package api

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	_ "github.com/lib/pq"
	db "github.com/mhdna/kashi/db/sqlc"
	"github.com/mhdna/kashi/util"
	"github.com/stretchr/testify/require"
)

// accessLogRig is kashi on a real database with two branches whose tills
// send their attendance machine's access log.
type accessLogRig struct {
	t      *testing.T
	conn   *sql.DB
	store  db.Store
	server *Server
	a, b   db.CreateBranchTxResult
	dir    string
}

const accessLogTestKey = "access-log-key"

func newAccessLogRig(t *testing.T) *accessLogRig {
	t.Helper()
	config, err := util.LoadConfig("..")
	require.NoError(t, err)
	conn, err := sql.Open(config.DBDriver, config.DBSource)
	require.NoError(t, err)
	t.Cleanup(func() { conn.Close() })
	if err := conn.Ping(); err != nil {
		t.Skipf("no database: %v", err)
	}
	store := db.NewStore(conn)
	hash, err := util.HashPassword(accessLogTestKey)
	require.NoError(t, err)
	rig := &accessLogRig{t: t, conn: conn, store: store, dir: t.TempDir()}
	for _, branch := range []*db.CreateBranchTxResult{&rig.a, &rig.b} {
		*branch, err = store.CreateBranchTx(context.Background(), db.CreateBranchTxParams{
			Name: util.RandomString(10), Code: util.RandomString(6), RegisterAPIKeyHash: hash,
		})
		require.NoError(t, err)
	}
	rig.server = newTestServer(t, store)
	rig.server.config.AccessLogStorageDir = rig.dir
	return rig
}

func (r *accessLogRig) do(req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	r.server.router.ServeHTTP(rec, req)
	return rec
}

func (r *accessLogRig) send(branch db.CreateBranchTxResult, entries ...branchAccessLogEntry) *httptest.ResponseRecorder {
	r.t.Helper()
	raw, err := json.Marshal(map[string]any{"entries": entries})
	require.NoError(r.t, err)
	req, err := http.NewRequest(http.MethodPost, "/branch/access_log", bytes.NewReader(raw))
	require.NoError(r.t, err)
	req.Header.Set(branchCodeHeaderKey, branch.Register.Code)
	req.Header.Set(branchKeyHeaderKey, accessLogTestKey)
	req.Header.Set("Content-Type", "application/json")
	return r.do(req)
}

func (r *accessLogRig) sendOK(branch db.CreateBranchTxResult, entries ...branchAccessLogEntry) int64 {
	r.t.Helper()
	rec := r.send(branch, entries...)
	require.Equal(r.t, http.StatusOK, rec.Code, rec.Body.String())
	var out struct{ Inserted int64 }
	require.NoError(r.t, json.Unmarshal(rec.Body.Bytes(), &out))
	return out.Inserted
}

func (r *accessLogRig) picture(branch db.CreateBranchTxResult, deviceEntryID int64, data []byte) *httptest.ResponseRecorder {
	r.t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	if data != nil {
		fw, err := mw.CreateFormFile("picture", "snapshot.jpg")
		require.NoError(r.t, err)
		_, _ = fw.Write(data)
	}
	require.NoError(r.t, mw.Close())
	req, err := http.NewRequest(http.MethodPut, fmt.Sprintf("/branch/access_log/%d/picture", deviceEntryID), &body)
	require.NoError(r.t, err)
	req.Header.Set(branchCodeHeaderKey, branch.Register.Code)
	req.Header.Set(branchKeyHeaderKey, accessLogTestKey)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	return r.do(req)
}

func (r *accessLogRig) list(branchID int64, day string) []db.ListAttendanceAccessLogRow {
	r.t.Helper()
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("/access_log?branch_id=%d&day=%s", branchID, day), nil)
	require.NoError(r.t, err)
	addAuthorization(r.t, req, r.server.tokenMaker, authorizationTypeBearer, "operator", time.Minute)
	rec := r.do(req)
	require.Equal(r.t, http.StatusOK, rec.Code, rec.Body.String())
	var out struct {
		Entries []db.ListAttendanceAccessLogRow `json:"entries"`
	}
	require.NoError(r.t, json.Unmarshal(rec.Body.Bytes(), &out))
	return out.Entries
}

