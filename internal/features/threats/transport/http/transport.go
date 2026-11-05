// Package threats_transport_http реализует HTTP-обработчики и DTO для REST API обмена информацией об угрозах.
package threats_transport_http

import (
	"context"
	"net/http"
	"safeboard/internal/core/domain"
	core_http_server "safeboard/internal/core/transport/http/server"
)

// ThreatsHTTPHandler обрабатывает входящие HTTP-запросы к эндпоинтам /info и /info/{md5}.
type ThreatsHTTPHandler struct {
	threatsService ThreatsService
}

// ThreatsService описывает интерфейс бизнес-логики, вызываемый HTTP-обработчиками.
type ThreatsService interface {
	CreateThreat(
		ctx context.Context,
		threat domain.Threat,
	) (domain.Threat, error)
	GetThreat(
		ctx context.Context,
		md5 string,
	) (domain.Threat, error)
	UpdateThreat(
		ctx context.Context,
		threat domain.Threat,
	) (domain.Threat, error)
}

// NewThreatsHTTPHandler создаёт новый экземпляр HTTP-обработчика угроз.
func NewThreatsHTTPHandler(
	threatsService ThreatsService,
) *ThreatsHTTPHandler {
	return &ThreatsHTTPHandler{
		threatsService: threatsService,
	}
}

// Routes возвращает список HTTP-маршрутов фичи threats согласно OpenAPI-спецификации.
func (h *ThreatsHTTPHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		core_http_server.NewRoute(http.MethodPost, "/info", h.CreateThreat),
		core_http_server.NewRoute(http.MethodGet, "/info/{md5}", h.GetInfoByMd5),
		core_http_server.NewRoute(http.MethodPut, "/info/{md5}", h.UpdateThreat),
	}
}
