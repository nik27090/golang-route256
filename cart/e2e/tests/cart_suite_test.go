//go:build e2e

package e2e_tests

import (
	"github.com/ozontech/allure-go/pkg/framework/provider"
	"github.com/ozontech/allure-go/pkg/framework/suite"
	"golang.org/x/net/context"
	"testing"

	e2eClientCart "route256/cart/e2e/clients/cart"
)

type cartSuite struct {
	suite.Suite

	ctx context.Context

	cartClient *e2eClientCart.Client
}

func TestSuite(t *testing.T) {
	suite.RunNamedSuite(t, "Cart service e2e", new(cartSuite))
}

func (s *cartSuite) BeforeAll(t provider.T) {
	s.ctx = context.Background()

	s.cartClient = e2eClientCart.NewClient("http://localhost:8080")
}
