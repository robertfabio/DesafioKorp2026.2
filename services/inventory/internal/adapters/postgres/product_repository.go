package postgres

import (
	"context"
	"errors"

	"github.com/fabioroberto/nfzin/services/inventory/internal/application"
	"github.com/fabioroberto/nfzin/services/inventory/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductRepository struct {
	pool *pgxpool.Pool
}

func NewProductRepository(pool *pgxpool.Pool) ProductRepository {
	return ProductRepository{pool: pool}
}

func (repository ProductRepository) Create(ctx context.Context, product domain.Product, movement domain.StockMovement) error {
	return pgx.BeginFunc(ctx, repository.pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO products (id, code, description, balance)
			VALUES ($1, $2, $3, $4)`,
			product.ID(), product.Code(), product.Description(), product.Balance(),
		)
		if err != nil {
			var postgresError *pgconn.PgError
			if errors.As(err, &postgresError) && postgresError.Code == "23505" {
				return application.ErrProductCodeConflict
			}
			return err
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO stock_movements (id, product_id, movement_type, quantity, balance_after, occurred_at)
			VALUES ($1, $2, $3, $4, $5, $6)`,
			movement.ID(), movement.ProductID(), movement.Type(), movement.Quantity(), movement.BalanceAfter(), movement.OccurredAt(),
		)
		return err
	})
}

func (repository ProductRepository) List(ctx context.Context, limit, offset int) ([]application.ProductListItem, int64, error) {
	rows, err := repository.pool.Query(ctx, `
		SELECT id, code, description, balance, count(*) OVER()
		FROM products
		ORDER BY created_at DESC, id DESC
		LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]application.ProductListItem, 0, limit)
	var total int64
	for rows.Next() {
		var item application.ProductListItem
		if err := rows.Scan(&item.ID, &item.Code, &item.Description, &item.Balance, &total); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	if len(items) == 0 {
		if err := repository.pool.QueryRow(ctx, `SELECT count(*) FROM products`).Scan(&total); err != nil {
			return nil, 0, err
		}
	}
	return items, total, nil
}

func (repository ProductRepository) ByID(ctx context.Context, id string) (application.ProductListItem, error) {
	var item application.ProductListItem
	err := repository.pool.QueryRow(ctx, `
		SELECT id, code, description, balance
		FROM products
		WHERE id = $1`, id).Scan(&item.ID, &item.Code, &item.Description, &item.Balance)
	if errors.Is(err, pgx.ErrNoRows) {
		return application.ProductListItem{}, application.ErrProductNotFound
	}
	return item, err
}
