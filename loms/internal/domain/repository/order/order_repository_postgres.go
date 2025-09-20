package order_repository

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

type PostgresOrderRepository struct {
	master *pgxpool.Pool
	read   *pgxpool.Pool
	qm     *dbgen.Queries // master
	qr     *dbgen.Queries // replica
}

func NewPostgresOrderRepository(master, replica *pgxpool.Pool) *PostgresOrderRepository {
	if replica == nil {
		replica = master
	}
	return &PostgresOrderRepository{
		master: master,
		read:   replica,
		qm:     dbgen.New(master),
		qr:     dbgen.New(replica),
	}
}

func (r *PostgresOrderRepository) q(ctx context.Context) (*dbgen.Queries, pgx.Tx, bool) {
	if tx, ok := postgres.TxFromCtx(ctx); ok {
		return r.qm.WithTx(tx), tx, true
	}
	return r.qm, nil, false
}

func (r *PostgresOrderRepository) Get(ctx context.Context, id int64) (dao.Order, error) {
	rows, err := r.qr.GetOrder(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return dao.Order{}, repository.ErrNotFound
		}
		return dao.Order{}, err
	}
	if len(rows) == 0 {
		return dao.Order{}, repository.ErrNotFound
	}

	order := dao.Order{
		ID:     rows[0].ID,
		UserID: rows[0].UserID,
		Status: dao.OrderStatus(rows[0].Status),
	}
	for _, row := range rows {
		if row.SkuID.Valid {
			order.Items = append(order.Items, dao.Item{
				SkuID: row.SkuID.Int64,
				Count: uint32(row.Count.Int32),
			})
		}
	}
	return order, nil
}

func (r *PostgresOrderRepository) Insert(ctx context.Context, order dao.Order) (dao.Order, error) {
	q, tx, hasTx := r.q(ctx)
	var err error
	if !hasTx {
		if tx, err = r.master.Begin(ctx); err != nil {
			return dao.Order{}, err
		}
		q = r.qm.WithTx(tx)
		defer func() { _ = tx.Rollback(ctx) }()
	}

	ins, err := q.InsertOrder(ctx, dbgen.InsertOrderParams{
		UserID: order.UserID,
		Status: order.Status.String(),
	})
	if err != nil {
		return dao.Order{}, err
	}

	for _, it := range order.Items {
		if err := q.InsertOrderItem(ctx, dbgen.InsertOrderItemParams{
			OrderID: ins.ID,
			SkuID:   it.SkuID,
			Count:   int32(it.Count), // #nosec G115
		}); err != nil {
			return dao.Order{}, err
		}
	}

	if !hasTx {
		if err := tx.Commit(ctx); err != nil {
			return dao.Order{}, err
		}
	}

	return dao.Order{
		ID:     ins.ID,
		UserID: ins.UserID,
		Status: dao.OrderStatus(ins.Status),
		Items:  order.Items,
	}, nil
}

func (r *PostgresOrderRepository) UpdateStatusByID(ctx context.Context, id int64, oldStatus, newStatus dao.OrderStatus) (dao.Order, error) {
	q, _, _ := r.q(ctx)
	upd, err := q.UpdateOrderStatusCAS(ctx, dbgen.UpdateOrderStatusCASParams{
		ID:       id,
		Status:   oldStatus.String(),
		Status_2: newStatus.String(),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return dao.Order{}, repository.ErrNotCorrectState
		}
		return dao.Order{}, err
	}
	return dao.Order{ID: upd.ID, UserID: upd.UserID, Status: dao.OrderStatus(upd.Status)}, nil
}