// report sends a till's settings report with the given access_log_status
// ("" for a till too old to send one).
func (r *accessLogRig) report(branch db.CreateBranchTxResult, status string) {
	r.t.Helper()
	body := `{"branch_name":"x"}`
	if status != "" {
		body = `{"branch_name":"x","access_log_status":` + status + `}`
	}
	req, err := http.NewRequest(http.MethodPut, "/branch/settings", strings.NewReader(body))
	require.NoError(r.t, err)
	req.Header.Set(branchCodeHeaderKey, branch.Register.Code)
	req.Header.Set(branchKeyHeaderKey, accessLogTestKey)
	req.Header.Set("Content-Type", "application/json")
	rec := r.do(req)
	require.Equal(r.t, http.StatusOK, rec.Code, rec.Body.String())
}

type accessLogTillAnswer struct {
	Code       string          `json:"code"`
	ReportedAt *time.Time      `json:"reported_at"`
	Status     json.RawMessage `json:"status"`
}

func (r *accessLogRig) tills(branchID int64) []accessLogTillAnswer {
	r.t.Helper()
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("/access_log?branch_id=%d&day=2026-12-10", branchID), nil)
	require.NoError(r.t, err)
	addAuthorization(r.t, req, r.server.tokenMaker, authorizationTypeBearer, "operator", time.Minute)
	rec := r.do(req)
	require.Equal(r.t, http.StatusOK, rec.Code, rec.Body.String())
	var out struct {
		Tills []accessLogTillAnswer `json:"tills"`
	}
	require.NoError(r.t, json.Unmarshal(rec.Body.Bytes(), &out))
	return out.Tills
}

func (r *accessLogRig) staff(branch db.CreateBranchTxResult, name, attendanceID string) db.Salesperson {
	r.t.Helper()
	ctx := context.Background()
	sp, err := r.store.CreateBranchSalesperson(ctx, db.CreateBranchSalespersonParams{
		Name: name, BranchID: sql.NullInt64{Int64: branch.Branch.ID, Valid: true}, IsSalesperson: true,
	})
	require.NoError(r.t, err)
	sp, err = r.store.SetSalespersonAttendanceID(ctx, db.SetSalespersonAttendanceIDParams{ID: sp.ID, AttendanceUserID: attendanceID})
	require.NoError(r.t, err)
	return sp
}

// The two shapes seen on the Centro machine: a staff face punch and a
// refused visitor.
func punchEntry(id int64, userID, name string, status int32, at time.Time) branchAccessLogEntry {
	door := "A"
	if userID == "-" {
		door = ""
	}
	return branchAccessLogEntry{DeviceEntryID: id, DeviceUserID: userID, Name: name, Method: 4, Door: door, Status: status,
		HappenedAt: at.Format(time.RFC3339), Day: at.Format("2006-01-02"), HasPicture: true}
}

var accessLogDay = time.Date(2026, 12, 10, 18, 0, 38, 0, time.FixedZone("Beirut", 2*3600))

