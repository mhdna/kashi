package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	db "github.com/mhdna/kashi/db/sqlc"
)

// The attendance machine's access log. The branch's till reads every entry
// at the door (staff punches, visitors, refused faces) from the machine's
// web panel and sends it here, then each entry's camera snapshot
// (kashi-pos attendance_access_log.go). A repeat is a no-op, so a till can
// resend whatever it isn't sure arrived. Pictures are files under
// ACCESS_LOG_STORAGE_DIR; the whole history is kept unless
// ACCESS_LOG_KEEP_DAYS says how many days to keep.

const (
	defaultAccessLogStorageDir = "./storage/access_log"
	maxAccessLogBatch          = 500
	maxAccessPictureBytes      = 4 << 20
	accessLogNameMaxRunes      = 100
	accessLogCleanupEvery   = 24 * time.Hour
	accessLogCleanupBatch   = 1000
	accessLogDayLayout      = "2006-01-02"
	accessLogMethodFace     = 4
	accessLogStatusAccepted = 0
)

var (
	errAccessPictureMissing  = errors.New("choose a picture to upload")
	errAccessPictureTooLarge = fmt.Errorf("the picture is too large (over %d MB)", maxAccessPictureBytes>>20)
	errAccessPictureFormat   = errors.New("the picture must be a JPEG or PNG image")
	errAccessEntryNotFound   = errors.New("no such access log entry for this branch")
)

func (server *Server) accessLogStorageDir() string {
	if dir := server.config.AccessLogStorageDir; dir != "" {
		return dir
	}
	return defaultAccessLogStorageDir
}

// branchAccessLogEntry is one entry as kashi-pos's accessLogEntryPayload
// sends it.
type branchAccessLogEntry struct {
	DeviceEntryID int64  `json:"device_entry_id" binding:"required,min=1"`
	DeviceUserID  string `json:"device_user_id"`
	Name          string `json:"name"`
	Method        int32  `json:"method"`
	Door          string `json:"door"`
	Status        int32  `json:"status"`
	HappenedAt    string `json:"happened_at"`
	Day           string `json:"day" binding:"required"`
	HasPicture    bool   `json:"has_picture"`
}

type branchAccessLogRequest struct {
	Entries []branchAccessLogEntry `json:"entries" binding:"required,min=1,dive"`
}

func cutRunes(s string, max int) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	return string([]rune(s)[:max])
}

// createBranchAccessLog stores a batch of entries. It answers how many were
// new; the rest were already here.
func (server *Server) createBranchAccessLog(ctx *gin.Context) {
	branchID := ctx.MustGet(branchIDKey).(int64)
	registerID := ctx.MustGet(registerIDKey).(int64)
	var req branchAccessLogRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}
	if len(req.Entries) > maxAccessLogBatch {
		server.writeError(ctx, http.StatusBadRequest, fmt.Errorf("send at most %d entries at a time", maxAccessLogBatch))
		return
	}
	type parsed struct {
		params db.CreateAttendanceAccessLogEntryParams
		userID string
	}
	rows := make([]parsed, 0, len(req.Entries))
	for _, e := range req.Entries {
		day, err := time.Parse(accessLogDayLayout, e.Day)
		if err != nil {
			server.writeError(ctx, http.StatusBadRequest, fmt.Errorf("entry %d: day %q is not YYYY-MM-DD", e.DeviceEntryID, e.Day))
			return
		}
		var happened sql.NullTime
		if e.HappenedAt != "" {
			at, err := time.Parse(time.RFC3339, e.HappenedAt)
			if err != nil {
				server.writeError(ctx, http.StatusBadRequest, fmt.Errorf("entry %d: happened_at %q is not RFC 3339", e.DeviceEntryID, e.HappenedAt))
				return
			}
			happened = sql.NullTime{Time: at, Valid: true}
		}
		userID := strings.TrimSpace(e.DeviceUserID)
		if userID == "-" {
			userID = ""
		}
		rows = append(rows, parsed{userID: userID, params: db.CreateAttendanceAccessLogEntryParams{
			BranchID:      branchID,
			RegisterID:    sql.NullInt64{Int64: registerID, Valid: registerID > 0},
			DeviceEntryID: e.DeviceEntryID,
			DeviceUserID:  cutRunes(userID, 32),
			Name:          cutRunes(e.Name, accessLogNameMaxRunes),
			Method:        e.Method,
			Door:          cutRunes(e.Door, 16),
			Status:        e.Status,
			HappenedAt:    happened,
			Day:           day,
			HasPicture:    e.HasPicture,
		}})
	}

	// The machine's user id is the staff member's attendance ID in this
	// branch.
	staff := map[string]sql.NullInt64{}
	inserted := int64(0)
	for _, row := range rows {
		if row.userID != "" {
			id, ok := staff[row.userID]
			if !ok {
				sp, err := server.store.GetSalespersonByAttendanceID(ctx, db.GetSalespersonByAttendanceIDParams{
					BranchID: sql.NullInt64{Int64: branchID, Valid: true}, AttendanceUserID: row.userID, ID: 0,
				})
				switch {
				case err == nil:
					id = sql.NullInt64{Int64: sp.ID, Valid: true}
				case errors.Is(err, sql.ErrNoRows):
				default:
					server.writeError(ctx, http.StatusInternalServerError, err)
					return
				}
				staff[row.userID] = id
			}
			row.params.SalespersonID = id
		}
		n, err := server.store.CreateAttendanceAccessLogEntry(ctx, row.params)
		if err != nil {
			server.writeError(ctx, http.StatusInternalServerError, err)
			return
		}
		inserted += n
	}
	server.writeJSON(ctx, http.StatusOK, envelope{"received": len(rows), "inserted": inserted})
}

