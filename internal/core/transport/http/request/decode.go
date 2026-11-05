// Package core_http_request содержит утилиты для декодирования и валидации входящих HTTP-запросов.
package core_http_request

import (
	"encoding/json"
	"fmt"
	"net/http"
	core_errors "safeboard/internal/core/errors"

	"github.com/go-playground/validator/v10"
)

var requestValidator = validator.New()

// DecodeAndValidateRequest декодирует JSON-тело запроса в целевую структуру dest
// и проверяет её поля по тегам validate. При ошибке возвращает обёрнутый core_errors.ErrInvalidArgument.
func DecodeAndValidateRequest(r *http.Request, dest any) error {
	if err := json.NewDecoder(r.Body).Decode(dest); err != nil {
		return fmt.Errorf("%w: decode json: %w", core_errors.ErrInvalidArgument, err)
	}
	if err := requestValidator.Struct(dest); err != nil {
		return fmt.Errorf("%w: request validation: %w", core_errors.ErrInvalidArgument, err)
	}
	return nil
}
