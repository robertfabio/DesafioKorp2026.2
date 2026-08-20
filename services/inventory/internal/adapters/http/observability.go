package http

import (
	"fmt"
	"log/slog"
	nethttp "net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/fabioroberto/nfzin/services/inventory/internal/platform"
)

const requestIDHeader = "X-Request-ID"

type requestIDGenerator interface {
	New() string
}

type Observability struct {
	logger  *slog.Logger
	ids     requestIDGenerator
	metrics *httpMetrics
}

func NewObservability(logger *slog.Logger, ids requestIDGenerator) *Observability {
	return &Observability{logger: logger, ids: ids, metrics: newHTTPMetrics()}
}

func (observability *Observability) Middleware(next nethttp.Handler) nethttp.Handler {
	return nethttp.HandlerFunc(func(response nethttp.ResponseWriter, request *nethttp.Request) {
		startedAt := time.Now()
		requestID := request.Header.Get(requestIDHeader)
		if !validRequestID(requestID) {
			requestID = observability.ids.New()
		}
		response.Header().Set(requestIDHeader, requestID)
		request = request.WithContext(platform.ContextWithRequestID(request.Context(), requestID))
		observedResponse := &statusResponseWriter{ResponseWriter: response, status: nethttp.StatusOK}

		next.ServeHTTP(observedResponse, request)

		duration := time.Since(startedAt)
		route := boundedRoute(request.Pattern)
		observability.metrics.observe(request.Method, route, observedResponse.status, duration)
		observability.logger.InfoContext(request.Context(), "http request",
			"request_id", requestID,
			"method", request.Method,
			"route", route,
			"status", observedResponse.status,
			"duration_ms", float64(duration.Microseconds())/1000,
		)
	})
}

func (observability *Observability) Metrics(response nethttp.ResponseWriter, _ *nethttp.Request) {
	response.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	_, _ = response.Write([]byte(observability.metrics.render()))
}

type statusResponseWriter struct {
	nethttp.ResponseWriter
	status      int
	wroteHeader bool
}

func (response *statusResponseWriter) WriteHeader(status int) {
	if response.wroteHeader {
		return
	}
	response.status = status
	response.wroteHeader = true
	response.ResponseWriter.WriteHeader(status)
}

func (response *statusResponseWriter) Write(body []byte) (int, error) {
	if !response.wroteHeader {
		response.WriteHeader(nethttp.StatusOK)
	}
	return response.ResponseWriter.Write(body)
}

func (response *statusResponseWriter) Unwrap() nethttp.ResponseWriter {
	return response.ResponseWriter
}

type metricLabels struct {
	method string
	route  string
	status int
}

type metricValue struct {
	count       uint64
	durationSum float64
}

type httpMetrics struct {
	mutex  sync.RWMutex
	values map[metricLabels]metricValue
}

func newHTTPMetrics() *httpMetrics {
	return &httpMetrics{values: make(map[metricLabels]metricValue)}
}

func (metrics *httpMetrics) observe(method, route string, status int, duration time.Duration) {
	labels := metricLabels{method: boundedMethod(method), route: route, status: status}
	metrics.mutex.Lock()
	value := metrics.values[labels]
	value.count++
	value.durationSum += duration.Seconds()
	metrics.values[labels] = value
	metrics.mutex.Unlock()
}

func (metrics *httpMetrics) render() string {
	metrics.mutex.RLock()
	labels := make([]metricLabels, 0, len(metrics.values))
	values := make(map[metricLabels]metricValue, len(metrics.values))
	for key, value := range metrics.values {
		labels = append(labels, key)
		values[key] = value
	}
	metrics.mutex.RUnlock()

	sort.Slice(labels, func(left, right int) bool {
		leftKey := labels[left]
		rightKey := labels[right]
		if leftKey.route != rightKey.route {
			return leftKey.route < rightKey.route
		}
		if leftKey.method != rightKey.method {
			return leftKey.method < rightKey.method
		}
		return leftKey.status < rightKey.status
	})

	var output strings.Builder
	output.WriteString("# HELP http_server_requests_total Total de requisicoes HTTP processadas.\n")
	output.WriteString("# TYPE http_server_requests_total counter\n")
	for _, key := range labels {
		writeMetric(&output, "http_server_requests_total", key, strconv.FormatUint(values[key].count, 10))
	}
	output.WriteString("# HELP http_server_request_duration_seconds Duracao das requisicoes HTTP em segundos.\n")
	output.WriteString("# TYPE http_server_request_duration_seconds summary\n")
	for _, key := range labels {
		value := values[key]
		writeMetric(&output, "http_server_request_duration_seconds_count", key, strconv.FormatUint(value.count, 10))
		writeMetric(&output, "http_server_request_duration_seconds_sum", key, strconv.FormatFloat(value.durationSum, 'f', 9, 64))
	}
	return output.String()
}

func writeMetric(output *strings.Builder, name string, labels metricLabels, value string) {
	_, _ = fmt.Fprintf(output, "%s{method=\"%s\",route=\"%s\",status=\"%d\"} %s\n",
		name, prometheusLabel(labels.method), prometheusLabel(labels.route), labels.status, value)
}

func boundedMethod(method string) string {
	switch method {
	case nethttp.MethodConnect, nethttp.MethodDelete, nethttp.MethodGet, nethttp.MethodHead,
		nethttp.MethodOptions, nethttp.MethodPatch, nethttp.MethodPost, nethttp.MethodPut, nethttp.MethodTrace:
		return method
	default:
		return "OTHER"
	}
}

func boundedRoute(pattern string) string {
	if pattern == "" {
		return "unmatched"
	}
	return pattern
}

func validRequestID(value string) bool {
	if len(value) == 0 || len(value) > 128 {
		return false
	}
	for _, character := range value {
		if character >= 'a' && character <= 'z' ||
			character >= 'A' && character <= 'Z' ||
			character >= '0' && character <= '9' ||
			strings.ContainsRune("-_.:", character) {
			continue
		}
		return false
	}
	return true
}

func prometheusLabel(value string) string {
	return strings.NewReplacer("\\", "\\\\", "\n", "\\n", "\"", "\\\"").Replace(value)
}
