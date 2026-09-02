package observehttp

import (
	"context"
	"net/http"
	"sync/atomic"
	"time"

	"goark.dev/observe"
)

// ClientRequest 是客户端 HTTP 边界的稳定元数据。
type ClientRequest struct{ Method, Scheme, Host, Protocol string }
type ClientOperation struct {
	instrumenter *Instrumenter
	ctx          context.Context
	span         observe.Span
	method, host string
	start        time.Time
	ended        atomic.Bool
}

// StartClient 开始客户端 span，并把传播上下文注入请求头。
func (i *Instrumenter) StartClient(ctx context.Context, carrier observe.TextMapCarrier, request ClientRequest) (context.Context, *ClientOperation) {
	if ctx == nil {
		ctx = context.Background()
	}
	if i == nil {
		return ctx, &ClientOperation{ctx: ctx, span: observe.NoopSpan()}
	}
	method := normalizeMethod(request.Method)
	attrs := []observe.Attr{observe.String(AttrHTTPMethod, method), observe.String(AttrURLScheme, request.Scheme), observe.String(AttrServerAddress, request.Host), observe.String(AttrNetworkProtocol, request.Protocol)}
	ctx, span := i.tracer.Start(ctx, method, observe.WithSpanKind(observe.SpanKindClient), observe.WithSpanAttrs(attrs...))
	i.propagator.Inject(ctx, carrier)
	return ctx, &ClientOperation{instrumenter: i, ctx: ctx, span: span, method: method, host: request.Host, start: time.Now()}
}
func (o *ClientOperation) End(status int, err error) {
	if o == nil || !o.ended.CompareAndSwap(false, true) {
		return
	}
	if o.instrumenter == nil {
		o.span.End()
		return
	}
	result := outcome(status, err)
	attrs := []observe.Attr{observe.String(AttrHTTPMethod, o.method), observe.String(AttrServerAddress, o.host), observe.String(AttrHTTPStatusClass, statusClass(status)), observe.String(observe.AttrOutcome, result)}
	o.instrumenter.clientRequests.AddAttrs(o.ctx, 1, attrs)
	o.instrumenter.clientDuration.RecordAttrs(o.ctx, time.Since(o.start).Seconds(), attrs)
	o.span.SetAttrs(observe.Int(AttrHTTPStatusCode, status), observe.String(observe.AttrOutcome, result))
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
