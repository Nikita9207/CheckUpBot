package bot

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"CheckUpBot/internal/analyzer"
	"CheckUpBot/internal/domain"
	"CheckUpBot/internal/parser"
	"CheckUpBot/internal/reference"
	"CheckUpBot/internal/report"
	"CheckUpBot/pkg/logger"
)

// UserSession хранит состояние пользователя
type UserSession struct {
	State    string
	Gender   domain.Gender
	Age      int
	FilePath string
}

type Handlers struct {
	api       *tgbotapi.BotAPI
	parser    *parser.Parser
	refLoader *reference.ReferenceLoader
	analyzer  *analyzer.Analyzer
	tempDir   string
	sessions  map[int64]*UserSession
	mu        sync.RWMutex
}

func (h *Handlers) getSession(userID int64) *UserSession {
	h.mu.Lock()
	defer h.mu.Unlock()

	if session, ok := h.sessions[userID]; ok {
		return session
	}

	session := &UserSession{
		State:  "idle",
		Gender: domain.GenderUnknown,
	}
	h.sessions[userID] = session
	return session
}

func (h *Handlers) clearSession(userID int64) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if session, ok := h.sessions[userID]; ok {
		if session.FilePath != "" {
			_ = os.Remove(session.FilePath)
		}
	}
	delete(h.sessions, userID)
}

// HandleStart обрабатывает команду /start
func (h *Handlers) HandleStart(msg *tgbotapi.Message) {
	logger.Log.Infof("HandleStart called for user %d", msg.From.ID)

	supportedFormats := "PDF"
	if parser.IsTesseractAvailable() {
		supportedFormats += ", JPG, PNG"
	}

	text := fmt.Sprintf(`Добро пожаловать в CheckUpBot!

Я помогу расшифровать ваш анализ крови.

Как использовать:
1. Отправьте файл с анализами
2. Укажите ваш пол и возраст
3. Получите подробную расшифровку в Excel и PDF

Поддерживаемые форматы: %s

Просто отправьте файл, чтобы начать!`, supportedFormats)

	reply := tgbotapi.NewMessage(msg.Chat.ID, text)

	resp, err := h.api.Send(reply)
	if err != nil {
		logger.Log.Errorw("Failed to send start message", "error", err)
	} else {
		logger.Log.Infof("Start message sent, message_id: %d", resp.MessageID)
	}
}

// HandleHelp обрабатывает команду /help
func (h *Handlers) HandleHelp(msg *tgbotapi.Message) {
	logger.Log.Infof("HandleHelp called for user %d", msg.From.ID)

	refs := h.refLoader.GetAll()

	text := fmt.Sprintf(`Справка

Команды:
/start - Начать работу
/help - Эта справка
/cancel - Отменить текущую операцию

Как это работает:
1. Отправьте файл с результатами анализа
2. Бот извлечет текст и найдет показатели
3. Сравнит их с референсными значениями
4. Сформирует подробный отчет
5. Отправит Excel и PDF файлы

В базе данных %d показателей:
- Общий анализ крови
- Биохимия
- Гормоны
- Витамины и минералы

Важно: Результат не является медицинским диагнозом!`, len(refs))

	reply := tgbotapi.NewMessage(msg.Chat.ID, text)

	_, err := h.api.Send(reply)
	if err != nil {
		logger.Log.Errorw("Failed to send help message", "error", err)
	}
}

// HandleCancel обрабатывает команду /cancel
func (h *Handlers) HandleCancel(msg *tgbotapi.Message) {
	logger.Log.Infof("HandleCancel called for user %d", msg.From.ID)

	h.clearSession(msg.From.ID)

	reply := tgbotapi.NewMessage(msg.Chat.ID, "Операция отменена. Отправьте файл с анализами, чтобы начать заново.")
	_, _ = h.api.Send(reply)
}

// HandleUnknownCommand обрабатывает неизвестные команды
func (h *Handlers) HandleUnknownCommand(msg *tgbotapi.Message) {
	logger.Log.Infof("HandleUnknownCommand called for user %d", msg.From.ID)

	reply := tgbotapi.NewMessage(msg.Chat.ID, "Неизвестная команда. Используйте /help для справки.")
	_, _ = h.api.Send(reply)
}

// HandleDocument обрабатывает документы
func (h *Handlers) HandleDocument(msg *tgbotapi.Message) {
	logger.Log.Infof("HandleDocument called for user %d", msg.From.ID)

	doc := msg.Document

	// Проверяем формат
	if !parser.IsSupported(doc.FileName) {
		reply := tgbotapi.NewMessage(msg.Chat.ID, "Неподдерживаемый формат файла. Отправьте PDF или изображение (JPG, PNG).")
		_, _ = h.api.Send(reply)
		return
	}

	// Проверяем размер (20 MB)
	if doc.FileSize > 20*1024*1024 {
		reply := tgbotapi.NewMessage(msg.Chat.ID, "Файл слишком большой. Максимальный размер: 20 МБ.")
		_, _ = h.api.Send(reply)
		return
	}

	h.processFile(msg.Chat.ID, msg.From.ID, doc.FileID, doc.FileName)
}