type accessLogEntryURI struct {
	DeviceEntryID int64 `uri:"device_entry_id" binding:"required,min=1"`
}

// checkAccessPicture returns the picture's file extension, or why it can't
// be kept.
func checkAccessPicture(data []byte) (string, error) {
	if len(data) == 0 {
		return "", errAccessPictureMissing
	}
	if len(data) > maxAccessPictureBytes {
		return "", errAccessPictureTooLarge
	}
	ext := ""
	switch http.DetectContentType(data) {
	case "image/jpeg":
		ext = ".jpg"
	case "image/png":
		ext = ".png"
	default:
		return "", errAccessPictureFormat
	}
	if _, _, err := image.DecodeConfig(bytes.NewReader(data)); err != nil {
		return "", errAccessPictureFormat
	}
	return ext, nil
}

// putBranchAccessLogPicture stores an entry's snapshot (multipart field
// "picture"). The entry must have been sent first. A picture already stored
// is kept: the machine's snapshot of an entry never changes.
func (server *Server) putBranchAccessLogPicture(ctx *gin.Context) {
	branchID := ctx.MustGet(branchIDKey).(int64)
	var uri accessLogEntryURI
	if err := ctx.ShouldBindUri(&uri); err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}
	entry, err := server.store.GetAttendanceAccessLogEntry(ctx, db.GetAttendanceAccessLogEntryParams{BranchID: branchID, DeviceEntryID: uri.DeviceEntryID})
	if errors.Is(err, sql.ErrNoRows) {
		server.writeError(ctx, http.StatusNotFound, errAccessEntryNotFound)
		return
	}
	if err != nil {
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}
	file, _, err := ctx.Request.FormFile("picture")
	if err != nil {
		server.writeError(ctx, http.StatusBadRequest, errAccessPictureMissing)
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxAccessPictureBytes+1))
	if err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}
	ext, err := checkAccessPicture(data)
	if err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}
	if entry.PicturePath != "" {
		server.writeJSON(ctx, http.StatusOK, envelope{"stored": false})
		return
	}
	dir := filepath.Join(server.accessLogStorageDir(), strconv.FormatInt(branchID, 10), entry.Day.Format(accessLogDayLayout))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}
	path := filepath.Join(dir, strconv.FormatInt(entry.DeviceEntryID, 10)+ext)
	tmp := path + ".part"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}
	sum := sha256.Sum256(data)
	if err := server.store.SetAttendanceAccessLogPicture(ctx, db.SetAttendanceAccessLogPictureParams{
		ID: entry.ID, PicturePath: path, PictureSha: hex.EncodeToString(sum[:8]),
	}); err != nil {
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}
	entry.PicturePath = path
	server.photoFromPunch(ctx, entry, data)
	server.writeJSON(ctx, http.StatusOK, envelope{"stored": true})
}

// photoFromPunch makes the snapshot of a successful face punch the
// person's staff photo when nobody uploaded one (and refreshes such a photo
// at most weekly). An uploaded photo is never replaced. Failures are only
// logged: the access log entry itself is stored either way.
// It answers whether the photo was set.
func (server *Server) photoFromPunch(ctx context.Context, entry db.AttendanceAccessLog, data []byte) bool {
	if entry.Method != accessLogMethodFace || entry.Status != accessLogStatusAccepted || !entry.SalespersonID.Valid {
		return false
	}
	salesperson, err := server.store.GetSalesperson(ctx, entry.SalespersonID.Int64)
	if err != nil || !salesperson.BranchID.Valid || salesperson.BranchID.Int64 != entry.BranchID || salesperson.PhotoSource == photoSourceUpload {
		return false
	}
	contentType, err := checkSalespersonPhoto(data)
	if err != nil {
		return false
	}
	stored, err := server.store.SetPunchSalespersonPhoto(ctx, db.SetPunchSalespersonPhotoParams{
		SalespersonID: salesperson.ID, ContentType: contentType, Data: data,
		RefreshBefore: time.Now().Add(-punchPhotoRefresh),
	})
	if err != nil {
		log.Printf("access log: photo from punch for salesperson %d: %v", salesperson.ID, err)
		return false
	}
	if stored == 0 {
		return false
	}
	updated, err := server.store.SetSalespersonPhotoSha(ctx, db.SetSalespersonPhotoShaParams{ID: salesperson.ID, PhotoSha: photoSha(data), PhotoSource: photoSourcePunch})
	if err != nil {
		log.Printf("access log: photo from punch for salesperson %d: %v", salesperson.ID, err)
		return false
	}
	server.branchHub.notify(updated.BranchID.Int64, branchWSMessage{Type: "salesperson_updated"})
	return true
}

