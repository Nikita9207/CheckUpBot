package bot

import (
	"fmt"
	"os"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"CheckUpBot/internal/analyzer"
	"CheckUpBot/internal/parser"
	"CheckUpBot/internal/reference"
	"CheckUpBot/pkg/logger"
)

type Bot struct {
	api      *tgbotapi.BotAPI
	handlers *Handlers
	debug    bool
}

func New(token, refFile, tempDir string, debug bool) (*Bot, error) {
	// Создаём API бота
	api, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, fmt.Errorf("failed to create bot API: %w", err)
	}

	api.Debug = debug

	logger.Log.Infof("Authorized on account @%s", api.Self.UserName)

	// ВАЖНО: Удаляем webhook если он был установлен
	_, err = api.Request(tgbotapi.DeleteWebhookConfig{DropPendingUpdates: true})
	if err != nil {
		logger.Log.Warnf("Failed to delete webhook: %v", err)
	} else {
		logger.Log.Info("Webhook deleted successfully")
	}

	// Загружаем референсные значения
	refLoader := reference.NewReferenceLoader(refFile)
	if err := refLoader.Load(); err != nil {
		return nil, fmt.Errorf("failed to load reference values: %w", err)
	}

	// Создаём директорию для временных файлов
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create temp dir: %w", err)
	}

	// Создаём обработчики
	handlers := &Handlers{
		api:       api,
		parser:    parser.NewParser(),
		refLoader: refLoader,
		analyzer:  analyzer.NewAnalyzer(refLoader),
		tempDir:   tempDir,
		sessions:  make(map[int64]*UserSession),
	}

	return &Bot{
		api:      api,
		handlers: handlers,
		debug:    debug,
	}, nil
}

func (b *Bot) Start() {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := b.api.GetUpdatesChan(u)

	logger.Log.Info("Listening for updates...")

	for update := range updates {
		logger.Log.Infof("Received update ID: %d", update.UpdateID)
		go b.handleUpdate(update)
	}
}

func (b *Bot) handleUpdate(update tgbotapi.Update) {
	defer func() {
		if r := recover(); r != nil {
			logger.Log.Errorw("Panic recovered", "error", r)
		}
	}()

	// Обработка callback-кнопок
	if update.CallbackQuery != nil {
		logger.Log.Infof("Callback from user %d: %s", update.CallbackQuery.From.ID, update.CallbackQuery.Data)
		b.handlers.HandleCallback(update.CallbackQuery)
		return
	}

	// Обработка сообщений
	if update.Message == nil {
		logger.Log.Debug("Update has no message, skipping")
		return
	}

	logger.Log.Infof("Message from user %d (@%s): %s",
		update.Message.From.ID,
		update.Message.From.UserName,
		update.Message.Text)

	// Команды
	if update.Message.IsCommand() {
		cmd := update.Message.Command()
		logger.Log.Infof("Command: /%s", cmd)

		switch cmd {
		case "start":
			b.handlers.HandleStart(update.Message)
		case "help":
			b.handlers.HandleHelp(update.Message)
		case "cancel":
			b.handlers.HandleCancel(update.Message)
		default:
			b.handlers.HandleUnknownCommand(update.Message)
		}
		return
	}

	// Документы
	if update.Message.Document != nil {
		logger.Log.Infof("Document received: %s", update.Message.Document.FileName)
		b.handlers.HandleDocument(update.Message)
		return
	}

	// Фото
	if update.Message.Photo != nil && len(update.Message.Photo) > 0 {
		logger.Log.Info("Photo received")
		b.handlers.HandlePhoto(update.Message)
		return
	}

	// Текстовые сообщения
	if update.Message.Text != "" {
		b.handlers.HandleText(update.Message)
		return
	}
}
