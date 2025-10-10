package order_repository

import (
	"context"
	"errors"
	"route256/loms/internal/domain/dao"
	"route256/loms/internal/domain/repository"
	postgres "route256/loms/internal/infra/db"
	dbgen "route256/loms/internal/infra/db/gen"
	"route256/loms/internal/infra/metrics"
	"route256/loms/internal/infra/tracing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresOrderRepository struct {
	q *dbgen.Queries
	t tracing.Tracer
}

func NewPostgresOrderRepository(master, replica *pgxpool.Pool, tracer tracing.Tracer) *PostgresOrderRepository {
	if replica == nil {
		replica = master
	}
	return &PostgresOrderRepository{
		q: dbgen.New(&postgres.CtxDB{Master: master, Replica: replica}),
		t: tracer,
	}
}

func (r *PostgresOrderRepository) Get(ctx context.Context, id int64) (dao.Order, error) {
	ctx, span := r.t.Start(ctx, "psql_GetOrderByID")
	defer span.End()

	ctx = postgres.WithRead(ctx)

	ctx = postgres.WithMethod(ctx, metrics.Select)
	rows, err := r.q.GetOrder(ctx, id)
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

func (r *PostgresOrderRepository) GetForUpdate(ctx context.Context, id int64) (dao.Order, error) {
	ctx, span := r.t.Start(ctx, "psql_GetOrderForUpdate")
	defer span.End()

	ctx = postgres.WithMethod(ctx, metrics.Select)
	rows, err := r.q.GetOrderForUpdate(ctx, id)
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
	ctx, span := r.t.Start(ctx, "psql_InsertOrder")
	defer span.End()

	ctx = postgres.WithMethod(ctx, metrics.Select)
	ins, err := r.q.InsertOrder(ctx, dbgen.InsertOrderParams{
		UserID: order.UserID,
		Status: dbgen.OrderStatus(order.Status.String()),
	})
	if err != nil {
		return dao.Order{}, err
	}

	ctx = postgres.WithMethod(ctx, metrics.Insert)
	for _, it := range order.Items {
		if err := r.q.InsertOrderItem(ctx, dbgen.InsertOrderItemParams{
			OrderID: ins.ID,
			SkuID:   it.SkuID,
			Count:   int32(it.Count), // #nosec G115
		}); err != nil {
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
	ctx, span := r.t.Start(ctx, "psql_UpdateStatusByID")
	defer span.End()

	ctx = postgres.WithMethod(ctx, metrics.Update)
	upd, err := r.q.UpdateOrderStatusCAS(ctx, dbgen.UpdateOrderStatusCASParams{
		ID:        id,
		OldStatus: dbgen.OrderStatus(oldStatus.String()),
		NewStatus: dbgen.OrderStatus(newStatus.String()),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return dao.Order{}, repository.ErrNotCorrectState
		}
		return dao.Order{}, err
	}
	return dao.Order{ID: upd.ID, UserID: upd.UserID, Status: dao.OrderStatus(upd.Status)}, nil
}
