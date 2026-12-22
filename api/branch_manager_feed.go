package api

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	db "github.com/mhdna/kashi/db/sqlc"
)

// The till's Manager page shows the home page's IT Management cards for its
// own branch: commands sent to it, its unknown items settled, and other
// changes made to it. A till asks for one card at a time, a page at a time.
//
// Only the branch of the register asking is ever read: branchAuthMiddleware
// sets it, and nothing in the request can name another. What can't be tied
// to a branch (company-wide changes, release notes, entries from before
// admin_activities.branch_id) is left out rather than guessed at. Payloads,
// results, errors and routes never leave: only what is in managerFeedEntry.

// managerFeedEntry is one row of a card. The till words it from kind and
// subject, so it can say it in its own language.
type managerFeedEntry struct {
	ID int64     `json:"id"`
	At time.Time `json:"at"`
	// command | resolved | auto_resolved | waived | added | edited | deleted | settings
	Kind string `json:"kind"`
	// The command's type, the product or unit, or the change's wording.
	Subject string `json:"subject"`
	Detail  string `json:"detail"`
	// Commands only: pending | success | failed | cancelled.
	Status       string `json:"status"`
	RegisterCode string `json:"register_code"`
	UserName     string `json:"user_name"`
	UserColor    string `json:"user_color"`
	// How many times in a row the same change was made.
	Repeat int32 `json:"repeat"`
}

const (
	managerFeedCommands = "commands"
	managerFeedUnknown  = "unknown"
	managerFeedOther    = "other"
)

var errManagerFeedList = errors.New("list must be commands, unknown or other")

// branchManagerFeed answers GET /branch/manager_feed?list=&before_at=&before_id=.
func (server *Server) branchManagerFeed(ctx *gin.Context) {
	branchID := ctx.MustGet(branchIDKey).(int64)
	var req struct {
		feedCursor
		List     string `form:"list"`
		PageSize int32  `form:"page_size,default=30" binding:"min=1,max=100"`
	}
	if err := ctx.ShouldBindQuery(&req); err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}
	at, _, id, err := req.args()
	if err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}

	// One more than the page tells whether there is another.
	limit := req.PageSize + 1
	entries := []managerFeedEntry{}
	switch req.List {
	case managerFeedCommands:
		rows, err := server.store.ListBranchManagerCommands(ctx, db.ListBranchManagerCommandsParams{
			BranchID: branchID, BeforeAt: at, BeforeID: id, PageSize: limit,
		})
		if err != nil {
			server.writeError(ctx, http.StatusInternalServerError, err)
			return
		}
		for _, row := range rows {
			entries = append(entries, managerFeedEntry{
				ID: row.ID, At: row.At, Kind: "command", Subject: row.Type, Status: row.Status,
				RegisterCode: row.RegisterCode, UserName: row.UserName, UserColor: row.UserAvatarColor, Repeat: 1,
			})
		}
	case managerFeedUnknown:
		rows, err := server.store.ListBranchManagerUnknownItems(ctx, db.ListBranchManagerUnknownItemsParams{
			BranchID: branchID, BeforeAt: at, BeforeID: id, PageSize: limit,
		})
		if err != nil {
			server.writeError(ctx, http.StatusInternalServerError, err)
			return
		}
		for _, row := range rows {
			subject := row.ProductName
			if subject == "" {
				subject = row.Label
			}
			entries = append(entries, managerFeedEntry{
				ID: row.ID, At: row.At, Kind: row.Kind, Subject: subject, Detail: row.InvoiceCode,
				UserName: row.UserName, Repeat: 1,
			})
		}
	case managerFeedOther:
		rows, err := server.store.ListBranchManagerChanges(ctx, db.ListBranchManagerChangesParams{
			BranchID: branchID, BeforeAt: at, BeforeID: id, PageSize: limit,
		})
		if err != nil {
			server.writeError(ctx, http.StatusInternalServerError, err)
			return
		}
		for _, row := range rows {
			subject := row.Summary
			if row.RegisterCode != "" {
				// "deactivated register" -> "deactivated register CT1"
				subject += " " + row.RegisterCode
			}
			entries = append(entries, managerFeedEntry{
				ID: row.ID, At: row.At, Kind: managerChangeKind(row.Method, row.Route, row.Summary), Subject: subject,
				Detail: row.Detail, RegisterCode: row.RegisterCode,
				UserName: row.UserName, UserColor: row.UserAvatarColor, Repeat: row.RepeatCount,
			})
		}
	default:
		server.writeError(ctx, http.StatusBadRequest, errManagerFeedList)
		return
	}

	hasMore := len(entries) > int(req.PageSize)
	if hasMore {
		entries = entries[:req.PageSize]
	}
	server.writeJSON(ctx, http.StatusOK, envelope{"entries": entries, "has_more": hasMore})
}

// managerChangeKind tags a change much as the home page does (kashiTag in
// ui/src/pages/home.vue). A POST can be an action on something that exists
// ("activated branch"), so "added" goes by the wording.
func managerChangeKind(method, route, summary string) string {
	switch {
	case strings.Contains(route, "settings"), strings.Contains(route, "quick_access"):
		return "settings"
	case strings.HasPrefix(summary, "added "), strings.HasPrefix(summary, "created "):
		return "added"
	case method == http.MethodDelete:
		return "deleted"
	default:
		return "edited"
	}
}
