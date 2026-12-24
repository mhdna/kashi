package db

import (
	"context"
	"database/sql"
	"math/rand"
	"strings"
	"testing"
	"time"

	"github.com/mhdna/kashi/util"
	"github.com/stretchr/testify/require"
)

// standShop is a list, a price list and a kind no other test uses, so rules
// limited to the kind see only this test's products.
type standShop struct {
	t            *testing.T
	list, prices int64
	kind         string
	kindValue    int64
}

func newStandShop(t *testing.T) standShop {
	ctx := context.Background()
	from, to := time.Now(), time.Now().Add(time.Hour)
	list, err := testQueries.CreateDiscountList(ctx, CreateDiscountListParams{Name: util.RandomString(8), ValidFrom: from, ValidTo: to})
	require.NoError(t, err)
	t.Cleanup(func() { _ = testQueries.DeleteDiscountList(ctx, list.ID) })
	prices, err := testQueries.CreatePriceList(ctx, CreatePriceListParams{Name: util.RandomString(8), IsActive: true, ValidFrom: from, ValidTo: to})
	require.NoError(t, err)
	t.Cleanup(func() { _, _ = testDB.ExecContext(ctx, `DELETE FROM price_lists WHERE id = $1`, prices.ID) })
	_, err = testDB.ExecContext(ctx, `INSERT INTO attributes (id, name) VALUES (3, 'kind') ON CONFLICT DO NOTHING`)
	require.NoError(t, err)
	s := standShop{t: t, list: list.ID, prices: prices.ID, kind: "Kind" + util.RandomString(8)}
	require.NoError(t, testDB.QueryRowContext(ctx, `INSERT INTO attributes_values (attribute_id, value) VALUES (3, $1) RETURNING id`, s.kind).Scan(&s.kindValue))
	return s
}

func (s standShop) product(name string, cents int64) ProductVariant {
	v := createRandomVariant(s.t)
	_, err := testDB.ExecContext(context.Background(), `INSERT INTO products_attributes (attribute_id, product_id, attribute_value_id) VALUES (3, $1, $2)`, v.ProductID, s.kindValue)
	require.NoError(s.t, err)
	s.rename(v, name)
	if cents > 0 {
		s.setPrice(v, cents)
	}
	return v
}

func (s standShop) rename(v ProductVariant, name string) {
	_, err := testDB.ExecContext(context.Background(), `UPDATE products SET name = $2 WHERE id = $1`, v.ProductID, name)
	require.NoError(s.t, err)
}

func (s standShop) setPrice(v ProductVariant, cents int64) {
	_, err := testQueries.CreatePriceListItem(context.Background(), CreatePriceListItemParams{PriceListID: s.prices, ProductVariantID: v.ID, Price: cents})
	require.NoError(s.t, err)
}

// plain is the variant's plain discount, -1 when the list gives it none.
func (s standShop) plain(v ProductVariant) int16 {
	row, err := testQueries.GetVariantDiscountFromList(context.Background(), GetVariantDiscountFromListParams{DiscountListID: s.list, ProductVariantID: v.ID})
	if err != nil {
		return -1
	}
	return row.Discount
}

// options is what the tills are sent for the variant, by option name.
func (s standShop) options(v ProductVariant) map[string]ListDiscountListOptionItemsForSyncRow {
	rows, err := testQueries.ListDiscountListOptionItemsForSync(context.Background(), s.list)
	require.NoError(s.t, err)
	out := map[string]ListDiscountListOptionItemsForSyncRow{}
	for _, r := range rows {
		if r.ProductVariantUid == v.Uid {
			out[r.SaleOption] = r
		}
	}
	return out
}

func (s standShop) save(rules ...DiscountListRuleInput) {
	require.NoError(s.t, testStore.ReplaceDiscountListRulesTx(context.Background(), s.list, rules))
}

