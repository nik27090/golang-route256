package stock_repository

import (
	"context"
	"errors"
	"route256/loms/internal/domain/model"
	"route256/loms/internal/domain/repository"
	postgres "route256/loms/internal/infra/db"
	dbgen "route256/loms/internal/infra/db/gen"
	"route256/loms/internal/infra/metrics"
	"route256/loms/internal/infra/tracing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresStocksRepository struct {
	q *dbgen.Queries
	t tracing.Tracer
}

func NewPostgresStocksRepository(master, replica *pgxpool.Pool, tracer tracing.Tracer) *PostgresStocksRepository {
	if replica == nil {
		replica = master
	}
	return &PostgresStocksRepository{
		q: dbgen.New(&postgres.CtxDB{Master: master, Replica: replica}),
		t: tracer,
	}
}

func (r *PostgresStocksRepository) GetByID(ctx context.Context, id int64) (model.Stock, error) {
	ctx, span := r.t.Start(ctx, "psql_GetStockByID")
	defer span.End()

	ctx = postgres.WithRead(ctx)

	ctx = postgres.WithMethod(ctx, metrics.Select)
	s, err := r.q.GetStock(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Stock{}, repository.ErrNotFound
		}
		return model.Stock{}, err
	}
	return model.Stock{
		SkuID:         s.SkuID,
		TotalCount:    uint32(s.TotalCount),
		ReservedCount: uint32(s.ReservedCount),
	}, nil
}

func (r *PostgresStocksRepository) Update(ctx context.Context, st model.Stock) error {
	ctx, span := r.t.Start(ctx, "psql_UpdateStock")
	defer span.End()

	ctx = postgres.WithMethod(ctx, metrics.Update)
	return r.q.UpdateStock(ctx, dbgen.UpdateStockParams{
		SkuID:         st.SkuID,
		TotalCount:    int32(st.TotalCount),    // #nosec G115
		ReservedCount: int32(st.ReservedCount), // #nosec G115
	})
}

func (r *PostgresStocksRepository) Reserve(ctx context.Context, items []model.Item) error {
	ctx, span := r.t.Start(ctx, "psql_ReserveStock")
	defer span.End()

	skus := make([]int64, 0, len(items))
	needs := make([]int32, 0, len(items))
	needBySKU := make(map[int64]int32, len(items))
	for _, it := range items {
		skus = append(skus, it.SkuID)
		n := int32(it.Count) // #nosec G115
		needs = append(needs, n)
		needBySKU[it.SkuID] += n
	}

	ctx = postgres.WithMethod(ctx, metrics.Select)
	rows, err := r.q.GetStocksForUpdate(ctx, skus)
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

	ctx = postgres.WithMethod(ctx, metrics.Insert)
	return r.q.IncReserve(ctx, dbgen.IncReserveParams{
		SkuIds: skus,
		Needs:  needs,
	})
}

func (r *PostgresStocksRepository) Apply(ctx context.Context, items []model.Item) error {
	ctx, span := r.t.Start(ctx, "psql_ApplyReserveStock")
	defer span.End()

	if len(items) == 0 {
		return nil
	}

	skus := make([]int64, 0, len(items))
	counts := make([]int32, 0, len(items))

	for _, it := range items {
		skus = append(skus, it.SkuID)
		counts = append(counts, int32(it.Count)) // #nosec G115
	}

	ctx = postgres.WithMethod(ctx, metrics.Update)
	return r.q.Apply(ctx, dbgen.ApplyParams{
		SkuID: skus,
		Needs: counts,
	})
}

func (r *PostgresStocksRepository) Cancel(ctx context.Context, items []model.Item) error {
	ctx, span := r.t.Start(ctx, "psql_CancelReserveStock")
	defer span.End()

	if len(items) == 0 {
		return nil
	}

	skus := make([]int64, 0, len(items))
	counts := make([]int32, 0, len(items))
	for _, it := range items {
		skus = append(skus, it.SkuID)
		counts = append(counts, int32(it.Count)) // #nosec G115
	}
	ctx = postgres.WithMethod(ctx, metrics.Update)
	return r.q.DecReserve(ctx, dbgen.DecReserveParams{
		SkuID: skus,
		Needs: counts,
	})
}
