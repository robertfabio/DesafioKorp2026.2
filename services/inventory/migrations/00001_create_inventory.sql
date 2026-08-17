-- +goose Up
CREATE TABLE products (
    id UUID PRIMARY KEY,
    code VARCHAR(64) NOT NULL,
    description VARCHAR(255) NOT NULL,
    balance BIGINT NOT NULL CHECK (balance >= 0),
    version BIGINT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX products_code_unique ON products (upper(code));

CREATE TABLE stock_movements (
    id UUID PRIMARY KEY,
    product_id UUID NOT NULL REFERENCES products (id),
    movement_type VARCHAR(32) NOT NULL,
    quantity BIGINT NOT NULL CHECK (quantity >= 0),
    balance_after BIGINT NOT NULL CHECK (balance_after >= 0),
    reference_id UUID,
    occurred_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX stock_movements_product_occurred_at_idx
    ON stock_movements (product_id, occurred_at DESC);

CREATE TABLE stock_consumptions (
    idempotency_key VARCHAR(255) PRIMARY KEY,
    invoice_id UUID NOT NULL,
    request_hash VARCHAR(64) NOT NULL,
    status VARCHAR(32) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX stock_movements_consumption_product_unique
    ON stock_movements (reference_id, product_id)
    WHERE reference_id IS NOT NULL;

-- +goose Down
DROP TABLE stock_consumptions;
DROP TABLE stock_movements;
DROP TABLE products;
