package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/golang/mock/gomock"
	mockdb "github.com/mhdna/kashi/db/mock"
	db "github.com/mhdna/kashi/db/sqlc"
	"github.com/stretchr/testify/require"
)

// mergeSalespersonRequest posts a merge_salesperson for register 23 of the
// branch; register and person are what the store answers.
func mergeSalespersonRequest(t *testing.T, body map[string]any, register *db.BranchRegister, person *db.Salesperson) (int, int64, json.RawMessage) {
	t.Helper()
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	store.EXPECT().GetBranch(gomock.Any(), buBranchID).Return(db.Branch{ID: buBranchID}, nil)
	if register != nil {
		store.EXPECT().GetBranchRegister(gomock.Any(), register.ID).Return(*register, nil).AnyTimes()
	}
	if person != nil {
		store.EXPECT().GetSalesperson(gomock.Any(), person.ID).Return(*person, nil).AnyTimes()
	}
	store.EXPECT().GetSalesperson(gomock.Any(), gomock.Any()).Return(db.Salesperson{}, sql.ErrNoRows).AnyTimes()
	store.EXPECT().ListActiveBranchRegisterIDs(gomock.Any(), gomock.Any()).Times(0)
	var sentTo int64
	var sent json.RawMessage
	store.EXPECT().CreateBranchCommand(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, arg db.CreateBranchCommandParams) (db.BranchCommand, error) {
			sentTo, sent = arg.RegisterID, json.RawMessage(arg.Payload)
			return db.BranchCommand{ID: 1, RegisterID: arg.RegisterID}, nil
		}).AnyTimes()
	server := newTestServer(t, store)
	body["type"] = "merge_salesperson"
	rec := adminRequest(t, server, http.MethodPost, fmt.Sprintf("/branches/%d/commands", buBranchID), body)
	return rec.Code, sentTo, sent
}

func TestCreateBranchCommand_MergeSalespersonGoesToTheNamedTill(t *testing.T) {
	register := &db.BranchRegister{ID: 23, BranchID: buBranchID}
	person := &db.Salesperson{ID: 7, Name: "Ahmad Manager", BranchID: sql.NullInt64{Int64: buBranchID, Valid: true}}
	code, sentTo, sent := mergeSalespersonRequest(t, map[string]any{
		"register_id": 23,
		"payload":     map[string]any{"local_id": 4, "salesperson_id": 7},
	}, register, person)
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, int64(23), sentTo)
	var p struct{ LocalID, SalespersonID int64 }
	require.NoError(t, json.Unmarshal(sent, &struct {
		LocalID       *int64 `json:"local_id"`
		SalespersonID *int64 `json:"salesperson_id"`
	}{&p.LocalID, &p.SalespersonID}))
	require.Equal(t, int64(4), p.LocalID)
	require.Equal(t, int64(7), p.SalespersonID)
}

func TestCreateBranchCommand_MergeSalespersonRefusals(t *testing.T) {
	ours := &db.BranchRegister{ID: 23, BranchID: buBranchID}
	theirs := &db.BranchRegister{ID: 24, BranchID: buBranchID + 1}
	person := &db.Salesperson{ID: 7, BranchID: sql.NullInt64{Int64: buBranchID, Valid: true}}
	otherBranchPerson := &db.Salesperson{ID: 8, BranchID: sql.NullInt64{Int64: buBranchID + 1, Valid: true}}
	cases := []struct {
		name     string
		body     map[string]any
		register *db.BranchRegister
		person   *db.Salesperson
		want     int
	}{
		{"no till named", map[string]any{"payload": map[string]any{"local_id": 4, "salesperson_id": 7}}, nil, person, http.StatusBadRequest},
		{"another branch's till", map[string]any{"register_id": 24, "payload": map[string]any{"local_id": 4, "salesperson_id": 7}}, theirs, person, http.StatusBadRequest},
		{"another branch's salesperson", map[string]any{"register_id": 23, "payload": map[string]any{"local_id": 4, "salesperson_id": 8}}, ours, otherBranchPerson, http.StatusBadRequest},
		{"no such salesperson", map[string]any{"register_id": 23, "payload": map[string]any{"local_id": 4, "salesperson_id": 99}}, ours, nil, http.StatusNotFound},
		{"missing local id", map[string]any{"register_id": 23, "payload": map[string]any{"salesperson_id": 7}}, ours, person, http.StatusBadRequest},
		{"missing salesperson", map[string]any{"register_id": 23, "payload": map[string]any{"local_id": 4}}, ours, person, http.StatusBadRequest},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			code, sentTo, _ := mergeSalespersonRequest(t, c.body, c.register, c.person)
			require.Equal(t, c.want, code)
			require.Zero(t, sentTo, "a refused merge was queued")
		})
	}
}
