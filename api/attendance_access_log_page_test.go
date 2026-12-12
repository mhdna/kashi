package api

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	db "github.com/mhdna/kashi/db/sqlc"
	"github.com/stretchr/testify/require"
)

type accessLogPageAnswer struct {
	Entries []db.ListAttendanceAccessLogPageRow `json:"entries"`
	Next    *accessLogCursor                    `json:"next"`
	Counts  map[string]int64                    `json:"counts"`
	Tills   []accessLogTillAnswer               `json:"tills"`
}

func (r *accessLogRig) pageRaw(branchID int64, q url.Values) (int, []byte) {
	r.t.Helper()
	q.Set("branch_id", fmt.Sprint(branchID))
	req, err := http.NewRequest(http.MethodGet, "/access_log?"+q.Encode(), nil)
	require.NoError(r.t, err)
	addAuthorization(r.t, req, r.server.tokenMaker, authorizationTypeBearer, "operator", time.Minute)
	rec := r.do(req)
	return rec.Code, rec.Body.Bytes()
}

func (r *accessLogRig) page(branchID int64, q url.Values) accessLogPageAnswer {
	r.t.Helper()
	code, body := r.pageRaw(branchID, q)
	require.Equal(r.t, http.StatusOK, code, string(body))
	var out accessLogPageAnswer
	require.NoError(r.t, json.Unmarshal(body, &out))
	return out
}

// pageAll follows the cursor to the end and returns every entry id in order.
func (r *accessLogRig) pageAll(branchID int64, filter string, size int) []int64 {
	r.t.Helper()
	q := url.Values{"filter": {filter}, "page_size": {fmt.Sprint(size)}}
	var ids []int64
	for pages := 0; ; pages++ {
		require.Less(r.t, pages, 1000, "the cursor never ends")
		ans := r.page(branchID, q)
		require.LessOrEqual(r.t, len(ans.Entries), size)
		for _, e := range ans.Entries {
			ids = append(ids, e.DeviceEntryID)
		}
		if ans.Next == nil {
			return ids
		}
		require.Len(r.t, ans.Entries, size, "only the last page is short")
		q.Set("before_day", ans.Next.Day)
		q.Set("before_entry", fmt.Sprint(ans.Next.Entry))
	}
}

// With no day the page gets the whole log, newest day first, a page at a
// time, with counts over everything.
func TestAccessLogFeedPagesAcrossDays(t *testing.T) {
	rig := newAccessLogRig(t)
	rig.staff(rig.a, "Mahdi Abbas", "9")
	day1 := accessLogDay.AddDate(0, 0, -2)
	day2 := accessLogDay.AddDate(0, 0, -1)
	rig.sendOK(rig.a,
		punchEntry(1, "9", "Mahdi A.", 0, day1),
		punchEntry(2, "-", "Visitor", 1, day1.Add(time.Minute)),
		punchEntry(3, "9", "Mahdi A.", 0, day2),
		punchEntry(4, "77", "Not in kashi", 0, day2.Add(time.Minute)),
		punchEntry(5, "-", "Visitor", 1, accessLogDay),
	)
	rig.sendOK(rig.b, punchEntry(1, "9", "B", 0, accessLogDay))

	first := rig.page(rig.a.Branch.ID, url.Values{"page_size": {"2"}})
	require.EqualValues(t, []int64{5, 4}, []int64{first.Entries[0].DeviceEntryID, first.Entries[1].DeviceEntryID})
	require.Equal(t, &accessLogCursor{Day: "2026-12-09", Entry: 4}, first.Next)
	require.Equal(t, map[string]int64{"all": 5, "staff": 3, "visitors": 2, "refused": 2}, first.Counts)
	require.Equal(t, "Mahdi Abbas", rig.page(rig.a.Branch.ID, url.Values{"filter": {"staff"}}).Entries[1].SalespersonName)

	second := rig.page(rig.a.Branch.ID, url.Values{"page_size": {"2"}, "before_day": {"2026-12-09"}, "before_entry": {"4"}})
	require.EqualValues(t, 3, second.Entries[0].DeviceEntryID)
	require.EqualValues(t, 2, second.Entries[1].DeviceEntryID)
	require.Equal(t, []int64{1}, rig.idsAfter(rig.a.Branch.ID, *second.Next))

	// Exactly a full last page: no next cursor.
	require.Nil(t, rig.page(rig.a.Branch.ID, url.Values{"page_size": {"5"}}).Next)
	require.Equal(t, []int64{5, 4, 3, 2, 1}, rig.pageAll(rig.a.Branch.ID, "all", 2))
	require.Equal(t, []int64{4, 3, 1}, rig.pageAll(rig.a.Branch.ID, "staff", 2))
	require.Equal(t, []int64{5, 2}, rig.pageAll(rig.a.Branch.ID, "visitors", 1))
	require.Equal(t, []int64{5, 2}, rig.pageAll(rig.a.Branch.ID, "refused", 10))

	// A day picked on the page starts the feed at that day's end.
	require.Equal(t, []int64{4, 3}, rig.idsAfter(rig.a.Branch.ID, accessLogCursor{Day: "2026-12-10", Entry: 0})[:2])

	// The other branch sees only its own.
	other := rig.page(rig.b.Branch.ID, url.Values{})
	require.Len(t, other.Entries, 1)
	require.Equal(t, int64(1), other.Counts["all"])

	empty := rig.page(rig.a.Branch.ID+rig.b.Branch.ID+1000, url.Values{})
	require.Empty(t, empty.Entries)
	require.NotNil(t, empty.Entries, "an empty list, not null")
	require.Nil(t, empty.Next)
	require.Equal(t, map[string]int64{"all": 0, "staff": 0, "visitors": 0, "refused": 0}, empty.Counts)
}

