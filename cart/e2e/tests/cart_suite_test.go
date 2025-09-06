//go:build e2e

package e2e_tests

import (
	"github.com/ozontech/allure-go/pkg/framework/provider"
	"github.com/ozontech/allure-go/pkg/framework/suite"
	"golang.org/x/net/context"
	"testing"

	e2e_client_cart "route256/cart/e2e/clients/cart"
)

type Suite struct {
	suite.Suite

	ctx context.Context

	cartClient *e2e_client_cart.Client
}

func TestSuite(t *testing.T) {
	suite.RunNamedSuite(t, "Cart service e2e", new(Suite))
}

func (s *Suite) BeforeAll(t provider.T) {
	s.ctx = context.Background()

	s.cartClient = e2e_client_cart.NewClient("http://localhost:8080")
}
