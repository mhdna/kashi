package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/lib/pq"
	mockdb "github.com/mhdna/kashi/db/mock"
	db "github.com/mhdna/kashi/db/sqlc"
	"github.com/mhdna/kashi/util"
	"github.com/stretchr/testify/require"
)

var secretName = regexp.MustCompile(`(?i)(key|token|secret|password)$`)

// Walks the struct itself, so a key added to app_settings later fails here
// until withoutSecrets blanks it.
func TestWithoutSecretsBlanksEveryKey(t *testing.T) {
	settings := db.AppSetting{}
	v := reflect.ValueOf(&settings).Elem()
	var keys []string
	for i := 0; i < v.NumField(); i++ {
		name := v.Type().Field(i).Name
		if v.Field(i).Kind() == reflect.String && secretName.MatchString(name) {
			v.Field(i).SetString("live-" + name)
			keys = append(keys, name)
		}
	}
	require.GreaterOrEqual(t, len(keys), 6, "the settings row holds at least these keys")

	raw, err := json.Marshal(withoutSecrets(settings))
	require.NoError(t, err)
	for _, name := range keys {
		require.NotContains(t, string(raw), "live-"+name)
	}
}

func TestWithoutCommandSecrets(t *testing.T) {
	for name, tc := range map[string]struct{ in, want string }{
		"pin":             {`{"username":"boss","pin":"4821"}`, `{"username":"boss","pin":null}`},
		"every password":  {`{"admin_password":"a","attendance_approver_password":"b","akuvox_password":"c","akuvox_panel_password":"d","tax_rate":0.11}`, `{"admin_password":null,"attendance_approver_password":null,"akuvox_password":null,"akuvox_panel_password":null,"tax_rate":0.11}`},
		"nothing secret":  {`{"tax_rate":0.11}`, `{"tax_rate":0.11}`},
		"empty":           {`{}`, `{}`},
		"not an object":   {`[1,2]`, `[1,2]`},
		"already cleared": {`{"pin":null}`, `{"pin":null}`},
	} {
		t.Run(name, func(t *testing.T) {
			require.JSONEq(t, tc.want, string(withoutCommandSecrets(json.RawMessage(tc.in))))
		})
	}
	require.True(t, commandSecretsCleared(json.RawMessage(`{"username":"boss","pin":null}`)))
	require.False(t, commandSecretsCleared(json.RawMessage(`{"username":"boss","pin":"4821"}`)))
	require.False(t, commandSecretsCleared(json.RawMessage(`{"notes":null}`)))
}

// Neither list shows a PIN, not even while the command waits for the till.
func TestCommandListsHidePins(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	payload := json.RawMessage(`{"username":"boss","pin":"4821"}`)
	store.EXPECT().ListBranchCommandsPage(gomock.Any(), gomock.Any()).
		Return([]db.ListBranchCommandsPageRow{{ID: 1, Type: "set_branch_user_pin", Status: "pending", Payload: payload}}, nil)
	store.EXPECT().CountBranchCommands(gomock.Any(), gomock.Any()).Return(int64(1), nil)
	store.EXPECT().ListBranchCommands(gomock.Any(), gomock.Any()).
		Return([]db.ListBranchCommandsRow{{ID: 1, Type: "set_branch_user_pin", Status: "pending", Payload: payload}}, nil)
	server := newTestServer(t, store)

	for _, path := range []string{"/branch_commands", "/branches/1/commands"} {
		rec := adminRequest(t, server, http.MethodGet, path, nil)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		require.NotContains(t, rec.Body.String(), "4821", path)
		require.Contains(t, rec.Body.String(), "boss", path)
	}
}

// Retrying a finished PIN change would send the till an empty PIN.
func TestRetryRefusesACommandWhoseSecretIsGone(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	store.EXPECT().GetBranchCommand(gomock.Any(), int64(7)).
		Return(db.BranchCommand{ID: 7, Type: "set_branch_user_pin", Status: "failed", Payload: json.RawMessage(`{"username":"boss","pin":null}`)}, nil)
	store.EXPECT().CreateBranchCommand(gomock.Any(), gomock.Any()).Times(0)
	rec := adminRequest(t, newTestServer(t, store), http.MethodPost, "/branch_commands/7/retry", nil)
	require.Equal(t, http.StatusConflict, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), "set it again")
}

func loginBody(username, password string) map[string]any {
	return map[string]any{"username": username, "password": password}
}

