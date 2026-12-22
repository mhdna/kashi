package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	mockdb "github.com/mhdna/kashi/db/mock"
	db "github.com/mhdna/kashi/db/sqlc"
	"github.com/mhdna/kashi/util"
	"github.com/stretchr/testify/require"
)

type managerFeedReply struct {
	Entries []managerFeedEntry `json:"entries"`
	HasMore bool               `json:"has_more"`
}

func getManagerFeed(t *testing.T, store *mockdb.MockStore, query string) (*httptest.ResponseRecorder, managerFeedReply) {
	t.Helper()
	stubBranchAuth(store)
	rec := httptest.NewRecorder()
	newTestServer(t, store).router.ServeHTTP(rec, newBranchRequest(t, http.MethodGet, "/branch/manager_feed"+query, nil))
	var reply managerFeedReply
	if rec.Code == http.StatusOK {
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &reply))
	}
	return rec, reply
}

var managerFeedAt = time.Date(2026, 12, 14, 9, 30, 0, 123456000, time.UTC)

// Each list reads its own query, and only ever for the register's own branch,
// even when the request names another.
func TestBranchManagerFeed_ListsAreTheBranchsOwn(t *testing.T) {
	const other = "&branch_id=99"

	t.Run("commands", func(t *testing.T) {
		store := mockdb.NewMockStore(gomock.NewController(t))
		store.EXPECT().ListBranchManagerCommands(gomock.Any(), db.ListBranchManagerCommandsParams{BranchID: testBranchID, PageSize: 31}).
			Return([]db.ListBranchManagerCommandsRow{{
				ID: 4, At: managerFeedAt, Type: "update_settings", Status: "success", RegisterCode: "CT1", UserName: "Alex", UserAvatarColor: "#123456",
			}}, nil)
		rec, got := getManagerFeed(t, store, "?list=commands"+other)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		require.False(t, got.HasMore)
		require.Equal(t, []managerFeedEntry{{
			ID: 4, At: managerFeedAt, Kind: "command", Subject: "update_settings", Status: "success",
			RegisterCode: "CT1", UserName: "Alex", UserColor: "#123456", Repeat: 1,
		}}, got.Entries)
	})

	t.Run("unknown items", func(t *testing.T) {
		store := mockdb.NewMockStore(gomock.NewController(t))
		store.EXPECT().ListBranchManagerUnknownItems(gomock.Any(), db.ListBranchManagerUnknownItemsParams{BranchID: testBranchID, PageSize: 31}).
			Return([]db.ListBranchManagerUnknownItemsRow{
				{ID: 20, At: managerFeedAt, Kind: "resolved", Label: "Unknown item 1", ProductName: "Blue shirt", InvoiceCode: "SA/1"},
				{ID: 21, At: managerFeedAt, Kind: "waived", Label: "Unknown item 1", UserName: "alex"},
			}, nil)
		_, got := getManagerFeed(t, store, "?list=unknown"+other)
		require.Equal(t, "Blue shirt", got.Entries[0].Subject)
		require.Equal(t, "SA/1", got.Entries[0].Detail)
		require.Equal(t, "Unknown item 1", got.Entries[1].Subject, "no product: the unit's own label")
		require.Equal(t, "waived", got.Entries[1].Kind)
	})

	t.Run("other changes", func(t *testing.T) {
		store := mockdb.NewMockStore(gomock.NewController(t))
		store.EXPECT().ListBranchManagerChanges(gomock.Any(), db.ListBranchManagerChangesParams{BranchID: testBranchID, PageSize: 31}).
			Return([]db.ListBranchManagerChangesRow{
				{ID: 2, At: managerFeedAt, Method: "PUT", Route: "/branches/:id/quick_access", Summary: "updated quick access of Hara", RepeatCount: 3},
				{ID: 1, At: managerFeedAt, Method: "POST", Route: "/branch_registers/:id/deactivate", Summary: "deactivated register", RegisterCode: "CT1", RepeatCount: 1},
			}, nil)
		rec, got := getManagerFeed(t, store, "?list=other"+other)
		require.Equal(t, "settings", got.Entries[0].Kind)
		require.Equal(t, int32(3), got.Entries[0].Repeat)
		require.Equal(t, "edited", got.Entries[1].Kind)
		require.Equal(t, "deactivated register CT1", got.Entries[1].Subject)
		require.NotContains(t, rec.Body.String(), "/branch_registers", "routes stay in kashi")
	})
}

