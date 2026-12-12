package api

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	db "github.com/mhdna/kashi/db/sqlc"
	"github.com/stretchr/testify/require"
)

func TestPlanMachineStaffSync(t *testing.T) {
	staff := []db.Salesperson{
		{ID: 1, Name: "Lama D.", AttendanceUserID: "111"},
		{ID: 2, Name: "Rama", AttendanceUserID: "210", PhotoSource: "upload"},
		{ID: 3, Name: "Old", AttendanceUserID: "38 "},
		{ID: 4, Name: "No ID"},
	}
	machine := []machineUser{
		{"111", "Lama D."}, {"210", "Rama"}, {"38", "Fatima Ballita"},
		{"115", "Hawraa  Yassine"}, {"115", "dup"}, {"x", "Bad"}, {"", "Empty"}, {"2", ""},
	}
	plan := planMachineStaffSync(machine, staff, map[string]bool{"111": true, "210": true, "115": true})
	require.Equal(t, []machineUser{{"115", "Hawraa Yassine"}, {"2", "ID 2"}}, plan.ToAdd)
	require.Equal(t, []machinePhotoWant{{SalespersonID: 1, Name: "Lama D.", AttendanceUserID: "111"}}, plan.Photos)
	require.Equal(t, 1, plan.PhotosAfterAdd)
	require.Equal(t, 3, plan.Count())

	empty := planMachineStaffSync(nil, nil, nil)
	require.Equal(t, 0, empty.Count())
	require.NotNil(t, empty.ToAdd)
}

func (r *accessLogRig) reportMachineUsers(branch db.CreateBranchTxResult, users string) {
	r.t.Helper()
	req, err := http.NewRequest(http.MethodPut, "/branch/settings", strings.NewReader(`{"branch_name":"x","machine_users":`+users+`}`))
	require.NoError(r.t, err)
	req.Header.Set(branchCodeHeaderKey, branch.Register.Code)
	req.Header.Set(branchKeyHeaderKey, accessLogTestKey)
	req.Header.Set("Content-Type", "application/json")
	rec := r.do(req)
	require.Equal(r.t, http.StatusOK, rec.Code, rec.Body.String())
}

func (r *accessLogRig) machineSync(method string, branchID int64) map[string]json.RawMessage {
	r.t.Helper()
	req, err := http.NewRequest(method, fmt.Sprintf("/branches/%d/machine_staff_sync", branchID), nil)
	require.NoError(r.t, err)
	addAuthorization(r.t, req, r.server.tokenMaker, authorizationTypeBearer, "operator", time.Minute)
	rec := r.do(req)
	require.Equal(r.t, http.StatusOK, rec.Code, rec.Body.String())
	var out map[string]json.RawMessage
	require.NoError(r.t, json.Unmarshal(rec.Body.Bytes(), &out))
	return out
}

// Centro: most staff were enrolled at the machine itself. The machine's list
// reaches kashi with the till's report; a sync adds the missing ones
// inactive, gives everyone without a photo their door picture and links
// their earlier door entries. A second sync does nothing.
func TestMachineStaffSyncAddsCentroStaffInactive(t *testing.T) {
	rig := newAccessLogRig(t)
	lama := rig.staff(rig.a, "Lama D.", "111")
	// Door entries before Fatima existed in kashi, and Lama's punch.
	rig.punchWithPicture(rig.a, punchEntry(1, "38", "Fatima Ballita", 0, accessLogDay), testJPEG(t, 300, 300))
	rig.punchWithPicture(rig.a, punchEntry(2, "38", "Fatima Ballita", 0, accessLogDay.Add(time.Hour)), testJPEG(t, 320, 320))
	rig.sendOK(rig.a, punchEntry(3, "38", "Fatima Ballita", 1, accessLogDay.Add(2*time.Hour)))

	// No report yet: nothing to offer.
	require.JSONEq(t, `0`, string(rig.machineSync(http.MethodGet, rig.a.Branch.ID)["count"]))

	rig.reportMachineUsers(rig.a, `[{"user_id":"111","name":"Lama D."},{"user_id":"38","name":"Fatima Ballita"},{"user_id":"7","name":"Batoul Souliman"}]`)
	rig.reportMachineUsers(rig.b, `[{"user_id":"500","name":"Other branch"}]`)
	got := rig.machineSync(http.MethodGet, rig.a.Branch.ID)
	require.JSONEq(t, `2`, string(got["count"]), string(got["plan"]))

	done := rig.machineSync(http.MethodPost, rig.a.Branch.ID)
	require.JSONEq(t, `2`, string(done["added"]))
	require.JSONEq(t, `1`, string(done["photos"]))
	require.JSONEq(t, `3`, string(done["linked"]))

	staff, err := rig.store.ListSalespersonsForBranch(t.Context(), sql.NullInt64{Int64: rig.a.Branch.ID, Valid: true})
	require.NoError(t, err)
	byID := map[string]db.Salesperson{}
	for _, s := range staff {
		byID[s.AttendanceUserID] = s
	}
	require.Len(t, byID, 3)
	fatima := byID["38"]
	require.Equal(t, "Fatima Ballita", fatima.Name)
	require.False(t, fatima.IsActive)
	require.False(t, fatima.IsSalesperson)
	require.Equal(t, photoSourcePunch, fatima.PhotoSource)
	_, data, _ := rig.photo(fatima.ID)
	require.Equal(t, testJPEG(t, 320, 320), data, "the newest accepted face picture")
	batoul := byID["7"]
	require.False(t, batoul.IsActive)
	require.Empty(t, batoul.PhotoSource)
	require.True(t, byID["111"].IsActive, "Lama stays as she was")
	require.Equal(t, lama.ID, byID["111"].ID)

	for _, e := range rig.list(rig.a.Branch.ID, accessLogDay.Format("2006-01-02")) {
		require.Equal(t, fatima.ID, e.SalespersonID.Int64)
	}

	require.JSONEq(t, `0`, string(rig.machineSync(http.MethodGet, rig.a.Branch.ID)["count"]))
	again := rig.machineSync(http.MethodPost, rig.a.Branch.ID)
	require.JSONEq(t, `0`, string(again["added"]))
	require.JSONEq(t, `0`, string(again["photos"]))

	// The other branch is untouched.
	other, err := rig.store.ListSalespersonsForBranch(t.Context(), sql.NullInt64{Int64: rig.b.Branch.ID, Valid: true})
	require.NoError(t, err)
	require.Empty(t, other)
}
