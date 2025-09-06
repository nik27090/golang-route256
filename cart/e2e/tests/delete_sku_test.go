//go:build e2e

package e2e_tests

import (
	"context"
	"math/rand"
	"net/http"
	"route256/cart/internal/dto"

	"github.com/ozontech/allure-go/pkg/framework/provider"
	e2e_asserts "route256/cart/e2e/asserts"
)

func (s *Suite) TestDeleteSkuSuccess(t provider.T) {
	t.Parallel()

	t.Title("Успешное удаление SKU из корзины")

	var (
		sku    = int64(1076963)
		sku2   = int64(1148162)
		count  = int64(2)
		count2 = int64(3)
		userID = int64(rand.Int())
		ctx    = context.Background()
	)

	t.WithNewParameters(
		"userID", userID,
		"Основной SKU", sku,
		"Количество экземпляров основного SKU", count,
		"Дополнительный SKU", sku2,
		"Количество экземпляров дополнительного SKU", count2,
	)

	t.WithTestSetup(func(t provider.T) {
		t.WithNewStep("Проверка что корзина пуста", func(sCtx provider.StepCtx) {
			cart, statusCode := s.cartClient.GetCart(ctx, sCtx, userID)

			e2e_asserts.StatusCode(sCtx, http.StatusNotFound, statusCode)
			e2e_asserts.EmptyCart(sCtx, cart)
		})

		t.WithNewStep("Наполнение корзины", func(sCtx provider.StepCtx) {
			statusCode := s.cartClient.AddItem(ctx, sCtx, userID, sku, count)
			e2e_asserts.StatusCode(sCtx, http.StatusOK, statusCode)

			statusCode = s.cartClient.AddItem(ctx, sCtx, userID, sku2, count2)
			e2e_asserts.StatusCode(sCtx, http.StatusOK, statusCode)

		})

		t.WithNewStep("Проверка корзины", func(sCtx provider.StepCtx) {
			cart, statusCode := s.cartClient.GetCart(ctx, sCtx, userID)

			e2e_asserts.StatusCode(sCtx, http.StatusOK, statusCode)
			e2e_asserts.NotEmptyCart(sCtx, cart)
			sCtx.Assert().Len(cart.Items, 2, "Ожидается два товара в корзине")
		})
	})

	t.WithNewStep("Удаление SKU из корзины", func(sCtx provider.StepCtx) {
		statusCode := s.cartClient.DeleteItem(ctx, sCtx, userID, sku)

		e2e_asserts.StatusCode(sCtx, http.StatusNoContent, statusCode)
	})

	t.WithNewStep("Проверка корзины после удаления", func(sCtx provider.StepCtx) {
		cart, statusCode := s.cartClient.GetCart(ctx, sCtx, userID)
		e2e_asserts.StatusCode(sCtx, http.StatusOK, statusCode)

		expectedCart := &dto.CartResponse{
			Items: []dto.CartItem{
				{
					Sku:   sku2,
					Count: uint32(count2),
					Name:  cart.Items[0].Name,
					Price: cart.Items[0].Price,
				},
			},
			TotalPrice: cart.TotalPrice,
		}
		e2e_asserts.Cart(sCtx, expectedCart, cart)
		e2e_asserts.NotEmptyCart(sCtx, cart)
	})
}
