package threats_service

import (
	"context"
	"fmt"
	"safeboard/internal/core/domain"
)

// UpdateThreat нормализует и валидирует обновлённые данные угрозы и перезаписывает существующую запись в хранилище.
func (s *ThreatsService) UpdateThreat(
	ctx context.Context,
	threat domain.Threat,
) (domain.Threat, error) {
	threat.Normalize()
	if err := threat.Validate(); err != nil {
		return domain.Threat{}, fmt.Errorf("validate threat domain: %w", err)
	}
	threat, err := s.threatsRepository.UpdateThreat(ctx, threat)
	if err != nil {
		return domain.Threat{}, fmt.Errorf("update threat: %w", err)
	}
	return threat, nil
}