// HandlePhoto обрабатывает фото
func (h *Handlers) HandlePhoto(msg *tgbotapi.Message) {
	logger.Log.Infof("HandlePhoto called for user %d", msg.From.ID)

	// Берём фото максимального размера
	photos := msg.Photo
	photo := photos[len(photos)-1]

	filename := fmt.Sprintf("photo_%d.jpg", time.Now().Unix())
	h.processFile(msg.Chat.ID, msg.From.ID, photo.FileID, filename)
}

// processFile обрабатывает загруженный файл
func (h *Handlers) processFile(chatID, userID int64, fileID, filename string) {
	logger.Log.Infof("processFile called: chatID=%d, userID=%d, filename=%s", chatID, userID, filename)

	// Отправляем сообщение о начале обработки
	statusMsg := tgbotapi.NewMessage(chatID, "📥 Файл получен. Загружаю...")
	sent, err := h.api.Send(statusMsg)
	if err != nil {
		logger.Log.Errorw("Failed to send status message", "error", err)
		return
	}

	// Скачиваем файл
	filePath, err := h.downloadFile(fileID, filename)
	if err != nil {
		logger.Log.Errorw("Failed to download file", "error", err)
		edit := tgbotapi.NewEditMessageText(chatID, sent.MessageID, "❌ Ошибка при загрузке файла. Попробуйте еще раз.")
		_, _ = h.api.Send(edit)
		return
	}

	logger.Log.Infof("File downloaded to: %s", filePath)

	// Проверяем, что файл существует и имеет размер
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		logger.Log.Errorw("File not found after download", "error", err)
		edit := tgbotapi.NewEditMessageText(chatID, sent.MessageID, "❌ Ошибка при сохранении файла. Попробуйте еще раз.")
		_, _ = h.api.Send(edit)
		return
	}
	logger.Log.Infof("File size: %d bytes", fileInfo.Size())

	// Сохраняем в сессию
	session := h.getSession(userID)
	session.FilePath = filePath
	session.State = "waiting_gender"

	// Обновляем сообщение
	edit := tgbotapi.NewEditMessageText(chatID, sent.MessageID, "✅ Файл загружен! Укажите пол пациента для определения норм:")

	// Добавляем кнопки
	keyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("👨 Мужской", "gender_male"),
			tgbotapi.NewInlineKeyboardButtonData("👩 Женский", "gender_female"),
		),
	)
	edit.ReplyMarkup = &keyboard

	_, err = h.api.Send(edit)
	if err != nil {
		logger.Log.Errorw("Failed to send gender selection", "error", err)
	}
}

// HandleCallback обрабатывает нажатия на inline-кнопки
func (h *Handlers) HandleCallback(callback *tgbotapi.CallbackQuery) {
	logger.Log.Infof("HandleCallback called: user=%d, data=%s", callback.From.ID, callback.Data)

	// Отвечаем на callback
	answer := tgbotapi.NewCallback(callback.ID, "")
	_, _ = h.api.Request(answer)

	userID := callback.From.ID
	chatID := callback.Message.Chat.ID
	messageID := callback.Message.MessageID
	session := h.getSession(userID)

	switch callback.Data {
	case "gender_male":
		session.Gender = domain.GenderMale
		session.State = "waiting_age"

		edit := tgbotapi.NewEditMessageText(chatID, messageID, "👨 Пол: мужской.\n\nВведите возраст (число полных лет):")
		_, err := h.api.Send(edit)
		if err != nil {
			logger.Log.Errorw("Failed to send age request", "error", err)
		}

	case "gender_female":
		session.Gender = domain.GenderFemale
		session.State = "waiting_age"

		edit := tgbotapi.NewEditMessageText(chatID, messageID, "👩 Пол: женский.\n\nВведите возраст (число полных лет):")
		_, err := h.api.Send(edit)
		if err != nil {
			logger.Log.Errorw("Failed to send age request", "error", err)
		}
	}
}

