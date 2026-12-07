package db

import (
	"context"
	"database/sql"
	"math/rand"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/mhdna/kashi/util"
	"github.com/stretchr/testify/require"
)

// The On Account page: what each client still owes on till sales, for a
// period, with the client found by uid or by the till's link.
func TestOnAccountReport(t *testing.T) {
	ctx := context.Background()
	till := newLoyaltyTill(t)
	maya := newLoyaltyClient(t, "Maya Haddad", "retail")
	omar := newLoyaltyClient(t, "Omar Khoury", "retail")
	mayaTill := till.link(t, maya.ID)

	beirut, err := time.LoadLocation("Asia/Beirut")
	require.NoError(t, err)
	from := time.Date(2026, 11, 26, 0, 0, 0, 0, beirut)
	to := time.Date(2026, 12, 4, 0, 0, 0, 0, beirut)

	type pay struct {
		account string
		amount  int64
	}
	mk := func(at time.Time, branchClient sql.NullInt64, uid uuid.NullUUID, total int64, pays ...pay) BranchInvoice {
		inv, err := testQueries.CreateBranchInvoice(ctx, CreateBranchInvoiceParams{
			BranchID: till.branchID, ClientRef: "oa-" + util.RandomString(12), Kind: "sales",
			BranchInvoiceCode: "OA" + util.RandomString(6), BranchCashboxAccountID: 1, BranchShiftID: 1, BranchInventoryID: 1,
			BranchClientID: branchClient, ClientUid: uid, OccurredAt: at, RegisterID: till.registerID,
			GrandTotal: total, SalespersonName: "Rana",
		})
		require.NoError(t, err)
		for _, p := range pays {
			_, err := testQueries.CreateBranchInvoicePayment(ctx, CreateBranchInvoicePaymentParams{BranchInvoiceID: inv.ID, AccountName: p.account, Amount: p.amount})
			require.NoError(t, err)
		}
		return inv
	}
	linked := func(id int64) sql.NullInt64 { return sql.NullInt64{Int64: id, Valid: true} }
	byUID := func(c Client) uuid.NullUUID { return uuid.NullUUID{UUID: c.Uid, Valid: true} }
	none := sql.NullInt64{}
	noUID := uuid.NullUUID{}
	day := func(d, h int) time.Time { return time.Date(2026, 11, d, h, 0, 0, 0, beirut) }

	// Maya through the till link: part cash, part on account, plus a second sale.
	a := mk(day(26, 0), linked(mayaTill), noUID, 10000, pay{"Cash $$", 4000}, pay{"On Account", 6000})
	b := mk(day(30, 12), linked(mayaTill), noUID, 2500, pay{" on account ", 2500})
	// Omar by uid only, on the last second of the period.
	c := mk(to.Add(-time.Second), none, byUID(omar), 3000, pay{"On Account", 3000})
	// A walk-in with no client.
	d := mk(day(28, 9), none, noUID, 1500, pay{"On Account", 1500})
	// Left out: paid in cash, before and after the period, cancelled, settled.
	mk(day(27, 10), linked(mayaTill), noUID, 5000, pay{"Cash $$", 5000})
	mk(from.Add(-time.Second), linked(mayaTill), noUID, 700, pay{"On Account", 700})
	mk(to, linked(mayaTill), noUID, 800, pay{"On Account", 800})
	cancelled := mk(day(29, 10), linked(mayaTill), noUID, 900, pay{"On Account", 900})
	require.NoError(t, testQueries.MarkBranchInvoicesCancelled(ctx, MarkBranchInvoicesCancelledParams{BranchID: till.branchID, ClientRefs: []string{cancelled.ClientRef}}))
	settled := mk(day(29, 11), linked(mayaTill), noUID, 1100, pay{"On Account", 1100})
	require.NoError(t, testQueries.DeleteBranchInvoicePaymentsForInvoice(ctx, settled.ID))
	_, err = testQueries.CreateBranchInvoicePayment(ctx, CreateBranchInvoicePaymentParams{BranchInvoiceID: settled.ID, AccountName: "Cash $$", Amount: 1100})
	require.NoError(t, err)

	rows, err := testQueries.OnAccountReport(ctx, OnAccountReportParams{FromAt: from, ToAt: to, BranchID: till.branchID})
	require.NoError(t, err)
	got := map[int64]OnAccountReportRow{}
	for _, r := range rows {
		got[r.ID] = r
	}
	require.Len(t, got, 4)
	require.Equal(t, []int64{a.ID, d.ID, b.ID, c.ID}, []int64{rows[0].ID, rows[1].ID, rows[2].ID, rows[3].ID}, "oldest first")

	require.Equal(t, int64(6000), got[a.ID].OnAccount, "only the On Account part")
	require.Equal(t, int64(10000), got[a.ID].GrandTotal)
	require.Equal(t, maya.ID, got[a.ID].ClientID)
	require.Equal(t, "Maya Haddad", got[a.ID].ClientName)
	require.Equal(t, maya.Phone, got[a.ID].ClientPhone)
	require.Equal(t, "Rana", got[a.ID].SalespersonName)
	require.NotEmpty(t, got[a.ID].BranchName)
	require.Equal(t, int64(2500), got[b.ID].OnAccount, "account name matched whatever its case and spaces")
	require.Equal(t, omar.ID, got[c.ID].ClientID, "client by uid")
	require.Equal(t, int64(0), got[d.ID].ClientID, "walk-in")
	require.Equal(t, "", got[d.ID].ClientName)

	// Another branch asked for: nothing. All branches (0): the same four at least.
	other, err := testQueries.OnAccountReport(ctx, OnAccountReportParams{FromAt: from, ToAt: to, BranchID: newBranchID(t)})
	require.NoError(t, err)
	require.Empty(t, other)

	// A register hidden from reports drops out.
	require.NoError(t, testQueries.SetBranchRegisterHiddenFromReports(ctx, SetBranchRegisterHiddenFromReportsParams{ID: till.registerID, HiddenFromReports: true}))
	hidden, err := testQueries.OnAccountReport(ctx, OnAccountReportParams{FromAt: from, ToAt: to, BranchID: till.branchID})
	require.NoError(t, err)
	require.Empty(t, hidden)
}