// A page is cut at page_size and says whether there is another; the next one
// starts after the last row's exact time and id.
func TestBranchManagerFeed_Pages(t *testing.T) {
	store := mockdb.NewMockStore(gomock.NewController(t))
	store.EXPECT().ListBranchManagerCommands(gomock.Any(), db.ListBranchManagerCommandsParams{
		BranchID: testBranchID, PageSize: 3,
		BeforeAt: sql.NullTime{Time: managerFeedAt, Valid: true}, BeforeID: sql.NullInt64{Int64: 9, Valid: true},
	}).Return([]db.ListBranchManagerCommandsRow{{ID: 8}, {ID: 7}, {ID: 6}}, nil)
	_, got := getManagerFeed(t, store, "?list=commands&page_size=2&before_id=9&before_at="+managerFeedAt.Format(time.RFC3339Nano))
	require.True(t, got.HasMore)
	require.Len(t, got.Entries, 2)
	require.Equal(t, int64(7), got.Entries[1].ID)
}

func TestBranchManagerFeed_EmptyIsAList(t *testing.T) {
	store := mockdb.NewMockStore(gomock.NewController(t))
	store.EXPECT().ListBranchManagerChanges(gomock.Any(), gomock.Any()).Return(nil, nil)
	rec, _ := getManagerFeed(t, store, "?list=other")
	require.JSONEq(t, `{"entries":[],"has_more":false}`, rec.Body.String())
}

func TestBranchManagerFeed_Refuses(t *testing.T) {
	for _, query := range []string{"", "?list=users", "?list=commands&page_size=0", "?list=commands&page_size=101", "?list=commands&before_at=yesterday"} {
		rec, _ := getManagerFeed(t, mockdb.NewMockStore(gomock.NewController(t)), query)
		require.Equal(t, http.StatusBadRequest, rec.Code, query)
	}

	// No till key, no feed.
	server := newTestServer(t, mockdb.NewMockStore(gomock.NewController(t)))
	req, err := http.NewRequest(http.MethodGet, "/branch/manager_feed?list=commands", nil)
	require.NoError(t, err)
	rec := httptest.NewRecorder()
	server.router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusUnauthorized, rec.Code)

	store := mockdb.NewMockStore(gomock.NewController(t))
	store.EXPECT().ListBranchManagerCommands(gomock.Any(), gomock.Any()).Return(nil, errors.New("db down"))
	rec, _ = getManagerFeed(t, store, "?list=commands")
	require.Equal(t, http.StatusInternalServerError, rec.Code)
}

func TestManagerChangeKind(t *testing.T) {
	for _, c := range []struct{ method, route, want string }{
		{"PUT", "/branches/:id/settings/managed_locally", "settings"},
		{"PUT", "/branch_registers/:id/quick_access_mode", "settings"},
		{"POST", "/branches/:id/salespersons", "added"},
		{"POST", "/branches/:id/activate", "edited"},
		{"POST", "/branches/:id/hide_from_reports", "edited"},
		{"PUT", "/branch_registers/:id", "edited"},
		{"DELETE", "/branches/:id/targets", "deleted"},
	} {
		require.Equal(t, c.want, managerChangeKind(c.method, c.route, describeAdminRoute(c.method, c.route)), c.method+" "+c.route)
	}
}

// A change on a branch's own route is recorded with the branch, any other
// without one: that is what keeps it off every other branch's till.
func TestRecordAdminActivity_KeepsTheBranch(t *testing.T) {
	record := func(a adminActivity, branch *db.Branch, branchErr error) db.CreateAdminActivityParams {
		store := mockdb.NewMockStore(gomock.NewController(t))
		if branch != nil || branchErr != nil {
			if branch == nil {
				branch = &db.Branch{}
			}
			store.EXPECT().GetBranch(gomock.Any(), int64(7)).Return(*branch, branchErr)
		}
		store.EXPECT().BumpAdminActivity(gomock.Any(), gomock.Any()).Return(int64(0), sql.ErrNoRows)
		var saved db.CreateAdminActivityParams
		store.EXPECT().CreateAdminActivity(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ context.Context, arg db.CreateAdminActivityParams) (db.AdminActivity, error) {
				saved = arg
				return db.AdminActivity{}, nil
			})
		newTestServer(t, store).recordAdminActivity(a)
		return saved
	}
	seven := sql.NullInt64{Int64: 7, Valid: true}

	got := record(adminActivity{userID: 1, method: "PUT", route: "/branches/:id/quick_access", entityID: seven,
		summary: "updated quick access of", isBranchRoute: true}, &db.Branch{ID: 7, Name: "Hara"}, nil)
	require.Equal(t, seven, got.BranchID)
	require.Equal(t, "updated quick access of Hara", got.Summary)

	got = record(adminActivity{userID: 1, method: "PUT", route: "/transfers/:id", entityID: seven, summary: "updated transfer"}, nil, nil)
	require.False(t, got.BranchID.Valid, "transfer 7 is not branch 7")

	got = record(adminActivity{userID: 1, method: "PUT", route: "/branches/:id/quick_access", entityID: seven,
		summary: "updated quick access of", isBranchRoute: true}, nil, sql.ErrNoRows)
	require.False(t, got.BranchID.Valid)
}

