package core_http_response

import "net/http"

var (
	// StatusCodeUninitialized обозначает состояние ResponseWriter до вызова WriteHeader.
	StatusCodeUninitialized = -1
)

// ResponseWriter является декоратором над http.ResponseWriter, сохраняющим записанный HTTP статус-код
// для последующего логирования и сбора метрик в middleware.
type ResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

// NewResponseWriter оборачивает стандартный http.ResponseWriter в декоратор ResponseWriter.
func NewResponseWriter(w http.ResponseWriter) *ResponseWriter {
	return &ResponseWriter{
		ResponseWriter: w,
		statusCode:     StatusCodeUninitialized,
	}
}

// WriteHeader отправляет HTTP-заголовок с кодом состояния и сохраняет его внутри структуры.
func (rw *ResponseWriter) WriteHeader(statusCode int) {
	rw.ResponseWriter.WriteHeader(statusCode)
	rw.statusCode = statusCode
}

// GetStatusCodeOrPanic возвращает записанный HTTP статус-код или вызывает панику, если статус не был установлен.
func (rw *ResponseWriter) GetStatusCodeOrPanic() int {
	if rw.statusCode == StatusCodeUninitialized {
		panic("no status code set")
	}
	return rw.statusCode
}
