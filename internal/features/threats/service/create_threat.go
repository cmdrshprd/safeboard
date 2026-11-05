package threats_service

import (
	"context"
	"fmt"
	"safeboard/internal/core/domain"
)

// CreateThreat нормализует поля угрозы, проверяет доменные инварианты и сохраняет новую запись в хранилище.
func (s *ThreatsService) CreateThreat(
	ctx context.Context,
	threat domain.Threat,
) (domain.Threat, error) {
	threat.Normalize()
	if err := threat.Validate(); err != nil {
		return domain.Threat{}, fmt.Errorf("validate threat domain: %w", err)
	}
	threat, err := s.threatsRepository.CreateThreat(ctx, threat)
	if err != nil {
		return domain.Threat{}, fmt.Errorf("create threat: %w", err)
	}
	return threat, nil
}