func TestAccessLogStoresStaffAndVisitorsAndRepeatsAreNoOps(t *testing.T) {
	rig := newAccessLogRig(t)
	mahdi := rig.staff(rig.a, "Mahdi Abbas", "9")
	rig.staff(rig.b, "Other branch, same ID", "9")

	entries := []branchAccessLogEntry{
		punchEntry(16822, "9", "Mahdi A.", 0, accessLogDay),
		punchEntry(16823, "-", "Visitor", 1, accessLogDay.Add(time.Minute)),
		punchEntry(16824, "77", "Not in kashi", 0, accessLogDay.Add(2*time.Minute)),
	}
	require.EqualValues(t, 3, rig.sendOK(rig.a, entries...))
	require.EqualValues(t, 0, rig.sendOK(rig.a, entries...), "a resend stores nothing new")
	require.EqualValues(t, 1, rig.sendOK(rig.a, entries[0], punchEntry(16825, "9", "Mahdi A.", 0, accessLogDay.Add(time.Hour))))

	rows := rig.list(rig.a.Branch.ID, "2026-12-10")
	require.Len(t, rows, 4)
	require.EqualValues(t, []int64{16825, 16824, 16823, 16822}, []int64{rows[0].DeviceEntryID, rows[1].DeviceEntryID, rows[2].DeviceEntryID, rows[3].DeviceEntryID}, "newest first")
	staff := rows[3]
	require.Equal(t, mahdi.ID, staff.SalespersonID.Int64, "linked by attendance ID within the branch")
	require.Equal(t, "Mahdi Abbas", staff.SalespersonName)
	require.Equal(t, "Mahdi A.", staff.Name)
	require.EqualValues(t, 4, staff.Method)
	require.Equal(t, "A", staff.Door)
	require.True(t, staff.HappenedAt.Time.Equal(accessLogDay))
	require.True(t, staff.HasPicture)
	require.False(t, staff.PictureReady)
	visitor := rows[2]
	require.False(t, visitor.SalespersonID.Valid)
	require.Equal(t, "", visitor.DeviceUserID, "the machine's '-' is nobody")
	require.EqualValues(t, 1, visitor.Status)
	require.False(t, rows[1].SalespersonID.Valid, "an ID nobody in this branch has stays unlinked")

	entry, err := rig.store.GetAttendanceAccessLogEntry(context.Background(), db.GetAttendanceAccessLogEntryParams{BranchID: rig.a.Branch.ID, DeviceEntryID: 16822})
	require.NoError(t, err)
	require.Equal(t, rig.a.Register.ID, entry.RegisterID.Int64)

	require.Empty(t, rig.list(rig.a.Branch.ID, "2026-12-11"))
	require.Empty(t, rig.list(rig.b.Branch.ID, "2026-12-10"))

	// The Access log page's tests read this real answer
	// (ui/src/utils/accessLog.test.js, ui/src/pages/access-log.test.js).
	require.Equal(t, http.StatusOK, rig.picture(rig.a, 16823, testJPEG(t, 64, 48)).Code)
	rig.report(rig.a, `{"enabled":true,"panel_password_set":true,"last_entry_id":16824,"waiting":0,"pictures_waiting":0,"read_error":"","send_error":"","last_read_at":"2026-12-10T18:05:00+02:00"}`)
	writeAccessLogFixture(t, rig, rig.a.Branch.ID, "2026-12-10")
}

func writeAccessLogFixture(t *testing.T, rig *accessLogRig, branchID int64, day string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("/access_log?branch_id=%d&day=%s", branchID, day), nil)
	require.NoError(t, err)
	addAuthorization(t, req, rig.server.tokenMaker, authorizationTypeBearer, "operator", time.Minute)
	rec := rig.do(req)
	require.Equal(t, http.StatusOK, rec.Code)
	var answer map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &answer))
	// Ids differ on every run; the page only passes them back.
	for i, e := range answer["entries"].([]any) {
		row := e.(map[string]any)
		row["id"] = i + 1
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
	data, err := json.MarshalIndent(answer, "", "  ")
	require.NoError(t, err)
	path := filepath.Join("..", "ui", "src", "utils", "testdata", "access_log.json")
	require.NoError(t, os.WriteFile(path, append(data, '\n'), 0o644))
}

// Two branches' machines number their entries independently.
func TestAccessLogSameEntryIDInAnotherBranch(t *testing.T) {
	rig := newAccessLogRig(t)
	require.EqualValues(t, 1, rig.sendOK(rig.a, punchEntry(5, "9", "In A", 0, accessLogDay)))
	require.EqualValues(t, 1, rig.sendOK(rig.b, punchEntry(5, "9", "In B", 0, accessLogDay)))
	require.Equal(t, "In A", rig.list(rig.a.Branch.ID, "2026-12-10")[0].Name)
	require.Equal(t, "In B", rig.list(rig.b.Branch.ID, "2026-12-10")[0].Name)

	// Branch B's picture lands on its own entry 5, never on A's.
	jpg := testJPEG(t, 64, 48)
	require.Equal(t, http.StatusOK, rig.picture(rig.b, 5, jpg).Code)
	require.False(t, rig.list(rig.a.Branch.ID, "2026-12-10")[0].PictureReady)
	require.True(t, rig.list(rig.b.Branch.ID, "2026-12-10")[0].PictureReady)
	// B has no entry 6; A's entry 6 is no business of B's.
	rig.sendOK(rig.a, punchEntry(6, "9", "Only A", 0, accessLogDay))
	require.Equal(t, http.StatusNotFound, rig.picture(rig.b, 6, jpg).Code)
}

