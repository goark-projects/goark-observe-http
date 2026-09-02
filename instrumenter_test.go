package observehttp_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"goark.dev/observe"
	observehttp "goark.dev/observe-http"
	observesdk "goark.dev/observe-sdk"
)

func TestServerAndClientEmitTracesMetricsAndPropagation(t *testing.T) {
	t.Parallel()
	exporter := &captureExporter{}
	provider, err := observesdk.NewProvider(observesdk.WithExporters(exporter))
	if err != nil {
		t.Fatalf("NewProvider: %v", err)
	}
	instrumenter, err := observehttp.New(provider)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	serverCtx, server := instrumenter.StartServer(t.Context(), observehttp.HeaderCarrier{}, observehttp.ServerRequest{Method: "get", Route: "/users/{id}", Scheme: "http", Host: "example.test", Protocol: "HTTP/1.1"})
	carrier := observehttp.HeaderCarrier{}
	_, client := instrumenter.StartClient(serverCtx, carrier, observehttp.ClientRequest{Method: "POST", Scheme: "https", Host: "downstream.test", Protocol: "HTTP/2"})
	if carrier.Get("traceparent") == "" {
		t.Fatal("traceparent was not injected")
	}
	client.End(503, errors.New("downstream unavailable"))
	server.End(200, nil)
	if err := provider.ForceFlush(t.Context()); err != nil {
		t.Fatalf("ForceFlush: %v", err)
	}
	exporter.mu.Lock()
	defer exporter.mu.Unlock()
	if len(exporter.spans) != 2 {
		t.Fatalf("spans=%d,want 2", len(exporter.spans))
	}
	if len(exporter.metrics) < 5 {
		t.Fatalf("metrics=%d,want at least 5", len(exporter.metrics))
	}
	if exporter.spans[0].SpanContext.TraceID != exporter.spans[1].SpanContext.TraceID {
		t.Fatal("client span is not correlated with server span")
	}
}

func TestUnsafeRouteFallsBackToUnknown(t *testing.T) {
	t.Parallel()
	exporter := &captureExporter{}
	provider, _ := observesdk.NewProvider(observesdk.WithExporters(exporter))
	instrumenter, _ := observehttp.New(provider)
	_, operation := instrumenter.StartServer(context.Background(), observehttp.HeaderCarrier{}, observehttp.ServerRequest{Method: "GET", Route: "/users/42?token=secret"})
	operation.End(200, nil)
	exporter.mu.Lock()
	defer exporter.mu.Unlock()
	if len(exporter.spans) != 1 {
		t.Fatalf("spans=%d", len(exporter.spans))
	}
	if exporter.spans[0].Name != "GET unknown" {
		t.Fatalf("span name=%q", exporter.spans[0].Name)
	}
}

type captureExporter struct {
	mu      sync.Mutex
	spans   []observe.SpanSnapshot
	metrics []observe.MetricData
}

func (*captureExporter) Descriptor() observe.ExporterDescriptor {
	return observe.ExporterDescriptor{Name: "capture-http", Signals: observe.SignalTraces | observe.SignalMetrics, Stability: observe.StabilityExperimental, Capabilities: observe.ExporterCapabilities{Push: true, CumulativeTemporality: true, Histogram: true}}
}
func (*captureExporter) ForceFlush(context.Context) error { return nil }
func (*captureExporter) Shutdown(context.Context) error   { return nil }
func (e *captureExporter) ExportSpans(_ context.Context, values []observe.SpanSnapshot) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, value := range values {
		e.spans = append(e.spans, value.Clone())
	}
	return nil
}
func (e *captureExporter) ExportMetrics(_ context.Context, values []observe.MetricData) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, value := range values {
		e.metrics = append(e.metrics, value.Clone())
	}
	return nil
}
