// Package core_http_server предоставляет обёртку над стандартным HTTP-сервером Go
// с поддержкой регистрации маршрутов, цепочки middleware и Graceful Shutdown.
package core_http_server

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

// Config содержит настройки HTTP-сервера, считываемые из переменных окружения с префиксом HTTP_.
type Config struct {
	Addr            string        `envconfig:"ADDR"             required:"true"`
	ShutdownTimeout time.Duration `envconfig:"SHUTDOWN_TIMEOUT" required:"true"`
}

// NewConfig загружает конфигурацию HTTP-сервера из переменных окружения.
func NewConfig() (Config, error) {
	var config Config

	if err := envconfig.Process("HTTP", &config); err != nil {
		return Config{}, fmt.Errorf("process envconfig: %w", err)
	}
	return config, nil
}

// NewConfigMust загружает конфигурацию HTTP-сервера или вызывает панику при ошибке.
func NewConfigMust() Config {
	config, err := NewConfig()
	if err != nil {
		err = fmt.Errorf("get HTTP server config: %w", err)
		panic(err)
	}
	return config
}
