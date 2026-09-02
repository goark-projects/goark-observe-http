package observehttp

import "goark.dev/observe"

const (
	AttrHTTPMethod      observe.Key = "http.request.method"
	AttrHTTPRoute       observe.Key = "http.route"
	AttrHTTPStatusCode  observe.Key = "http.response.status_code"
	AttrHTTPStatusClass observe.Key = "http.response.status_class"
	AttrURLScheme       observe.Key = "url.scheme"
	AttrServerAddress   observe.Key = "server.address"
	AttrNetworkProtocol observe.Key = "network.protocol.version"
)

const UnknownRoute = "unknown"

const (
	MetricServerRequests = "http.server.requests"
	MetricServerDuration = "http.server.request.duration"
	MetricServerActive   = "http.server.active_requests"
	MetricClientRequests = "http.client.requests"
	MetricClientDuration = "http.client.request.duration"
)
