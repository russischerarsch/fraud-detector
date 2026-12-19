package repository

import (
	"context"
	"fraud-detector/intern/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *repository {
	return &repository{pool: pool}
}

func (r *repository) CreateTransaction(ctx context.Context, t domain.Transaction) (int64, error) {
	query := `
	insert into transactions (type, user_id, merchant, amount_minor, currency, country, status)
	values ($1, $2, $3, $4, $5, $6, $7)
	returning id
	`
	var id int64
	if err := r.pool.QueryRow(
		ctx,
		query,
		t.Type,
		t.UserID,
		t.Merchant,
		t.Amount,
		t.Currency,
		t.Country,
		t.Status).Scan(&id); err != nil {
		return 0, err
	}
	return id, nil
}
