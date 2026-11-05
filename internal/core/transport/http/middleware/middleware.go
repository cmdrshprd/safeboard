// Package core_http_middleware предоставляет переиспользуемые HTTP middleware
// для трассировки запросов, внедрения логгера, генерации Request-ID и перехвата паник.
package core_http_middleware

import "net/http"

// Middleware представляет функцию-обёртку над http.Handler.
type Middleware func(http.Handler) http.Handler

// ChainMiddleware последовательно оборачивает базовый http.Handler цепочкой переданных middleware.
func ChainMiddleware(
	h http.Handler,
	m ...Middleware,
) http.Handler {
	if len(m) == 0 {
		return h
	}
	for i := len(m) - 1; i >= 0; i-- {
		h = m[i](h)
	}
	return h
}
