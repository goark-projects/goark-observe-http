// Package observehttp 实现 HTTP 服务端和客户端的可观测接入。
//
// 本包负责处理请求上下文传播、HTTP 边界 span 和 RED 指标，
// 不负责把观测信号导出到具体后端。
package observehttp
