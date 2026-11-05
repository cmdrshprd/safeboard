// Package core_logger предоставляет структурированный логгер на базе Uber Zap
// с одновременной записью в stdout и лог-файл, а также передачей логгера через context.Context.
package core_logger

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

// Config хранит параметры конфигурации логгера, загружаемые из переменных окружения с префиксом LOGGER_.
type Config struct {
	Level  string `envconfig:"LEVEL"  required:"true"`
	Folder string `envconfig:"FOLDER" required:"true"`
}

// NewConfig загружает конфигурацию логгера из переменных окружения.
func NewConfig() (Config, error) {
	var config Config

	if err := envconfig.Process("LOGGER", &config); err != nil {
		return Config{}, fmt.Errorf("process envconfig: %w", err)
	}
	return config, nil
}

// NewConfigMust загружает конфигурацию логгера или вызывает панику при ошибке.
func NewConfigMust() Config {
	config, err := NewConfig()
	if err != nil {
		err = fmt.Errorf("get Logger config: %w", err)
		panic(err)
	}
	return config
}
