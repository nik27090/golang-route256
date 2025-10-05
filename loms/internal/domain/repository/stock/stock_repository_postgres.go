package stock_repository

import (
	"context"
	"errors"
	"route256/loms/internal/domain/dao"
	"route256/loms/internal/domain/repository"
	postgres "route256/loms/internal/infra/db"
	dbgen "route256/loms/internal/infra/db/gen"
	"route256/loms/internal/infra/metrics"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresStocksRepository struct {
	q *dbgen.Queries
	m *metrics.DBMetrics
}

func NewPostgresStocksRepository(master, replica *pgxpool.Pool, m *metrics.DBMetrics) *PostgresStocksRepository {
	if replica == nil {
		replica = master
	}
	return &PostgresStocksRepository{
		q: dbgen.New(&postgres.CtxDB{Master: master, Replica: replica}),
		m: m,
	}
}

func (r *PostgresStocksRepository) GetByID(ctx context.Context, id int64) (dao.Stock, error) {
	ctx = postgres.WithRead(ctx)

	s, err := metrics.Call(r.m, metrics.Select, func() (dbgen.Stock, error) {
		return r.q.GetStock(ctx, id)
	})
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
	return r.m.Call(metrics.Update, func() error {
		return r.q.UpdateStock(ctx, dbgen.UpdateStockParams{
			SkuID:         st.SkuID,
			TotalCount:    int32(st.TotalCount),    // #nosec G115
			ReservedCount: int32(st.ReservedCount), // #nosec G115
		})
	})
}

func (r *PostgresStocksRepository) Reserve(ctx context.Context, items []dao.Item) error {
	skus := make([]int64, 0, len(items))
	needs := make([]int32, 0, len(items))
	needBySKU := make(map[int64]int32, len(items))
	for _, it := range items {
		skus = append(skus, it.SkuID)
		n := int32(it.Count) // #nosec G115
		needs = append(needs, n)
		needBySKU[it.SkuID] += n
	}

	rows, err := metrics.Call(r.m, metrics.Select, func() ([]dbgen.Stock, error) {
		return r.q.GetStocksForUpdate(ctx, skus)
	})
	if err != nil {
		return err
	}
	if len(rows) != len(needBySKU) {
		return repository.ErrNotFound
	}
	for _, st := range rows {
		need := needBySKU[st.SkuID]
		available := st.TotalCount - st.ReservedCount
		if available < need {
			return repository.ErrStockLimitIsNotEnough
		}
	}

	return r.m.Call(metrics.Update, func() error {
		return r.q.IncReserve(ctx, dbgen.IncReserveParams{
			SkuIds: skus,
			Needs:  needs,
		})
	})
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

	return r.m.Call(metrics.Update, func() error {
		return r.q.Apply(ctx, dbgen.ApplyParams{
			SkuID: skus,
			Needs: counts,
		})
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
	return r.m.Call(metrics.Update, func() error {
		return r.q.DecReserve(ctx, dbgen.DecReserveParams{
			SkuID: skus,
			Needs: counts,
		})
	})
}