func newOption(t *testing.T, sort int32) SaleOption {
	o, err := testQueries.CreateSaleOption(context.Background(), CreateSaleOptionParams{Name: "Stand" + util.RandomString(8), SortOrder: sort})
	require.NoError(t, err)
	return o
}

func fixedPrice(t *testing.T, cents int64) Deal {
	d, err := testQueries.CreateDeal(context.Background(), CreateDealParams{Name: "Fixed " + util.RandomString(6), Kind: "bundle_price", BuyQty: 1, BundlePrice: cents})
	require.NoError(t, err)
	return d
}

func over(cents int64) sql.NullInt64 { return sql.NullInt64{Int64: cents, Valid: true} }

// The shop's own case: lady pants are on a 50% rail or a $10 rail, and the
// till has to ask which.
func TestStandRuleAsksAndGivesAFixedPrice(t *testing.T) {
	ctx := context.Background()
	s := newStandShop(t)
	half, ten := newOption(t, 10), newOption(t, 11)
	price := fixedPrice(t, 1000)
	onDeal := DiscountListRuleOptionInput{DealID: sql.NullInt64{Int64: price.ID, Valid: true}}
	pants := s.product("Lady Pants", 3000)

	rule := DiscountListRuleInput{
		Rule:    CreateDiscountListRuleParams{Name: "lady pants", Kinds: []string{s.kind}, AskOptions: true},
		Options: map[int64]DiscountListRuleOptionInput{half.ID: {Discount: 50}, ten.ID: onDeal},
	}
	s.save(rule)
	got := s.options(pants)
	require.Len(t, got, 2)
	require.Equal(t, int16(50), got[half.Name].Discount)
	require.False(t, got[half.Name].DealUid.Valid)
	require.Equal(t, int16(0), got[ten.Name].Discount)
	require.Equal(t, price.Uid, got[ten.Name].DealUid.UUID)
	require.True(t, got[half.Name].Asks && got[ten.Name].Asks)
	require.Equal(t, int32(11), got[ten.Name].SortOrder)

	// The deal's terms travel with the list though only an option names it.
	deals, err := testQueries.ListDealsForDiscountListSync(ctx, s.list)
	require.NoError(t, err)
	require.Len(t, deals, 1)
	require.Equal(t, price.Uid, deals[0].Uid)

	// Changing the price re-sends the list to the tills.
	updatedAt := func() (at time.Time) {
		require.NoError(t, testDB.QueryRowContext(ctx, `SELECT updated_at FROM discount_lists WHERE id = $1`, s.list).Scan(&at))
		return at
	}
	before := updatedAt()
	_, err = testQueries.UpdateDeal(ctx, UpdateDealParams{ID: price.ID, Name: price.Name, Kind: price.Kind, BuyQty: 1, BundlePrice: 1200})
	require.NoError(t, err)
	require.True(t, updatedAt().After(before))
	require.Error(t, testQueries.DeleteDeal(ctx, price.ID), "a deal an option gives can't be deleted")

	// Swapping what the options give, and no longer asking, both reach the rows.
	rule.Options = map[int64]DiscountListRuleOptionInput{half.ID: onDeal, ten.ID: {Discount: 50}}
	s.save(rule)
	got = s.options(pants)
	require.True(t, got[half.Name].DealUid.Valid)
	require.Equal(t, int16(50), got[ten.Name].Discount)
	require.False(t, got[ten.Name].DealUid.Valid)
	// Saved in place, under its id, as the page saves it.
	inPlace, err := testQueries.ListDiscountListRules(ctx, s.list)
	require.NoError(t, err)
	rule.ID, rule.Rule.AskOptions = inPlace[0].ID, false
	rule.Rule.NameWords, rule.Rule.OverPrice = []string{"pants"}, over(100)
	s.save(rule)
	got = s.options(pants)
	require.Len(t, got, 2)
	require.False(t, got[half.Name].Asks || got[ten.Name].Asks)
	rule.Rule.AskOptions = true
	s.save(rule)
	got = s.options(pants)
	require.True(t, got[half.Name].Asks && got[ten.Name].Asks, "and asks again")

	// An option gives one or the other, never both.
	rules, err := testQueries.ListDiscountListRules(ctx, s.list)
	require.NoError(t, err)
	require.Equal(t, rule.ID, rules[0].ID)
	require.Equal(t, []string{"pants"}, rules[0].NameWords)
	require.Equal(t, over(100), rules[0].OverPrice)
	require.NoError(t, testQueries.DeleteDiscountListRuleOptions(ctx, rules[0].ID))
	require.Error(t, testQueries.CreateDiscountListRuleOption(ctx, CreateDiscountListRuleOptionParams{
		RuleID: rules[0].ID, SaleOptionID: half.ID, Discount: 10, DealID: onDeal.DealID,
	}))
}

