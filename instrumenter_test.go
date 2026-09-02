package observehttp_test

import (
	"context"
	"encoding/binary"
	"errors"
	"sync"
	"testing"

	"goark.dev/observe"
	observehttp "goark.dev/observe-http"
)

func TestServerAndClientEmitTracesMetricsAndPropagation(t *testing.T) {
	t.Parallel()
	provider := newTestProvider()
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
	provider.mu.Lock()
	defer provider.mu.Unlock()
	if len(provider.spans) != 2 {
		t.Fatalf("spans=%d,want 2", len(provider.spans))
	}
	if len(provider.metrics) < 5 {
		t.Fatalf("metric records=%d,want at least 5", len(provider.metrics))
	}
	if provider.spans[0].SpanContext().TraceID != provider.spans[1].SpanContext().TraceID {
		t.Fatal("client span is not correlated with server span")
	}
}

func TestUnsafeRouteFallsBackToUnknown(t *testing.T) {
	t.Parallel()
	provider := newTestProvider()
	instrumenter, _ := observehttp.New(provider)
	_, operation := instrumenter.StartServer(context.Background(), observehttp.HeaderCarrier{}, observehttp.ServerRequest{Method: "GET", Route: "/users/42?token=secret"})
	operation.End(200, nil)
	provider.mu.Lock()
	defer provider.mu.Unlock()
	if len(provider.spans) != 1 || provider.spans[0].name != "GET unknown" {
		t.Fatalf("spans = %#v", provider.spans)
	}
}

type testProvider struct {
	observe.Provider
	mu      sync.Mutex
	spans   []*testSpan
	metrics []string
	next    uint64
}

func newTestProvider() *testProvider { return &testProvider{Provider: observe.NoopProvider()} }
func (p *testProvider) Tracer(string, ...observe.ScopeOption) observe.Tracer {
	return testTracer{provider: p}
}
func (p *testProvider) Meter(string, ...observe.ScopeOption) observe.Meter {
	return &testMeter{Meter: observe.NoopMeter(), provider: p}
}
func (*testProvider) Propagator() observe.Propagator { return testPropagator{} }

type testTracer struct{ provider *testProvider }

func (t testTracer) Start(ctx context.Context, name string, options ...observe.SpanStartOption) (context.Context, observe.Span) {
	parent := observe.SpanContextFromContext(ctx)
	t.provider.mu.Lock()
	t.provider.next++
	next := t.provider.next
	t.provider.mu.Unlock()
	traceID := parent.TraceID
	if !traceID.IsValid() {
		binary.BigEndian.PutUint64(traceID[8:], 1)
	}
	var spanID observe.SpanID
	binary.BigEndian.PutUint64(spanID[:], next)
	span := &testSpan{provider: t.provider, name: name, context: observe.NewSpanContext(traceID, spanID, observe.TraceFlagsSampled, "", false)}
	return observe.ContextWithSpan(ctx, span), span
}

type testSpan struct {
	provider *testProvider
	name     string
	context  observe.SpanContext
	ended    bool
}

func (s *testSpan) SpanContext() observe.SpanContext   { return s.context }
func (s *testSpan) IsRecording() bool                  { return !s.ended }
func (s *testSpan) SetName(name string)                { s.name = name }
func (*testSpan) SetStatus(observe.StatusCode, string) {}
func (*testSpan) SetAttrs(...observe.Attr)             {}
func (*testSpan) AddEvent(string, ...observe.Attr)     {}
func (*testSpan) AddEventRecord(observe.SpanEvent)     {}
func (*testSpan) RecordError(error, ...observe.Attr)   {}
func (s *testSpan) End(...observe.SpanEndOption) {
	if s.ended {
		return
	}
	s.ended = true
	s.provider.mu.Lock()
	s.provider.spans = append(s.provider.spans, s)
	s.provider.mu.Unlock()
}

type testMeter struct {
	observe.Meter
	provider *testProvider
}

func (m *testMeter) Int64Counter(name string, _ ...observe.MetricOption) (observe.Int64Counter, error) {
	return testInt64Counter{provider: m.provider, name: name}, nil
}
func (m *testMeter) Float64Histogram(name string, _ ...observe.MetricOption) (observe.Float64Histogram, error) {
	return testFloat64Histogram{provider: m.provider, name: name}, nil
}
func (m *testMeter) Int64UpDownCounter(name string, _ ...observe.MetricOption) (observe.Int64UpDownCounter, error) {
	return testInt64Counter{provider: m.provider, name: name}, nil
}
func (m *testMeter) record(name string) {
	m.provider.mu.Lock()
	m.provider.metrics = append(m.provider.metrics, name)
	m.provider.mu.Unlock()
}

type testInt64Counter struct {
	provider *testProvider
	name     string
}

func (c testInt64Counter) Add(context.Context, int64, ...observe.Attr) {
	(&testMeter{provider: c.provider}).record(c.name)
}
func (c testInt64Counter) AddAttrs(context.Context, int64, []observe.Attr) {
	(&testMeter{provider: c.provider}).record(c.name)
}

type testFloat64Histogram struct {
	provider *testProvider
	name     string
}

func (h testFloat64Histogram) Record(context.Context, float64, ...observe.Attr) {
	(&testMeter{provider: h.provider}).record(h.name)
}
func (h testFloat64Histogram) RecordAttrs(context.Context, float64, []observe.Attr) {
	(&testMeter{provider: h.provider}).record(h.name)
}

type testPropagator struct{}

func (testPropagator) Inject(ctx context.Context, carrier observe.TextMapCarrier) {
	span := observe.SpanContextFromContext(ctx)
	if span.IsValid() {
		carrier.Set("traceparent", "00-"+span.TraceID.String()+"-"+span.SpanID.String()+"-01")
	}
}
func (testPropagator) Extract(ctx context.Context, _ observe.TextMapCarrier) context.Context {
	return ctx
}
func (testPropagator) Fields() []string { return []string{"traceparent"} }