func TestAccessLogPictures(t *testing.T) {
	rig := newAccessLogRig(t)
	require.Equal(t, http.StatusNotFound, rig.picture(rig.a, 1, testJPEG(t, 64, 48)).Code, "a picture before its entry")
	rig.sendOK(rig.a, punchEntry(1, "9", "A", 0, accessLogDay), punchEntry(2, "9", "B", 0, accessLogDay))

	require.Equal(t, http.StatusBadRequest, rig.picture(rig.a, 1, nil).Code, "no file")
	require.Equal(t, http.StatusBadRequest, rig.picture(rig.a, 1, []byte("<html>not found</html>")).Code)
	require.Equal(t, http.StatusBadRequest, rig.picture(rig.a, 1, append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, make([]byte, 30)...)).Code, "a broken JPEG")
	huge := append(testJPEG(t, 8, 8), make([]byte, maxAccessPictureBytes)...)
	require.Equal(t, http.StatusBadRequest, rig.picture(rig.a, 1, huge).Code)

	jpg := testJPEG(t, 64, 48)
	rec := rig.picture(rig.a, 1, jpg)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), `"stored":true`)
	rec = rig.picture(rig.a, 1, testJPEG(t, 32, 32))
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), `"stored":false`, "a repeat keeps the first picture")
	require.Equal(t, http.StatusOK, rig.picture(rig.a, 2, testPNG(t, 20, 20)).Code)

	entry, err := rig.store.GetAttendanceAccessLogEntry(context.Background(), db.GetAttendanceAccessLogEntryParams{BranchID: rig.a.Branch.ID, DeviceEntryID: 1})
	require.NoError(t, err)
	require.Equal(t, filepath.Join(rig.dir, strconv.FormatInt(rig.a.Branch.ID, 10), "2026-12-10", "1.jpg"), entry.PicturePath)
	onDisk, err := os.ReadFile(entry.PicturePath)
	require.NoError(t, err)
	require.Equal(t, jpg, onDisk)
	require.NotEmpty(t, entry.PictureSha)

	// The admin page gets the same bytes.
	req, _ := http.NewRequest(http.MethodGet, fmt.Sprintf("/access_log/%d/picture", entry.ID), nil)
	addAuthorization(t, req, rig.server.tokenMaker, authorizationTypeBearer, "operator", time.Minute)
	got := rig.do(req)
	require.Equal(t, http.StatusOK, got.Code)
	require.Equal(t, jpg, got.Body.Bytes())

	other, err := rig.store.GetAttendanceAccessLogEntry(context.Background(), db.GetAttendanceAccessLogEntryParams{BranchID: rig.a.Branch.ID, DeviceEntryID: 2})
	require.NoError(t, err)
	require.Equal(t, ".png", filepath.Ext(other.PicturePath))

	rig.sendOK(rig.a, punchEntry(3, "9", "C", 0, accessLogDay))
	third, _ := rig.store.GetAttendanceAccessLogEntry(context.Background(), db.GetAttendanceAccessLogEntryParams{BranchID: rig.a.Branch.ID, DeviceEntryID: 3})
	req, _ = http.NewRequest(http.MethodGet, fmt.Sprintf("/access_log/%d/picture", third.ID), nil)
	addAuthorization(t, req, rig.server.tokenMaker, authorizationTypeBearer, "operator", time.Minute)
	require.Equal(t, http.StatusNotFound, rig.do(req).Code, "no picture yet")
}

func TestAccessLogAuthAndBadInput(t *testing.T) {
	rig := newAccessLogRig(t)
	req, _ := http.NewRequest(http.MethodPost, "/branch/access_log", bytes.NewReader([]byte(`{"entries":[]}`)))
	req.Header.Set(branchCodeHeaderKey, rig.a.Register.Code)
	req.Header.Set(branchKeyHeaderKey, "wrong")
	require.Equal(t, http.StatusUnauthorized, rig.do(req).Code)

	req, _ = http.NewRequest(http.MethodGet, "/access_log?branch_id=1&day=2026-12-10", nil)
	require.Equal(t, http.StatusUnauthorized, rig.do(req).Code, "the admin list needs a login")

	good := punchEntry(1, "9", "A", 0, accessLogDay)
	require.Equal(t, http.StatusBadRequest, rig.send(rig.a).Code, "no entries")
	bad := good
	bad.Day = "10/12/2026"
	require.Equal(t, http.StatusBadRequest, rig.send(rig.a, bad).Code)
	bad = good
	bad.HappenedAt = "2026-12-10 18:00"
	require.Equal(t, http.StatusBadRequest, rig.send(rig.a, bad).Code)
	bad = good
	bad.DeviceEntryID = 0
	require.Equal(t, http.StatusBadRequest, rig.send(rig.a, bad).Code)
	many := make([]branchAccessLogEntry, maxAccessLogBatch+1)
	for i := range many {
		many[i] = punchEntry(int64(i+1), "9", "A", 0, accessLogDay)
	}
	require.Equal(t, http.StatusBadRequest, rig.send(rig.a, many...).Code)
	require.Empty(t, rig.list(rig.a.Branch.ID, "2026-12-10"), "a refused batch stores nothing")

	// No happened_at (a time the till could not read) still keeps the day.
	noTime := good
	noTime.HappenedAt = ""
	require.EqualValues(t, 1, rig.sendOK(rig.a, noTime))
	require.False(t, rig.list(rig.a.Branch.ID, "2026-12-10")[0].HappenedAt.Valid)
	// A long name is cut, not refused.
	long := punchEntry(2, "9", string(bytes.Repeat([]byte("é"), 300)), 0, accessLogDay)
	rig.sendOK(rig.a, long)
	require.Len(t, []rune(rig.list(rig.a.Branch.ID, "2026-12-10")[0].Name), accessLogNameMaxRunes)
}

