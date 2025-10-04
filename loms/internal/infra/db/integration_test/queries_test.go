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
			SkuID: []int64{skuID},
			Needs: []int32{reservedCount},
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

		err := q(t).Apply(ctx, dbgen.ApplyParams{
			SkuID: []int64{skuID},
			Needs: []int32{reservedCount},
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

func TestDB_OrderRepository(t *testing.T) {
	t.Parallel()

	t.Run("InsertOrder", func(t *testing.T) {
		t.Parallel()

		var (
			ctx    = context.Background()
			userID = int64(42)
			status = "new"
		)

		ins, err := q(t).InsertOrder(ctx, dbgen.InsertOrderParams{
			UserID: userID, Status: dbgen.OrderStatus(status),
		})
		require.NoError(t, err)
		assert.EqualValues(t, userID, ins.UserID)
		assert.EqualValues(t, status, ins.Status)
	})

	t.Run("InsertOrderItem", func(t *testing.T) {
		t.Parallel()

		var (
			ctx       = context.Background()
			userID    = int64(77)
			newStatus = "new"
		)

		ins, err := q(t).InsertOrder(ctx, dbgen.InsertOrderParams{
			UserID: userID, Status: dbgen.OrderStatus(newStatus),
		})
		require.NoError(t, err)

		err = q(t).InsertOrderItem(ctx, dbgen.InsertOrderItemParams{
			OrderID: ins.ID,
			SkuID:   10001,
			Count:   2,
		})
		require.NoError(t, err)
	})

	t.Run("GetOrder", func(t *testing.T) {
		t.Parallel()

		var (
			ctx             = context.Background()
			userID          = int64(99)
			statusNew       = "new"
			skuID           = int64(30816475)
			count           = int32(2)
			expectedRowsLen = 1
		)

		ins, err := q(t).InsertOrder(ctx, dbgen.InsertOrderParams{
			UserID: userID, Status: dbgen.OrderStatus(statusNew),
		})
		require.NoError(t, err)

		err = q(t).InsertOrderItem(ctx, dbgen.InsertOrderItemParams{
			OrderID: ins.ID, SkuID: skuID, Count: count,
		})
		require.NoError(t, err)

		rows, err := q(t).GetOrder(ctx, ins.ID)
		require.NoError(t, err)
		assert.EqualValues(t, expectedRowsLen, len(rows))
		assert.EqualValues(t, statusNew, rows[0].Status)
		assert.EqualValues(t, userID, rows[0].UserID)
		assert.EqualValues(t, skuID, rows[0].SkuID.Int64)
		assert.EqualValues(t, count, rows[0].Count.Int32)
	})

	t.Run("UpdateOrderStatusCAS", func(t *testing.T) {
		t.Parallel()

		var (
			ctx                   = context.Background()
			userID                = int64(55)
			statusNew             = "new"
			statusAwaitingPayment = "awaiting payment"
		)

		ins, err := q(t).InsertOrder(ctx, dbgen.InsertOrderParams{UserID: userID, Status: dbgen.OrderStatus(statusNew)})
		require.NoError(t, err)

		upd, err := q(t).UpdateOrderStatusCAS(ctx, dbgen.UpdateOrderStatusCASParams{
			ID: ins.ID, OldStatus: dbgen.OrderStatus(statusNew), NewStatus: dbgen.OrderStatus(statusAwaitingPayment),
		})
		require.NoError(t, err)
		assert.EqualValues(t, statusAwaitingPayment, upd.Status)
	})
}
