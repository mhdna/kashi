package api

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
	mockdb "github.com/mhdna/kashi/db/mock"
	db "github.com/mhdna/kashi/db/sqlc"
	"github.com/stretchr/testify/require"
)

// The attendance secrets typed in Branch settings reach the tills in the
// update_settings payload but are never saved in kashi.
func TestBranchSettingsSecretsPassThroughUnsaved(t *testing.T) {
	secrets := map[string]string{
		"akuvox_password":              "device-pw-1",
		"akuvox_panel_password":        "panel-pw-2",
		"attendance_approver_password": "manager-pw-3",
		"admin_password":               "admin-pw-4",
	}
	for key, value := range secrets {
		store := mockdb.NewMockStore(gomock.NewController(t))
		store.EXPECT().GetBranchSettings(gomock.Any(), int64(7)).Return(db.BranchSetting{BranchID: 7, OversellMode: "allow", RoundingMode: "half_up"}, nil)
		var saved []byte
		store.EXPECT().UpsertBranchSettings(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ context.Context, arg db.UpsertBranchSettingsParams) (db.BranchSetting, error) {
				saved, _ = json.Marshal(arg)
				return db.BranchSetting{BranchID: 7}, nil
			})
		ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
		ctx.Request = httptest.NewRequest("PUT", "/", nil)
		payload, _ := json.Marshal(map[string]any{key: value, "duplicate_interval_seconds": 60})
		sent, err := newTestServer(t, store).applyBranchSettingsPatch(ctx, 7, payload)
		require.NoError(t, err, key)
		var got map[string]any
		require.NoError(t, json.Unmarshal(sent, &got))
		require.Equal(t, value, got[key], key)
		require.NotContains(t, string(saved), value, key)
	}
}