// Randomized: each row's on_account equals the sum of its sale's On Account
// lines, and no other sale shows.
func TestOnAccountReportRandomTotals(t *testing.T) {
	ctx := context.Background()
	till := newLoyaltyTill(t)
	client := newLoyaltyClient(t, "Random Client", "retail")
	link := till.link(t, client.ID)
	start := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	want := map[int64]int64{}
	r := rand.New(rand.NewSource(7))
	for i := 0; i < 200; i++ {
		inv, err := testQueries.CreateBranchInvoice(ctx, CreateBranchInvoiceParams{
			BranchID: till.branchID, ClientRef: "oar-" + util.RandomString(12), Kind: "sales",
			BranchInvoiceCode: "OR" + util.RandomString(6), BranchCashboxAccountID: 1, BranchShiftID: 1, BranchInventoryID: 1,
			BranchClientID: sql.NullInt64{Int64: link, Valid: true}, OccurredAt: start.Add(time.Duration(i) * time.Hour), RegisterID: till.registerID,
		})
		require.NoError(t, err)
		var owed int64
		for n := r.Intn(4); n > 0; n-- {
			account := []string{"On Account", "Cash $$", "Visa", "ON ACCOUNT"}[r.Intn(4)]
			amount := int64(r.Intn(50000) + 1)
			_, err := testQueries.CreateBranchInvoicePayment(ctx, CreateBranchInvoicePaymentParams{BranchInvoiceID: inv.ID, AccountName: account, Amount: amount})
			require.NoError(t, err)
			if account != "Cash $$" && account != "Visa" {
				owed += amount
			}
		}
		if owed != 0 {
			want[inv.ID] = owed
		}
	}
	rows, err := testQueries.OnAccountReport(ctx, OnAccountReportParams{FromAt: start, ToAt: start.AddDate(1, 0, 0), BranchID: till.branchID})
	require.NoError(t, err)
	got := map[int64]int64{}
	for _, row := range rows {
		got[row.ID] = row.OnAccount
		require.Equal(t, client.ID, row.ClientID)
	}
	require.Equal(t, want, got)
}

