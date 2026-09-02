package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"StockAnalyzer/internal/model"
)

// ValuationDB is the database operations required by ValuationRepository.
type ValuationDB interface {
	QueryRow(ctx context.Context, query string, args ...any) pgx.Row
	Exec(ctx context.Context, query string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, query string, args ...any) (pgx.Rows, error)
}

// ValuationRepository persists valuation runs.
type ValuationRepository struct {
	db ValuationDB
}

func NewValuationRepository(db ValuationDB) (*ValuationRepository, error) {
	if db == nil {
		return nil, fmt.Errorf("database connection is required")
	}
	return &ValuationRepository{db: db}, nil
}

func (r *ValuationRepository) Upsert(ctx context.Context, valuation model.Valuation) (model.Valuation, error) {
	const query = `
INSERT INTO valuations (user_id, ticker, model_type, shared, assumptions)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (user_id, ticker, model_type) DO UPDATE SET
  shared = EXCLUDED.shared,
  assumptions = EXCLUDED.assumptions,
  updated_at = NOW()
RETURNING id, user_id, ticker, model_type, shared, assumptions, updated_at, created_at`

	var result model.Valuation
	err := r.db.QueryRow(ctx, query, valuation.UserID, valuation.Ticker, valuation.ModelType, valuation.Shared, valuation.Assumptions).Scan(
		&result.ID,
		&result.UserID,
		&result.Ticker,
		&result.ModelType,
		&result.Shared,
		&result.Assumptions,
		&result.UpdatedAt,
		&result.CreatedAt,
	)
	if err != nil {
		return model.Valuation{}, fmt.Errorf("upsert valuation: %w", err)
	}
	return result, nil
}

func (r *ValuationRepository) Get(ctx context.Context, userID int64, ticker, modelType string) (model.Valuation, error) {
	const query = `
SELECT id, user_id, ticker, model_type, shared, assumptions, updated_at, created_at
FROM valuations
WHERE user_id = $1 AND ticker = $2 AND model_type = $3`
	var v model.Valuation
	err := r.db.QueryRow(ctx, query, userID, ticker, modelType).Scan(
		&v.ID, &v.UserID, &v.Ticker, &v.ModelType, &v.Shared, &v.Assumptions, &v.UpdatedAt, &v.CreatedAt,
	)
	if err != nil {
		return model.Valuation{}, fmt.Errorf("get valuation: %w", err)
	}
	return v, nil
}

func (r *ValuationRepository) ListByTicker(ctx context.Context, userID int64, ticker string) ([]model.Valuation, error) {
	const query = `
SELECT id, user_id, ticker, model_type, shared, assumptions, updated_at, created_at
FROM valuations
WHERE user_id = $1 AND ticker = $2`
	rows, err := r.db.Query(ctx, query, userID, ticker)
	if err != nil {
		return nil, fmt.Errorf("list valuations: %w", err)
	}
	defer rows.Close()

	var result []model.Valuation
	for rows.Next() {
		var v model.Valuation
		if err := rows.Scan(&v.ID, &v.UserID, &v.Ticker, &v.ModelType, &v.Shared, &v.Assumptions, &v.UpdatedAt, &v.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan valuation: %w", err)
		}
		result = append(result, v)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list valuations rows: %w", err)
	}
	return result, nil
}

func (r *ValuationRepository) ListByUser(ctx context.Context, userID int64) ([]model.Valuation, error) {
	const query = `
SELECT id, user_id, ticker, model_type, shared, assumptions, updated_at, created_at
FROM valuations
WHERE user_id = $1`
	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("list valuations: %w", err)
	}
	defer rows.Close()

	var result []model.Valuation
	for rows.Next() {
		var v model.Valuation
		if err := rows.Scan(&v.ID, &v.UserID, &v.Ticker, &v.ModelType, &v.Shared, &v.Assumptions, &v.UpdatedAt, &v.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan valuation: %w", err)
		}
		result = append(result, v)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list valuations rows: %w", err)
	}
	return result, nil
}
