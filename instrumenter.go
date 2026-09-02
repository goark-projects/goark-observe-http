package observehttp

import (
	"fmt"

	"goark.dev/observe"
)

const scopeName = "goark.dev/observe-http"

// Instrumenter 统一持有 HTTP trace、metric 和传播组件。
type Instrumenter struct {
	tracer         observe.Tracer
	propagator     observe.Propagator
	serverRequests observe.Int64Counter
	serverDuration observe.Float64Histogram
	serverActive   observe.Int64UpDownCounter
	clientRequests observe.Int64Counter
	clientDuration observe.Float64Histogram
}

// New 创建 HTTP instrumenter，并在初始化阶段校验全部指标描述。
func New(provider observe.Provider) (*Instrumenter, error) {
	if provider == nil {
		provider = observe.NoopProvider()
	}
	meter := provider.Meter(scopeName)
	serverKeys := []observe.Key{AttrHTTPMethod, AttrHTTPRoute, AttrHTTPStatusClass, observe.AttrOutcome}
	serverRequests, err := meter.Int64Counter(MetricServerRequests, observe.WithDescription("Completed HTTP server requests"), observe.WithUnit(observe.UnitCount), observe.WithAttributeKeys(serverKeys...))
	if err != nil {
		return nil, fmt.Errorf("observe-http: create server request counter: %w", err)
	}
	serverDuration, err := meter.Float64Histogram(MetricServerDuration, observe.WithDescription("HTTP server request duration"), observe.WithUnit(observe.UnitSeconds), observe.WithAttributeKeys(serverKeys...), observe.WithExplicitBounds(.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10))
	if err != nil {
		return nil, fmt.Errorf("observe-http: create server duration histogram: %w", err)
	}
	serverActive, err := meter.Int64UpDownCounter(MetricServerActive, observe.WithDescription("Active HTTP server requests"), observe.WithUnit(observe.UnitCount), observe.WithAttributeKeys(AttrHTTPMethod, AttrHTTPRoute))
	if err != nil {
		return nil, fmt.Errorf("observe-http: create active request counter: %w", err)
	}
	clientKeys := []observe.Key{AttrHTTPMethod, AttrServerAddress, AttrHTTPStatusClass, observe.AttrOutcome}
	clientRequests, err := meter.Int64Counter(MetricClientRequests, observe.WithDescription("Completed HTTP client requests"), observe.WithUnit(observe.UnitCount), observe.WithAttributeKeys(clientKeys...))
	if err != nil {
		return nil, fmt.Errorf("observe-http: create client request counter: %w", err)
	}
	clientDuration, err := meter.Float64Histogram(MetricClientDuration, observe.WithDescription("HTTP client request duration"), observe.WithUnit(observe.UnitSeconds), observe.WithAttributeKeys(clientKeys...), observe.WithExplicitBounds(.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10))
	if err != nil {
		return nil, fmt.Errorf("observe-http: create client duration histogram: %w", err)
	}
	return &Instrumenter{tracer: provider.Tracer(scopeName), propagator: provider.Propagator(), serverRequests: serverRequests, serverDuration: serverDuration, serverActive: serverActive, clientRequests: clientRequests, clientDuration: clientDuration}, nil
}