// By default the whole history stays: nothing is ever deleted.
func TestAccessLogKeepsTheWholeHistoryByDefault(t *testing.T) {
	rig := newAccessLogRig(t)
	now := time.Date(2026, 12, 10, 3, 0, 0, 0, time.UTC)
	ancient := now.AddDate(-2, 0, 0)
	rig.sendOK(rig.a, punchEntry(1, "9", "Two years ago", 0, ancient), punchEntry(2, "9", "New", 0, now))
	require.Equal(t, http.StatusOK, rig.picture(rig.a, 1, testJPEG(t, 16, 16)).Code)
	entry, _ := rig.store.GetAttendanceAccessLogEntry(context.Background(), db.GetAttendanceAccessLogEntryParams{BranchID: rig.a.Branch.ID, DeviceEntryID: 1})

	n, err := rig.server.cleanAccessLog(context.Background(), now)
	require.NoError(t, err)
	require.Zero(t, n)
	require.Len(t, rig.list(rig.a.Branch.ID, ancient.Format("2006-01-02")), 1, "a two-year-old entry stays")
	_, statErr := os.Stat(entry.PicturePath)
	require.NoError(t, statErr, "and its picture")

	// RunAccessLogCleanup returns at once with no limit (it would block on its ticker otherwise).
	done := make(chan struct{})
	go func() { rig.server.RunAccessLogCleanup(context.Background()); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("the clean-up runs with no limit set")
	}
}

// ACCESS_LOG_KEEP_DAYS, when set, deletes older entries and their pictures.
func TestAccessLogCleanupKeepsTheSetDays(t *testing.T) {
	rig := newAccessLogRig(t)
	rig.server.config.AccessLogKeepDays = 90
	now := time.Date(2026, 12, 10, 3, 0, 0, 0, time.UTC)
	old := now.AddDate(0, 0, -91)
	edge := now.AddDate(0, 0, -90)
	rig.sendOK(rig.a, punchEntry(1, "9", "Old", 0, old), punchEntry(2, "9", "Edge", 0, edge), punchEntry(3, "9", "New", 0, now))
	for _, id := range []int64{1, 2, 3} {
		require.Equal(t, http.StatusOK, rig.picture(rig.a, id, testJPEG(t, 16, 16)).Code)
	}
	oldEntry, _ := rig.store.GetAttendanceAccessLogEntry(context.Background(), db.GetAttendanceAccessLogEntryParams{BranchID: rig.a.Branch.ID, DeviceEntryID: 1})

	_, err := rig.server.cleanAccessLog(context.Background(), now)
	require.NoError(t, err)
	_, err = rig.store.GetAttendanceAccessLogEntry(context.Background(), db.GetAttendanceAccessLogEntryParams{BranchID: rig.a.Branch.ID, DeviceEntryID: 1})
	require.ErrorIs(t, err, sql.ErrNoRows)
	_, statErr := os.Stat(oldEntry.PicturePath)
	require.True(t, os.IsNotExist(statErr), "the old picture file is gone")
	require.Len(t, rig.list(rig.a.Branch.ID, edge.Format("2006-01-02")), 1, "exactly 90 days is kept")
	require.Len(t, rig.list(rig.a.Branch.ID, now.Format("2006-01-02")), 1)
}

