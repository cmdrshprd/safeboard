package threat_postgres_repository

import (
	"context"
	"errors"
	"fmt"
	"safeboard/internal/core/domain"
	core_errors "safeboard/internal/core/errors"

	"github.com/jackc/pgx/v5"
)

// UpdateThreat полностью обновляет поля существующей угрозы по её MD5 и актуализирует поле updated_at.
// Если запись с указанным MD5 отсутствует, возвращает core_errors.ErrNotFound.
func (r *ThreatRepository) UpdateThreat(
	ctx context.Context,
	threat domain.Threat,
) (domain.Threat, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	UPDATE safeboard.threats
	SET name = $2,
		sha256 = $3,
		threat_type = $4,
		severity = $5,
		file_type = $6,
		description = $7,
		tags = $8,
		detected_at = $9,
		updated_at = NOW()
	WHERE md5 = $1
	RETURNING md5, name, sha256, threat_type,
				severity, file_type, description,
				tags, detected_at, created_at, updated_at;
	`
	row := r.pool.QueryRow(
		ctx, query, threat.MD5,
		threat.Name, threat.SHA256, threat.ThreatType,
		threat.Severity, threat.FileType, threat.Description,
		threat.Tags, threat.DetectedAt,
	)

	var threatModel ThreatModel
	err := row.Scan(
		&threatModel.MD5,
		&threatModel.Name,
		&threatModel.SHA256,
		&threatModel.ThreatType,
		&threatModel.Severity,
		&threatModel.FileType,
		&threatModel.Description,
		&threatModel.Tags,
		&threatModel.DetectedAt,
		&threatModel.CreatedAt,
		&threatModel.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Threat{}, fmt.Errorf("threat with md5 %s not found: %w", threat.MD5, core_errors.ErrNotFound)
		}
		return domain.Threat{}, fmt.Errorf("scan error: %w", err)
	}

	return threatModel.toDomain(), nil
}
