//go:build e2e

package e2e_asserts

import (
	"github.com/ozontech/allure-go/pkg/framework/provider"
	"route256/cart/internal/dto"
)

func StatusCode(sCtx provider.StepCtx, expected, actual int) {
	sCtx.Require().Equal(expected, actual, "Не совпадает статус код")
}

func EmptyCart(sCtx provider.StepCtx, cart *dto.CartResponse) {
	sCtx.Require().NotNil(cart, "Корзина не должна быть nil")
	sCtx.Require().Empty(cart.Items, "Ожидается пустая корзина")
}

func NotEmptyCart(sCtx provider.StepCtx, cart *dto.CartResponse) {
	sCtx.Require().NotNil(cart, "Корзина не должна быть nil")
	sCtx.Require().NotEmpty(cart.Items, "Ожидается наличие товаров в корзине")
}

func Cart(sCtx provider.StepCtx, expected, actual *dto.CartResponse) {
	sCtx.Require().NotNil(expected, "Ожидаемая корзина не должна быть nil")
	sCtx.Require().NotNil(actual, "Фактическая корзина не должна быть nil")

	sCtx.Require().Equal(int64(expected.TotalPrice), int64(actual.TotalPrice), "Не совпадает общая цена корзины")
	sCtx.Require().Equal(len(expected.Items), len(actual.Items), "Не совпадает количество товаров в корзине")

	for i := range len(expected.Items) {
		sCtx.Require().Equal(expected.Items[i].Sku, actual.Items[i].Sku, "Не совпадает SKU товара в корзине")
		sCtx.Require().Equal(expected.Items[i].Name, actual.Items[i].Name, "Не совпадает название товара в корзине")
		sCtx.Require().Equal(expected.Items[i].Count, actual.Items[i].Count, "Не совпадает количество товара в корзине")
		sCtx.Require().Equal(expected.Items[i].Price, actual.Items[i].Price, "Не совпадает цена товара в корзине")
	}
}