// "Outlet shirt above 25$ 70%, under 25$ 50%": exactly $25 is not above it.
func TestStandRuleOverPrice(t *testing.T) {
	s := newStandShop(t)
	at, above, below, unpriced := s.product("Shirt", 2500), s.product("Shirt", 2501), s.product("Shirt", 900), s.product("Shirt", 0)
	s.save(
		DiscountListRuleInput{Rule: CreateDiscountListRuleParams{Name: "above", Kinds: []string{s.kind}, OverPrice: over(2500), Discount: 70}},
		DiscountListRuleInput{Rule: CreateDiscountListRuleParams{Name: "rest", Kinds: []string{s.kind}, Discount: 50}},
	)
	require.Equal(t, []int16{50, 70, 50, 50}, []int16{s.plain(at), s.plain(above), s.plain(below), s.plain(unpriced)})
	s.setPrice(at, 2600)
	require.Equal(t, int16(70), s.plain(at), "a new price moves it across the limit")
}

func TestStandRuleNameWords(t *testing.T) {
	s := newStandShop(t)
	bra, bracelet, bras, shortSleeve := s.product("Lady Sport BRA", 500), s.product("Lady Bracelet", 500), s.product("Two Bras", 500), s.product("Kids Boy Shirt S/S", 500)
	s.save(DiscountListRuleInput{Rule: CreateDiscountListRuleParams{Name: "words", Kinds: []string{s.kind}, NameWords: []string{"bra", "s/s"}, Discount: 20}})
	require.Equal(t, []int16{20, -1, 20, 20}, []int16{s.plain(bra), s.plain(bracelet), s.plain(bras), s.plain(shortSleeve)})
	s.rename(bracelet, "Lady Bra")
	require.Equal(t, int16(20), s.plain(bracelet), "renaming re-runs the rules")
	s.rename(bra, "Lady Top")
	require.Equal(t, int16(-1), s.plain(bra))

	// An exclusion by word counts what it keeps out, as the page shows it.
	s.save(DiscountListRuleInput{Rule: CreateDiscountListRuleParams{Name: "out", Kinds: []string{s.kind}, NameWords: []string{"bra"}}})
	decided, err := testQueries.CountDiscountListRuleDecided(context.Background(), s.list)
	require.NoError(t, err)
	require.Len(t, decided, 1)
	require.Equal(t, int64(2), decided[0].Variants)
}