// Hundreds of entries sent in random batches, shuffled, with repeats and
// from both branches: every entry is stored exactly once, as sent.
func TestAccessLogRandomizedBatchesStoreEachEntryOnce(t *testing.T) {
	rig := newAccessLogRig(t)
	rig.staff(rig.a, "Staff 9", "9")
	rng := rand.New(rand.NewSource(7))
	want := map[int64]map[int64]branchAccessLogEntry{rig.a.Branch.ID: {}, rig.b.Branch.ID: {}}
	branches := []db.CreateBranchTxResult{rig.a, rig.b}
	var sent []branchAccessLogEntry
	for i := 0; i < 600; i++ {
		id := int64(1 + rng.Intn(400))
		user, name, status := "9", "Staff", int32(0)
		if rng.Intn(3) == 0 {
			user, name, status = "-", "Visitor", 1
		}
		e := punchEntry(id, user, name, status, accessLogDay.Add(time.Duration(rng.Intn(36000))*time.Second))
		sent = append(sent, e)
	}
	inserted := map[int64]int64{}
	for len(sent) > 0 {
		n := 1 + rng.Intn(60)
		if n > len(sent) {
			n = len(sent)
		}
		batch := sent[:n]
		sent = sent[n:]
		branch := branches[rng.Intn(2)]
		// Within one request the first copy of an id wins, as on the till.
		for _, e := range batch {
			if _, ok := want[branch.Branch.ID][e.DeviceEntryID]; !ok {
				want[branch.Branch.ID][e.DeviceEntryID] = e
			}
		}
		inserted[branch.Branch.ID] += rig.sendOK(branch, batch...)
		if rng.Intn(4) == 0 {
			inserted[branch.Branch.ID] += rig.sendOK(branch, batch...)
		}
	}
	for _, branch := range branches {
		byDay := map[int64]db.ListAttendanceAccessLogRow{}
		for d := 0; d < 2; d++ {
			for _, row := range rig.list(branch.Branch.ID, accessLogDay.AddDate(0, 0, d).Format("2006-01-02")) {
				_, dup := byDay[row.DeviceEntryID]
				require.False(t, dup, "entry %d stored twice", row.DeviceEntryID)
				byDay[row.DeviceEntryID] = row
			}
		}
		require.Len(t, byDay, len(want[branch.Branch.ID]))
		require.EqualValues(t, len(want[branch.Branch.ID]), inserted[branch.Branch.ID], "inserted counts add up to what is stored")
		for id, e := range want[branch.Branch.ID] {
			row := byDay[id]
			require.Equal(t, e.Name, row.Name)
			require.Equal(t, e.Status, row.Status)
			at, _ := time.Parse(time.RFC3339, e.HappenedAt)
			require.True(t, row.HappenedAt.Time.Equal(at))
			require.Equal(t, e.Day, row.Day.Format("2006-01-02"))
			require.Equal(t, branch.Branch.ID == rig.a.Branch.ID && e.DeviceUserID == "9", row.SalespersonID.Valid)
		}
	}
}

// punchWithPicture sends one entry and its snapshot, as the till does.
func (r *accessLogRig) punchWithPicture(branch db.CreateBranchTxResult, e branchAccessLogEntry, picture []byte) {
	r.t.Helper()
	r.sendOK(branch, e)
	rec := r.picture(branch, e.DeviceEntryID, picture)
	require.Equal(r.t, http.StatusOK, rec.Code, rec.Body.String())
}

func (r *accessLogRig) photo(id int64) (db.Salesperson, []byte, string) {
	r.t.Helper()
	sp, err := r.store.GetSalesperson(context.Background(), id)
	require.NoError(r.t, err)
	photo, err := r.store.GetSalespersonPhoto(context.Background(), id)
	if errors.Is(err, sql.ErrNoRows) {
		return sp, nil, ""
	}
	require.NoError(r.t, err)
	return sp, photo.Data, photo.Source
}

func (r *accessLogRig) tillPhotoStatus(branch db.CreateBranchTxResult, id int64) int {
	req, _ := http.NewRequest(http.MethodGet, fmt.Sprintf("/branch/salesperson_photos/%d", id), nil)
	req.Header.Set(branchCodeHeaderKey, branch.Register.Code)
	req.Header.Set(branchKeyHeaderKey, accessLogTestKey)
	return r.do(req).Code
}

