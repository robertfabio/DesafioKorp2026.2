package http

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	nethttp "net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/fabioroberto/nfzin/services/inventory/internal/platform"
)

type fixedRequestIDGenerator struct {
	value string
}

func (generator fixedRequestIDGenerator) New() string { return generator.value }

func TestObservabilityUsesRequestIDAndBoundedRoute(t *testing.T) {
	var logs bytes.Buffer
	observability := NewObservability(
		slog.New(slog.NewJSONHandler(&logs, nil)),
		fixedRequestIDGenerator{value: "generated-id"},
	)
	mux := nethttp.NewServeMux()
	mux.HandleFunc("POST /resources/{id}", func(response nethttp.ResponseWriter, request *nethttp.Request) {
		if requestID := platform.RequestIDFromContext(request.Context()); requestID != "request-123" {
			t.Fatalf("request ID in context = %q", requestID)
		}
		response.WriteHeader(nethttp.StatusCreated)
	})

	request := httptest.NewRequest(nethttp.MethodPost, "/resources/dynamic-id", nil)
	request.Header.Set("X-Request-ID", "request-123")
	response := httptest.NewRecorder()
	observability.Middleware(mux).ServeHTTP(response, request)

	if response.Header().Get("X-Request-ID") != "request-123" {
		t.Fatalf("X-Request-ID = %q", response.Header().Get("X-Request-ID"))
	}
	logEntry := logs.String()
	for _, value := range []string{`"request_id":"request-123"`, `"method":"POST"`, `"route":"POST /resources/{id}"`, `"status":201`, `"duration_ms":`} {
		if !strings.Contains(logEntry, value) {
			t.Fatalf("log = %q, want %q", logEntry, value)
		}
	}
	if strings.Contains(logEntry, "dynamic-id") {
		t.Fatalf("log contains dynamic URL: %q", logEntry)
	}

	metricsResponse := httptest.NewRecorder()
	observability.Metrics(metricsResponse, httptest.NewRequest(nethttp.MethodGet, "/metrics", nil))
	metrics := metricsResponse.Body.String()
	if contentType := metricsResponse.Header().Get("Content-Type"); contentType != "text/plain; version=0.0.4; charset=utf-8" {
		t.Fatalf("Content-Type = %q", contentType)
	}
	for _, value := range []string{
		`http_server_requests_total{method="POST",route="POST /resources/{id}",status="201"} 1`,
		`http_server_request_duration_seconds_count{method="POST",route="POST /resources/{id}",status="201"} 1`,
		`http_server_request_duration_seconds_sum{method="POST",route="POST /resources/{id}",status="201"}`,
	} {
		if !strings.Contains(metrics, value) {
			t.Fatalf("metrics = %q, want %q", metrics, value)
		}
	}
	if strings.Contains(metrics, "dynamic-id") {
		t.Fatalf("metrics contain dynamic URL: %q", metrics)
	}
}

func TestObservabilityGeneratesRequestIDWhenIncomingValueIsMissingOrInvalid(t *testing.T) {
	for _, incoming := range []string{"", "invalid request id"} {
		t.Run(strconv.Quote(incoming), func(t *testing.T) {
			observability := NewObservability(
				slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)),
				fixedRequestIDGenerator{value: "generated-id"},
			)
			var contextRequestID string
			handler := nethttp.HandlerFunc(func(response nethttp.ResponseWriter, request *nethttp.Request) {
				contextRequestID = platform.RequestIDFromContext(request.Context())
				_, _ = response.Write([]byte("ok"))
			})
			request := httptest.NewRequest(nethttp.MethodGet, "/", nil)
			if incoming != "" {
				request.Header.Set("X-Request-ID", incoming)
			}
			response := httptest.NewRecorder()

			observability.Middleware(handler).ServeHTTP(response, request)

			if response.Header().Get("X-Request-ID") != "generated-id" {
				t.Fatalf("X-Request-ID = %q", response.Header().Get("X-Request-ID"))
			}
			if contextRequestID != "generated-id" {
				t.Fatalf("request ID in context = %q", contextRequestID)
			}
		})
	}
}

func TestObservabilityMetricsAreSafeUnderConcurrency(t *testing.T) {
	const requestCount = 200
	observability := NewObservability(
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		fixedRequestIDGenerator{value: "generated-id"},
	)
	mux := nethttp.NewServeMux()
	mux.HandleFunc("GET /resources/{id}", func(response nethttp.ResponseWriter, _ *nethttp.Request) {
		response.WriteHeader(nethttp.StatusNoContent)
	})
	handler := observability.Middleware(mux)

	var waitGroup sync.WaitGroup
	for index := 0; index < requestCount; index++ {
		waitGroup.Add(1)
		go func() {
			defer waitGroup.Done()
			handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(nethttp.MethodGet, "/resources/one", nil))
		}()
	}
	waitGroup.Wait()

	response := httptest.NewRecorder()
	observability.Metrics(response, httptest.NewRequestWithContext(context.Background(), nethttp.MethodGet, "/metrics", nil))
	want := `http_server_requests_total{method="GET",route="GET /resources/{id}",status="204"} ` + strconv.Itoa(requestCount)
	if !strings.Contains(response.Body.String(), want) {
		t.Fatalf("metrics = %q, want %q", response.Body.String(), want)
	}
}
