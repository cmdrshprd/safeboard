// Package domain содержит ключевые бизнес-сущности сервиса и правила их валидации.
package domain

import (
	"encoding/hex"
	"fmt"
	core_errors "safeboard/internal/core/errors"
	"strings"
	"time"
)

// Threat представляет доменную модель угрозы.
type Threat struct {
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

// NormalizeMD5 приводит строку MD5-хеша к каноническому виду (без крайних пробелов и в нижнем регистре).
func NormalizeMD5(md5 string) string {
	return strings.ToLower(strings.TrimSpace(md5))
}

// ValidateMD5 проверяет, что строка является валидным 32-символьным шестнадцатеричным MD5-хешем.
// Возвращает core_errors.ErrInvalidArgument при несоответствии формату.
func ValidateMD5(md5 string) error {
	if _, err := hex.DecodeString(md5); err != nil || len(md5) != 32 {
		return fmt.Errorf("invalid md5 %v: %w", md5, core_errors.ErrInvalidArgument)
	}
	return nil
}

// Normalize приводит поля угрозы к каноническому представлению перед валидацией и сохранением:
// хеши, тип файла и теги переводятся в нижний регистр, а nil-слайс тегов инициализируется пустым срезом.
func (t *Threat) Normalize() {
	t.MD5 = NormalizeMD5(t.MD5)
	if t.SHA256 != nil {
		lowerSHA := strings.ToLower(strings.TrimSpace(*t.SHA256))
		t.SHA256 = &lowerSHA
	}
	if t.FileType != nil {
		lowerFileType := strings.ToLower(strings.TrimSpace(*t.FileType))
		t.FileType = &lowerFileType
	}
	if t.Tags == nil {
		t.Tags = []string{}
	}
	for i := range t.Tags {
		t.Tags[i] = strings.ToLower(strings.TrimSpace(t.Tags[i]))
	}
}

// Validate проверяет бизнес-инварианты сущности Threat (форматы хешей, длины строк и допустимые перечисления).
// Возвращает ошибку, обёрнутую в core_errors.ErrInvalidArgument, если какое-либо поле невалидно.
func (t *Threat) Validate() error {
	if err := ValidateMD5(t.MD5); err != nil {
		return err
	}
	if len(strings.TrimSpace(t.Name)) == 0 || len(t.Name) > 255 {
		return fmt.Errorf("invalid name %v: %w", t.Name, core_errors.ErrInvalidArgument)
	}
	if t.SHA256 != nil {
		if _, err := hex.DecodeString(*t.SHA256); err != nil || len(*t.SHA256) != 64 {
			return fmt.Errorf("invalid sha256 %v: %w", *t.SHA256, core_errors.ErrInvalidArgument)
		}
	}
	switch t.ThreatType {
	case "malware", "ransomware", "trojan", "backdoor",
		"spyware", "miner", "adware", "worm", "virus", "other":

	default:
		return fmt.Errorf("invalid threat_type %q: %w", t.ThreatType, core_errors.ErrInvalidArgument)
	}
	switch t.Severity {
	case "low", "medium", "high", "critical":

	default:
		return fmt.Errorf("invalid severity %q: %w", t.Severity, core_errors.ErrInvalidArgument)
	}
	if t.FileType != nil && len(*t.FileType) > 50 {
		return fmt.Errorf("invalid file_type %v: %w", *t.FileType, core_errors.ErrInvalidArgument)
	}
	if t.Description != nil && len(*t.Description) > 5000 {
		return fmt.Errorf("invalid description: %w", core_errors.ErrInvalidArgument)
	}
	for _, tag := range t.Tags {
		if len(strings.TrimSpace(tag)) == 0 || len(tag) > 50 {
			return fmt.Errorf("invalid tag %v: %w", tag, core_errors.ErrInvalidArgument)
		}
	}
	return nil
}
