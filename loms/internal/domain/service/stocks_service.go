package service

import (
	"context"
	"route256/loms/internal/domain/dao"
	"route256/loms/internal/domain/repository"
)

//go:generate minimock -i StocksServiceInterface -o ./minimock/stocks_service_interface_mock.go -n StocksServiceInterfaceMock -p grpc_test
type StocksServiceInterface interface {
	CreateReserve(ctx context.Context, items []dao.Item) error
	ApplyReserve(ctx context.Context, items []dao.Item) error
	CancelReserve(ctx context.Context, items []dao.Item) error
	GetStockBySkuID(ctx context.Context, skuID int64) (dao.Stock, error)
}

type stocksService struct {
	stocksRepository repository.StocksRepositoryInterface
}

func NewStocksService(stocksRepository repository.StocksRepositoryInterface) StocksServiceInterface {
	return &stocksService{
		stocksRepository: stocksRepository,
	}
}

func (s *stocksService) CreateReserve(ctx context.Context, items []dao.Item) error {
	return s.stocksRepository.Reserve(ctx, items)
}

func (s *stocksService) ApplyReserve(ctx context.Context, items []dao.Item) error {
	return s.stocksRepository.Apply(ctx, items)
}

func (s *stocksService) CancelReserve(ctx context.Context, items []dao.Item) error {
	return s.stocksRepository.Cancel(ctx, items)
}

func (s *stocksService) GetStockBySkuID(ctx context.Context, skuID int64) (dao.Stock, error) {
	return s.stocksRepository.GetByID(ctx, skuID)
}
