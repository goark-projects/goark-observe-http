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

## 边界

`goark.dev/observe-http` 只观测 HTTP 流量。telemetry 导出由 `goark.dev/observe-exporter-otel`、`goark.dev/observe-exporter-prometheus` 或其他 exporter 模块负责。

## 许可证

Apache-2.0