func (r *accessLogRig) idsAfter(branchID int64, c accessLogCursor) []int64 {
	ans := r.page(branchID, url.Values{"before_day": {c.Day}, "before_entry": {fmt.Sprint(c.Entry)}})
	ids := []int64{}
	for _, e := range ans.Entries {
		ids = append(ids, e.DeviceEntryID)
	}
	return ids
}

func TestAccessLogFeedBadInput(t *testing.T) {
	rig := newAccessLogRig(t)
	for _, q := range []url.Values{
		{"filter": {"everyone"}},
		{"before_day": {"10/12/2026"}},
		{"page_size": {"x"}},
	} {
		code, body := rig.pageRaw(rig.a.Branch.ID, q)
		require.Equal(t, http.StatusBadRequest, code, "%v: %s", q, body)
	}
	many := make([]branchAccessLogEntry, accessLogMaxPage+5)
	for i := range many {
		many[i] = punchEntry(int64(i+1), "9", "A", 0, accessLogDay)
	}
	rig.sendOK(rig.a, many...)
	big := rig.page(rig.a.Branch.ID, url.Values{"page_size": {"100000"}})
	require.Len(t, big.Entries, accessLogMaxPage, "the page size is capped")
	require.NotNil(t, big.Next)
	require.Len(t, rig.page(rig.a.Branch.ID, url.Values{}).Entries, accessLogDefaultPage)
}