// The feature's case: someone added in kashi without a photo punches in by
// face, and that snapshot becomes their photo in kashi. The till is never
// given it to send back to the machine.
func TestPunchSnapshotBecomesStaffPhoto(t *testing.T) {
	rig := newAccessLogRig(t)
	rama := rig.staff(rig.a, "Rama", "15")
	before := time.Now().Add(-time.Hour)
	_, err := rig.conn.Exec(`UPDATE salespersons SET updated_at = $2 WHERE id = $1`, rama.ID, before)
	require.NoError(t, err)
	snap := testJPEG(t, 320, 240)
	rig.punchWithPicture(rig.a, punchEntry(1, "15", "Rama", 0, accessLogDay), snap)

	sp, data, source := rig.photo(rama.ID)
	require.Equal(t, snap, data)
	require.Equal(t, "punch", source)
	require.Equal(t, "punch", sp.PhotoSource)
	require.Equal(t, photoSha(snap), sp.PhotoSha)
	require.True(t, sp.UpdatedAt.After(before.Add(time.Minute)), "the salespersons feed carries the change")
	require.Equal(t, http.StatusNotFound, rig.tillPhotoStatus(rig.a, rama.ID), "a punch photo is not sent to the machine")

	// A second punch the same week leaves it alone.
	rig.punchWithPicture(rig.a, punchEntry(2, "15", "Rama", 0, accessLogDay.Add(time.Hour)), testJPEG(t, 300, 300))
	_, data, _ = rig.photo(rama.ID)
	require.Equal(t, snap, data)

	// A week later the newest punch replaces it.
	_, err = rig.conn.Exec(`UPDATE salesperson_photos SET updated_at = now() - interval '8 days' WHERE salesperson_id = $1`, rama.ID)
	require.NoError(t, err)
	newer := testJPEG(t, 400, 300)
	rig.punchWithPicture(rig.a, punchEntry(3, "15", "Rama", 0, accessLogDay.AddDate(0, 0, 8)), newer)
	sp, data, _ = rig.photo(rama.ID)
	require.Equal(t, newer, data)
	require.Equal(t, photoSha(newer), sp.PhotoSha)
}

func TestUploadedPhotoAlwaysWinsOverPunches(t *testing.T) {
	rig := newAccessLogRig(t)
	rama := rig.staff(rig.a, "Rama", "15")
	rig.punchWithPicture(rig.a, punchEntry(1, "15", "Rama", 0, accessLogDay), testJPEG(t, 320, 240))

	// Uploading replaces the punch photo, and the till may now fetch it.
	uploaded := testJPEG(t, 600, 600)
	rec := photoUpload(t, rig.server, strconv.FormatInt(rama.ID, 10), "photo", uploaded)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	sp, data, source := rig.photo(rama.ID)
	require.Equal(t, uploaded, data)
	require.Equal(t, "upload", source)
	require.Equal(t, "upload", sp.PhotoSource)
	require.Equal(t, http.StatusOK, rig.tillPhotoStatus(rig.a, rama.ID))

	// Even a much older upload is never replaced by a punch.
	_, err := rig.conn.Exec(`UPDATE salesperson_photos SET updated_at = now() - interval '400 days' WHERE salesperson_id = $1`, rama.ID)
	require.NoError(t, err)
	rig.punchWithPicture(rig.a, punchEntry(2, "15", "Rama", 0, accessLogDay), testJPEG(t, 320, 240))
	sp, data, source = rig.photo(rama.ID)
	require.Equal(t, uploaded, data)
	require.Equal(t, "upload", source)
	require.Equal(t, photoSha(uploaded), sp.PhotoSha)

	// Removing the photo clears the source; the next punch fills it again.
	req, _ := http.NewRequest(http.MethodDelete, fmt.Sprintf("/salespersons/%d/photo", rama.ID), nil)
	addAuthorization(t, req, rig.server.tokenMaker, authorizationTypeBearer, "operator", time.Minute)
	require.Equal(t, http.StatusOK, rig.do(req).Code)
	sp, data, _ = rig.photo(rama.ID)
	require.Nil(t, data)
	require.Equal(t, "", sp.PhotoSource)
	rig.punchWithPicture(rig.a, punchEntry(3, "15", "Rama", 0, accessLogDay), testJPEG(t, 320, 240))
	_, _, source = rig.photo(rama.ID)
	require.Equal(t, "punch", source)
}

