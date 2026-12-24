package db

import (
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
)

// draftCount is an inventory holding onHand of one variant, with a draft
// count saying counted.
func draftCount(t *testing.T, onHand, counted int64) (StockCount, int64, func() int64) {
	t.Helper()
	ctx := context.Background()
	inventory := createRandomInventory(t)
	variant := createRandomVariant(t)
	if onHand > 0 {
		_, err := testQueries.AddInventoryStockQuantity(ctx, AddInventoryStockQuantityParams{
			InventoryID: inventory.ID, VariantID: variant.ID, Quantity: onHand,
		})
		require.NoError(t, err)
	}
	count, err := testQueries.CreateStockCount(ctx, CreateStockCountParams{InventoryID: inventory.ID})
	require.NoError(t, err)
	_, err = testQueries.AddStockCountItem(ctx, AddStockCountItemParams{
		StockCountID: count.ID, VariantID: variant.ID,
		SystemQuantity: onHand, CountedQuantity: counted, Difference: counted - onHand,
	})
	require.NoError(t, err)
	return count, variant.ID, func() int64 {
		stock, err := testQueries.GetInventoryStock(ctx, GetInventoryStockParams{InventoryID: inventory.ID, VariantID: variant.ID})
		if err == sql.ErrNoRows {
			return 0
		}
		require.NoError(t, err)
		return stock.Quantity
	}
}

// Posting used to fail on every count: Postgres could not tell the status
// parameter's type ("inconsistent types deduced for parameter $2").
func TestPostStockCountTxSetsStockToWhatWasCounted(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name            string
		onHand, counted int64
		wantsAMovement  bool
	}{
		{"fewer than expected", 10, 7, true},
		{"more than expected", 3, 9, true},
		{"none left", 4, 0, true},
		{"as expected", 5, 5, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			count, variantID, stock := draftCount(t, tc.onHand, tc.counted)
			result, err := testStore.PostStockCountTx(ctx, count.ID, sql.NullInt64{})
			require.NoError(t, err)
			require.Equal(t, StockCountStatusPosted, result.StockCount.Status)
			require.True(t, result.StockCount.PostedAt.Valid)
			require.Equal(t, tc.counted, stock())
			if !tc.wantsAMovement {
				require.Empty(t, result.Movements)
			} else {
				require.Len(t, result.Movements, 1)
				require.Equal(t, variantID, result.Movements[0].VariantID)
				require.Equal(t, tc.counted-tc.onHand, result.Movements[0].Quantity)
			}

			// Once only.
			_, err = testStore.PostStockCountTx(ctx, count.ID, sql.NullInt64{})
			require.Error(t, err)
			require.Equal(t, tc.counted, stock())
		})
	}
}

func TestCancelStockCountTxLeavesStockAlone(t *testing.T) {
	ctx := context.Background()
	count, _, stock := draftCount(t, 10, 7)
	cancelled, err := testStore.CancelStockCountTx(ctx, count.ID)
	require.NoError(t, err)
	require.Equal(t, StockCountStatusCancelled, cancelled.Status)
	require.False(t, cancelled.PostedAt.Valid)
	require.Equal(t, int64(10), stock())

	_, err = testStore.PostStockCountTx(ctx, count.ID, sql.NullInt64{})
	require.Error(t, err)
	require.Equal(t, int64(10), stock())
}
