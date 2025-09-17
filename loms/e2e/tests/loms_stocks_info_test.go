//go:build e2e

package e2e_tests

import (
	"context"
	"net/http"

	"github.com/ozontech/allure-go/pkg/framework/provider"
)

func (s *lomsSuite) TestStocksInfoOK(t provider.T) {
	t.Parallel()
	t.Title("Позитив: получить доступный остаток по SKU")

	var (
		sku = int64(2956315)
		ctx = context.Background()
	)
	t.WithNewParameters("sku", sku)
	t.WithNewStep("Получение остатков", func(st provider.StepCtx) {
		count, code := s.cl.StocksInfo(ctx, st, sku)
		st.Require().Equal(http.StatusOK, code, "200 на StocksInfo")
		st.Assert().GreaterOrEqual(int(count), 0, "count >= 0")
	})
}
