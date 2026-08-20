package postgres

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/fabioroberto/nfzin/services/inventory/internal/application"
	"github.com/fabioroberto/nfzin/services/inventory/internal/domain"
	"github.com/fabioroberto/nfzin/services/inventory/internal/platform"
	"github.com/jackc/pgx/v5/pgxpool"
)

const inventoryTestDatabaseURL = "INVENTORY_TEST_DATABASE_URL"

type persistedStockMovement struct {
	movementType string
	quantity     int64
	balanceAfter int64
	referenceID  string
}

func TestStockRepositoryConsumeCompetingLastUnit(t *testing.T) {
	pool := newInventoryIntegrationPool(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	productID := platform.UUIDGenerator{}.New()
	invoiceIDs := []string{platform.UUIDGenerator{}.New(), platform.UUIDGenerator{}.New()}
	idempotencyKeys := []string{platform.UUIDGenerator{}.New(), platform.UUIDGenerator{}.New()}
	registerStockTestCleanup(t, pool, productID, idempotencyKeys...)
	seedProduct(t, ctx, pool, productID, 1)

	consumeStock := application.NewConsumeStock(NewStockRepository(pool))
	commands := []application.ConsumeStockCommand{
		newConsumeStockCommand(idempotencyKeys[0], invoiceIDs[0], productID, 1),
		newConsumeStockCommand(idempotencyKeys[1], invoiceIDs[1], productID, 1),
	}

	start := make(chan struct{})
	results := make(chan error, len(commands))
	var ready sync.WaitGroup
	var consumers sync.WaitGroup
	ready.Add(len(commands))
	for _, command := range commands {
		consumers.Add(1)
		go func(command application.ConsumeStockCommand) {
			defer consumers.Done()
			ready.Done()
			<-start
			results <- consumeStock.Execute(ctx, command)
		}(command)
	}
	ready.Wait()
	close(start)
	consumers.Wait()
	close(results)

	var successfulConsumptions int
	var insufficientStockErrors int
	for err := range results {
		switch {
		case err == nil:
			successfulConsumptions++
		case errors.Is(err, domain.ErrInsufficientStock):
			insufficientStockErrors++
		default:
			t.Fatalf("Consume() error = %v, want nil or insufficient stock", err)
		}
	}
	if successfulConsumptions != 1 || insufficientStockErrors != 1 {
		t.Fatalf("Consume() results = %d success and %d insufficient stock, want 1 and 1", successfulConsumptions, insufficientStockErrors)
	}

	assertProductBalance(t, ctx, pool, productID, 0)
	movement := requireSingleStockMovement(t, ctx, pool, productID)
	assertStockMovement(t, movement, "OUT_INVOICE", 1, 0)
	if movement.referenceID != invoiceIDs[0] && movement.referenceID != invoiceIDs[1] {
		t.Fatalf("stock movement reference_id = %q, want one of the competing invoice IDs", movement.referenceID)
	}
}

func TestStockRepositoryConsumeSameRequestTwice(t *testing.T) {
	pool := newInventoryIntegrationPool(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	productID := platform.UUIDGenerator{}.New()
	invoiceID := platform.UUIDGenerator{}.New()
	idempotencyKey := platform.UUIDGenerator{}.New()
	registerStockTestCleanup(t, pool, productID, idempotencyKey)
	seedProduct(t, ctx, pool, productID, 2)

	consumeStock := application.NewConsumeStock(NewStockRepository(pool))
	command := newConsumeStockCommand(idempotencyKey, invoiceID, productID, 1)
	if err := consumeStock.Execute(ctx, command); err != nil {
		t.Fatalf("first Consume() error = %v, want nil", err)
	}
	if err := consumeStock.Execute(ctx, command); err != nil {
		t.Fatalf("second Consume() error = %v, want nil", err)
	}

	assertProductBalance(t, ctx, pool, productID, 1)
	movement := requireSingleStockMovement(t, ctx, pool, productID)
	assertStockMovement(t, movement, "OUT_INVOICE", 1, 1)
	if movement.referenceID != invoiceID {
		t.Fatalf("stock movement reference_id = %q, want %q", movement.referenceID, invoiceID)
	}
	assertConsumptionStatus(t, ctx, pool, idempotencyKey, "CONSUMED")
}

func TestStockRepositoryRejectsIdempotencyKeyWithDifferentContent(t *testing.T) {
	pool := newInventoryIntegrationPool(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	productID := platform.UUIDGenerator{}.New()
	invoiceID := platform.UUIDGenerator{}.New()
	idempotencyKey := platform.UUIDGenerator{}.New()
	registerStockTestCleanup(t, pool, productID, idempotencyKey)
	seedProduct(t, ctx, pool, productID, 3)

	consumeStock := application.NewConsumeStock(NewStockRepository(pool))
	if err := consumeStock.Execute(ctx, newConsumeStockCommand(idempotencyKey, invoiceID, productID, 1)); err != nil {
		t.Fatalf("first Consume() error = %v, want nil", err)
	}
	err := consumeStock.Execute(ctx, newConsumeStockCommand(idempotencyKey, invoiceID, productID, 2))
	if !errors.Is(err, application.ErrIdempotencyConflict) {
		t.Fatalf("second Consume() error = %v, want %v", err, application.ErrIdempotencyConflict)
	}

	assertProductBalance(t, ctx, pool, productID, 2)
	movement := requireSingleStockMovement(t, ctx, pool, productID)
	assertStockMovement(t, movement, "OUT_INVOICE", 1, 2)
	if movement.referenceID != invoiceID {
		t.Fatalf("stock movement reference_id = %q, want %q", movement.referenceID, invoiceID)
	}
}

func newInventoryIntegrationPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	databaseURL := os.Getenv(inventoryTestDatabaseURL)
	if databaseURL == "" {
		t.Skip(inventoryTestDatabaseURL + " is not configured")
	}

	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		t.Fatalf("parse %s: %v", inventoryTestDatabaseURL, err)
	}
	if config.MaxConns < 2 {
		config.MaxConns = 2
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatalf("connect to inventory test database: %v", err)
	}
	t.Cleanup(pool.Close)
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping inventory test database: %v", err)
	}
	return pool
}

