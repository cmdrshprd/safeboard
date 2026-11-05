package threats_transport_http

import (
	"net/http"
	core_logger "safeboard/internal/core/logger"
	core_http_response "safeboard/internal/core/transport/http/response"
)

// GetInfoByMd5 обрабатывает запрос GET /info/{md5} и возвращает полную информацию об угрозе по её MD5-хешу.
func (h *ThreatsHTTPHandler) GetInfoByMd5(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	log.Debug("invoke GetInfoByMd5 handler")

	md5 := r.PathValue("md5")

	threatDomain, err := h.threatsService.GetThreat(ctx, md5)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get threat")
		return
	}

	response := dtoFromDomain(threatDomain)
	responseHandler.JSONResponse(response, http.StatusOK)
}