// A return of an on-account sale refunds its On Account part as a negative
// On Account line on the return (kashi-pos settleRefundOnAccount). The report
// nets that into the sale's own row: a fully returned sale drops out, a part
// return lowers what is owed, and the return never shows as a row of its own.
// A return refunded in cash leaves the debt as it was (money went out).
func TestOnAccountReportNetsReturns(t *testing.T) {
	ctx := context.Background()
	till := newLoyaltyTill(t)
	client := newLoyaltyClient(t, "Returning Client", "retail")
	link := sql.NullInt64{Int64: till.link(t, client.ID), Valid: true}
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

	mk := func(kind string, at time.Time, related string, total int64, account string, amount int64) BranchInvoice {
		inv, err := testQueries.CreateBranchInvoice(ctx, CreateBranchInvoiceParams{
			BranchID: till.branchID, ClientRef: "oan-" + util.RandomString(12), Kind: kind,
			BranchInvoiceCode: "ON" + util.RandomString(6), BranchCashboxAccountID: 1, BranchShiftID: 1, BranchInventoryID: 1,
			BranchClientID: link, RelatedClientRef: sql.NullString{String: related, Valid: related != ""},
			OccurredAt: at, RegisterID: till.registerID, GrandTotal: total,
		})
		require.NoError(t, err)
		_, err = testQueries.CreateBranchInvoicePayment(ctx, CreateBranchInvoicePaymentParams{BranchInvoiceID: inv.ID, AccountName: account, Amount: amount})
		require.NoError(t, err)
		return inv
	}
	day := func(d int) time.Time { return from.AddDate(0, 0, d) }

	// Returned in full (SA/CT/2026/03022 once its refund is On Account).
	full := mk("sales", day(8), "", 6556, "On Account", 6556)
	mk("return", day(8).Add(time.Hour), full.ClientRef, -6556, "On Account", -6556)
	// Part return: 2000 of 5000 comes off.
	part := mk("sales", day(9), "", 5000, "On Account", 5000)
	mk("return", day(9).Add(time.Hour), part.ClientRef, -2000, "On Account", -2000)
	// Returned after the period ends: still netted, the sale is what is dated.
	late := mk("sales", day(10), "", 3000, "On Account", 3000)
	mk("return", to.AddDate(0, 0, 3), late.ClientRef, -3000, "On Account", -3000)
	// Refunded in cash (tills before kashi-pos 09c18cf0): the record says the
	// money went out, so the debt stands; such a sale needs its refund fixed.
	cash := mk("sales", day(11), "", 1278, "On Account", 1278)
	mk("return", day(11).Add(time.Hour), cash.ClientRef, -1278, "Cash $$", -1278)
	// A cancelled return gives nothing back.
	kept := mk("sales", day(12), "", 900, "On Account", 900)
	cancelledReturn := mk("return", day(12).Add(time.Hour), kept.ClientRef, -900, "On Account", -900)
	require.NoError(t, testQueries.MarkBranchInvoicesCancelled(ctx, MarkBranchInvoicesCancelledParams{BranchID: till.branchID, ClientRefs: []string{cancelledReturn.ClientRef}}))
	// A return whose sale is outside the period (or unknown) shows nowhere.
	old := mk("sales", from.AddDate(0, 0, -5), "", 4000, "On Account", 4000)
	mk("return", day(2), old.ClientRef, -4000, "On Account", -4000)

	rows, err := testQueries.OnAccountReport(ctx, OnAccountReportParams{FromAt: from, ToAt: to, BranchID: till.branchID})
	require.NoError(t, err)
	got := map[int64]int64{}
	var total int64
	for _, r := range rows {
		require.Equal(t, "sales", r.Kind, "returns never show as rows")
		got[r.ID] = r.OnAccount
		total += r.OnAccount
	}
	require.Equal(t, map[int64]int64{part.ID: 3000, cash.ID: 1278, kept.ID: 900}, got)
	require.Equal(t, int64(5178), total)
}
