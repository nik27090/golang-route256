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
	master *pgxpool.Pool
	read   *pgxpool.Pool
	qm     *dbgen.Queries // на master
	qr     *dbgen.Queries // на replica (или master)
}

func NewPostgresStocksRepository(master, replica *pgxpool.Pool) *PostgresStocksRepository {
	if replica == nil {
		replica = master
	}
	return &PostgresStocksRepository{
		master: master,
		read:   replica,
		qm:     dbgen.New(master),
		qr:     dbgen.New(replica),
	}
}

func (r *PostgresStocksRepository) q(ctx context.Context) (*dbgen.Queries, pgx.Tx, bool) {
	if tx, ok := postgres.TxFromCtx(ctx); ok {
		return r.qm.WithTx(tx), tx, true
	}
	return r.qm, nil, false
}

func (r *PostgresStocksRepository) GetByID(ctx context.Context, id int64) (dao.Stock, error) {
	s, err := r.qr.GetStock(ctx, id)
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
	q, _, _ := r.q(ctx)
	return q.UpdateStock(ctx, dbgen.UpdateStockParams{
		SkuID:         st.SkuID,
		TotalCount:    int32(st.TotalCount),    // #nosec G115
		ReservedCount: int32(st.ReservedCount), // #nosec G115
	})
}

func (r *PostgresStocksRepository) Reserve(ctx context.Context, items []dao.Item) error {
	q, tx, hasTx := r.q(ctx)
	var err error
	if !hasTx {
		if tx, err = r.master.Begin(ctx); err != nil {
			return err
		}
		q = r.qm.WithTx(tx)
		defer func() { _ = tx.Rollback(ctx) }()
	}

	for _, it := range items {
		affected, er := q.TryReserve(ctx, dbgen.TryReserveParams{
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

	if !hasTx {
		if err := tx.Commit(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (r *PostgresStocksRepository) Apply(ctx context.Context, items []dao.Item) error {
	q, tx, hasTx := r.q(ctx)
	var err error
	if !hasTx {
		if tx, err = r.master.Begin(ctx); err != nil {
			return err
		}
		q = r.qm.WithTx(tx)
		defer func() { _ = tx.Rollback(ctx) }()
	}

	for _, it := range items {
		if err := q.ApplyOne(ctx, dbgen.ApplyOneParams{
			SkuID:         it.SkuID,
			ReservedCount: int32(it.Count), // #nosec G115
		}); err != nil {
			return err
		}
	}

	if !hasTx {
		if err := tx.Commit(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (r *PostgresStocksRepository) Cancel(ctx context.Context, items []dao.Item) error {
	q, tx, hasTx := r.q(ctx)
	var err error
	if !hasTx {
		if tx, err = r.master.Begin(ctx); err != nil {
			return err
		}
		q = r.qm.WithTx(tx)
		defer func() { _ = tx.Rollback(ctx) }()
	}

	for _, it := range items {
		if err := q.DecReserve(ctx, dbgen.DecReserveParams{
			SkuID:         it.SkuID,
			ReservedCount: int32(it.Count), // #nosec G115
		}); err != nil {
			return err
		}
	}

	if !hasTx {
		if err := tx.Commit(ctx); err != nil {
			return err
		}
	}
	return nil
}