// Against a real database: two branches, each with commands and changes, and
// each till reads back only its own, page by page, with nothing private.
func TestBranchManagerFeed_TwoBranches(t *testing.T) {
	config, err := util.LoadConfig("..")
	require.NoError(t, err)
	conn, err := sql.Open(config.DBDriver, config.DBSource)
	require.NoError(t, err)
	defer conn.Close()
	if err := conn.Ping(); err != nil {
		t.Skipf("no database: %v", err)
	}
	store, ctx := db.NewStore(conn), context.Background()
	var userID int64
	if err := conn.QueryRowContext(ctx, `SELECT id FROM users ORDER BY id LIMIT 1`).Scan(&userID); err != nil {
		t.Skipf("no user to act as: %v", err)
	}
	server := newTestServer(t, store)

	const key = "manager-feed-key"
	hash, err := util.HashPassword(key)
	require.NoError(t, err)
	var branches []db.CreateBranchTxResult
	for i := 0; i < 2; i++ {
		branch, err := store.CreateBranchTx(ctx, db.CreateBranchTxParams{
			Name: util.RandomString(10), Code: util.RandomString(6), RegisterAPIKeyHash: hash,
		})
		require.NoError(t, err)
		branches = append(branches, branch)
		_, err = conn.ExecContext(ctx, `
			INSERT INTO branch_commands (branch_id, register_id, type, payload, issued_by, created_at)
			SELECT $1, $2, 'command_' || n, '{"admin_password":"hunter2"}', $3, now() - (n / 2) * interval '1 minute' FROM generate_series(1, 5) n`,
			branch.Branch.ID, branch.Register.ID, userID)
		require.NoError(t, err)
		_, err = conn.ExecContext(ctx, `
			INSERT INTO branch_commands (branch_id, register_id, type, payload, issued_by)
			VALUES ($1, $2, 'set_branch_user_pin', '{"pin":"1234"}', $3)`, branch.Branch.ID, branch.Register.ID, userID)
		require.NoError(t, err)
		for _, route := range []string{"/branches/:id/quick_access", "/branches/:id/commands", "/branches/:id/branch_users"} {
			server.recordAdminActivity(adminActivity{userID: userID, method: "PUT", route: route, isBranchRoute: true,
				entityID: sql.NullInt64{Int64: branch.Branch.ID, Valid: true}, summary: "updated " + route + " of"})
		}
		for _, route := range []string{"/branch_registers/:id/deactivate", "/branch_registers/:id/rotate_key"} {
			server.recordAdminActivity(adminActivity{userID: userID, method: "POST", route: route,
				entityID: sql.NullInt64{Int64: branch.Register.ID, Valid: true}, summary: describeAdminRoute("POST", route)})
		}
	}

	read := func(branch db.CreateBranchTxResult, list string) []managerFeedEntry {
		var all []managerFeedEntry
		query := ""
		for {
			req, err := http.NewRequest(http.MethodGet, "/branch/manager_feed?page_size=2&list="+list+query, nil)
			require.NoError(t, err)
			req.Header.Set(branchCodeHeaderKey, branch.Register.Code)
			req.Header.Set(branchKeyHeaderKey, key)
			rec := httptest.NewRecorder()
			server.router.ServeHTTP(rec, req)
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			require.NotContains(t, rec.Body.String(), "hunter2")
			var reply managerFeedReply
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &reply))
			all = append(all, reply.Entries...)
			if !reply.HasMore {
				return all
			}
			last := all[len(all)-1]
			query = fmt.Sprintf("&before_id=%d&before_at=%s", last.ID, last.At.UTC().Format(time.RFC3339Nano))
		}
	}
	for _, branch := range branches {
		commands := read(branch, "commands")
		require.Len(t, commands, 5)
		for _, entry := range commands {
			require.Equal(t, branch.Register.Code, entry.RegisterCode)
		}
		changes := read(branch, "other")
		require.Len(t, changes, 2)
		require.Equal(t, "deactivated register "+branch.Register.Code, changes[0].Subject)
		require.Equal(t, "updated /branches/:id/quick_access of "+branch.Branch.Name, changes[1].Subject)
		require.Empty(t, read(branch, "unknown"))
	}
}
