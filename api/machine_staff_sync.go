package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	db "github.com/mhdna/kashi/db/sqlc"
)

// Sync from the attendance machine (Staff dialog). The till reports who is
// enrolled on the machine (machine_users in its settings report, kashi-pos
// attendance_staff.go). People enrolled at the machine itself but missing in
// kashi are added inactive, staff without a photo get the picture of their
// latest face punch at the door, and door entries read before a person
// existed in kashi are linked to them. The machine keeps faces only as
// templates, so a photo can only come from the door camera.

type machineUser struct {
	UserID string `json:"user_id"`
	Name   string `json:"name"`
}

type machinePhotoWant struct {
	SalespersonID    int64  `json:"salesperson_id"`
	Name             string `json:"name"`
	AttendanceUserID string `json:"attendance_user_id"`
}

type machineStaffSyncPlan struct {
	Till       string             `json:"till"` // register code the list came from, "" when none reports it
	ReportedAt *time.Time         `json:"reported_at"`
	ToAdd      []machineUser      `json:"to_add"`
	Photos     []machinePhotoWant `json:"photos"`
	// Photos for people about to be added, once they are.
	PhotosAfterAdd int `json:"photos_after_add"`
}

func (p machineStaffSyncPlan) Count() int { return len(p.ToAdd) + len(p.Photos) }

// planMachineStaffSync decides what a sync would do. staff is every person of
// the branch, active or not; pictureIDs are attendance IDs with a face punch
// picture in the access log.
func planMachineStaffSync(machine []machineUser, staff []db.Salesperson, pictureIDs map[string]bool) machineStaffSyncPlan {
	plan := machineStaffSyncPlan{ToAdd: []machineUser{}, Photos: []machinePhotoWant{}}
	known := map[string]bool{}
	for _, s := range staff {
		id := strings.TrimSpace(s.AttendanceUserID)
		if id == "" {
			continue
		}
		known[id] = true
		if s.PhotoSource == "" && pictureIDs[id] {
			plan.Photos = append(plan.Photos, machinePhotoWant{SalespersonID: s.ID, Name: s.Name, AttendanceUserID: id})
		}
	}
	seen := map[string]bool{}
	for _, u := range machine {
		id := strings.TrimSpace(u.UserID)
		if !validMachineUserID(id) || known[id] || seen[id] {
			continue
		}
		seen[id] = true
		name := strings.Join(strings.Fields(u.Name), " ")
		if name == "" {
			name = "ID " + id
		}
		plan.ToAdd = append(plan.ToAdd, machineUser{UserID: id, Name: cutRunes(name, 100)})
		if pictureIDs[id] {
			plan.PhotosAfterAdd++
		}
	}
	sort.SliceStable(plan.ToAdd, func(i, j int) bool { return plan.ToAdd[i].Name < plan.ToAdd[j].Name })
	return plan
}

// validMachineUserID is what the machine allows: 1 to 11 digits.
func validMachineUserID(id string) bool {
	if id == "" || len(id) > 11 {
		return false
	}
	for _, r := range id {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// machineUsersOf reads the newest machine_users list among the branch's
// active tills.
func (server *Server) machineUsersOf(ctx *gin.Context, branchID int64) ([]machineUser, string, *time.Time, error) {
	registers, err := server.store.ListBranchRegisters(ctx, branchID)
	if err != nil {
		return nil, "", nil, err
	}
	var best []machineUser
	code := ""
	var at *time.Time
	for _, r := range registers {
		if !r.IsActive || !r.ReportedSettings.Valid || !r.ReportedSettingsAt.Valid {
			continue
		}
		var report struct {
			MachineUsers *[]machineUser `json:"machine_users"`
		}
		if json.Unmarshal(r.ReportedSettings.RawMessage, &report) != nil || report.MachineUsers == nil {
			continue
		}
		t := r.ReportedSettingsAt.Time
		if at == nil || t.After(*at) {
			best, code, at = *report.MachineUsers, r.Code, &t
		}
	}
	return best, code, at, nil
}

func (server *Server) machineStaffPlanFor(ctx *gin.Context, branchID int64) (machineStaffSyncPlan, error) {
	machine, code, at, err := server.machineUsersOf(ctx, branchID)
	if err != nil {
		return machineStaffSyncPlan{}, err
	}
	staff, err := server.store.ListSalespersonsForBranch(ctx, sql.NullInt64{Int64: branchID, Valid: true})
	if err != nil {
		return machineStaffSyncPlan{}, err
	}
	ids, err := server.store.ListAttendanceAccessLogFacePictureUserIDs(ctx, branchID)
	if err != nil {
		return machineStaffSyncPlan{}, err
	}
	pictureIDs := map[string]bool{}
	for _, id := range ids {
		pictureIDs[id] = true
	}
	plan := planMachineStaffSync(machine, staff, pictureIDs)
	plan.Till, plan.ReportedAt = code, at
	return plan, nil
}

// getMachineStaffSync answers what a sync would do (the button lights when
// the count is above zero).
func (server *Server) getMachineStaffSync(ctx *gin.Context) {
	var uri branchIDRequest
	if err := ctx.ShouldBindUri(&uri); err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}
	plan, err := server.machineStaffPlanFor(ctx, uri.ID)
	if err != nil {
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"plan": plan, "count": plan.Count()})
}

