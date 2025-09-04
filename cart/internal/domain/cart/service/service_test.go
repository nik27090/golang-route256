package service_test

import (
	"context"
	"errors"
	"fmt"
	"math"
	"route256/cart/internal/domain/model"
	"route256/cart/internal/dto"
	"testing"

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
				td.ProductService.GetOneProductBySkuMock.Return(&model.Product{Sku: 10, Name: "P", Price: 100}, nil)
				td.Repository.AddItemMock.Return(nil)
			},
			arg: model.Item{UserID: 1, SkuID: 10, Count: 2},
			err: nil,
		},
		{
			name: "product not found",
			prepare: func(td testDeps) {
				td.ProductService.GetOneProductBySkuMock.Return(nil, model.ErrCartNotFound)
			},
			arg: model.Item{UserID: 1, SkuID: 2, Count: 2},
			err: model.ErrCartNotFound,
		},
		{
			name: "repo add failed",
			prepare: func(td testDeps) {
				td.ProductService.GetOneProductBySkuMock.Return(&model.Product{Name: "A", Price: 500, Sku: 3}, nil)
				td.Repository.AddItemMock.Return(dbDownErr)
			},
			arg: model.Item{UserID: 2, SkuID: 3, Count: 1},
			err: dbDownErr,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			td := newTestDeps(t)
			tt.prepare(td)

			ctx := context.Background()
			err := td.SUT.AddItemToCart(ctx, tt.arg)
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
				td.Repository.GetItemsByUserIDMock.Return([]model.Item{
					{UserID: 42, SkuID: 2, Count: 1},
					{UserID: 42, SkuID: 1, Count: 3},
				}, nil)
				td.ProductService.GetOneProductBySkuMock.Set(func(_ context.Context, sku uint64) (*model.Product, error) {
					switch sku {
					case 1:
						return &model.Product{Sku: 1, Name: "A", Price: 10}, nil
					case 2:
						return &model.Product{Sku: 2, Name: "B", Price: 20}, nil
					default:
						return nil, fmt.Errorf("unexpected sku: %d", sku)
					}
				})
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
				td.Repository.GetItemsByUserIDMock.Return([]model.Item{}, nil)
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
				td.Repository.GetItemsByUserIDMock.Return([]model.Item{{UserID: 42, SkuID: 1001, Count: uint64(math.MaxUint32) + 1}}, nil)
				td.ProductService.GetOneProductBySkuMock.Return(&model.Product{Sku: 1001, Name: "A", Price: 10}, nil)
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

			resp, err := td.SUT.GetCart(ctx, tt.userID)
			tt.check(t, resp, err)
		})
	}
}

func TestCartService_DeleteAndClear_OK(t *testing.T) {
	t.Parallel()
	td := newTestDeps(t)
	ctx := context.Background()

	td.Repository.DeleteItemMock.Return(nil)
	td.Repository.DeleteItemsByUserIDMock.Return(nil)

	assert.NoError(t, td.SUT.DeleteItemFromCart(ctx, 1, 2))
	assert.NoError(t, td.SUT.ClearCartByUserID(ctx, 1))
}

func TestCartService_DeleteAndClear_Failed(t *testing.T) {
	t.Parallel()
	td := newTestDeps(t)
	ctx := context.Background()
	dbDownErr := errors.New("db down")

	td.Repository.DeleteItemMock.Return(dbDownErr)
	td.Repository.DeleteItemsByUserIDMock.Return(dbDownErr)

	assert.ErrorIs(t, td.SUT.DeleteItemFromCart(ctx, 1, 2), dbDownErr)
	assert.ErrorIs(t, td.SUT.ClearCartByUserID(ctx, 1), dbDownErr)
}
