package service_test

import (
	"route256/cart/internal/domain/cart/service"
	mocks "route256/cart/internal/domain/cart/service/minimock"
	"route256/cart/internal/infra/tracing"
	"testing"

	"github.com/gojuno/minimock/v3"
)

type testDeps struct {
	mc             *minimock.Controller
	repository     *mocks.RepositoryMock
	productService *mocks.ProductServiceMock
	lomsClient     *mocks.LomsClientInterfaceMock
	sut            *service.CartService
}

func newTestDeps(t *testing.T) testDeps {
	t.Helper()

	mc := minimock.NewController(t)

	repo := mocks.NewRepositoryMock(t)
	ps := mocks.NewProductServiceMock(t)
	lomsClient := mocks.NewLomsClientInterfaceMock(t)
	tracer := tracing.NewNoop().Tracer

	sut := service.New(repo, ps, lomsClient, tracer)

	return testDeps{
		mc:             mc,
		repository:     repo,
		productService: ps,
		lomsClient:     lomsClient,
		sut:            sut,
	}
}