// HandleText обрабатывает текстовые сообщения
func (h *Handlers) HandleText(msg *tgbotapi.Message) {
	logger.Log.Infof("HandleText called: user=%d, text=%s", msg.From.ID, msg.Text)

	userID := msg.From.ID
	session := h.getSession(userID)

	logger.Log.Infof("Session state: %s", session.State)

	if session.State != "waiting_age" {
		reply := tgbotapi.NewMessage(msg.Chat.ID, "📎 Отправьте файл с анализами (PDF или фото) для расшифровки.\n\nИли введите /help для справки.")
		_, _ = h.api.Send(reply)
		return
	}

	// Парсим возраст
	age, err := strconv.Atoi(strings.TrimSpace(msg.Text))
	if err != nil || age < 1 || age > 120 {
		reply := tgbotapi.NewMessage(msg.Chat.ID, "⚠️ Введите корректный возраст (число от 1 до 120):")
		_, _ = h.api.Send(reply)
		return
	}

	session.Age = age
	session.State = "processing"

	logger.Log.Infof("Starting analysis for user %d, age %d", userID, age)

	// Запускаем обработку
	go h.processAnalysis(msg.Chat.ID, userID, session)
}

// processAnalysis выполняет анализ файла
func (h *Handlers) processAnalysis(chatID, userID int64, session *UserSession) {
	logger.Log.Infof("processAnalysis started for user %d", userID)

	defer h.clearSession(userID)

	// Отправляем статус
	statusMsg := tgbotapi.NewMessage(chatID, "🔍 Извлекаю текст из файла...")
	sent, err := h.api.Send(statusMsg)
	if err != nil {
		logger.Log.Errorw("Failed to send processing status", "error", err)
		return
	}

	// Проверяем, что файл существует
	if _, err := os.Stat(session.FilePath); os.IsNotExist(err) {
		logger.Log.Errorw("File does not exist", "path", session.FilePath)
		edit := tgbotapi.NewEditMessageText(chatID, sent.MessageID, "❌ Файл не найден. Пожалуйста, отправьте файл заново.")
		_, _ = h.api.Send(edit)
		return
	}

	// Извлекаем показатели
	logger.Log.Infof("Extracting indicators from: %s", session.FilePath)
	indicators, err := h.parser.ExtractIndicators(session.FilePath)
	if err != nil {
		logger.Log.Errorw("Failed to extract indicators", "error", err)
		errMsg := sanitizeErrorMessage(err.Error())
		edit := tgbotapi.NewEditMessageText(chatID, sent.MessageID,
			fmt.Sprintf("❌ Не удалось распознать текст из файла.\n\nОши��ка: %s", errMsg))
		_, _ = h.api.Send(edit)
		return
	}

	logger.Log.Infof("Found %d indicators", len(indicators))

	if len(indicators) == 0 {
		edit := tgbotapi.NewEditMessageText(chatID, sent.MessageID,
			"⚠️ Не найдено показателей крови в файле.\n\nУбедитесь, что это результаты анализа крови и текст читаем.")
		_, _ = h.api.Send(edit)
		return
	}

	// Обновляем статус
	edit := tgbotapi.NewEditMessageText(chatID, sent.MessageID,
		fmt.Sprintf("📊 Найдено показателей: %d. Анализирую...", len(indicators)))
	_, _ = h.api.Send(edit)

	// Анализируем
	patientInfo := domain.PatientInfo{
		Gender: session.Gender,
		Age:    session.Age,
	}

	analysisReport := h.analyzer.Analyze(indicators, patientInfo)
	logger.Log.Infof("Analysis complete: %d results", len(analysisReport.Results))

	// Обновляем статус
	edit = tgbotapi.NewEditMessageText(chatID, sent.MessageID, "📝 Формирую отчеты...")
	_, _ = h.api.Send(edit)

	// Генерируем отчёты
	timestamp := time.Now().Unix()
	excelPath := filepath.Join(h.tempDir, fmt.Sprintf("report_%d_%d.xlsx", userID, timestamp))
	pdfPath := filepath.Join(h.tempDir, fmt.Sprintf("report_%d_%d.pdf", userID, timestamp))

	// Excel
	logger.Log.Infof("Generating Excel report: %s", excelPath)
	excelGen := report.NewExcelReportGenerator()
	if err := excelGen.Generate(analysisReport, excelPath); err != nil {
		logger.Log.Errorw("Failed to generate Excel report", "error", err)
		edit := tgbotapi.NewEditMessageText(chatID, sent.MessageID, "❌ Ошибка при создании отчета.")
		_, _ = h.api.Send(edit)
		return
	}
	defer func() { _ = os.Remove(excelPath) }()

	// PDF
	logger.Log.Infof("Generating PDF report: %s", pdfPath)
	pdfGen := report.NewPDFReportGenerator()
	pdfErr := pdfGen.Generate(analysisReport, pdfPath)
	if pdfErr != nil {
		logger.Log.Warnw("Failed to generate PDF report", "error", pdfErr)
	}
	defer func() { _ = os.Remove(pdfPath) }()

	// Отправляем текстовую сводку
	summary := h.analyzer.GenerateTextSummary(analysisReport)
	summary = sanitizeForTelegram(summary)

	edit = tgbotapi.NewEditMessageText(chatID, sent.MessageID, summary)
	_, _ = h.api.Send(edit)

	// Отправляем Excel
	logger.Log.Info("Sending Excel file")
	excelDoc := tgbotapi.NewDocument(chatID, tgbotapi.FilePath(excelPath))
	excelDoc.Caption = "📊 Отчет в формате Excel"
	if _, err := h.api.Send(excelDoc); err != nil {
		logger.Log.Errorw("Failed to send Excel", "error", err)
	}

	// Отправляем PDF (если создан)
	if pdfErr == nil {
		logger.Log.Info("Sending PDF file")
		pdfDoc := tgbotapi.NewDocument(chatID, tgbotapi.FilePath(pdfPath))
		pdfDoc.Caption = "📄 Отчет в формате PDF"
		if _, err := h.api.Send(pdfDoc); err != nil {
			logger.Log.Errorw("Failed to send PDF", "error", err)
		}
	}

	logger.Log.Infof("Analysis complete for user %d", userID)
}

