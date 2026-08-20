package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	httpadapter "github.com/fabioroberto/nfzin/services/inventory/internal/adapters/http"
	"github.com/fabioroberto/nfzin/services/inventory/internal/adapters/postgres"
	"github.com/fabioroberto/nfzin/services/inventory/internal/application"
	"github.com/fabioroberto/nfzin/services/inventory/internal/platform"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", "inventory")
	if err := run(logger); err != nil {
		logger.Error("inventory stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return errors.New("DATABASE_URL is required")
	}
	address := os.Getenv("HTTP_ADDR")
	if address == "" {
		address = ":8081"
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		return err
	}

	repository := postgres.NewProductRepository(pool)
	createProduct := application.NewCreateProduct(repository, platform.UUIDGenerator{}, platform.SystemClock{})
	productHandler := httpadapter.NewProductHandler(createProduct)
	productQueryHandler := httpadapter.NewProductQueryHandler(application.NewListProducts(repository), application.NewGetProduct(repository))
	stockMovementQueryHandler := httpadapter.NewStockMovementQueryHandler(
		application.NewListStockMovements(postgres.NewStockMovementRepository(pool)),
	)
	stockConsumptionHandler := httpadapter.NewStockConsumptionHandler(application.NewConsumeStock(postgres.NewStockRepository(pool)))
	observability := httpadapter.NewObservability(logger, platform.UUIDGenerator{})

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", func(response http.ResponseWriter, _ *http.Request) {
		response.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /health/ready", func(response http.ResponseWriter, request *http.Request) {
		if err := pool.Ping(request.Context()); err != nil {
			http.Error(response, http.StatusText(http.StatusServiceUnavailable), http.StatusServiceUnavailable)
			return
		}
		response.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /api/v1/products", productHandler.Create)
	mux.HandleFunc("GET /api/v1/products", productQueryHandler.List)
	mux.HandleFunc("GET /api/v1/products/{id}", productQueryHandler.Get)
	mux.HandleFunc("GET /api/v1/products/{id}/movements", stockMovementQueryHandler.List)
	mux.HandleFunc("POST /api/v1/stock-consumptions", stockConsumptionHandler.Create)
	mux.HandleFunc("GET /metrics", observability.Metrics)

	server := &http.Server{
		Addr:              address,
		Handler:           observability.Middleware(mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErrors := make(chan error, 1)
	go func() {
		logger.Info("inventory started", "address", address)
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	case err := <-serverErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}
