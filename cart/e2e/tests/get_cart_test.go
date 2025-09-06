//go:build e2e

package e2e_tests

import (
	"github.com/ozontech/allure-go/pkg/framework/provider"
	"golang.org/x/net/context"
	"math"
	"math/rand"
	"net/http"
	e2e_asserts "route256/cart/e2e/asserts"
)

func (s *Suite) TestGetListSuccess(t provider.T) {
	t.Parallel()

	t.Title("Успешное получение содержимого корзины")

	var (
		userID         = rand.Int63()
		skuList        = []int64{1076963, 1148162}
		zeroUserID     = int64(0)
		negativeUserID = int64(math.MinInt64)
		ctx            = context.Background()
	)

	t.WithNewParameters(
		"userID", userID,
		"Список SKU", skuList,
		"Нулевой userID", zeroUserID,
		"Отрицательный userID", negativeUserID,
	)

	t.WithTestSetup(func(t provider.T) {
		t.WithNewStep("Проверка что корзина пуста", func(sCtx provider.StepCtx) {
			cart, statusCode := s.cartClient.GetCart(ctx, sCtx, userID)

			e2e_asserts.StatusCode(sCtx, http.StatusNotFound, statusCode)
			e2e_asserts.EmptyCart(sCtx, cart)
		})

		t.WithNewStep("Наполнение корзины SKU", func(sCtx provider.StepCtx) {
			for _, sku := range skuList {
				statusCode := s.cartClient.AddItem(ctx, sCtx, userID, sku, 1)

				e2e_asserts.StatusCode(sCtx, http.StatusOK, statusCode)
			}
		})
	})

	t.WithNewStep("Получение содержимого корзины", func(sCtx provider.StepCtx) {
		cart, statusCode := s.cartClient.GetCart(ctx, sCtx, userID)

		e2e_asserts.StatusCode(sCtx, http.StatusOK, statusCode)
		e2e_asserts.NotEmptyCart(sCtx, cart)
		sCtx.Assert().Len(cart.Items, len(skuList), "Ожидается соответствие количества товаров в корзине")
	})
}
