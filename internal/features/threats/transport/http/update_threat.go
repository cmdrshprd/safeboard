package threats_transport_http

import (
	"net/http"
	"safeboard/internal/core/domain"
	core_logger "safeboard/internal/core/logger"
	core_http_request "safeboard/internal/core/transport/http/request"
	core_http_response "safeboard/internal/core/transport/http/response"
	"time"
)

// UpdateThreatRequest представляет DTO входящего тела запроса для обновления угрозы (PUT /info/{md5}).
type UpdateThreatRequest struct {
	Name        string     `json:"name"        validate:"required,min=1,max=255"`
	SHA256      *string    `json:"sha256"      validate:"omitempty,len=64,hexadecimal"`
	ThreatType  string     `json:"threat_type" validate:"required,oneof=malware ransomware trojan backdoor spyware miner adware worm virus other"`
	Severity    string     `json:"severity"    validate:"required,oneof=low medium high critical"`
	FileType    *string    `json:"file_type"   validate:"omitempty,max=50"`
	Description *string    `json:"description" validate:"omitempty,max=5000"`
	Tags        []string   `json:"tags"        validate:"omitempty,dive,min=1,max=50"`
	DetectedAt  *time.Time `json:"detected_at"`
}

// UpdateThreat обрабатывает запрос PUT /info/{md5} для полной замены информации о существующей угрозе.
func (h *ThreatsHTTPHandler) UpdateThreat(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	log.Debug("invoke UpdateThreat handler")

	md5 := r.PathValue("md5")

	var request UpdateThreatRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate HTTP request")
		return
	}

	threatDomain := domainFromUpdateDTO(md5, request)
	threatDomain, err := h.threatsService.UpdateThreat(ctx, threatDomain)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to update threat")
		return
	}

	response := dtoFromDomain(threatDomain)
	responseHandler.JSONResponse(response, http.StatusOK)
}

func domainFromUpdateDTO(md5 string, dto UpdateThreatRequest) domain.Threat {
	return domain.Threat{
		MD5:         md5,
		Name:        dto.Name,
		SHA256:      dto.SHA256,
		ThreatType:  dto.ThreatType,
		Severity:    dto.Severity,
		FileType:    dto.FileType,
		Description: dto.Description,
		Tags:        dto.Tags,
		DetectedAt:  dto.DetectedAt,
	}
}
