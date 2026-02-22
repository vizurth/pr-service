// Package config содержит логику загрузки конфигурации приложения.
package config

import (
	"avito-test-quest/internal/postgres"
	"fmt"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

// PRConfig содержит настройки для сервера PR
type PRConfig struct {
	Host string `yaml:"host"`
	Port string `yaml:"port"`
}

// Config содержит общие настройки приложения
type Config struct {
	Postgres postgres.Config `yaml:"postgres"`
	PR       PRConfig        `yaml:"pr"`
}

func New() (*Config, error) {
	var cfg Config

	// Приоритет: переменная окружения
	configPath := os.Getenv("CONFIG_PATH")

	if configPath == "" {
		// Ищем config.yaml в нескольких местах для совместимости с тестами и Docker
		candidates := []string{
			"./configs/config.yaml",
			"configs/config.yaml",
			"../configs/config.yaml",
			"../../configs/config.yaml",
		}
		for _, path := range candidates {
			if _, err := os.Stat(path); err == nil {
				configPath = path
				break
			}
		}
	}

	if configPath == "" {
		return nil, fmt.Errorf("config file not found: set CONFIG_PATH or place config.yaml in ./configs/")
	}

	if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
		return nil, fmt.Errorf("error reading config %q: %w", configPath, err)
	}
	return &cfg, nil
}