// Hundreds of random entries over many days and random page sizes: following
// the cursor returns every matching entry exactly once, newest first, and the
// counts equal what the pages hold.
func TestAccessLogFeedRandomizedPagesCoverEverything(t *testing.T) {
	rig := newAccessLogRig(t)
	rng := rand.New(rand.NewSource(11))
	type sent struct {
		id      int64
		day     string
		staff   bool
		refused bool
	}
	var all []sent
	var batch []branchAccessLogEntry
	for id := int64(1); id <= 400; id++ {
		at := accessLogDay.AddDate(0, 0, -rng.Intn(20)).Add(time.Duration(rng.Intn(600)) * time.Minute)
		user := "-"
		if rng.Intn(3) > 0 {
			user = fmt.Sprint(rng.Intn(5) + 1)
		}
		status := int32(0)
		if rng.Intn(4) == 0 {
			status = 1
		}
		e := punchEntry(id, user, "N", status, at)
		batch = append(batch, e)
		all = append(all, sent{id: id, day: e.Day, staff: user != "-", refused: status != 0})
	}
	rng.Shuffle(len(batch), func(i, j int) { batch[i], batch[j] = batch[j], batch[i] })
	rig.sendOK(rig.a, batch[:250]...)
	rig.sendOK(rig.a, batch[250:]...)

	want := func(keep func(sent) bool) []int64 {
		var out []sent
		for _, s := range all {
			if keep(s) {
				out = append(out, s)
			}
		}
		// newest day first, then the machine's entry id
		for i := 1; i < len(out); i++ {
			for j := i; j > 0 && (out[j].day > out[j-1].day || (out[j].day == out[j-1].day && out[j].id > out[j-1].id)); j-- {
				out[j], out[j-1] = out[j-1], out[j]
			}
		}
		ids := make([]int64, len(out))
		for i, s := range out {
			ids[i] = s.id
		}
		return ids
	}
	filters := map[string]func(sent) bool{
		"all":      func(sent) bool { return true },
		"staff":    func(s sent) bool { return s.staff },
		"visitors": func(s sent) bool { return !s.staff },
		"refused":  func(s sent) bool { return s.refused },
	}
	counts := rig.page(rig.a.Branch.ID, url.Values{}).Counts
	for name, keep := range filters {
		expected := want(keep)
		require.EqualValues(t, len(expected), counts[name], name)
		for range 5 {
			size := rng.Intn(40) + 1
			require.Equal(t, expected, rig.pageAll(rig.a.Branch.ID, name, size), "%s, pages of %d", name, size)
		}
	}
	require.Equal(t, counts["all"], counts["staff"]+counts["visitors"], "staff and visitors add up to all")
}

// The page's feed tests read this real answer (ui/src/pages/access-log.test.js).
func TestAccessLogFeedFixture(t *testing.T) {
	rig := newAccessLogRig(t)
	rig.staff(rig.a, "Mahdi Abbas", "9")
	prev := accessLogDay.AddDate(0, 0, -1)
	rig.sendOK(rig.a,
		punchEntry(10, "9", "Mahdi A.", 0, prev),
		punchEntry(11, "-", "Visitor", 1, prev.Add(time.Hour)),
		punchEntry(12, "9", "Mahdi A.", 0, accessLogDay),
		punchEntry(13, "-", "Visitor", 1, accessLogDay.Add(time.Minute)),
	)
	require.Equal(t, http.StatusOK, rig.picture(rig.a, 13, testJPEG(t, 64, 48)).Code)
	rig.report(rig.a, `{"enabled":true,"panel_password_set":true,"last_entry_id":13,"waiting":0,"pictures_waiting":0,"read_error":"","send_error":"","last_read_at":"2026-12-10T18:05:00+02:00"}`)
	pages := []map[string]any{}
	q := url.Values{"page_size": {"3"}}
	for {
		code, body := rig.pageRaw(rig.a.Branch.ID, q)
		require.Equal(t, http.StatusOK, code)
		var answer map[string]any
		require.NoError(t, json.Unmarshal(body, &answer))
		for _, e := range answer["entries"].([]any) {
			row := e.(map[string]any)
			row["id"] = row["device_entry_id"]
			row["branch_id"] = 3
			if sp, ok := row["salesperson_id"].(map[string]any); ok && sp["Valid"] == true {
				sp["Int64"] = 41
			}
		}
		for _, till := range answer["tills"].([]any) {
			row := till.(map[string]any)
			row["code"] = "CT"
			row["reported_at"] = "2026-12-10T16:05:00Z"
		}
		pages = append(pages, answer)
		next, _ := answer["next"].(map[string]any)
		if next == nil {
			break
		}
		q.Set("before_day", next["day"].(string))
		q.Set("before_entry", fmt.Sprint(next["entry"]))
	}
	require.Len(t, pages, 2)
	data, err := json.MarshalIndent(pages, "", "  ")
	require.NoError(t, err)
	path := filepath.Join("..", "ui", "src", "utils", "testdata", "access_log_pages.json")
	require.NoError(t, os.WriteFile(path, append(data, '\n'), 0o644))
}

