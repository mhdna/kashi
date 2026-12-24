package api

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	mockdb "github.com/mhdna/kashi/db/mock"
	db "github.com/mhdna/kashi/db/sqlc"
	"github.com/stretchr/testify/require"
)

func putStandRule(t *testing.T, store *mockdb.MockStore, rule map[string]any) *httptest.ResponseRecorder {
	server := newTestServer(t, store)
	body, err := json.Marshal(map[string]any{"groups": []any{map[string]any{"name": "Stands", "enabled": true, "rules": []any{rule}}}})
	require.NoError(t, err)
	req, err := http.NewRequest(http.MethodPut, "/discount_lists/3/rules", bytes.NewReader(body))
	require.NoError(t, err)
	addAuthorization(t, req, server.tokenMaker, authorizationTypeBearer, "user", time.Minute)
	rec := httptest.NewRecorder()
	server.router.ServeHTTP(rec, req)
	return rec
}

// "Lady pants: the 50% stand or the $10 stand" is saved as it was sent, and
// reads back the same.
func TestSetStandRuleAPI(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	store := mockdb.NewMockStore(ctrl)
	store.EXPECT().GetDiscountList(gomock.Any(), int64(3)).Return(db.DiscountList{ID: 3}, nil)
	store.EXPECT().GetSaleOption(gomock.Any(), gomock.Any()).Return(db.SaleOption{}, nil).Times(2)
	store.EXPECT().GetDeal(gomock.Any(), int64(9)).Return(db.Deal{ID: 9}, nil)
	var saved []db.DiscountListRuleGroupInput
	store.EXPECT().ReplaceDiscountListRuleGroupsTx(gomock.Any(), int64(3), gomock.Any()).
		DoAndReturn(func(_ any, _ int64, groups []db.DiscountListRuleGroupInput) error { saved = groups; return nil })
	ten := sql.NullInt64{Int64: 9, Valid: true}
	store.EXPECT().ListDiscountListRuleGroups(gomock.Any(), int64(3)).Return([]db.DiscountListRuleGroup{{ID: 1, IsEnabled: true}}, nil)
	store.EXPECT().ListDiscountListRules(gomock.Any(), int64(3)).Return([]db.ListDiscountListRulesRow{{
		ID: 7, GroupID: 1, NameWords: []string{"pants"}, OverPrice: sql.NullInt64{Int64: 1000, Valid: true}, AskOptions: true, IsEnabled: true, Variants: 4,
	}}, nil)
	store.EXPECT().ListDiscountListRuleOptions(gomock.Any(), int64(3)).Return([]db.ListDiscountListRuleOptionsRow{
		{RuleID: 7, SaleOptionID: 5, SaleOption: "50% stand", Discount: 50}, {RuleID: 7, SaleOptionID: 6, SaleOption: "$10 stand", DealID: ten},
	}, nil)
	store.EXPECT().CountDiscountListRuleDecided(gomock.Any(), int64(3)).Return(nil, nil)

	rec := putStandRule(t, store, map[string]any{
		"name": "Lady pants", "name_words": []string{" pants ", ""}, "over_price": 1000, "enabled": true, "ask_options": true,
		"options": []any{map[string]any{"sale_option_id": 5, "discount": 50}, map[string]any{"sale_option_id": 6, "deal_id": 9}},
	})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	rule := saved[0].Rules[0]
	require.Equal(t, []string{"pants"}, rule.Rule.NameWords)
	require.Equal(t, sql.NullInt64{Int64: 1000, Valid: true}, rule.Rule.OverPrice)
	require.True(t, rule.Rule.AskOptions)
	require.Equal(t, map[int64]db.DiscountListRuleOptionInput{5: {Discount: 50}, 6: {DealID: ten}}, rule.Options)

	var body struct {
		Groups []discountRuleGroup `json:"groups"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	got := body.Groups[0].Rules[0]
	require.Equal(t, []string{"pants"}, got.NameWords)
	require.Equal(t, int64(1000), got.OverPrice)
	require.True(t, got.AskOptions)
	require.Equal(t, []discountRuleOption{{5, "50% stand", 50, 0}, {6, "$10 stand", 0, 9}}, got.Options)
}

func TestSetStandRuleAPIRefuses(t *testing.T) {
	for name, rule := range map[string]map[string]any{
		"asks with nothing to ask":          {"name_words": []string{"pants"}, "ask_options": true},
		"an option with a percent and deal": {"name_words": []string{"pants"}, "options": []any{map[string]any{"sale_option_id": 5, "discount": 50, "deal_id": 9}}},
		"no condition at all":               {"name_words": []string{"  "}, "discount": 10},
	} {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			store := mockdb.NewMockStore(ctrl)
			store.EXPECT().GetDiscountList(gomock.Any(), int64(3)).Return(db.DiscountList{ID: 3}, nil)
			store.EXPECT().GetSaleOption(gomock.Any(), gomock.Any()).Return(db.SaleOption{}, nil).AnyTimes()
			require.Equal(t, http.StatusBadRequest, putStandRule(t, store, rule).Code)
		})
	}
}

// A sale's line keeps what it was sold as.
func TestBranchSaleKeepsTheStand(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	stubBranchAuth(store)
	store.EXPECT().GetBranchSettings(gomock.Any(), gomock.Any()).Return(db.BranchSetting{}, sql.ErrNoRows).AnyTimes()
	store.EXPECT().GetBranchInvoiceByClientRef(gomock.Any(), gomock.Any()).Return(db.BranchInvoice{}, sql.ErrNoRows)
	store.EXPECT().GetDefaultCurrency(gomock.Any()).Return(db.Currency{Code: "USD"}, nil).AnyTimes()
	store.EXPECT().InheritBranchInvoiceCancellation(gomock.Any(), int64(1)).Return(nil)
	var got []string
	store.EXPECT().CreateBranchInvoiceTx(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ any, arg db.CreateBranchInvoiceTxParams) (db.CreateBranchInvoiceTxResult, error) {
			for _, item := range arg.Items {
				got = append(got, item.SaleOption)
			}
			return db.CreateBranchInvoiceTxResult{Invoice: db.BranchInvoice{ID: 1}}, nil
		})
	body := map[string]any{
		"client_ref": "stand-1", "branch_invoice_code": "S-1", "branch_cashbox_account_id": 1, "branch_shift_id": 1,
		"branch_inventory_id": 1, "occurred_at": time.Now().UTC(), "historical": true,
		"items": []map[string]any{
			{"branch_product_id": 1, "quantity": 1, "unit_price": 3000, "line_total": 1000, "sale_option": "$10 stand"},
			{"branch_product_id": 1, "quantity": 1, "unit_price": 3000, "line_total": 3000},
		},
	}
	rec := httptest.NewRecorder()
	newTestServer(t, store).router.ServeHTTP(rec, newBranchRequest(t, http.MethodPost, "/branch/sales_invoices", body))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, []string{"$10 stand", ""}, got)
}

// The history a till pulls back says everything that came off a line, or the
// till would refund it at the shelf price.
func TestHistoryLinesCarryWhatCameOff(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	store.EXPECT().ListBranchInvoiceItemsForHistory(gomock.Any(), gomock.Any()).Return([]db.ListBranchInvoiceItemsForHistoryRow{
		{BranchInvoiceID: 7, UnitPrice: 3000, LineTotal: 900, Quantity: 1, Deal: "$10 each", DealDiscount: 2000, InvoiceDiscount: 100, SaleOption: "$10 stand"},
		{BranchInvoiceID: 7, UnitPrice: 500, LineTotal: 500, Quantity: 1},
	}, nil)
	store.EXPECT().ListBranchInvoicePaymentsForHistory(gomock.Any(), gomock.Any()).Return(nil, nil).AnyTimes()
	store.EXPECT().ListBranchInvoiceCouponCodesForHistory(gomock.Any(), gomock.Any()).Return(nil, nil).AnyTimes()
	rows, err := newTestServer(t, store).branchInvoiceHistoryRows(context.Background(), 1, []db.BranchInvoice{{ID: 7, Kind: "sales"}})
	require.NoError(t, err)
	require.Len(t, rows, 1)
	line := rows[0].Items[0]
	require.Equal(t, line.UnitPrice-line.DealDiscount-line.InvoiceDiscount, line.LineTotal)
	require.Equal(t, "$10 each", line.Deal)
	require.Equal(t, "$10 stand", line.SaleOption)
	plain, err := json.Marshal(rows[0].Items[1])
	require.NoError(t, err)
	require.NotContains(t, string(plain), "deal")
	require.NotContains(t, string(plain), "sale_option")
}
