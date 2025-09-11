//go:build e2e

package e2e_tests

import (
	"context"
	"testing"

	"github.com/ozontech/allure-go/pkg/framework/provider"
	"github.com/ozontech/allure-go/pkg/framework/suite"

	lomsclient "route256/loms/e2e/clients/loms"
)

type lomsSuite struct {
	suite.Suite

	ctx context.Context
	cl  *lomsclient.Client
}

func TestLomsSuite(t *testing.T) {
	suite.RunNamedSuite(t, "LOMS service e2e", new(lomsSuite))
}

func (s *lomsSuite) BeforeAll(t provider.T) {
	s.ctx = context.Background()
	s.cl = lomsclient.New("http://localhost:8084")
}
