package db

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/mhdna/kashi/util"
	"github.com/stretchr/testify/require"
)

func pinCommand(t *testing.T, payload string) BranchCommand {
	t.Helper()
	ctx := context.Background()
	branch, err := testStore.CreateBranchTx(ctx, CreateBranchTxParams{
		Name: "Pins " + util.RandomString(8), Code: util.RandomString(6), RegisterAPIKeyHash: "x",
	})
	require.NoError(t, err)
	user := createRandomUser(t)
	c, err := testQueries.CreateBranchCommand(ctx, CreateBranchCommandParams{
		BranchID: branch.Branch.ID, RegisterID: branch.Register.ID, Type: "set_branch_user_pin",
		Payload: json.RawMessage(payload), IssuedBy: user.ID,
	})
	require.NoError(t, err)
	return c
}

// The till still gets the PIN; once it answered, or the command is withdrawn,
// the PIN is gone from the database and the rest of the payload stays.
func TestFinishedCommandKeepsNoSecret(t *testing.T) {
	ctx := context.Background()
	payload := `{"username":"boss","pin":"4821","admin_password":"hunter2","tax_rate":0.11,"list":[1,2]}`
	cleared := `{"username":"boss","pin":null,"admin_password":null,"tax_rate":0.11,"list":[1,2]}`

	for _, status := range []string{"success", "failed"} {
		c := pinCommand(t, payload)
		pending, err := testQueries.ListPendingBranchCommands(ctx, c.RegisterID)
		require.NoError(t, err)
		require.Len(t, pending, 1)
		require.JSONEq(t, payload, string(pending[0].Payload), "the till must get the PIN")
		_, err = testQueries.CompleteBranchCommand(ctx, CompleteBranchCommandParams{ID: c.ID, Status: status})
		require.NoError(t, err)
		stored, err := testQueries.GetBranchCommand(ctx, c.ID)
		require.NoError(t, err)
		require.JSONEq(t, cleared, string(stored.Payload))
	}

	c := pinCommand(t, payload)
	_, err := testQueries.CancelBranchCommand(ctx, c.ID)
	require.NoError(t, err)
	stored, err := testQueries.GetBranchCommand(ctx, c.ID)
	require.NoError(t, err)
	require.JSONEq(t, cleared, string(stored.Payload))
}

func TestCommandSecretsFunctionLeavesOthersAlone(t *testing.T) {
	for in, want := range map[string]string{
		`{}`:                 `{}`,
		`{"tax_rate":0.11}`:  `{"tax_rate":0.11}`,
		`[1,2]`:              `[1,2]`,
		`{"shipping":"pin"}`: `{"shipping":"pin"}`,
	} {
		var got string
		require.NoError(t, testDB.QueryRow(`SELECT without_command_secrets($1::jsonb)::text`, in).Scan(&got))
		require.JSONEq(t, want, got)
	}
}

func TestInactiveUserHasNoAccessAndIsNoAdmin(t *testing.T) {
	ctx := context.Background()
	user := createRandomUser(t)
	_, err := testDB.Exec(`UPDATE users SET activated = true, role_id = (SELECT id FROM roles WHERE is_admin LIMIT 1) WHERE id = $1`, user.ID)
	require.NoError(t, err)
	rows, err := testQueries.GetUserAccess(ctx, user.ID)
	require.NoError(t, err)
	require.NotEmpty(t, rows)
	before, err := testQueries.CountOtherAdmins(ctx, 0)
	require.NoError(t, err)

	_, err = testDB.Exec(`UPDATE users SET activated = false WHERE id = $1`, user.ID)
	require.NoError(t, err)
	rows, err = testQueries.GetUserAccess(ctx, user.ID)
	require.NoError(t, err)
	require.Empty(t, rows)
	after, err := testQueries.CountOtherAdmins(ctx, 0)
	require.NoError(t, err)
	require.Equal(t, before-1, after)
}

func TestBlockUserSessionsOnlyTouchesThatUser(t *testing.T) {
	ctx := context.Background()
	session := func(username string) uuid.UUID {
		s, err := testQueries.CreateSession(ctx, CreateSessionParams{
			ID: uuid.New(), Username: username, RefreshToken: "r", UserAgent: "a", ClientIp: "1.1.1.1", ExpiresAt: time.Now().Add(time.Hour),
		})
		require.NoError(t, err)
		return s.ID
	}
	a, b := createRandomUser(t), createRandomUser(t)
	a1, a2, b1 := session(a.Username), session(a.Username), session(b.Username)
	require.NoError(t, testQueries.BlockUserSessions(ctx, a.Username))
	for id, want := range map[uuid.UUID]bool{a1: true, a2: true, b1: false} {
		s, err := testQueries.GetSession(ctx, id)
		require.NoError(t, err)
		require.Equal(t, want, s.IsBlocked)
	}
}
