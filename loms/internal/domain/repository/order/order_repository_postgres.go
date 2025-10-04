package order_repository

import (
	"context"
	"errors"
	"route256/loms/internal/infra/metrics"
	"time"

	"route256/loms/internal/domain/dao"
	"route256/loms/internal/domain/repository"
	postgres "route256/loms/internal/infra/db"
	dbgen "route256/loms/internal/infra/db/gen"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresOrderRepository struct {
	q *dbgen.Queries
	m *metrics.DBMetrics
}

func NewPostgresOrderRepository(master, replica *pgxpool.Pool, m *metrics.DBMetrics) *PostgresOrderRepository {
	if replica == nil {
		replica = master
	}
	return &PostgresOrderRepository{
		q: dbgen.New(&postgres.CtxDB{Master: master, Replica: replica}),
		m: m,
	}
}

func (r *PostgresOrderRepository) Get(ctx context.Context, id int64) (dao.Order, error) {
	defer r.m.Inc(metrics.Select)
	status := metrics.DBStatusOk
	defer func(now time.Time) {
		r.m.Observe(metrics.Select, status, time.Since(now))
	}(time.Now())

	ctx = postgres.WithRead(ctx)
	rows, err := r.q.GetOrder(ctx, id)
	if err != nil {
		status = metrics.DBStatusError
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
	defer r.m.Inc(metrics.Select)
	status := metrics.DBStatusOk
	defer func(now time.Time) {
		r.m.Observe(metrics.Select, status, time.Since(now))
	}(time.Now())

	rows, err := r.q.GetOrderForUpdate(ctx, id)
	if err != nil {
		status = metrics.DBStatusError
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
	defer r.m.Inc(metrics.Insert)
	status := metrics.DBStatusOk
	defer func(now time.Time) {
		r.m.Observe(metrics.Select, status, time.Since(now))
	}(time.Now())

	ins, err := r.q.InsertOrder(ctx, dbgen.InsertOrderParams{
		UserID: order.UserID,
		Status: dbgen.OrderStatus(order.Status.String()),
	})
	if err != nil {
		status = metrics.DBStatusError
		return dao.Order{}, err
	}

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
	defer r.m.Inc(metrics.Update)
	status := metrics.DBStatusOk
	defer func(now time.Time) {
		r.m.Observe(metrics.Select, status, time.Since(now))
	}(time.Now())

	upd, err := r.q.UpdateOrderStatusCAS(ctx, dbgen.UpdateOrderStatusCASParams{
		ID:        id,
		OldStatus: dbgen.OrderStatus(oldStatus.String()),
		NewStatus: dbgen.OrderStatus(newStatus.String()),
	})
	if err != nil {
		status = metrics.DBStatusError
		if errors.Is(err, pgx.ErrNoRows) {
			return dao.Order{}, repository.ErrNotCorrectState
		}
		return dao.Order{}, err
	}
	return dao.Order{ID: upd.ID, UserID: upd.UserID, Status: dao.OrderStatus(upd.Status)}, nil
}
