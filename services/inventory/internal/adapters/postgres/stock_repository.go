package postgres

import (
	"context"
	"errors"

	"github.com/fabioroberto/nfzin/services/inventory/internal/application"
	"github.com/fabioroberto/nfzin/services/inventory/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type StockRepository struct {
	pool *pgxpool.Pool
}

func NewStockRepository(pool *pgxpool.Pool) StockRepository {
	return StockRepository{pool: pool}
}

func (repository StockRepository) Consume(ctx context.Context, consumption domain.StockConsumption, requestHash string) error {
	return pgx.BeginFunc(ctx, repository.pool, func(tx pgx.Tx) error {
		result, err := tx.Exec(ctx, `
			INSERT INTO stock_consumptions (idempotency_key, invoice_id, request_hash, status)
			VALUES ($1, $2, $3, 'PROCESSING')
			ON CONFLICT (idempotency_key) DO NOTHING`,
			consumption.IdempotencyKey(), consumption.InvoiceID(), requestHash,
		)
		if err != nil {
			return err
		}
		if result.RowsAffected() == 0 {
			return verifyPreviousConsumption(ctx, tx, consumption.IdempotencyKey(), requestHash)
		}

		for _, item := range consumption.Items() {
			var balanceAfter int64
			err := tx.QueryRow(ctx, `
				UPDATE products
				SET balance = balance - $1, version = version + 1, updated_at = now()
				WHERE id = $2 AND balance >= $1
				RETURNING balance`, item.Quantity(), item.ProductID()).Scan(&balanceAfter)
			if errors.Is(err, pgx.ErrNoRows) {
				return domain.ErrInsufficientStock
			}
			if err != nil {
				return err
			}

			_, err = tx.Exec(ctx, `
				INSERT INTO stock_movements
				    (id, product_id, movement_type, quantity, balance_after, reference_id, occurred_at)
				VALUES (gen_random_uuid(), $1, 'OUT_INVOICE', $2, $3, $4, now())`,
				item.ProductID(), item.Quantity(), balanceAfter, consumption.InvoiceID(),
			)
			if err != nil {
				return err
			}
		}

		_, err = tx.Exec(ctx, `
			UPDATE stock_consumptions
			SET status = 'CONSUMED', completed_at = now()
			WHERE idempotency_key = $1`, consumption.IdempotencyKey())
		return err
	})
}

func verifyPreviousConsumption(ctx context.Context, tx pgx.Tx, key, requestHash string) error {
	var previousHash string
	var status string
	err := tx.QueryRow(ctx, `
		SELECT request_hash, status
		FROM stock_consumptions
		WHERE idempotency_key = $1`, key).Scan(&previousHash, &status)
	if err != nil {
		return err
	}
	if previousHash != requestHash {
		return application.ErrIdempotencyConflict
	}
	if status != "CONSUMED" {
		return application.ErrConsumptionInProcess
	}
	return nil
}
