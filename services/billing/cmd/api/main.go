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

	httpadapter "github.com/fabioroberto/nfzin/services/billing/internal/adapters/http"
	"github.com/fabioroberto/nfzin/services/billing/internal/adapters/inventory"
	"github.com/fabioroberto/nfzin/services/billing/internal/adapters/postgres"
	"github.com/fabioroberto/nfzin/services/billing/internal/application"
	"github.com/fabioroberto/nfzin/services/billing/internal/platform"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", "billing")
	if err := run(logger); err != nil {
		logger.Error("billing stopped", "error", err)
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
		address = ":8082"
	}
	inventoryURL := os.Getenv("INVENTORY_URL")
	if inventoryURL == "" {
		return errors.New("INVENTORY_URL is required")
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

	repository := postgres.NewInvoiceRepository(pool)
	inventoryClient, err := inventory.NewClient(inventoryURL, &http.Client{Timeout: 3 * time.Second})
	if err != nil {
		return err
	}
	handler := httpadapter.NewInvoiceHandler(
		application.NewCreateInvoice(repository, platform.UUIDGenerator{}),
		application.NewAddInvoiceItem(repository, inventoryClient),
		application.NewCloseInvoice(repository, inventoryClient),
	)
	queryHandler := httpadapter.NewInvoiceQueryHandler(
		application.NewListInvoices(repository),
		application.NewGetInvoice(repository),
	)
	observability := httpadapter.NewObservability(logger, platform.UUIDGenerator{})
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", func(response http.ResponseWriter, _ *http.Request) { response.WriteHeader(http.StatusNoContent) })
	mux.HandleFunc("GET /health/ready", func(response http.ResponseWriter, request *http.Request) {
		if err := pool.Ping(request.Context()); err != nil {
			http.Error(response, http.StatusText(http.StatusServiceUnavailable), http.StatusServiceUnavailable)
			return
		}
		response.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /api/v1/invoices", handler.Create)
	mux.HandleFunc("GET /api/v1/invoices", queryHandler.List)
	mux.HandleFunc("GET /api/v1/invoices/{id}", queryHandler.Get)
	mux.HandleFunc("POST /api/v1/invoices/{id}/items", handler.AddItem)
	mux.HandleFunc("POST /api/v1/invoices/{id}/close", handler.Close)
	mux.HandleFunc("GET /metrics", observability.Metrics)

	server := &http.Server{Addr: address, Handler: observability.Middleware(mux), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	errorsChannel := make(chan error, 1)
	go func() {
		logger.Info("billing started", "address", address)
		errorsChannel <- server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	case err := <-errorsChannel:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}
