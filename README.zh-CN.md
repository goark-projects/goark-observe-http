# Goark Observe HTTP

`goark.dev/observe-http` 为 Goark 应用提供 HTTP 服务端和客户端观测实现。

本仓库把 HTTP 请求、响应和调用边界转换为 Goark 统一观测信号。它负责生成信号，不负责导出 telemetry。

## 模块路径

```bash
go get goark.dev/observe-http
```

GitHub 仓库：

```text
github.com/goark-projects/goark-observe-http
```

## 职责

- 观测 HTTP 服务端 middleware 与客户端 round trip。
- 通过 header 传播 trace 和 correlation 上下文。
- 输出 RED 指标：请求速率、错误数量和耗时直方图。
- 使用 route template 与状态码分组，避免 raw URL 和无界 label。

## API

```go
instrumenter, err := observehttp.New(provider)
ctx, operation := instrumenter.StartServer(ctx, headers, observehttp.ServerRequest{
    Method: request.Method,
    Route:  "/users/{id}",
    Scheme: "https",
    Host:   request.Host,
})
defer operation.End(statusCode, handlerErr)
```

客户端适配使用 `StartClient` 和 `ClientOperation.End`。`HeaderCarrier` 把 `http.Header` 适配为上下文传播载体。instrumenter 产生请求计数、耗时直方图、活跃请求数、server/client span、状态分组、结果和 W3C 上下文传播。

## 基数约束

`ServerRequest.Route` 必须是注册路由模板，不能传入原始请求路径。空路由或包含 query、fragment 分隔符的值统一变为 `unknown`。指标标签排除完整 URL、请求 ID、远端地址和完整错误消息。no-op Provider 不记录 telemetry，且不改变 HTTP 行为。

## 边界

`goark.dev/observe-http` 只观测 HTTP 流量。telemetry 导出由 `goark.dev/observe-exporter-otel`、`goark.dev/observe-exporter-prometheus` 或其他 exporter 模块负责。

## 许可证

Apache-2.0
