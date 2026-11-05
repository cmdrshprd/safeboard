package threats_transport_http

import (
	"safeboard/internal/core/domain"
	"time"
)

// ThreatResponse представляет единую DTO-структуру JSON-ответа с полной информацией об угрозе.
type ThreatResponse struct {
	MD5         string     `json:"md5"`
	Name        string     `json:"name"`
	SHA256      *string    `json:"sha256"`
	ThreatType  string     `json:"threat_type"`
	Severity    string     `json:"severity"`
	FileType    *string    `json:"file_type"`
	Description *string    `json:"description"`
	Tags        []string   `json:"tags"`
	DetectedAt  *time.Time `json:"detected_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

func dtoFromDomain(threat domain.Threat) ThreatResponse {
	return ThreatResponse{
		MD5:         threat.MD5,
		Name:        threat.Name,
		SHA256:      threat.SHA256,
		ThreatType:  threat.ThreatType,
		Severity:    threat.Severity,
		FileType:    threat.FileType,
		Description: threat.Description,
		Tags:        threat.Tags,
		DetectedAt:  threat.DetectedAt,
		CreatedAt:   threat.CreatedAt,
		UpdatedAt:   threat.UpdatedAt,
	}
}