func TestInactiveUserCannotSignIn(t *testing.T) {
	hash, err := util.HashPassword("right-pass1")
	require.NoError(t, err)
	user := randomUser()
	user.PasswordHash, user.Activated = hash, false

	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	store.EXPECT().GetUserByUsername(gomock.Any(), user.Username).Return(user, nil).Times(2)
	store.EXPECT().CreateSession(gomock.Any(), gomock.Any()).Times(0)
	server := newTestServer(t, store)

	rec := adminRequest(t, server, http.MethodPost, "/users/login", loginBody(user.Username, "right-pass1"))
	require.Equal(t, http.StatusUnauthorized, rec.Code)
	require.Contains(t, rec.Body.String(), "inactive")
	rec = adminRequest(t, server, http.MethodPost, "/users/login", loginBody(user.Username, "wrong-pass1"))
	require.Equal(t, http.StatusUnauthorized, rec.Code)
	require.NotContains(t, rec.Body.String(), "inactive", "a wrong password must not tell")
}

// An open session of a user who was made inactive can't renew its token.
func TestInactiveUserCannotRenew(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	server := newTestServer(t, store)
	server.store = store // the real access lookup, not the admin stub
	refresh, payload, err := server.tokenMaker.CreateToken(5, "gone", time.Hour)
	require.NoError(t, err)
	store.EXPECT().GetSession(gomock.Any(), payload.ID).
		Return(db.Session{ID: payload.ID, Username: "gone", RefreshToken: refresh, ExpiresAt: time.Now().Add(time.Hour)}, nil)
	store.EXPECT().GetUserAccess(gomock.Any(), int64(5)).Return(nil, nil)

	body := strings.NewReader(`{"refresh_token":"` + refresh + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/tokens/renew_access", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	server.router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
	require.NotEqual(t, uuid.Nil, payload.ID)
}

func TestUpdateUserEndsSessionsOnlyWhenNeeded(t *testing.T) {
	for name, tc := range map[string]struct {
		active   bool
		password string
		signOut  bool
	}{
		"renamed only":    {true, "", false},
		"made inactive":   {false, "", true},
		"password change": {true, "new-pass12", true},
	} {
		t.Run(name, func(t *testing.T) {
			user := randomUser()
			ctrl := gomock.NewController(t)
			store := mockdb.NewMockStore(ctrl)
			store.EXPECT().GetUser(gomock.Any(), user.ID).Return(user, nil).AnyTimes()
			store.EXPECT().GetRole(gomock.Any(), user.RoleID).Return(db.Role{ID: user.RoleID}, nil).AnyTimes()
			store.EXPECT().UpdateUser(gomock.Any(), gomock.Any()).Return(nil)
			times := 0
			if tc.signOut {
				times = 1
			}
			store.EXPECT().BlockUserSessions(gomock.Any(), user.Username).Return(nil).Times(times)
			rec := adminRequest(t, newTestServer(t, store), http.MethodPut, "/users", map[string]any{
				"id": user.ID, "username": user.Username, "name": "New Name", "role_id": user.RoleID,
				"activated": tc.active, "password": tc.password,
			})
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		})
	}
}

func TestLastActiveAdminCannotBeMadeInactive(t *testing.T) {
	user := randomUser()
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	store.EXPECT().GetUser(gomock.Any(), user.ID).Return(user, nil).AnyTimes()
	store.EXPECT().GetRole(gomock.Any(), user.RoleID).Return(db.Role{ID: user.RoleID, IsAdmin: true}, nil)
	store.EXPECT().CountOtherAdmins(gomock.Any(), user.ID).Return(int64(0), nil)
	store.EXPECT().UpdateUser(gomock.Any(), gomock.Any()).Times(0)
	rec := adminRequest(t, newTestServer(t, store), http.MethodPut, "/users", map[string]any{
		"id": user.ID, "username": user.Username, "name": user.Name, "role_id": user.RoleID, "activated": false,
	})
	require.Equal(t, http.StatusConflict, rec.Code, rec.Body.String())
}

func TestDeletingAUserWithRecordsSaysWhatToDo(t *testing.T) {
	user := randomUser()
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	store.EXPECT().GetUser(gomock.Any(), user.ID).Return(user, nil).AnyTimes()
	store.EXPECT().GetRole(gomock.Any(), user.RoleID).Return(db.Role{ID: user.RoleID}, nil)
	store.EXPECT().DeleteUser(gomock.Any(), user.ID).Return(&pq.Error{Code: "23503"})
	rec := adminRequest(t, newTestServer(t, store), http.MethodDelete, fmt.Sprintf("/users/%d", user.ID), nil)
	require.Equal(t, http.StatusConflict, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), "Active")
}

// The till is the one reader that must get the PIN.
func TestTillStillReceivesThePin(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	store.EXPECT().ListPendingBranchCommands(gomock.Any(), gomock.Any()).
		Return([]db.BranchCommand{{ID: 1, Type: "set_branch_user_pin", Status: "pending", Payload: json.RawMessage(`{"username":"boss","pin":"4821"}`)}}, nil)
	server := newTestServer(t, store)
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Request = httptest.NewRequest(http.MethodGet, "/branch/commands/pending", nil)
	ctx.Set(registerIDKey, int64(3))
	ctx.Set(branchIDKey, int64(1))
	server.branchPendingCommands(ctx)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), "4821")
}