func registerStockTestCleanup(t *testing.T, pool *pgxpool.Pool, productID string, idempotencyKeys ...string) {
	t.Helper()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		for _, idempotencyKey := range idempotencyKeys {
			if _, err := pool.Exec(ctx, `DELETE FROM stock_consumptions WHERE idempotency_key = $1`, idempotencyKey); err != nil {
				t.Errorf("clean stock consumption %q: %v", idempotencyKey, err)
			}
		}
		if _, err := pool.Exec(ctx, `DELETE FROM stock_movements WHERE product_id = $1`, productID); err != nil {
			t.Errorf("clean stock movements for product %q: %v", productID, err)
		}
		if _, err := pool.Exec(ctx, `DELETE FROM products WHERE id = $1`, productID); err != nil {
			t.Errorf("clean product %q: %v", productID, err)
		}
	})
}

func seedProduct(t *testing.T, ctx context.Context, pool *pgxpool.Pool, productID string, balance int64) {
	t.Helper()
	_, err := pool.Exec(ctx, `
		INSERT INTO products (id, code, description, balance)
		VALUES ($1, $2, 'Stock repository integration test', $3)`,
		productID, "integration-"+productID, balance,
	)
	if err != nil {
		t.Fatalf("seed product: %v", err)
	}
}

func newConsumeStockCommand(idempotencyKey, invoiceID, productID string, quantity int64) application.ConsumeStockCommand {
	return application.ConsumeStockCommand{
		IdempotencyKey: idempotencyKey,
		InvoiceID:      invoiceID,
		Items: []application.ConsumeStockItem{
			{ProductID: productID, Quantity: quantity},
		},
	}
}

func assertProductBalance(t *testing.T, ctx context.Context, pool *pgxpool.Pool, productID string, want int64) {
	t.Helper()
	var got int64
	if err := pool.QueryRow(ctx, `SELECT balance FROM products WHERE id = $1`, productID).Scan(&got); err != nil {
		t.Fatalf("query product balance: %v", err)
	}
	if got != want {
		t.Fatalf("product balance = %d, want %d", got, want)
	}
}

func requireSingleStockMovement(t *testing.T, ctx context.Context, pool *pgxpool.Pool, productID string) persistedStockMovement {
	t.Helper()
	rows, err := pool.Query(ctx, `
		SELECT movement_type, quantity, balance_after, reference_id::text
		FROM stock_movements
		WHERE product_id = $1`, productID)
	if err != nil {
		t.Fatalf("query stock movements: %v", err)
	}
	defer rows.Close()

	movements := make([]persistedStockMovement, 0, 1)
	for rows.Next() {
		var movement persistedStockMovement
		if err := rows.Scan(&movement.movementType, &movement.quantity, &movement.balanceAfter, &movement.referenceID); err != nil {
			t.Fatalf("scan stock movement: %v", err)
		}
		movements = append(movements, movement)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate stock movements: %v", err)
	}
	if len(movements) != 1 {
		t.Fatalf("stock movement count = %d, want 1", len(movements))
	}
	return movements[0]
}

func assertStockMovement(t *testing.T, movement persistedStockMovement, movementType string, quantity, balanceAfter int64) {
	t.Helper()
	if movement.movementType != movementType || movement.quantity != quantity || movement.balanceAfter != balanceAfter {
		t.Fatalf(
			"stock movement = %s/%d/%d, want %s/%d/%d",
			movement.movementType,
			movement.quantity,
			movement.balanceAfter,
			movementType,
			quantity,
			balanceAfter,
		)
	}
}

func assertConsumptionStatus(t *testing.T, ctx context.Context, pool *pgxpool.Pool, idempotencyKey, want string) {
	t.Helper()
	var got string
	if err := pool.QueryRow(ctx, `SELECT status FROM stock_consumptions WHERE idempotency_key = $1`, idempotencyKey).Scan(&got); err != nil {
		t.Fatalf("query stock consumption status: %v", err)
	}
	if got != want {
		t.Fatalf("stock consumption status = %q, want %q", got, want)
	}
}
