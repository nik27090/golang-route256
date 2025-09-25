package stock_repository

import (
	"context"
	"errors"

	"route256/loms/internal/domain/dao"
	"route256/loms/internal/domain/repository"
	postgres "route256/loms/internal/infra/db"
	dbgen "route256/loms/internal/infra/db/gen"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresStocksRepository struct {
	q *dbgen.Queries
}

func NewPostgresStocksRepository(master, replica *pgxpool.Pool) *PostgresStocksRepository {
	if replica == nil {
		replica = master
	}
	return &PostgresStocksRepository{q: dbgen.New(&postgres.CtxDB{Master: master, Replica: replica})}
}

func (r *PostgresStocksRepository) GetByID(ctx context.Context, id int64) (dao.Stock, error) {
	s, err := r.q.GetStock(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return dao.Stock{}, repository.ErrNotFound
		}
		return dao.Stock{}, err
	}
	return dao.Stock{
		SkuID:         s.SkuID,
		TotalCount:    uint32(s.TotalCount),
		ReservedCount: uint32(s.ReservedCount),
	}, nil
}

func (r *PostgresStocksRepository) Update(ctx context.Context, st dao.Stock) error {
	return r.q.UpdateStock(ctx, dbgen.UpdateStockParams{
		SkuID:         st.SkuID,
		TotalCount:    int32(st.TotalCount),    // #nosec G115
		ReservedCount: int32(st.ReservedCount), // #nosec G115
	})
}

func (r *PostgresStocksRepository) Reserve(ctx context.Context, items []dao.Item) error {
	for _, it := range items {
		affected, er := r.q.TryReserve(ctx, dbgen.TryReserveParams{
			SkuID:         it.SkuID,
			ReservedCount: int32(it.Count), // #nosec G115
		})
		if er != nil {
			return er
		}
		if affected == 0 {
			return repository.ErrStockLimitIsNotEnough
		}
	}
	return nil
}

func (r *PostgresStocksRepository) Apply(ctx context.Context, items []dao.Item) error {
	if len(items) == 0 {
		return nil
	}

	skus := make([]int64, 0, len(items))
	counts := make([]int32, 0, len(items))

	for _, it := range items {
		skus = append(skus, it.SkuID)
		counts = append(counts, int32(it.Count)) // #nosec G115
	}

	return r.q.Apply(ctx, dbgen.ApplyParams{
		SkuID: skus,
		Needs: counts,
	})
}

func (r *PostgresStocksRepository) Cancel(ctx context.Context, items []dao.Item) error {
	if len(items) == 0 {
		return nil
	}

	skus := make([]int64, 0, len(items))
	counts := make([]int32, 0, len(items))
	for _, it := range items {
		skus = append(skus, it.SkuID)
		counts = append(counts, int32(it.Count)) // #nosec G115
	}
	return r.q.DecReserve(ctx, dbgen.DecReserveParams{
		SkuID: skus,
		Needs: counts,
	})
}
