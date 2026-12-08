package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	mockdb "github.com/mhdna/kashi/db/mock"
	db "github.com/mhdna/kashi/db/sqlc"
	"github.com/stretchr/testify/require"
)

const testReminder = `{"enabled":true,"logo":"data:image/png;base64,AAAA","badge":"CANCELLATION WARNING","title":"VPS hosting","subtitle":"2 months unpaid: $80","message":"Past due since 01/11/2026","lock_seconds":15,"print_delay_seconds":5}`

func TestValidPaymentReminder(t *testing.T) {
	require.NoError(t, validPaymentReminder(""))
	require.NoError(t, validPaymentReminder(testReminder))
	require.NoError(t, validPaymentReminder(`{"enabled":false}`))
	require.Error(t, validPaymentReminder("not json"))
	require.Error(t, validPaymentReminder(`{"enabled":"yes"}`))
	require.Error(t, validPaymentReminder(`{"enabled":true,"logo":"`+strings.Repeat("A", paymentReminderMaxBytes)+`"}`))
	require.Equal(t, "", paymentReminderJSON(nil))
	bad := "not json"
	require.Equal(t, "", paymentReminderJSON(&bad))
	good := " " + testReminder + " "
	require.Equal(t, testReminder, paymentReminderJSON(&good))
}

// Turning the card on for a branch stores it and sends it to every register;
// the branch's other settings stay as they were.
func TestUpdateSettingsPaymentReminder(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)

	store.EXPECT().GetBranch(gomock.Any(), buBranchID).Return(db.Branch{ID: buBranchID}, nil)
	store.EXPECT().GetBranchSettings(gomock.Any(), buBranchID).
		Return(db.BranchSetting{BranchID: buBranchID, OversellMode: "allow", MarketName: "Shop"}, nil)
	store.EXPECT().UpsertBranchSettings(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, arg db.UpsertBranchSettingsParams) (db.BranchSetting, error) {
			require.Equal(t, testReminder, arg.PaymentReminder)
			require.Equal(t, "Shop", arg.MarketName, "the rest is untouched")
			return db.BranchSetting{}, nil
		})
	store.EXPECT().ListActiveBranchRegisterIDs(gomock.Any(), buBranchID).Return([]int64{21}, nil)
	store.EXPECT().CreateBranchCommand(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, arg db.CreateBranchCommandParams) (db.BranchCommand, error) {
			var payload map[string]any
			require.NoError(t, json.Unmarshal(arg.Payload, &payload))
			require.Equal(t, testReminder, payload["payment_reminder"], "the till is sent the card")
			return db.BranchCommand{ID: 1, RegisterID: arg.RegisterID}, nil
		})

	server := newTestServer(t, store)
	rec := adminRequest(t, server, http.MethodPost, fmt.Sprintf("/branches/%d/commands", buBranchID), map[string]any{
		"type": "update_settings", "payload": map[string]any{"payment_reminder": testReminder},
	})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
}

// A save that doesn't mention the card keeps it on.
func TestUpdateSettingsKeepsPaymentReminder(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	store.EXPECT().GetBranch(gomock.Any(), buBranchID).Return(db.Branch{ID: buBranchID}, nil)
	store.EXPECT().GetBranchSettings(gomock.Any(), buBranchID).
		Return(db.BranchSetting{BranchID: buBranchID, OversellMode: "allow", PaymentReminder: testReminder}, nil)
	store.EXPECT().UpsertBranchSettings(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, arg db.UpsertBranchSettingsParams) (db.BranchSetting, error) {
			require.Equal(t, testReminder, arg.PaymentReminder)
			return db.BranchSetting{}, nil
		})
	store.EXPECT().ListActiveBranchRegisterIDs(gomock.Any(), buBranchID).Return([]int64{}, nil)
	store.EXPECT().CreateBranchCommand(gomock.Any(), gomock.Any()).AnyTimes().Return(db.BranchCommand{ID: 1}, nil)

	server := newTestServer(t, store)
	rec := adminRequest(t, server, http.MethodPost, fmt.Sprintf("/branches/%d/commands", buBranchID), map[string]any{
		"type": "update_settings", "payload": map[string]any{"oversell_mode": "warn"},
	})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
}

// A broken card is refused before anything is stored or sent.
func TestUpdateSettingsRefusesBadPaymentReminder(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	store.EXPECT().GetBranch(gomock.Any(), buBranchID).Return(db.Branch{ID: buBranchID}, nil)
	store.EXPECT().GetBranchSettings(gomock.Any(), buBranchID).
		Return(db.BranchSetting{BranchID: buBranchID, OversellMode: "allow"}, nil)

	server := newTestServer(t, store)
	rec := adminRequest(t, server, http.MethodPost, fmt.Sprintf("/branches/%d/commands", buBranchID), map[string]any{
		"type": "update_settings", "payload": map[string]any{"payment_reminder": "not json"},
	})
	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
}
