package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	TelegramToken     string
	ReferenceFilePath string
	TempDir           string
	Debug             bool
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	return &Config{
		TelegramToken:     os.Getenv("TELEGRAM_BOT_TOKEN"),
		ReferenceFilePath: getEnvOrDefault("REFERENCE_FILE", "data/reference_values.xlsx"),
		TempDir:           getEnvOrDefault("TEMP_DIR", "/tmp/blood-bot"),
		Debug:             os.Getenv("DEBUG") == "true",
	}, nil
}

func getEnvOrDefault(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}
