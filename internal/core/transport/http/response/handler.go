// Package core_http_response отвечает за унифицированную сериализацию JSON-ответов,
// сопоставление доменных ошибок с HTTP-кодами и перехват статус-кодов в middleware.
package core_http_response

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	core_errors "safeboard/internal/core/errors"
	core_logger "safeboard/internal/core/logger"

	"go.uber.org/zap"
)

// HTTPResponseHandler инкапсулирует логику записи успешных и ошибочных HTTP-ответов.
type HTTPResponseHandler struct {
	log *core_logger.Logger
	rw  http.ResponseWriter
}

// NewHTTPResponseHandler создаёт новый экземпляр обработчика HTTP-ответов.
func NewHTTPResponseHandler(
	log *core_logger.Logger,
	rw http.ResponseWriter,
) *HTTPResponseHandler {
	return &HTTPResponseHandler{
		log: log,
		rw:  rw,
	}
}

// JSONResponse сериализует responseBody в формат JSON и отправляет ответ с указанным HTTP статус-кодом.
func (h *HTTPResponseHandler) JSONResponse(
	responseBody any,
	statusCode int,
) {
	h.rw.Header().Set("Content-Type", "application/json")
	h.rw.WriteHeader(statusCode)

	if err := json.NewEncoder(h.rw).Encode(responseBody); err != nil {
		h.log.Error("write HTTP response", zap.Error(err))
	}
}

// ErrorResponse сопоставляет доменную ошибку с соответствующим HTTP статус-кодом (400, 404, 409, 500),
// логирует событие и отправляет стандартизированный JSON-ответ ErrorResponse.
func (h *HTTPResponseHandler) ErrorResponse(err error, msg string) {
	var (
		statusCode int
		logFunc    func(string, ...zap.Field)
	)
	switch {
	case errors.Is(err, core_errors.ErrInvalidArgument):
		statusCode = http.StatusBadRequest
		logFunc = h.log.Warn

	case errors.Is(err, core_errors.ErrNotFound):
		statusCode = http.StatusNotFound
		logFunc = h.log.Debug

	case errors.Is(err, core_errors.ErrConflict):
		statusCode = http.StatusConflict
		logFunc = h.log.Warn

	default:
		statusCode = http.StatusInternalServerError
		logFunc = h.log.Error
	}
	logFunc(msg, zap.Error(err))

	h.errorResponse(
		statusCode,
		err,
		msg,
	)
}

// PanicResponse логирует перехваченную панику и отправляет ответ 500 Internal Server Error.
func (h *HTTPResponseHandler) PanicResponse(p any, msg string) {
	statusCode := http.StatusInternalServerError
	err := fmt.Errorf("unexpected panic: %v", p)

	h.log.Error(msg, zap.Error(err))

	h.errorResponse(
		statusCode,
		err,
		msg,
	)
}

func (h *HTTPResponseHandler) errorResponse(
	statusCode int,
	err error,
	msg string,
) {
	details := err.Error()
	// Маскируем внутренние технические детали при 500 Internal Server Error для предотвращения утечки данных.
	if statusCode == http.StatusInternalServerError {
		details = "internal server error"
	}
	response := map[string]string{
		"message": msg,
		"details": details,
	}
	h.JSONResponse(response, statusCode)
}
