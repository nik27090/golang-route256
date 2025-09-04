package repository_test

import (
	"context"
	"math"
	"route256/cart/internal/domain/cart/repository"
	"route256/cart/internal/domain/model"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func asMap(items []model.Item) map[uint64]uint64 {
	out := make(map[uint64]uint64, len(items))
	for _, it := range items {
		out[it.SkuID] += it.Count
	}
	return out
}

func TestInMemoryRepository_AddItem(t *testing.T) {
	t.Parallel()

	t.Run("concurrent add same sku for same user", func(t *testing.T) {
		t.Parallel()

		r := repository.NewInMemoryRepository()
		ctx := context.Background()

		const (
			userID   = uint64(42)
			skuID    = uint64(100500)
			perAdd   = uint64(1)
			gorCount = 100
		)

		wg := sync.WaitGroup{}
		wg.Add(gorCount)
		for i := 0; i < gorCount; i++ {
			go func() {
				defer wg.Done()
				err := r.AddItem(ctx, model.Item{
					UserID: userID,
					SkuID:  skuID,
					Count:  perAdd,
				})
				require.NoError(t, err)
			}()
		}
		wg.Wait()

		items, err := r.GetItemsByUserID(ctx, userID)
		require.NoError(t, err)
		m := asMap(items)
		require.Len(t, m, 1)
		assert.EqualValues(t, uint64(gorCount)*perAdd, m[skuID])
	})

	t.Run("add twice same sku sums count", func(t *testing.T) {
		t.Parallel()

		r := repository.NewInMemoryRepository()
		ctx := context.Background()

		const userID = uint64(1)
		const skuID = uint64(10)

		require.NoError(t, r.AddItem(ctx, model.Item{UserID: userID, SkuID: skuID, Count: 2}))
		require.NoError(t, r.AddItem(ctx, model.Item{UserID: userID, SkuID: skuID, Count: 3}))

		items, err := r.GetItemsByUserID(ctx, userID)
		require.NoError(t, err)

		m := asMap(items)
		require.Len(t, m, 1)
		assert.EqualValues(t, 5, m[skuID])
	})

	t.Run("add different skus for one user", func(t *testing.T) {
		t.Parallel()

		r := repository.NewInMemoryRepository()
		ctx := context.Background()

		const userID = uint64(7)
		const sku1, sku2 = uint64(11), uint64(12)

		require.NoError(t, r.AddItem(ctx, model.Item{UserID: userID, SkuID: sku1, Count: 1}))
		require.NoError(t, r.AddItem(ctx, model.Item{UserID: userID, SkuID: sku2, Count: 2}))

		items, err := r.GetItemsByUserID(ctx, userID)
		require.NoError(t, err)

		m := asMap(items)
		require.Len(t, m, 2)
		assert.EqualValues(t, 1, m[sku1])
		assert.EqualValues(t, 2, m[sku2])
	})

	t.Run("count overflow returns ErrCountOverflow", func(t *testing.T) {
		t.Parallel()

		r := repository.NewInMemoryRepository()
		ctx := context.Background()

		const userID = uint64(1)
		const skuID = uint64(2)

		// Сначала доведём значение до MaxUint64-1
		require.NoError(t, r.AddItem(ctx, model.Item{UserID: userID, SkuID: skuID, Count: math.MaxUint64 - 1}))

		// Добавляем ещё 2 — должно переполниться и вернуть ошибку
		err := r.AddItem(ctx, model.Item{UserID: userID, SkuID: skuID, Count: 2})
		require.Error(t, err)
		assert.ErrorIs(t, err, model.ErrCountOverflow)

		// Значение в хранилище должно остаться прежним (без изменения)
		items, getErr := r.GetItemsByUserID(ctx, userID)
		require.NoError(t, getErr)
		m := asMap(items)
		require.Len(t, m, 1)
		assert.EqualValues(t, uint64(math.MaxUint64-1), m[skuID])
	})
}

func TestInMemoryRepository_DeleteItem(t *testing.T) {
	t.Parallel()

	t.Run("delete single item", func(t *testing.T) {
		t.Parallel()

		r := repository.NewInMemoryRepository()
		ctx := context.Background()

		const userID = uint64(5)
		const skuKeep, skuDelete = uint64(1), uint64(2)

		require.NoError(t, r.AddItem(ctx, model.Item{UserID: userID, SkuID: skuKeep, Count: 3}))
		require.NoError(t, r.AddItem(ctx, model.Item{UserID: userID, SkuID: skuDelete, Count: 4}))

		require.NoError(t, r.DeleteItem(ctx, userID, skuDelete))

		items, err := r.GetItemsByUserID(ctx, userID)
		require.NoError(t, err)

		m := asMap(items)
		require.Len(t, m, 1)
		assert.EqualValues(t, 3, m[skuKeep])
	})

	t.Run("delete all items for user (clear cart)", func(t *testing.T) {
		t.Parallel()

		r := repository.NewInMemoryRepository()
		ctx := context.Background()

		const userID = uint64(9)

		require.NoError(t, r.AddItem(ctx, model.Item{UserID: userID, SkuID: 1, Count: 1}))
		require.NoError(t, r.AddItem(ctx, model.Item{UserID: userID, SkuID: 2, Count: 2}))

		require.NoError(t, r.DeleteItemsByUserID(ctx, userID))

		items, err := r.GetItemsByUserID(ctx, userID)
		require.NoError(t, err)
		assert.Len(t, items, 0)
	})

	t.Run("idempotent delete on missing item", func(t *testing.T) {
		t.Parallel()

		r := repository.NewInMemoryRepository()
		ctx := context.Background()

		err := r.DeleteItem(ctx, 777, 888)
		require.NoError(t, err)
	})
}

func TestInMemoryRepository_GetItems(t *testing.T) {
	t.Parallel()

	t.Run("get for empty user returns empty slice", func(t *testing.T) {
		r := repository.NewInMemoryRepository()
		ctx := context.Background()

		items, err := r.GetItemsByUserID(ctx, 123456)
		require.NoError(t, err)
		assert.Len(t, items, 0)
	})
}
