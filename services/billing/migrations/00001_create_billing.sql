-- +goose Up
CREATE TABLE invoice_counters (
    series VARCHAR(16) PRIMARY KEY,
    next_number BIGINT NOT NULL CHECK (next_number > 0)
);

INSERT INTO invoice_counters (series, next_number) VALUES ('DEFAULT', 1);

CREATE TABLE invoices (
    id UUID PRIMARY KEY,
    series VARCHAR(16) NOT NULL DEFAULT 'DEFAULT',
    sequential_number BIGINT NOT NULL CHECK (sequential_number > 0),
    business_status VARCHAR(16) NOT NULL,
    processing_status VARCHAR(16) NOT NULL DEFAULT 'IDLE',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    closed_at TIMESTAMPTZ,
    UNIQUE (series, sequential_number)
);

CREATE TABLE invoice_items (
    id UUID PRIMARY KEY,
    invoice_id UUID NOT NULL REFERENCES invoices (id) ON DELETE CASCADE,
    product_id UUID NOT NULL,
    product_code VARCHAR(64) NOT NULL,
    product_description VARCHAR(255) NOT NULL,
    quantity BIGINT NOT NULL CHECK (quantity > 0),
    UNIQUE (invoice_id, product_id)
);

CREATE INDEX invoices_status_created_at_idx ON invoices (business_status, created_at DESC);

-- +goose Down
DROP TABLE invoice_items;
DROP TABLE invoices;
DROP TABLE invoice_counters;