// runMachineStaffSync adds the missing people (inactive, not offered at
// checkout), fills photos from the door camera and links old door entries.
// Running it again does nothing new.
func (server *Server) runMachineStaffSync(ctx *gin.Context) {
	var uri branchIDRequest
	if err := ctx.ShouldBindUri(&uri); err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}
	plan, err := server.machineStaffPlanFor(ctx, uri.ID)
	if err != nil {
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}
	branchID := sql.NullInt64{Int64: uri.ID, Valid: true}
	added := 0
	for _, u := range plan.ToAdd {
		if taken, err := server.attendanceIDTaken(ctx, branchID, u.UserID, 0); err != nil {
			server.writeError(ctx, http.StatusInternalServerError, err)
			return
		} else if taken {
			continue
		}
		sp, err := server.store.CreateBranchSalesperson(ctx, db.CreateBranchSalespersonParams{Name: u.Name, BranchID: branchID, IsSalesperson: false})
		if err != nil {
			server.writeError(ctx, http.StatusInternalServerError, err)
			return
		}
		if _, err := server.store.SetSalespersonAttendanceID(ctx, db.SetSalespersonAttendanceIDParams{ID: sp.ID, AttendanceUserID: u.UserID}); err != nil {
			server.writeError(ctx, http.StatusInternalServerError, err)
			return
		}
		if _, err := server.store.SetSalespersonActive(ctx, db.SetSalespersonActiveParams{ID: sp.ID, IsActive: false}); err != nil {
			server.writeError(ctx, http.StatusInternalServerError, err)
			return
		}
		added++
	}

	// Link door entries and fill photos for everyone with an ID, the new
	// people included.
	staff, err := server.store.ListSalespersonsForBranch(ctx, branchID)
	if err != nil {
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}
	var linked int64
	photos := 0
	for _, s := range staff {
		id := strings.TrimSpace(s.AttendanceUserID)
		if id == "" {
			continue
		}
		n, err := server.store.LinkAttendanceAccessLogToSalesperson(ctx, db.LinkAttendanceAccessLogToSalespersonParams{
			SalespersonID: sql.NullInt64{Int64: s.ID, Valid: true}, BranchID: uri.ID, DeviceUserID: id,
		})
		if err != nil {
			server.writeError(ctx, http.StatusInternalServerError, err)
			return
		}
		linked += n
		if s.PhotoSource != "" {
			continue
		}
		entry, err := server.store.LatestAttendanceAccessLogFacePicture(ctx, db.LatestAttendanceAccessLogFacePictureParams{BranchID: uri.ID, DeviceUserID: id})
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			server.writeError(ctx, http.StatusInternalServerError, err)
			return
		}
		data, err := os.ReadFile(entry.PicturePath)
		if err != nil {
			continue
		}
		entry.SalespersonID = sql.NullInt64{Int64: s.ID, Valid: true}
		if server.photoFromPunch(ctx, entry, data) {
			photos++
		}
	}
	server.branchHub.notify(uri.ID, branchWSMessage{Type: "salesperson_updated"})
	ctx.JSON(http.StatusOK, gin.H{"added": added, "photos": photos, "linked": linked})
}
