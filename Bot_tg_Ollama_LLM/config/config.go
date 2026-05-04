package config

import (
	"os"

	"github.com/joho/godotenv"
)

// Config хранит конфигурацию приложения
type Config struct {
	TGToken     string
	OllamaHost  string
	OllamaModel string
}

// Load загружает конфигурацию из переменных окружения
func Load() (*Config, error) {
	// Игнорируем ошибку, если .env не найден
	_ = godotenv.Load()

	return &Config{
		TGToken:     getEnv("TELEGRAM_BOT_TOKEN", ""),
		OllamaHost:  getEnv("OLLAMA_HOST", "http://localhost:11434"),
		OllamaModel: getEnv("OLLAMA_MODEL", "llama2"),
	}, nil
}

// Validate проверяет обязательные поля конфигурации
func (c *Config) Validate() error {
	if c.TGToken == "" {
		return ErrMissingToken
	}
	return nil
}

// getEnv получает переменную окружения или возвращает значение по умолчанию
func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
