package postgres

import (
	"context"

	"github.com/fabioroberto/nfzin/services/inventory/internal/application"
	"github.com/jackc/pgx/v5/pgxpool"
)

type StockMovementRepository struct {
	pool *pgxpool.Pool
}

func NewStockMovementRepository(pool *pgxpool.Pool) StockMovementRepository {
	return StockMovementRepository{pool: pool}
}

func (repository StockMovementRepository) ListByProductID(
	ctx context.Context,
	productID string,
	limit, offset int,
) ([]application.StockMovementRecord, int64, error) {
	rows, err := repository.pool.Query(ctx, `
		SELECT id, product_id, movement_type, quantity, balance_after,
		       COALESCE(reference_id::text, ''), occurred_at, count(*) OVER()
		FROM stock_movements
		WHERE product_id = $1
		ORDER BY occurred_at DESC, id DESC
		LIMIT $2 OFFSET $3`, productID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	records := make([]application.StockMovementRecord, 0, limit)
	var total int64
	for rows.Next() {
		var record application.StockMovementRecord
		var referenceID string
		if err := rows.Scan(
			&record.ID,
			&record.ProductID,
			&record.Type,
			&record.Quantity,
			&record.BalanceAfter,
			&referenceID,
			&record.OccurredAt,
			&total,
		); err != nil {
			return nil, 0, err
		}
		if referenceID != "" {
			record.ReferenceID = &referenceID
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	rows.Close()
	if len(records) != 0 {
		return records, total, nil
	}

	var productExists bool
	if err := repository.pool.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM products WHERE id = $1),
		       (SELECT count(*) FROM stock_movements WHERE product_id = $1)`,
		productID,
	).Scan(&productExists, &total); err != nil {
		return nil, 0, err
	}
	if !productExists {
		return nil, 0, application.ErrProductNotFound
	}
	return records, total, nil
}
