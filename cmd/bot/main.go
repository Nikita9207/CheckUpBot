package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"

	"CheckUpBot/internal/bot"
	"CheckUpBot/pkg/logger"
)

func main() {
	// Загружаем .env файл
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Проверяем debug режим
	debug := os.Getenv("DEBUG") == "true"

	// ВАЖНО: Инициализируем логгер ПЕРВЫМ
	logger.Init(debug)
	defer logger.Sync()

	// Получаем токен
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN is required. Set it in .env file or environment variable")
	}

	logger.Log.Info("Starting Blood Analysis Bot...")

	// Получаем путь к файлу референсов
	refFile := os.Getenv("REFERENCE_FILE")
	if refFile == "" {
		refFile = "data/reference_values.xlsx"
	}

	// Временная директория
	tempDir := os.Getenv("TEMP_DIR")
	if tempDir == "" {
		tempDir = "/tmp/blood-bot"
	}

	// Создаём и запускаем бота
	b, err := bot.New(token, refFile, tempDir, debug)
	if err != nil {
		logger.Log.Fatalw("Failed to create bot", "error", err)
	}

	// Обработка сигналов для graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		logger.Log.Info("Shutting down bot...")
		os.Exit(0)
	}()

	logger.Log.Info("Bot started successfully!")
	b.Start()
}
