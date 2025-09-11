//go:build e2e

package e2e_tests

import (
	"github.com/ozontech/allure-go/pkg/framework/provider"
	"golang.org/x/net/context"
	"math/rand"
	"net/http"
	e2e_loms_client "route256/loms/e2e/clients/loms"
)

func (s *lomsSuite) TestOrderCreatePayFlow(t provider.T) {
	t.Parallel()
	t.Title("Позитивный сценарий: создать заказ, оплатить, проверить статус paid")

	var (
		userID = int64(rand.Intn(1_000_000))
		items  = []e2e_loms_client.Item{
			{Sku: 1076963, Count: 2},
			{Sku: 1148162, Count: 1},
		}
		ctx = context.Background()
	)

	t.WithNewParameters(
		"userID", userID,
		"items", items,
	)

	t.WithNewStep("Создание заказа", func(st provider.StepCtx) {
		orderID, code := s.cl.OrderCreate(ctx, st, userID, items)
		st.Require().Equal(http.StatusOK, code, "ожидаем 200 на OrderCreate")

		st.WithNewStep("Проверка статуса заказа", func(st2 provider.StepCtx) {
			info, code := s.cl.OrderInfo(ctx, st2, orderID)
			st2.Require().Equal(http.StatusOK, code, "ожидаем 200 на OrderInfo")
			st2.Assert().Equal(userID, info.UserID)
			st2.Assert().Equal("awaiting payment", info.Status)
			st2.Assert().Len(info.Items, len(items))
		})

		st.WithNewStep("Оплата заказа", func(st2 provider.StepCtx) {
			code := s.cl.OrderPay(ctx, st2, orderID)
			st2.Require().Equal(http.StatusOK, code, "ожидаем 200 на OrderPay")
		})

		st.WithNewStep("Проверка статуса заказа", func(st2 provider.StepCtx) {
			info, code := s.cl.OrderInfo(ctx, st2, orderID)
			st2.Require().Equal(http.StatusOK, code, "ожидаем 200 на OrderInfo")
			st2.Assert().Equal("paid", info.Status)
		})
	})
}
