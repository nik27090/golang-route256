package service_test

import (
	"route256/cart/internal/domain/cart/service"
	service_test "route256/cart/internal/domain/cart/service/minimock"
	"testing"

	"github.com/gojuno/minimock/v3"
)

type testDeps struct {
	MC             *minimock.Controller
	Repository     *service_test.RepositoryMock
	ProductService *service_test.ProductServiceMock
	SUT            *service.CartService
}

func newTestDeps(t *testing.T) testDeps {
	t.Helper()

	mc := minimock.NewController(t)

	repo := service_test.NewRepositoryMock(t)
	ps := service_test.NewProductServiceMock(t)

	sut := service.New(repo, ps)

	return testDeps{
		MC:             mc,
		Repository:     repo,
		ProductService: ps,
		SUT:            sut,
	}
}
