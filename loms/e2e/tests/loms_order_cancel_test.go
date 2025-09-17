//go:build e2e

package e2e_tests

import (
	"context"
	"github.com/ozontech/allure-go/pkg/framework/provider"
	"math/rand"
	"net/http"
	e2e_loms_client "route256/loms/e2e/clients/loms"
)

func (s *lomsSuite) TestOrderCreateCancelFlow(t provider.T) {
	t.Parallel()
	t.Title("Позитивный сценарий: создать заказ и отменить")

	var (
		userID = int64(rand.Intn(1_000_000))
		items  = []e2e_loms_client.Item{
			{Sku: 135937324, Count: 1},
		}
		ctx = context.Background()
	)

	t.WithNewParameters(
		"userID", userID,
		"items", items,
	)

	t.WithNewStep("Создание заказа", func(st provider.StepCtx) {
		orderID, code := s.cl.OrderCreate(ctx, st, userID, items)
		st.Require().Equal(http.StatusOK, code, "200 на OrderCreate")

		st.WithNewStep("Отмена заказа", func(st2 provider.StepCtx) {
			code := s.cl.OrderCancel(ctx, st2, orderID)
			st2.Require().Equal(http.StatusOK, code, "200 на OrderCancel")
		})

		st.WithNewStep("Проверка статуса заказа", func(st2 provider.StepCtx) {
			info, code := s.cl.OrderInfo(ctx, st2, orderID)
			st2.Require().Equal(http.StatusOK, code, "200 на OrderInfo")
			st2.Assert().Equal("cancelled", info.Status)
		})
	})
}
