package observehttp

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"goark.dev/observe"
)

// ServerRequest 是服务端 HTTP 边界的低基数元数据。
type ServerRequest struct{ Method, Route, Scheme, Host, Protocol string }

// ServerOperation 保存一次服务端请求的观测状态。
type ServerOperation struct {
	instrumenter  *Instrumenter
	ctx           context.Context
	span          observe.Span
	method, route string
	start         time.Time
	ended         atomic.Bool
}

// StartServer 提取远端上下文并开始服务端 span 和 active request 指标。
func (i *Instrumenter) StartServer(ctx context.Context, carrier observe.TextMapCarrier, request ServerRequest) (context.Context, *ServerOperation) {
	if ctx == nil {
		ctx = context.Background()
	}
	if i == nil {
		return ctx, &ServerOperation{ctx: ctx, span: observe.NoopSpan()}
	}
	ctx = i.propagator.Extract(ctx, carrier)
	method := normalizeMethod(request.Method)
	route := normalizeRoute(request.Route)
	attrs := []observe.Attr{observe.String(AttrHTTPMethod, method), observe.String(AttrHTTPRoute, route), observe.String(AttrURLScheme, request.Scheme), observe.String(AttrServerAddress, request.Host), observe.String(AttrNetworkProtocol, request.Protocol)}
	ctx, span := i.tracer.Start(ctx, method+" "+route, observe.WithSpanKind(observe.SpanKindServer), observe.WithSpanAttrs(attrs...))
	i.serverActive.Add(ctx, 1, observe.String(AttrHTTPMethod, method), observe.String(AttrHTTPRoute, route))
	return ctx, &ServerOperation{instrumenter: i, ctx: ctx, span: span, method: method, route: route, start: time.Now()}
}

// End 完成服务端 span 并记录 RED 指标；重复调用无操作。
func (o *ServerOperation) End(status int, err error) {
	if o == nil || !o.ended.CompareAndSwap(false, true) {
		return
	}
	if o.instrumenter == nil {
		o.span.End()
		return
	}
	outcome := outcome(status, err)
	class := statusClass(status)
	attrs := []observe.Attr{observe.String(AttrHTTPMethod, o.method), observe.String(AttrHTTPRoute, o.route), observe.String(AttrHTTPStatusClass, class), observe.String(observe.AttrOutcome, outcome)}
	o.instrumenter.serverActive.Add(o.ctx, -1, attrs[:2]...)
	o.instrumenter.serverRequests.AddAttrs(o.ctx, 1, attrs)
	o.instrumenter.serverDuration.RecordAttrs(o.ctx, time.Since(o.start).Seconds(), attrs)
	o.span.SetAttrs(observe.Int(AttrHTTPStatusCode, status), observe.String(observe.AttrOutcome, outcome))
	if err != nil {
		o.span.RecordError(err)
		o.span.SetStatus(observe.StatusError, err.Error())
	} else if status >= 500 {
		o.span.SetStatus(observe.StatusError, http.StatusText(status))
	} else {
		o.span.SetStatus(observe.StatusOK, "")
	}
	o.span.End()
}

func normalizeMethod(method string) string {
	method = strings.ToUpper(strings.TrimSpace(method))
	if method == "" {
		return "UNKNOWN"
	}
	return method
}
func normalizeRoute(route string) string {
	route = strings.TrimSpace(route)
	if route == "" || strings.ContainsAny(route, "?#") {
		return UnknownRoute
	}
	return route
}
func statusClass(status int) string {
	if status < 100 || status > 599 {
		return "unknown"
	}
	return string(rune('0'+status/100)) + "xx"
}
func outcome(status int, err error) string {
	if errors.Is(err, context.Canceled) {
		return observe.OutcomeCanceled
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return observe.OutcomeTimeout
	}
	if err != nil || status >= 500 || status <= 0 {
		return observe.OutcomeError
	}
	return observe.OutcomeOK
}
