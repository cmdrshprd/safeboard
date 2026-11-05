// Package core_errors определяет базовые доменные ошибки приложения,
// используемые для независимого от транспорта сопоставления статусов ответа.
package core_errors

import "errors"

var (
	// ErrNotFound возвращается, когда запрашиваемая сущность не найдена в хранилище.
	ErrNotFound = errors.New("not found")
	// ErrInvalidArgument возвращается при ошибках валидации входных данных или параметров запроса.
	ErrInvalidArgument = errors.New("invalid argument")
	// ErrConflict возвращается при конфликте уникальности (например, дубликат первичного ключа MD5).
	ErrConflict = errors.New("conflict")
)