// A punch photo chosen by hand (salesperson_photos.chosen) stays when newer
// punches come, still isn't sent to the machine, and an upload replaces it.
func TestChosenPunchPhotoStays(t *testing.T) {
	rig := newAccessLogRig(t)
	rama := rig.staff(rig.a, "Rama", "15")
	chosen := testJPEG(t, 320, 240)
	rig.punchWithPicture(rig.a, punchEntry(1, "15", "Rama", 0, accessLogDay), chosen)
	_, err := rig.conn.Exec(`UPDATE salesperson_photos SET chosen = true, updated_at = now() - interval '400 days' WHERE salesperson_id = $1`, rama.ID)
	require.NoError(t, err)

	rig.punchWithPicture(rig.a, punchEntry(2, "15", "Rama", 0, accessLogDay.AddDate(0, 0, 8)), testJPEG(t, 400, 300))
	sp, data, source := rig.photo(rama.ID)
	require.Equal(t, chosen, data)
	require.Equal(t, "punch", source)
	require.Equal(t, photoSha(chosen), sp.PhotoSha)
	require.Equal(t, http.StatusNotFound, rig.tillPhotoStatus(rig.a, rama.ID), "a chosen punch photo is still not sent to the machine")

	uploaded := testJPEG(t, 600, 600)
	rec := photoUpload(t, rig.server, strconv.FormatInt(rama.ID, 10), "photo", uploaded)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var stillChosen bool
	require.NoError(t, rig.conn.QueryRow(`SELECT chosen FROM salesperson_photos WHERE salesperson_id = $1`, rama.ID).Scan(&stillChosen))
	require.False(t, stillChosen, "an upload clears the flag")
	_, data, source = rig.photo(rama.ID)
	require.Equal(t, uploaded, data)
	require.Equal(t, "upload", source)
}

// Only a successful face punch of a known person, with a usable picture.
func TestOnlyGoodFacePunchesBecomePhotos(t *testing.T) {
	rig := newAccessLogRig(t)
	rama := rig.staff(rig.a, "Rama", "15")
	snap := testJPEG(t, 320, 240)
	refused := punchEntry(1, "15", "Rama", 1, accessLogDay)
	card := punchEntry(2, "15", "Rama", 0, accessLogDay)
	card.Method = 3
	visitor := punchEntry(3, "-", "Visitor", 0, accessLogDay)
	stranger := punchEntry(4, "99", "Nobody", 0, accessLogDay)
	tiny := punchEntry(5, "15", "Rama", 0, accessLogDay)
	for _, e := range []branchAccessLogEntry{refused, card, visitor, stranger} {
		rig.punchWithPicture(rig.a, e, snap)
	}
	rig.punchWithPicture(rig.a, tiny, testJPEG(t, 80, 60))
	sp, data, _ := rig.photo(rama.ID)
	require.Nil(t, data)
	require.Equal(t, "", sp.PhotoSha)

	// Branch B's machine using the same ID 15 is not Rama.
	rig.punchWithPicture(rig.b, punchEntry(6, "15", "Rama?", 0, accessLogDay), snap)
	_, data, _ = rig.photo(rama.ID)
	require.Nil(t, data)
}

// The Centro case: nothing arrived and the reason was only on the till. The
// till's reported status now comes with the day's answer, per till and only
// for that branch; a till that never reported shows null.
func TestAccessLogShowsWhatEachTillReported(t *testing.T) {
	rig := newAccessLogRig(t)
	tills := rig.tills(rig.a.Branch.ID)
	require.Len(t, tills, 1)
	require.Equal(t, rig.a.Register.Code, tills[0].Code)
	require.Nil(t, tills[0].ReportedAt)
	require.JSONEq(t, `null`, string(tills[0].Status))

	// An older till reports settings without a status.
	rig.report(rig.a, "")
	tills = rig.tills(rig.a.Branch.ID)
	require.NotNil(t, tills[0].ReportedAt)
	require.JSONEq(t, `null`, string(tills[0].Status))

	failing := `{"enabled":true,"panel_password_set":true,"last_entry_id":0,"waiting":0,"pictures_waiting":0,"read_error":"the attendance machine refused the panel password","send_error":"","last_read_at":""}`
	rig.report(rig.a, failing)
	tills = rig.tills(rig.a.Branch.ID)
	require.JSONEq(t, failing, string(tills[0].Status))
	require.JSONEq(t, `null`, string(rig.tills(rig.b.Branch.ID)[0].Status), "another branch's till")

	// A later report replaces it.
	good := `{"enabled":true,"panel_password_set":true,"last_entry_id":9,"waiting":0,"pictures_waiting":0,"read_error":"","send_error":"","last_read_at":"2026-12-11T10:00:00+02:00"}`
	rig.report(rig.a, good)
	require.JSONEq(t, good, string(rig.tills(rig.a.Branch.ID)[0].Status))
}
