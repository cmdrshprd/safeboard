package threat_postgres_repository

import (
	"context"
	"errors"
	"fmt"
	"safeboard/internal/core/domain"
	core_errors "safeboard/internal/core/errors"

	"github.com/jackc/pgx/v5/pgconn"
)

// CreateThreat вставляет новую запись об угрозе в таблицу safeboard.threats.
// При нарушении уникальности первичного ключа MD5 (SQLSTATE 23505) возвращает core_errors.ErrConflict.
func (r *ThreatRepository) CreateThreat(
	ctx context.Context,
	threat domain.Threat,
) (domain.Threat, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	INSERT INTO safeboard.threats (md5, name, sha256, threat_type, 
									severity, file_type, description, 
									tags, detected_at)
	VALUES 	($1, $2, $3, $4, $5, $6, $7, $8, $9)
	RETURNING md5, name, sha256, threat_type, 
				severity, file_type, description, 
				tags, detected_at, created_at, updated_at;
	`
	row := r.pool.QueryRow(
		ctx, query, threat.MD5,
		threat.Name, threat.SHA256, threat.ThreatType,
		threat.Severity, threat.FileType, threat.Description,
		threat.Tags, threat.DetectedAt)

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
		var pgErr *pgconn.PgError
		// Код 23505 (unique_violation) сигнализирует о том, что запись с таким MD5 уже существует.
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.Threat{}, fmt.Errorf("threat with md5 %s already exists: %w", threat.MD5, core_errors.ErrConflict)
		}
		return domain.Threat{}, fmt.Errorf("scan error: %w", err)
	}
	return threatModel.toDomain(), nil
}
