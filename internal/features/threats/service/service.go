// Package threats_service реализует бизнес-логику работы с угрозами безопасности.
package threats_service

import (
	"context"
	"safeboard/internal/core/domain"
)

// ThreatsService координирует нормализацию, валидацию и вызовы хранилища для операций с угрозами.
type ThreatsService struct {
	threatsRepository ThreatsRepository
}

// ThreatsRepository описывает контракт хранилища данных, необходимый бизнес-логике сервиса.
type ThreatsRepository interface {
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

// NewThreatService создаёт новый экземпляр сервиса бизнес-логики угроз.
func NewThreatService(
	threatsRepository ThreatsRepository,
) *ThreatsService {
	return &ThreatsService{
		threatsRepository: threatsRepository,
	}
}
