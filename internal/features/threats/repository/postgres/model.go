package threat_postgres_repository

import (
	"safeboard/internal/core/domain"
	"time"
)

// ThreatModel представляет структуру строки таблицы safeboard.threats для сканирования драйвером pgx.
type ThreatModel struct {
	MD5         string
	Name        string
	SHA256      *string
	ThreatType  string
	Severity    string
	FileType    *string
	Description *string
	Tags        []string
	DetectedAt  *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (m ThreatModel) toDomain() domain.Threat {
	return domain.Threat{
		MD5:         m.MD5,
		Name:        m.Name,
		SHA256:      m.SHA256,
		ThreatType:  m.ThreatType,
		Severity:    m.Severity,
		FileType:    m.FileType,
		Description: m.Description,
		Tags:        m.Tags,
		DetectedAt:  m.DetectedAt,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}
