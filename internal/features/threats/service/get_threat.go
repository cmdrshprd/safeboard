package threats_service

import (
	"context"
	"fmt"
	"safeboard/internal/core/domain"
)

// GetThreat нормализует и валидирует MD5-хеш, после чего возвращает информацию об угрозе из хранилища.
func (s *ThreatsService) GetThreat(
	ctx context.Context,
	md5 string,
) (domain.Threat, error) {
	md5 = domain.NormalizeMD5(md5)
	if err := domain.ValidateMD5(md5); err != nil {
		return domain.Threat{}, fmt.Errorf("validate md5: %w", err)
	}
	threat, err := s.threatsRepository.GetThreat(ctx, md5)
	if err != nil {
		return domain.Threat{}, fmt.Errorf("get threat: %w", err)
	}
	return threat, nil
}
