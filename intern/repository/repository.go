package repository

import (
	"context"
	"fmt"
	"fraud-detector/intern/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *repository {
	return &repository{pool: pool}
}

func (r *repository) CreateTransaction(ctx context.Context, t domain.Transaction) (int64, error) {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return 0, fmt.Errorf("create tx: err", err)
	}
	defer tx.Rollback(ctx)

	TransQuery := `
	insert into transactions (type, user_id, merchant, amount_minor, currency, country, status)
	values ($1, $2, $3, $4, $5, $6, $7)
	returning id
	`
	var id int64
	if err := tx.QueryRow(
		ctx,
		TransQuery,
		t.Type,
		t.UserID,
		t.Merchant,
		t.Amount,
		t.Currency,
		t.Country,
		t.Status).Scan(&id); err != nil {
		return 0, err
	}
	OutboxQuery := `
	insert into outbox (transaction_id)
	values ($1)
	`
	if _, err := tx.Exec(ctx, OutboxQuery, id); err != nil {
		return 0, fmt.Errorf("create event: err", err)
	}
	tx.Commit(ctx)
	return id, nil
}
