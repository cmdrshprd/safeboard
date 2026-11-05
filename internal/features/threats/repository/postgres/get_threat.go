package threat_postgres_repository

import (
	"context"
	"errors"
	"fmt"
	"safeboard/internal/core/domain"
	core_errors "safeboard/internal/core/errors"

	"github.com/jackc/pgx/v5"
)

// GetThreat выполняет поиск записи об угрозе по первичному ключу MD5.
// Если запись не найдена (pgx.ErrNoRows), возвращает core_errors.ErrNotFound.
func (r *ThreatRepository) GetThreat(
	ctx context.Context,
	md5 string,
) (domain.Threat, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	SELECT md5, name, sha256, threat_type,
			severity, file_type, description,
			tags, detected_at, created_at, updated_at
	FROM safeboard.threats
	WHERE md5 = $1;
	`
	row := r.pool.QueryRow(ctx, query, md5)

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
			return domain.Threat{}, fmt.Errorf("threat with md5 %s not found: %w", md5, core_errors.ErrNotFound)
		}
		return domain.Threat{}, fmt.Errorf("scan error: %w", err)
	}

	return threatModel.toDomain(), nil
}
