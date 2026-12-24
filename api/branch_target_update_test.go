package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	mockdb "github.com/mhdna/kashi/db/mock"
	db "github.com/mhdna/kashi/db/sqlc"
	"github.com/stretchr/testify/require"
)

func putTarget(t *testing.T, server *Server, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(http.MethodPut, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	addAuthorization(t, request, server.tokenMaker, authorizationTypeBearer, "user", time.Minute)
	recorder := httptest.NewRecorder()
	server.router.ServeHTTP(recorder, request)
	return recorder
}

// Changing a target used to answer 400 every time: the id was read with the
// body's required fields still empty.
func TestUpdateBranchTargetSavesTheBody(t *testing.T) {
	store := mockdb.NewMockStore(gomock.NewController(t))
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	want := db.BranchTarget{ID: 5, BranchID: 2, DateFrom: from, DateTo: to, TargetAmount: 6000000, Color: "#4C6EF5"}
	store.EXPECT().GetBranchTarget(gomock.Any(), int64(5)).Return(db.BranchTarget{ID: 5, Color: "#4C6EF5"}, nil)
	store.EXPECT().UpdateBranchTarget(gomock.Any(), db.UpdateBranchTargetParams{
		ID: 5, DateFrom: from, DateTo: to, TargetAmount: 6000000, Color: "#4C6EF5",
	}).Return(want, nil)
	store.EXPECT().SumBranchRevenueForRange(gomock.Any(), gomock.Any()).Return(int64(100), nil)

	recorder := putTarget(t, newTestServer(t, store), "/branch_targets/5",
		`{"date_from":"2026-12-01T00:00:00Z","date_to":"2026-12-31T00:00:00Z","target_amount":6000000}`)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
}

func TestUpdateBranchTargetSeriesSavesTheBody(t *testing.T) {
	store := mockdb.NewMockStore(gomock.NewController(t))
	store.EXPECT().UpdateBranchTargetSeries(gomock.Any(), db.UpdateBranchTargetSeriesParams{
		ID: 7, TargetAmount: 100, Color: "#111111", StartDay: 26, IntervalCount: 1,
	}).Return(db.BranchTargetSeries{ID: 7}, nil)

	recorder := putTarget(t, newTestServer(t, store), "/target_series/7",
		`{"target_amount":100,"start_day":26,"interval_count":1,"color":"#111111"}`)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
}

// What was required still is.
func TestUpdateTargetsRefuseABadBody(t *testing.T) {
	server := newTestServer(t, mockdb.NewMockStore(gomock.NewController(t)))
	for path, bodies := range map[string][]string{
		"/branch_targets/5": {
			`{}`,
			`{"date_from":"2026-12-01T00:00:00Z","date_to":"2026-12-31T00:00:00Z","target_amount":0}`,
			`{"date_from":"2026-12-01T00:00:00Z","date_to":"2026-12-31T00:00:00Z","target_amount":5,"color":"red"}`,
		},
		"/branch_targets/0": {
			`{"date_from":"2026-12-01T00:00:00Z","date_to":"2026-12-31T00:00:00Z","target_amount":5}`,
		},
		"/target_series/7": {
			`{}`,
			`{"target_amount":100,"start_day":32,"interval_count":1}`,
		},
	} {
		for _, body := range bodies {
			require.Equal(t, http.StatusBadRequest, putTarget(t, server, path, body).Code, "%s %s", path, body)
		}
	}
}