type listAccessLogRequest struct {
	BranchID int64  `form:"branch_id" binding:"required,min=1"`
	Day      string `form:"day"`
	// The paged feed: entries before (BeforeDay, BeforeEntry), newest first,
	// matching Filter, PageSize at a time.
	BeforeDay   string `form:"before_day"`
	BeforeEntry int64  `form:"before_entry"`
	Filter      string `form:"filter"`
	PageSize    int32  `form:"page_size"`
	// Only days from..to (either may be empty), and only names containing Q.
	FromDay string `form:"from_day"`
	ToDay   string `form:"to_day"`
	Q       string `form:"q"`
}

// optionalDay parses a YYYY-MM-DD query value; empty is no bound.
func optionalDay(name, value string) (sql.NullTime, error) {
	if value == "" {
		return sql.NullTime{}, nil
	}
	day, err := time.Parse(accessLogDayLayout, value)
	if err != nil {
		return sql.NullTime{}, fmt.Errorf("%s %q is not YYYY-MM-DD", name, value)
	}
	return sql.NullTime{Time: day, Valid: true}, nil
}


const (
	accessLogDefaultPage = 60
	accessLogMaxPage     = 200
)

var accessLogFilters = map[string]bool{"all": true, "staff": true, "visitors": true, "refused": true}

// accessLogCursor is where the next page starts: the last entry sent.
type accessLogCursor struct {
	Day   string `json:"day"`
	Entry int64  `json:"entry"`
}

// listAccessLog is the Access log page. With day, one branch's day, newest
// first (older pages). Without it, the branch's whole log newest first, a
// page at a time, with the filter counts and the cursor of the next page
// (null on the last one).
func (server *Server) listAccessLog(ctx *gin.Context) {
	var req listAccessLogRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}
	if req.Day == "" {
		server.listAccessLogPage(ctx, req)
		return
	}
	day, err := time.Parse(accessLogDayLayout, req.Day)
	if err != nil {
		server.writeError(ctx, http.StatusBadRequest, fmt.Errorf("day %q is not YYYY-MM-DD", req.Day))
		return
	}
	rows, err := server.store.ListAttendanceAccessLog(ctx, db.ListAttendanceAccessLogParams{BranchID: req.BranchID, Day: day})
	if err != nil {
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}
	if rows == nil {
		rows = []db.ListAttendanceAccessLogRow{}
	}
	tills, err := server.accessLogTills(ctx, req.BranchID)
	if err != nil {
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}
	server.writeJSON(ctx, http.StatusOK, envelope{"entries": rows, "tills": tills})
}

func (server *Server) listAccessLogPage(ctx *gin.Context, req listAccessLogRequest) {
	filter := req.Filter
	if filter == "" {
		filter = "all"
	}
	if !accessLogFilters[filter] {
		server.writeError(ctx, http.StatusBadRequest, fmt.Errorf("filter %q is not all, staff, visitors or refused", req.Filter))
		return
	}
	size := req.PageSize
	if size <= 0 {
		size = accessLogDefaultPage
	}
	if size > accessLogMaxPage {
		size = accessLogMaxPage
	}
	before, err := optionalDay("before_day", req.BeforeDay)
	if err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}
	from, err := optionalDay("from_day", req.FromDay)
	if err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}
	to, err := optionalDay("to_day", req.ToDay)
	if err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}
	if from.Valid && to.Valid && to.Time.Before(from.Time) {
		from, to = to, from
	}
	search := likeEscaper.Replace(strings.TrimSpace(req.Q))
	params := db.ListAttendanceAccessLogPageParams{
		BranchID: req.BranchID, Filter: filter, PageSize: size + 1,
		BeforeDay: before, FromDay: from, ToDay: to, Search: search,
	}
	if before.Valid {
		params.BeforeEntry = req.BeforeEntry
	}
	rows, err := server.store.ListAttendanceAccessLogPage(ctx, params)
	if err != nil {
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}
	// One extra row says whether there is another page.
	var next *accessLogCursor
	if len(rows) > int(size) {
		rows = rows[:size]
		last := rows[len(rows)-1]
		next = &accessLogCursor{Day: last.Day.Format(accessLogDayLayout), Entry: last.DeviceEntryID}
	}
	if rows == nil {
		rows = []db.ListAttendanceAccessLogPageRow{}
	}
	counts, err := server.store.CountAttendanceAccessLog(ctx, db.CountAttendanceAccessLogParams{
		BranchID: req.BranchID, FromDay: from, ToDay: to, Search: search,
	})
	if err != nil {
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}
	tills, err := server.accessLogTills(ctx, req.BranchID)
	if err != nil {
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}
	server.writeJSON(ctx, http.StatusOK, envelope{
		"entries": rows,
		"tills":   tills,
		"next":    next,
		"counts": map[string]int64{
			"all": counts.AllEntries, "staff": counts.Staff, "visitors": counts.Visitors, "refused": counts.Refused,
		},
	})
}

