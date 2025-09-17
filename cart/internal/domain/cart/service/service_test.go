package service_test

import (
	"context"
	"errors"
	"math"
	"route256/cart/internal/domain/model"
	"route256/cart/internal/dto"
	"testing"

	"github.com/gojuno/minimock/v3"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCartService_AddItemToCart(t *testing.T) {
	t.Parallel()

	dbDownErr := errors.New("db down")
	tests := []struct {
		name    string
		prepare func(td testDeps)
		arg     model.Item
		err     error
	}{
		{
			name: "ok",
			prepare: func(td testDeps) {
				td.productService.GetOneProductBySkuMock.Return(&model.Product{Sku: 10, Name: "P", Price: 100}, nil)
				td.repository.AddItemMock.Return(nil)
				td.lomsClient.StocksInfoMock.Return(4, nil)
				td.repository.GetItemsByUserIDMock.Return([]model.Item{{UserID: 1, SkuID: 10, Count: 1}}, nil)
			},
			arg: model.Item{UserID: 1, SkuID: 10, Count: 2},
			err: nil,
		},
		{
			name: "product not found",
			prepare: func(td testDeps) {
				td.productService.GetOneProductBySkuMock.Return(nil, model.ErrCartNotFound)
			},
			arg: model.Item{UserID: 1, SkuID: 2, Count: 2},
			err: model.ErrCartNotFound,
		},
		{
			name: "repo add failed",
			prepare: func(td testDeps) {
				td.productService.GetOneProductBySkuMock.Return(&model.Product{Name: "A", Price: 500, Sku: 3}, nil)
				td.repository.AddItemMock.Return(dbDownErr)
				td.lomsClient.StocksInfoMock.Return(4, nil)
				td.repository.GetItemsByUserIDMock.Return([]model.Item{{UserID: 1, SkuID: 10, Count: 1}}, nil)
			},
			arg: model.Item{UserID: 2, SkuID: 3, Count: 1},
			err: dbDownErr,
		},
		{
			name: "stock overflow",
			prepare: func(td testDeps) {
				td.productService.GetOneProductBySkuMock.Return(&model.Product{Sku: 10, Name: "P", Price: 100}, nil)
				td.lomsClient.StocksInfoMock.Return(1, nil)
				td.repository.GetItemsByUserIDMock.Return([]model.Item{{UserID: 1, SkuID: 10, Count: 1}}, nil)
			},
			arg: model.Item{UserID: 1, SkuID: 10, Count: 2},
			err: model.ErrStockOverflow,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			td := newTestDeps(t)
			tt.prepare(td)

			ctx := context.Background()
			err := td.sut.AddItemToCart(ctx, tt.arg)
			if tt.err == nil {
				require.NoError(t, err)
			} else {
				require.Equal(t, tt.err, err)
			}
		})
	}
}

func TestCartService_GetCart(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		prepare func(td testDeps)
		userID  uint64
		check   func(t *testing.T, resp *dto.CartResponse, err error)
	}{
		{
			name:   "ok two items, sorted, total",
			userID: 42,
			prepare: func(td testDeps) {
				td.repository.GetItemsByUserIDMock.Return([]model.Item{
					{UserID: 42, SkuID: 2, Count: 1},
					{UserID: 42, SkuID: 1, Count: 3},
				}, nil)
				td.productService.GetOneProductBySkuMock.When(minimock.AnyContext, 1).Then(&model.Product{Sku: 1, Name: "A", Price: 10}, nil)
				td.productService.GetOneProductBySkuMock.When(minimock.AnyContext, 2).Then(&model.Product{Sku: 2, Name: "B", Price: 20}, nil)
			},
			check: func(t *testing.T, resp *dto.CartResponse, err error) {
				require.NoError(t, err)
				require.NotNil(t, resp)
				require.Len(t, resp.Items, 2)
				assert.EqualValues(t, int64(1), resp.Items[0].Sku)
				assert.EqualValues(t, int64(2), resp.Items[1].Sku)
				assert.EqualValues(t, uint64(50), resp.TotalPrice)
			},
		},
		{
			name:   "empty -> not found",
			userID: 100,
			prepare: func(td testDeps) {
				td.repository.GetItemsByUserIDMock.Return([]model.Item{}, nil)
			},
			check: func(t *testing.T, resp *dto.CartResponse, err error) {
				require.Error(t, err)
				assert.Nil(t, resp)
				assert.ErrorIs(t, err, model.ErrCartNotFound)
			},
		},
		{
			name:   "count overflow",
			userID: 42,
			prepare: func(td testDeps) {
				td.repository.GetItemsByUserIDMock.Return([]model.Item{{UserID: 42, SkuID: 1001, Count: uint64(math.MaxUint32) + 1}}, nil)
				td.productService.GetOneProductBySkuMock.Return(&model.Product{Sku: 1001, Name: "A", Price: 10}, nil)
			},
			check: func(t *testing.T, resp *dto.CartResponse, err error) {
				require.Error(t, err)
				assert.Nil(t, resp)
				assert.Contains(t, err.Error(), "count overflow")
			},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			td := newTestDeps(t)
			tt.prepare(td)

			resp, err := td.sut.GetCart(ctx, tt.userID)
			tt.check(t, resp, err)
		})
	}
}

func TestCartService_DeleteAndClear_OK(t *testing.T) {
	t.Parallel()
	td := newTestDeps(t)
	ctx := context.Background()

	td.repository.DeleteItemMock.Return(nil)
	td.repository.DeleteItemsByUserIDMock.Return(nil)

	assert.NoError(t, td.sut.DeleteItemFromCart(ctx, 1, 2))
	assert.NoError(t, td.sut.ClearCartByUserID(ctx, 1))
}

func TestCartService_DeleteAndClear_Failed(t *testing.T) {
	t.Parallel()
	td := newTestDeps(t)
	ctx := context.Background()
	dbDownErr := errors.New("db down")

	td.repository.DeleteItemMock.Return(dbDownErr)
	td.repository.DeleteItemsByUserIDMock.Return(dbDownErr)

	assert.ErrorIs(t, td.sut.DeleteItemFromCart(ctx, 1, 2), dbDownErr)
	assert.ErrorIs(t, td.sut.ClearCartByUserID(ctx, 1), dbDownErr)
}
