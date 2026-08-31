# Goark Observe HTTP

[中文说明](README.zh-CN.md)

`goark.dev/observe-http` provides HTTP server and client instrumentation for Goark applications.

This repository adapts HTTP request and response boundaries into Goark observability signals. It is focused on signal generation, not telemetry export.

## Module

```bash
go get goark.dev/observe-http
```

GitHub repository:

```text
github.com/goark-projects/goark-observe-http
```

## Scope

- Instrument HTTP server middleware and client round trips.
- Propagate trace and correlation context through headers.
- Emit RED metrics: request rate, error count, and latency histograms.
- Use route templates and status classes instead of raw URLs or unbounded labels.

## Boundary

`goark.dev/observe-http` observes HTTP traffic. Exporting telemetry is handled by `goark.dev/observe-exporter-otel`, `goark.dev/observe-exporter-prometheus`, or other exporter modules.

## License

Apache-2.0
