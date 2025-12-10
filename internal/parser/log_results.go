package parser

import (
	"CheckUpBot/internal/domain"
	"CheckUpBot/pkg/logger"
)

// LogParseResults логирует результаты парсинга
func LogParseResults(indicators []domain.ExtractedIndicator, text string) {
	logger.Log.Infof("=== PARSING RESULTS ===")
	logger.Log.Infof("Text length: %d characters", len(text))
	logger.Log.Infof("Found %d indicators:", len(indicators))

	for i, ind := range indicators {
		logger.Log.Infof("%d. %s (code: %s) = %.2f %s",
			i+1, ind.OriginalName, ind.Code, ind.Value, ind.Unit)
	}

	// Логируем первые 1000 символов текста для отладки
	if len(text) > 1000 {
		logger.Log.Debugf("First 1000 chars of text: %s", text[:1000])
	} else {
		logger.Log.Debugf("Text: %s", text)
	}
	logger.Log.Infof("=== END PARSING RESULTS ===")
}
