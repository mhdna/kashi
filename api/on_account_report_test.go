package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	mockdb "github.com/mhdna/kashi/db/mock"
	db "github.com/mhdna/kashi/db/sqlc"
	"github.com/mhdna/kashi/internal/businesstime"
	"github.com/stretchr/testify/require"
)

func onAccountSale(id int64, at string, client int64, name, phone string, total, owed int64) db.OnAccountReportRow {
	t, _ := time.ParseInLocation("2006-01-02 15:04", at, businesstime.Zone)
	return db.OnAccountReportRow{
		ID: id, BranchID: 2, BranchName: "Hara", BranchInvoiceCode: "SA/HR/2026/0" + string(rune('0'+id)), Kind: "sales",
		OccurredAt: t, GrandTotal: total, OnAccount: owed, ClientID: client, ClientName: name, ClientPhone: phone, SalespersonName: "Rana Haddad",
	}
}

// The reported ask: on account from the 26th of last month to yesterday.
// The days are Beirut days and the end day is included.
func TestOnAccountReportPeriod(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	sales := []db.OnAccountReportRow{
		onAccountSale(1, "2026-11-26 10:15", 6, "Maya Haddad", "+961 70 123 456", 10000, 6000),
		onAccountSale(2, "2026-11-28 09:00", 0, "", "", 1500, 1500),
		onAccountSale(3, "2026-11-30 12:00", 6, "Maya Haddad", "+961 70 123 456", 2500, 2500),
		onAccountSale(4, "2026-12-03 23:59", 7, "Omar Khoury", "03 555 111", 3000, 3000),
	}
	from := time.Date(2026, 11, 26, 0, 0, 0, 0, businesstime.Zone)
	to := time.Date(2026, 12, 4, 0, 0, 0, 0, businesstime.Zone)
	store.EXPECT().OnAccountReport(gomock.Any(), db.OnAccountReportParams{FromAt: from, ToAt: to, BranchID: 2}).Return(sales, nil)
	server := newTestServer(t, store)

	rec := adminRequest(t, server, http.MethodGet, "/on_account_report?from=2026-11-26&to=2026-12-03&branch_id=2", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var body struct {
		Sales []db.OnAccountReportRow `json:"sales"`
		Total int64                   `json:"total"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	require.Len(t, body.Sales, 4)
	require.Equal(t, int64(13000), body.Total)
	require.Equal(t, "Maya Haddad", body.Sales[0].ClientName)
	require.Equal(t, int64(6000), body.Sales[0].OnAccount)

	var pretty bytes.Buffer
	require.NoError(t, json.Indent(&pretty, rec.Body.Bytes(), "", "  "))
	path := filepath.Join("..", "ui", "src", "utils", "testdata", "on_account_report.json")
	require.NoError(t, os.WriteFile(path, append(pretty.Bytes(), '\n'), 0o644))
}

func TestOnAccountReportEmptyAndAllTime(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	store.EXPECT().OnAccountReport(gomock.Any(), gomock.Any()).DoAndReturn(func(_ any, p db.OnAccountReportParams) ([]db.OnAccountReportRow, error) {
		require.Equal(t, int64(0), p.BranchID, "no branch = every branch")
		require.True(t, p.FromAt.Year() <= 2000, "no dates = all time")
		require.True(t, p.ToAt.After(time.Now()))
		return nil, nil
	})
	server := newTestServer(t, store)
	rec := adminRequest(t, server, http.MethodGet, "/on_account_report", nil)
	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, `{"sales":[],"total":0}`, rec.Body.String())
}

func TestOnAccountReportBadInput(t *testing.T) {
	for _, q := range []string{"from=26-11-2026", "to=yesterday", "from=2026-12-03&to=2026-11-26", "branch_id=x"} {
		ctrl := gomock.NewController(t)
		store := mockdb.NewMockStore(ctrl)
		server := newTestServer(t, store)
		rec := adminRequest(t, server, http.MethodGet, "/on_account_report?"+q, nil)
		require.Equal(t, http.StatusBadRequest, rec.Code, q)
	}
}

func TestOnAccountReportStoreError(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	store.EXPECT().OnAccountReport(gomock.Any(), gomock.Any()).Return(nil, errors.New("db down"))
	rec := adminRequest(t, newTestServer(t, store), http.MethodGet, "/on_account_report?from=2026-11-26&to=2026-12-03", nil)
	require.Equal(t, http.StatusInternalServerError, rec.Code)
}

// Randomized: the total always equals the sum of what each sale shows.
func TestOnAccountReportTotalIsSumOfSales(t *testing.T) {
	r := rand.New(rand.NewSource(42))
	for n := 0; n < 300; n++ {
		ctrl := gomock.NewController(t)
		store := mockdb.NewMockStore(ctrl)
		rows := make([]db.OnAccountReportRow, r.Intn(30))
		var want int64
		for i := range rows {
			rows[i] = onAccountSale(int64(i+1), "2026-11-27 10:00", int64(r.Intn(5)), "x", "", 0, int64(r.Intn(200000)-20000))
			want += rows[i].OnAccount
		}
		store.EXPECT().OnAccountReport(gomock.Any(), gomock.Any()).Return(rows, nil)
		rec := adminRequest(t, newTestServer(t, store), http.MethodGet, "/on_account_report?from=2026-11-26&to=2026-12-03", nil)
		require.Equal(t, http.StatusOK, rec.Code)
		var body struct {
			Sales []db.OnAccountReportRow `json:"sales"`
			Total int64                   `json:"total"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		require.Equal(t, want, body.Total)
		require.Len(t, body.Sales, len(rows))
	}
}

func TestOnAccountReportNeedsAnalytics(t *testing.T) {
	r, found := ruleFor("/on_account_report")
	require.True(t, found)
	require.False(t, r.open)
	require.Contains(t, r.read, "analytics")
}
