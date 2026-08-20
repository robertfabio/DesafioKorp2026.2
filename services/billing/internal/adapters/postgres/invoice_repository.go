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

type rowScanner interface {
	Scan(dest ...any) error
}

func (repository InvoiceRepository) ByID(ctx context.Context, id string) (application.InvoiceListItem, error) {
	item, err := scanInvoice(repository.pool.QueryRow(ctx, `
		SELECT
			i.id,
			i.sequential_number,
			i.business_status,
			i.processing_status,
			COALESCE(
				jsonb_agg(jsonb_build_object(
					'productId', invoice_item.product_id,
					'productCode', invoice_item.product_code,
					'description', invoice_item.product_description,
					'quantity', invoice_item.quantity
				) ORDER BY invoice_item.id) FILTER (WHERE invoice_item.id IS NOT NULL),
				'[]'::jsonb
			) AS items
		FROM invoices i
		LEFT JOIN invoice_items invoice_item ON invoice_item.invoice_id = i.id
		WHERE i.id = $1
		GROUP BY i.id`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return application.InvoiceListItem{}, application.ErrInvoiceNotFound
	}
	return item, err
}

func (repository InvoiceRepository) List(ctx context.Context, limit, offset int) ([]application.InvoiceListItem, int64, error) {
	rows, err := repository.pool.Query(ctx, `
		SELECT
			paged.id,
			paged.sequential_number,
			paged.business_status,
			paged.processing_status,
			COALESCE(
				jsonb_agg(jsonb_build_object(
					'productId', item.product_id,
					'productCode', item.product_code,
					'description', item.product_description,
					'quantity', item.quantity
				) ORDER BY item.id) FILTER (WHERE item.id IS NOT NULL),
				'[]'::jsonb
			) AS items,
			paged.total
		FROM (
			SELECT
				i.id,
				i.sequential_number,
				i.business_status,
				i.processing_status,
				i.created_at,
				count(*) OVER() AS total
			FROM invoices i
			ORDER BY i.created_at DESC, i.id DESC
			LIMIT $1 OFFSET $2
		) paged
		LEFT JOIN invoice_items item ON item.invoice_id = paged.id
		GROUP BY
			paged.id,
			paged.sequential_number,
			paged.business_status,
			paged.processing_status,
			paged.created_at,
			paged.total
		ORDER BY paged.created_at DESC, paged.id DESC`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]application.InvoiceListItem, 0, limit)
	var total int64
	for rows.Next() {
		var item application.InvoiceListItem
		var rawItems []byte
		if err := rows.Scan(&item.ID, &item.Number, &item.Status, &item.ProcessingStatus, &rawItems, &total); err != nil {
			return nil, 0, err
		}
		if err := json.Unmarshal(rawItems, &item.Items); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	if len(items) == 0 {
		if err := repository.pool.QueryRow(ctx, `SELECT count(*) FROM invoices`).Scan(&total); err != nil {
			return nil, 0, err
		}
	}
	return items, total, nil
}

func scanInvoice(row rowScanner) (application.InvoiceListItem, error) {
	var item application.InvoiceListItem
	var rawItems []byte
	if err := row.Scan(&item.ID, &item.Number, &item.Status, &item.ProcessingStatus, &rawItems); err != nil {
		return application.InvoiceListItem{}, err
	}
	if err := json.Unmarshal(rawItems, &item.Items); err != nil {
		return application.InvoiceListItem{}, err
	}
	return item, nil
}

func (repository InvoiceRepository) AddItem(ctx context.Context, invoiceID string, item domain.InvoiceItem) (domain.Invoice, error) {
	var invoice domain.Invoice
	err := pgx.BeginFunc(ctx, repository.pool, func(tx pgx.Tx) error {
		restored, err := loadInvoiceForUpdate(ctx, tx, invoiceID)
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
			INSERT INTO invoices (id, sequential_number, business_status, processing_status)
			VALUES ($1, $2, $3, $4)`, created.ID(), created.Number(), created.Status(), created.ProcessingStatus())
		if err != nil {
			return err
		}
		invoice = created
		return nil
	})
	return invoice, err
}

func (repository InvoiceRepository) StartClosing(ctx context.Context, invoiceID string) (domain.Invoice, error) {
	var invoice domain.Invoice
	err := pgx.BeginFunc(ctx, repository.pool, func(tx pgx.Tx) error {
		current, err := loadInvoiceForUpdate(ctx, tx, invoiceID)
		if err != nil {
			return err
		}
		previousProcessingStatus := current.ProcessingStatus()
		if err := current.StartClosing(); err != nil {
			return err
		}
		if current.ProcessingStatus() != previousProcessingStatus {
			_, err = tx.Exec(ctx, `
				UPDATE invoices
				SET processing_status = $2, updated_at = now()
				WHERE id = $1`, invoiceID, current.ProcessingStatus())
			if err != nil {
				return err
			}
		}
		invoice = current
		return nil
	})
	return invoice, err
}

func (repository InvoiceRepository) CompleteClosing(ctx context.Context, invoiceID string) (domain.Invoice, error) {
	var invoice domain.Invoice
	err := pgx.BeginFunc(ctx, repository.pool, func(tx pgx.Tx) error {
		current, err := loadInvoiceForUpdate(ctx, tx, invoiceID)
		if err != nil {
			return err
		}
		wasClosed := current.Status() == domain.InvoiceStatusClosed
		if err := current.CompleteClosing(); err != nil {
			return err
		}
		if !wasClosed {
			_, err = tx.Exec(ctx, `
				UPDATE invoices
				SET business_status = $2,
					processing_status = $3,
					closed_at = COALESCE(closed_at, now()),
					updated_at = now()
				WHERE id = $1`, invoiceID, current.Status(), current.ProcessingStatus())
			if err != nil {
				return err
			}
		}
		invoice = current
		return nil
	})
	return invoice, err
}

func (repository InvoiceRepository) FailClosing(ctx context.Context, invoiceID string) error {
	return pgx.BeginFunc(ctx, repository.pool, func(tx pgx.Tx) error {
		current, err := loadInvoiceForUpdate(ctx, tx, invoiceID)
		if err != nil {
			return err
		}
		previousProcessingStatus := current.ProcessingStatus()
		if err := current.FailClosing(); err != nil {
			return err
		}
		if current.ProcessingStatus() == previousProcessingStatus {
			return nil
		}
		_, err = tx.Exec(ctx, `
			UPDATE invoices
			SET processing_status = $2, updated_at = now()
			WHERE id = $1`, invoiceID, current.ProcessingStatus())
		return err
	})
}

func loadInvoiceForUpdate(ctx context.Context, tx pgx.Tx, invoiceID string) (domain.Invoice, error) {
	var number int64
	var status domain.InvoiceStatus
	var processingStatus domain.InvoiceProcessingStatus
	err := tx.QueryRow(ctx, `
		SELECT sequential_number, business_status, processing_status
		FROM invoices
		WHERE id = $1
		FOR UPDATE`, invoiceID).Scan(&number, &status, &processingStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Invoice{}, application.ErrInvoiceNotFound
	}
	if err != nil {
		return domain.Invoice{}, err
	}

	rows, err := tx.Query(ctx, `
		SELECT product_id, product_code, product_description, quantity
		FROM invoice_items
		WHERE invoice_id = $1
		ORDER BY id`, invoiceID)
	if err != nil {
		return domain.Invoice{}, err
	}
	defer rows.Close()
	items := make([]domain.InvoiceItem, 0)
	for rows.Next() {
		var item domain.InvoiceItem
		if err := rows.Scan(&item.ProductID, &item.ProductCode, &item.Description, &item.Quantity); err != nil {
			return domain.Invoice{}, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return domain.Invoice{}, err
	}
	return domain.RestoreInvoice(invoiceID, number, status, processingStatus, items)
}
