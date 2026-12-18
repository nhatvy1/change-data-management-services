package services

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	sqlc "CDMS/sqlc/db"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type sqlcOrderRepository struct {
	queries *sqlc.Queries
	pool    *pgxpool.Pool
}

func NewSQLCOrderRepository(pool *pgxpool.Pool) OrderRepository {
	if pool == nil {
		panic("services: pgxpool.Pool is nil")
	}

	return &sqlcOrderRepository{
		queries: sqlc.New(pool),
		pool:    pool,
	}
}

func (r *sqlcOrderRepository) CreateOrder(ctx context.Context, params CreateOrderParams) (CreateOrderResult, error) {
	if params.IdempotencyKey == "" {
		order, err := createOrder(ctx, r.queries, params)
		if err != nil {
			return CreateOrderResult{}, err
		}

		return CreateOrderResult{Order: order}, nil
	}

	return r.createOrderIdempotent(ctx, params)
}

// createOrderIdempotent claims the (user_id, idempotency_key) pair, creates the
// order and stores the response snapshot in a single transaction. PostgreSQL's
// unique constraint plus INSERT ... ON CONFLICT DO NOTHING makes concurrent
// retries with the same key wait for the first transaction and replay its
// result instead of inserting a second order.
func (r *sqlcOrderRepository) createOrderIdempotent(ctx context.Context, params CreateOrderParams) (CreateOrderResult, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return CreateOrderResult{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	qtx := r.queries.WithTx(tx)

	recordID, err := qtx.InsertIdempotencyOrder(ctx, sqlc.InsertIdempotencyOrderParams{
		IdempotencyKey: params.IdempotencyKey,
		UserID:         params.UserID,
		RequestHash:    params.RequestHash,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		existing, getErr := qtx.GetIdempotencyOrder(ctx, sqlc.GetIdempotencyOrderParams{
			UserID:         params.UserID,
			IdempotencyKey: params.IdempotencyKey,
		})
		if getErr != nil {
			return CreateOrderResult{}, getErr
		}

		if existing.RequestHash != params.RequestHash {
			return CreateOrderResult{}, ErrIdempotencyConflict
		}
		if existing.Status != "completed" || existing.Response == "" {
			return CreateOrderResult{}, ErrIdempotencyInProgress
		}

		order, decodeErr := decodeOrderSnapshot(existing.Response)
		if decodeErr != nil {
			return CreateOrderResult{}, decodeErr
		}

		return CreateOrderResult{Order: order, Replayed: true}, nil
	}
	if err != nil {
		return CreateOrderResult{}, err
	}

	order, err := createOrder(ctx, qtx, params)
	if err != nil {
		return CreateOrderResult{}, err
	}

	snapshot, err := json.Marshal(orderSnapshotFromOrder(order))
	if err != nil {
		return CreateOrderResult{}, err
	}

	rows, err := qtx.CompleteIdempotencyOrder(ctx, sqlc.CompleteIdempotencyOrderParams{
		OrderID:  order.ID,
		Response: string(snapshot),
		ID:       recordID,
	})
	if err != nil {
		return CreateOrderResult{}, err
	}
	if rows != 1 {
		return CreateOrderResult{}, errors.New("complete idempotency order: unexpected rows affected")
	}

	if err := tx.Commit(ctx); err != nil {
		return CreateOrderResult{}, err
	}

	return CreateOrderResult{Order: order}, nil
}

func createOrder(ctx context.Context, queries *sqlc.Queries, params CreateOrderParams) (Order, error) {
	row, err := queries.CreateOrder(ctx, sqlc.CreateOrderParams{
		UserID:      params.UserID,
		TotalAmount: params.TotalAmount,
	})
	if err != nil {
		return Order{}, err
	}

	return Order{
		ID:          row.ID,
		UserID:      row.UserID,
		TotalAmount: row.TotalAmount,
		Status:      row.Status,
		CreatedAt:   row.CreatedAt.Time,
	}, nil
}

func (r *sqlcOrderRepository) GetOrder(ctx context.Context, id string) (Order, error) {
	row, err := r.queries.GetOrder(ctx, id)
	if err != nil {
		return Order{}, err
	}

	return Order{
		ID:          row.ID,
		UserID:      row.UserID,
		TotalAmount: row.TotalAmount,
		Status:      row.Status,
		CreatedAt:   row.CreatedAt.Time,
	}, nil
}

// orderSnapshot is the JSON stored in idempotency_orders.response so a replay
// returns exactly the order payload that was produced by the first request.
type orderSnapshot struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`
	TotalAmount string    `json:"total_amount"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

func orderSnapshotFromOrder(order Order) orderSnapshot {
	return orderSnapshot{
		ID:          order.ID,
		UserID:      order.UserID,
		TotalAmount: order.TotalAmount,
		Status:      order.Status,
		CreatedAt:   order.CreatedAt,
	}
}

func decodeOrderSnapshot(raw string) (Order, error) {
	var snapshot orderSnapshot
	if err := json.Unmarshal([]byte(raw), &snapshot); err != nil {
		return Order{}, err
	}

	return Order{
		ID:          snapshot.ID,
		UserID:      snapshot.UserID,
		TotalAmount: snapshot.TotalAmount,
		Status:      snapshot.Status,
		CreatedAt:   snapshot.CreatedAt,
	}, nil
}