// accessLogTill is what one till last said about reading the machine: the
// access_log_status of its settings report (kashi-pos
// attendance_access_log.go), null from a till too old to send it.
type accessLogTill struct {
	Code       string          `json:"code"`
	ReportedAt *time.Time      `json:"reported_at"`
	Status     json.RawMessage `json:"status"`
}

func (server *Server) accessLogTills(ctx *gin.Context, branchID int64) ([]accessLogTill, error) {
	registers, err := server.store.ListBranchRegisters(ctx, branchID)
	if err != nil {
		return nil, err
	}
	out := []accessLogTill{}
	for _, r := range registers {
		if !r.IsActive {
			continue
		}
		till := accessLogTill{Code: r.Code, Status: json.RawMessage("null")}
		if r.ReportedSettingsAt.Valid {
			at := r.ReportedSettingsAt.Time
			till.ReportedAt = &at
		}
		if r.ReportedSettings.Valid {
			var report struct {
				Status json.RawMessage `json:"access_log_status"`
			}
			if json.Unmarshal(r.ReportedSettings.RawMessage, &report) == nil && len(report.Status) > 0 {
				till.Status = report.Status
			}
		}
		out = append(out, till)
	}
	return out, nil
}

type accessLogIDURI struct {
	ID int64 `uri:"id" binding:"required,min=1"`
}

// getAccessLogPicture serves an entry's snapshot to the admin UI.
func (server *Server) getAccessLogPicture(ctx *gin.Context) {
	var uri accessLogIDURI
	if err := ctx.ShouldBindUri(&uri); err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}
	entry, err := server.store.GetAttendanceAccessLogEntryByID(ctx, uri.ID)
	if err != nil {
		server.writeError(ctx, statusForLookup(err), err)
		return
	}
	if entry.PicturePath == "" {
		server.writeError(ctx, http.StatusNotFound, errors.New("this entry has no picture"))
		return
	}
	ctx.Header("Cache-Control", "private, max-age=86400")
	ctx.File(entry.PicturePath)
}

// RunAccessLogCleanup deletes entries and pictures older than
// ACCESS_LOG_KEEP_DAYS once a day; with no limit set it does nothing, and
// the whole history stays.
func (server *Server) RunAccessLogCleanup(ctx context.Context) {
	if server.config.AccessLogKeepDays <= 0 {
		return
	}
	ticker := time.NewTicker(accessLogCleanupEvery)
	defer ticker.Stop()
	for {
		if n, err := server.cleanAccessLog(ctx, time.Now()); err != nil {
			log.Printf("access log clean-up: %v", err)
		} else if n > 0 {
			log.Printf("access log clean-up: removed %d entries", n)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// cleanAccessLog removes entries whose day is more than
// ACCESS_LOG_KEEP_DAYS before now: rows first (so nothing points at a
// missing file), then files. With no limit set it removes nothing.
func (server *Server) cleanAccessLog(ctx context.Context, now time.Time) (int, error) {
	keep := server.config.AccessLogKeepDays
	if keep <= 0 {
		return 0, nil
	}
	cutoff, _ := time.Parse(accessLogDayLayout, now.AddDate(0, 0, -keep).Format(accessLogDayLayout))
	removed := 0
	for {
		rows, err := server.store.ListAttendanceAccessLogBefore(ctx, db.ListAttendanceAccessLogBeforeParams{Day: cutoff, Limit: accessLogCleanupBatch})
		if err != nil || len(rows) == 0 {
			return removed, err
		}
		ids := make([]int64, len(rows))
		for i, row := range rows {
			ids[i] = row.ID
		}
		if err := server.store.DeleteAttendanceAccessLogEntries(ctx, ids); err != nil {
			return removed, err
		}
		for _, row := range rows {
			if row.PicturePath != "" {
				_ = os.Remove(row.PicturePath)
			}
		}
		removed += len(rows)
	}
}