// Products under random rules: each gets exactly what the first rule it
// matches gives, worked out here in Go.
func TestStandRulesRandomized(t *testing.T) {
	s := newStandShop(t)
	r := rand.New(rand.NewSource(20261224))
	words := []string{"bra", "bracelet", "pant", "s/s", "l/s", "winter dress", "winter", "dress", "coat"}
	type item struct {
		v     ProductVariant
		name  string
		cents int64
	}
	items := make([]item, 100)
	for i := range items {
		parts := []string{"Lady"}
		for range 1 + r.Intn(3) {
			parts = append(parts, words[r.Intn(len(words))])
		}
		name, cents := strings.Join(parts, " "), int64(1+r.Intn(6))*500
		items[i] = item{s.product(name, cents), name, cents}
	}
	hasWord := func(name string, any []string) bool {
		padded := " " + strings.ToLower(name) + " "
		for _, w := range any {
			if strings.Contains(padded, " "+w+" ") || strings.Contains(padded, " "+w+"s ") {
				return true
			}
		}
		return len(any) == 0
	}
	for round := range 9 {
		rules := make([]DiscountListRuleInput, 6)
		for i := range rules {
			p := &rules[i].Rule
			p.Kinds, p.Discount = []string{s.kind}, int16(round*10+i+1)
			if r.Intn(4) > 0 {
				p.NameWords = []string{words[r.Intn(len(words))], words[r.Intn(len(words))]}
			}
			if r.Intn(2) == 0 {
				p.OverPrice = over(int64(1+r.Intn(6)) * 500)
			}
			if r.Intn(3) == 0 {
				p.MaxPrice = over(int64(1+r.Intn(6)) * 500)
			}
		}
		s.save(rules...)
		for _, it := range items {
			want := int16(-1)
			for _, rule := range rules {
				p := rule.Rule
				if hasWord(it.name, p.NameWords) && (!p.OverPrice.Valid || it.cents > p.OverPrice.Int64) && (!p.MaxPrice.Valid || it.cents <= p.MaxPrice.Int64) {
					want = p.Discount
					break
				}
			}
			require.Equal(t, want, s.plain(it.v), "round %d: %q at %d", round, it.name, it.cents)
		}
	}
}

// Each rule's words and codes are prepared once, not once per product: folded
// into the join it took minutes on the real catalog (docs/PERFORMANCE.md).
func TestDiscountRulesRefreshStaysFast(t *testing.T) {
	ctx := context.Background()
	s := newStandShop(t)
	tx, err := testDB.BeginTx(ctx, nil)
	require.NoError(t, err)
	defer tx.Rollback()
	exec := func(query string, args ...any) {
		_, err := tx.ExecContext(ctx, query, args...)
		require.NoError(t, err)
	}
	prefix := "FAST" + util.RandomString(8)
	exec(`CREATE TEMP TABLE like_variant ON COMMIT DROP AS SELECT color_id, size_id FROM product_variants WHERE id = $1`, s.product("seed", 0).ID)
	exec(`WITH p AS (INSERT INTO products (code, name, description) SELECT $1 || g, 'lady item ' || g, '' FROM generate_series(1, 4000) g RETURNING id, code)
		INSERT INTO product_variants (product_id, color_id, size_id, barcode, price) SELECT p.id, l.color_id, l.size_id, p.code, 1000 FROM p, like_variant l`, prefix)
	var group int64
	require.NoError(t, tx.QueryRowContext(ctx, `INSERT INTO discount_list_rule_groups (discount_list_id, name) VALUES ($1, 'g') RETURNING id`, s.list).Scan(&group))
	exec(`INSERT INTO discount_list_rules (discount_list_id, group_id, position, name_words, discount)
		SELECT $1, $2, g, ARRAY['no' || g, 'such' || g, 'word' || g, 'here' || g], 10 FROM generate_series(1, 60) g`, s.list, group)
	exec(`INSERT INTO discount_list_rules (discount_list_id, group_id, position, code_prefixes, name_words, discount)
		VALUES ($1, $2, 99, ARRAY[$3::text], ARRAY['item'], 20)`, s.list, group, prefix)

	start := time.Now()
	exec(`SELECT refresh_discount_rules(ARRAY[$1::bigint], NULL)`, s.list)
	took := time.Since(start)
	t.Logf("60 word rules over 4,000 products: %s", took)
	var n int
	require.NoError(t, tx.QueryRowContext(ctx, `SELECT count(*) FROM discount_list_items WHERE discount_list_id = $1 AND discount = 20`, s.list).Scan(&n))
	require.Equal(t, 4000, n)
	require.Less(t, took, 2500*time.Millisecond)
}
