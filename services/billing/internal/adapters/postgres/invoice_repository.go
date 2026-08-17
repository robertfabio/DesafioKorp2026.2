package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/fabioroberto/nfzin/services/billing/internal/application"
	"github.com/fabioroberto/nfzin/services/billing/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type InvoiceRepository struct {
	pool *pgxpool.Pool
}

func (repository InvoiceRepository) List(ctx context.Context, limit int) ([]application.InvoiceListItem, error) {
	rows, err := repository.pool.Query(ctx, `
		SELECT
			i.id,
			i.sequential_number,
			i.business_status,
			COALESCE(
				jsonb_agg(jsonb_build_object(
					'productId', item.product_id,
					'productCode', item.product_code,
					'description', item.product_description,
					'quantity', item.quantity
				) ORDER BY item.id) FILTER (WHERE item.id IS NOT NULL),
				'[]'::jsonb
			) AS items
		FROM invoices i
		LEFT JOIN invoice_items item ON item.invoice_id = i.id
		GROUP BY i.id
		ORDER BY i.created_at DESC, i.id DESC
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]application.InvoiceListItem, 0, limit)
	for rows.Next() {
		var item application.InvoiceListItem
		var rawItems []byte
		if err := rows.Scan(&item.ID, &item.Number, &item.Status, &rawItems); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(rawItems, &item.Items); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (repository InvoiceRepository) AddItem(ctx context.Context, invoiceID string, item domain.InvoiceItem) (domain.Invoice, error) {
	var invoice domain.Invoice
	err := pgx.BeginFunc(ctx, repository.pool, func(tx pgx.Tx) error {
		var number int64
		var status domain.InvoiceStatus
		err := tx.QueryRow(ctx, `SELECT sequential_number, business_status FROM invoices WHERE id = $1 FOR UPDATE`, invoiceID).Scan(&number, &status)
		if errors.Is(err, pgx.ErrNoRows) {
			return application.ErrInvoiceNotFound
		}
		if err != nil {
			return err
		}

		rows, err := tx.Query(ctx, `SELECT product_id, product_code, product_description, quantity FROM invoice_items WHERE invoice_id = $1`, invoiceID)
		if err != nil {
			return err
		}
		var items []domain.InvoiceItem
		for rows.Next() {
			var current domain.InvoiceItem
			if err := rows.Scan(&current.ProductID, &current.ProductCode, &current.Description, &current.Quantity); err != nil {
				rows.Close()
				return err
			}
			items = append(items, current)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}

		restored, err := domain.RestoreInvoice(invoiceID, number, status, items)
		if err != nil {
			return err
		}
		if err := restored.AddItem(item); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO invoice_items (id, invoice_id, product_id, product_code, product_description, quantity)
			VALUES (gen_random_uuid(), $1, $2, $3, $4, $5)`, invoiceID, item.ProductID, item.ProductCode, item.Description, item.Quantity)
		if err != nil {
			return err
		}
		invoice = restored
		return nil
	})
	return invoice, err
}

func NewInvoiceRepository(pool *pgxpool.Pool) InvoiceRepository {
	return InvoiceRepository{pool: pool}
}

func (repository InvoiceRepository) Create(ctx context.Context, invoiceID string) (domain.Invoice, error) {
	var invoice domain.Invoice
	err := pgx.BeginFunc(ctx, repository.pool, func(tx pgx.Tx) error {
		var number int64
		if err := tx.QueryRow(ctx, `
			UPDATE invoice_counters
			SET next_number = next_number + 1
			WHERE series = 'DEFAULT'
			RETURNING next_number - 1`).Scan(&number); err != nil {
			return err
		}

		created, err := domain.NewInvoice(invoiceID, number)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO invoices (id, sequential_number, business_status)
			VALUES ($1, $2, $3)`, created.ID(), created.Number(), created.Status())
		if err != nil {
			return err
		}
		invoice = created
		return nil
	})
	return invoice, err
}
