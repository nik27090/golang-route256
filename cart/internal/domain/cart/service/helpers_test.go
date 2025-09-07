package service_test

import (
	"route256/cart/internal/domain/cart/service"
	mocks "route256/cart/internal/domain/cart/service/minimock"
	"testing"

	"github.com/gojuno/minimock/v3"
)

type testDeps struct {
	mc             *minimock.Controller
	repository     *mocks.RepositoryMock
	productService *mocks.ProductServiceMock
	sut            *service.CartService
}

func newTestDeps(t *testing.T) testDeps {
	t.Helper()

	mc := minimock.NewController(t)

	repo := mocks.NewRepositoryMock(t)
	ps := mocks.NewProductServiceMock(t)

	sut := service.New(repo, ps)

	return testDeps{
		mc:             mc,
		repository:     repo,
		productService: ps,
		sut:            sut,
	}
}