// A day range and a name search narrow both the entries and the counts.
func TestAccessLogFeedDayRangeAndSearch(t *testing.T) {
	rig := newAccessLogRig(t)
	rig.staff(rig.a, "Roula Khalefe", "9")
	d := func(n int) time.Time { return accessLogDay.AddDate(0, 0, n) }
	rig.sendOK(rig.a,
		punchEntry(1, "9", "R. K.", 0, d(-10)),
		punchEntry(2, "-", "Visitor", 1, d(-5)),
		punchEntry(3, "9", "R. K.", 0, d(-5)),
		punchEntry(4, "77", "Hawraa 50%_off", 0, d(-1)),
		punchEntry(5, "-", "Visitor", 1, d(0)),
	)
	ids := func(q url.Values) ([]int64, map[string]int64) {
		ans := rig.page(rig.a.Branch.ID, q)
		out := []int64{}
		for _, e := range ans.Entries {
			out = append(out, e.DeviceEntryID)
		}
		return out, ans.Counts
	}

	got, counts := ids(url.Values{"from_day": {"2026-12-05"}, "to_day": {"2026-12-09"}})
	require.Equal(t, []int64{4, 3, 2}, got, "both ends included")
	require.Equal(t, map[string]int64{"all": 3, "staff": 2, "visitors": 1, "refused": 1}, counts)
	got, _ = ids(url.Values{"from_day": {"2026-12-09"}, "to_day": {"2026-12-05"}})
	require.Equal(t, []int64{4, 3, 2}, got, "a reversed range is swapped")
	got, _ = ids(url.Values{"from_day": {"2026-12-09"}})
	require.Equal(t, []int64{5, 4}, got, "from only")
	got, _ = ids(url.Values{"to_day": {"2026-11-30"}})
	require.Equal(t, []int64{1}, got, "to only")
	got, _ = ids(url.Values{"from_day": {"2026-12-10"}, "to_day": {"2026-12-10"}})
	require.Equal(t, []int64{5}, got, "one day")
	got, _ = ids(url.Values{"from_day": {"2026-12-05"}, "to_day": {"2026-12-05"}, "filter": {"refused"}})
	require.Equal(t, []int64{2}, got)

	got, counts = ids(url.Values{"q": {"roula"}})
	require.Equal(t, []int64{3, 1}, got, "kashi's name, any case")
	require.Equal(t, int64(2), counts["all"])
	got, _ = ids(url.Values{"q": {"  r. k. "}})
	require.Equal(t, []int64{3, 1}, got, "the machine's spelling, trimmed")
	got, _ = ids(url.Values{"q": {"%"}})
	require.Equal(t, []int64{4}, got, "% is a letter, not a wildcard")
	got, _ = ids(url.Values{"q": {"_"}})
	require.Equal(t, []int64{4}, got)
	got, counts = ids(url.Values{"q": {"nobody"}})
	require.Empty(t, got)
	require.Equal(t, int64(0), counts["all"])

	// Paging within a range still ends inside it.
	q := url.Values{"from_day": {"2026-12-05"}, "page_size": {"1"}}
	var all []int64
	for {
		ans := rig.page(rig.a.Branch.ID, q)
		for _, e := range ans.Entries {
			all = append(all, e.DeviceEntryID)
		}
		if ans.Next == nil {
			break
		}
		q.Set("before_day", ans.Next.Day)
		q.Set("before_entry", fmt.Sprint(ans.Next.Entry))
	}
	require.Equal(t, []int64{5, 4, 3, 2}, all)

	for _, bad := range []url.Values{{"from_day": {"x"}}, {"to_day": {"12/10/2026"}}} {
		code, _ := rig.pageRaw(rig.a.Branch.ID, bad)
		require.Equal(t, http.StatusBadRequest, code)
	}
}
