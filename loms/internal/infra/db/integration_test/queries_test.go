//go:build integration

package integration_db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	dbgen "route256/loms/internal/infra/db/gen"
)

func TestDB_StockRepository(t *testing.T) {
	t.Parallel()

	t.Run("GetStock", func(t *testing.T) {
		t.Parallel()

		var (
			ctx           = context.Background()
			skuID         = int64(139275865)
			totalCount    = int32(65534)
			reservedCount = int32(0)
		)

		got, err := q(t).GetStock(ctx, skuID)
		require.NoError(t, err)
		assert.EqualValues(t, skuID, got.SkuID)
		assert.EqualValues(t, totalCount, got.TotalCount)
		assert.EqualValues(t, reservedCount, got.ReservedCount)
	})

	t.Run("TryReserve", func(t *testing.T) {
		t.Parallel()

		var (
			ctx              = context.Background()
			skuID            = int64(139275865)
			reservedCount    = int32(3)
			expectedAffected = 1
		)

		affected, err := q(t).TryReserve(ctx, dbgen.TryReserveParams{
			SkuID:         skuID,
			ReservedCount: reservedCount,
		})
		require.NoError(t, err)
		assert.EqualValues(t, expectedAffected, affected)
	})

	t.Run("DecReserve", func(t *testing.T) {
		t.Parallel()

		var (
			ctx                   = context.Background()
			skuID                 = int64(135717466)
			reservedCount         = int32(1)
			expectedReservedCount = int32(19)
		)

		err := q(t).DecReserve(ctx, dbgen.DecReserveParams{
			SkuID:         skuID,
			ReservedCount: reservedCount,
		})
		require.NoError(t, err)

		st, err := q(t).GetStock(ctx, skuID)
		require.NoError(t, err)
		assert.EqualValues(t, expectedReservedCount, st.ReservedCount)
	})

	t.Run("ApplyOne", func(t *testing.T) {
		t.Parallel()

		var (
			ctx                   = context.Background()
			skuID                 = int64(135937324)
			reservedCount         = int32(30)
			expectedTotalCount    = int32(270)
			expectedReservedCount = int32(0)
		)

		err := q(t).ApplyOne(ctx, dbgen.ApplyOneParams{
			SkuID:         skuID,
			ReservedCount: reservedCount,
		})
		require.NoError(t, err)

		st, err := q(t).GetStock(ctx, skuID)
		require.NoError(t, err)
		assert.EqualValues(t, expectedTotalCount, st.TotalCount)
		assert.EqualValues(t, expectedReservedCount, st.ReservedCount)
	})

	t.Run("UpdateStock", func(t *testing.T) {
		t.Parallel()

		var (
			ctx                   = context.Background()
			skuID                 = int64(139819069)
			totalCount            = int32(20)
			reservedCount         = int32(0)
			expectedTotalCount    = int32(20)
			expectedReservedCount = int32(0)
		)

		err := q(t).UpdateStock(ctx, dbgen.UpdateStockParams{
			SkuID:         skuID,
			TotalCount:    totalCount,
			ReservedCount: reservedCount,
		})
		require.NoError(t, err)

		st, err := q(t).GetStock(ctx, skuID)
		require.NoError(t, err)
		assert.EqualValues(t, expectedTotalCount, st.TotalCount)
		assert.EqualValues(t, expectedReservedCount, st.ReservedCount)
	})
}