// downloadFile скачивает файл из Telegram
func (h *Handlers) downloadFile(fileID, filename string) (string, error) {
	logger.Log.Infof("Downloading file: %s", fileID)

	// Получаем информацию о файле
	fileConfig := tgbotapi.FileConfig{FileID: fileID}
	file, err := h.api.GetFile(fileConfig)
	if err != nil {
		return "", fmt.Errorf("failed to get file: %w", err)
	}

	// Формируем URL
	fileURL := file.Link(h.api.Token)
	logger.Log.Infof("File URL obtained, downloading...")

	// Скачиваем
	resp, err := http.Get(fileURL)
	if err != nil {
		return "", fmt.Errorf("failed to download: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("bad status: %s", resp.Status)
	}

	// Определяем расширение
	ext := filepath.Ext(filename)
	if ext == "" {
		contentType := resp.Header.Get("Content-Type")
		switch {
		case strings.Contains(contentType, "jpeg"), strings.Contains(contentType, "jpg"):
			ext = ".jpg"
		case strings.Contains(contentType, "png"):
			ext = ".png"
		case strings.Contains(contentType, "pdf"):
			ext = ".pdf"
		default:
			ext = ".tmp"
		}
	}

	// Создаём временный файл
	localPath := filepath.Join(h.tempDir, fmt.Sprintf("%d%s", time.Now().UnixNano(), ext))

	// Создаём файл
	out, err := os.Create(localPath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}

	// Копируем содержимое
	written, err := io.Copy(out, resp.Body)
	if err != nil {
		_ = out.Close()
		_ = os.Remove(localPath)
		return "", fmt.Errorf("failed to save file: %w", err)
	}

	// Закрываем файл
	if err := out.Close(); err != nil {
		_ = os.Remove(localPath)
		return "", fmt.Errorf("failed to close file: %w", err)
	}

	logger.Log.Infof("File saved to: %s (%d bytes)", localPath, written)

	if written == 0 {
		_ = os.Remove(localPath)
		return "", fmt.Errorf("downloaded file is empty")
	}

	return localPath, nil
}

// sanitizeErrorMessage очищает сообщение об ошибке от не-UTF8 символов
func sanitizeErrorMessage(msg string) string {
	result := make([]rune, 0, len(msg))
	for _, r := range msg {
		if r >= 32 && r < 127 {
			result = append(result, r)
		} else if r == '\n' || r == '\t' {
			result = append(result, ' ')
		}
	}
	return string(result)
}

// sanitizeForTelegram очищает текст для отправки в Telegram
func sanitizeForTelegram(text string) string {
	var result strings.Builder
	for _, r := range text {
		switch {
		case r == 0x00D7: // ×
			result.WriteString("x")
		case r == 0x00B9: // ¹
			result.WriteString("1")
		case r == 0x00B2: // ²
			result.WriteString("2")
		case r == 0x00B3: // ³
			result.WriteString("3")
		case r == 0x2079: // ⁹
			result.WriteString("9")
		case r == 0x2014 || r == 0x2013: // — –
			result.WriteString("-")
		case r == 0x00AB || r == 0x00BB: // « »
			result.WriteString("\"")
		case r == 0x201C || r == 0x201D: // " "
			result.WriteString("\"")
		case r == 0x2018 || r == 0x2019: // ' '
			result.WriteString("'")
		case r == 0x2022: // •
			result.WriteString("-")
		case r == 0x2026: // …
			result.WriteString("...")
		case r == 0x00B0: // °
			result.WriteString(" ")
		default:
			result.WriteRune(r)
		}
	}
	return result.String()
}
