package parser

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"CheckUpBot/internal/domain"
	"CheckUpBot/pkg/logger"
)

// Parser - основной парсер документов
type Parser struct{}

// NewParser создаёт новый парсер
func NewParser() *Parser {
	return &Parser{}
}

// ExtractIndicators извлекает показатели из файла
func (p *Parser) ExtractIndicators(filePath string) ([]domain.ExtractedIndicator, error) {
	logger.Log.Infof("Processing file: %s", filePath)

	text, err := ExtractText(filePath)
	if err != nil {
		return nil, err
	}

	if len(text) == 0 {
		return nil, fmt.Errorf("не удалось извлечь текст из файла")
	}

	// Сохраняем для диагностики
	debugFile := fmt.Sprintf("debug_extracted_%d.txt", time.Now().Unix())
	_ = os.WriteFile(debugFile, []byte(text), 0644)
	logger.Log.Infof("Extracted text saved to: %s (length: %d chars)", debugFile, len(text))

	// Очищаем текст
	cleanedText := cleanText(text)

	// Сохраняем очищенный текст
	_ = os.WriteFile("debug_cleaned.txt", []byte(cleanedText), 0644)

	// Парсим показатели
	indicators := parseIndicators(cleanedText)

	logger.Log.Infof("Found %d indicators", len(indicators))
	for i, ind := range indicators {
		logger.Log.Infof("  %d. %s = %.2f %s", i+1, ind.OriginalName, ind.Value, ind.Unit)
	}

	return indicators, nil
}

// cleanText очищает текст от мусора и нормализует
func cleanText(text string) string {
	// Удаляем символ � и другие некорректные
	text = strings.ReplaceAll(text, "�", "")
	text = strings.ReplaceAll(text, "\r", "")

	// Заменяем множественные пробелы и табы
	spaceRegex := regexp.MustCompile(`[ \t]+`)
	text = spaceRegex.ReplaceAllString(text, " ")

	// Заменяем множественные переносы строк
	newlineRegex := regexp.MustCompile(`\n{3,}`)
	text = newlineRegex.ReplaceAllString(text, "\n\n")

	// Заменяем запятые на точки в числах
	commaRegex := regexp.MustCompile(`(\d),(\d)`)
	text = commaRegex.ReplaceAllString(text, "$1.$2")

	return strings.TrimSpace(text)
}

// parseIndicators извлекает показатели из текста
func parseIndicators(text string) []domain.ExtractedIndicator {
	var results []domain.ExtractedIndicator
	seen := make(map[string]bool)

	textLower := strings.ToLower(text)

	// Проходим по всем известным показателям
	for code, info := range knownIndicators {
		if seen[code] {
			continue
		}

		// Ищем показатель по всем его названиям
		for _, name := range info.Names {
			if seen[code] {
				break
			}

			nameLower := strings.ToLower(name)

			// Находим позицию названия в тексте
			idx := strings.Index(textLower, nameLower)
			if idx == -1 {
				continue
			}

			logger.Log.Debugf("Found '%s' at position %d", name, idx)

			// Извлекаем контекст ПОСЛЕ названия (там должно быть значение)
			// Берём 200 символов после названия
			startPos := idx + len(name)
			endPos := startPos + 200
			if endPos > len(text) {
				endPos = len(text)
			}

			contextAfter := text[startPos:endPos]

			// Ищем значение с единицей измерения
			value, unit, found := extractValueWithUnit(contextAfter, info)
			if found {
				results = append(results, domain.ExtractedIndicator{
					Code:         code,
					Name:         info.DisplayName,
					OriginalName: name,
					Value:        value,
					Unit:         unit,
					Category:     info.Category,
					Priority:     info.Priority,
				})
				seen[code] = true
				logger.Log.Infof("✓ Extracted %s = %.2f %s", code, value, unit)
				break
			}
		}
	}

	return results
}

// extractValueWithUnit извлекает значение с единицей измерения
func extractValueWithUnit(text string, info IndicatorInfo) (float64, string, bool) {
	// Паттерны для поиска значения с единицей измерения
	// Ключевой момент: ищем ЧИСЛО + ЕДИНИЦА ИЗМЕРЕНИЯ

	patterns := []struct {
		regex *regexp.Regexp
		desc  string
	}{
		// Число + единица (нг/мл, ммоль/л, г/л и т.д.)
		{
			regexp.MustCompile(`(\d+\.?\d*)\s*(нг/мл|пг/мл|мкг/л|мг/л|ммоль/л|мкмоль/л|г/л|Ед/л|МЕ/мл|мМЕ/л|пмоль/л|%|мм/ч|фл|пг)`),
			"value + unit",
		},
		// Просто число в контексте (если единицы известны для показателя)
		{
			regexp.MustCompile(`^\s*(\d+\.?\d*)\s`),
			"standalone number",
		},
	}

	for _, p := range patterns {
		matches := p.regex.FindStringSubmatch(text)
		if matches == nil || len(matches) < 2 {
			continue
		}

		valueStr := matches[1]
		value, err := strconv.ParseFloat(valueStr, 64)
		if err != nil {
			continue
		}

		// Проверяем диапазон
		if !isValidValue(value, info) {
			logger.Log.Debugf("Value %.2f out of range for %s (%.2f-%.2f)",
				value, info.DisplayName, info.MinValue, info.MaxValue)
			continue
		}

		unit := ""
		if len(matches) >= 3 {
			unit = matches[2]
		}
		if unit == "" {
			unit = info.DefaultUnit
		}

		return value, unit, true
	}

	return 0, "", false
}

// isValidValue проверяет, что значение в допустимом диапазоне
func isValidValue(value float64, info IndicatorInfo) bool {
	if value <= 0 {
		return false
	}

	// Расширенные границы для валидации
	minThreshold := info.MinValue * 0.05 // 5% от минимума
	maxThreshold := info.MaxValue * 5    // 500% от максимума

	if info.MinValue > 0 && value < minThreshold {
		return false
	}
	if info.MaxValue > 0 && value > maxThreshold {
		return false
	}

	return true
}

// IndicatorInfo - информация о показателе
type IndicatorInfo struct {
	DisplayName string
	Names       []string
	Category    string
	Priority    int
	MinValue    float64
	MaxValue    float64
	DefaultUnit string
}

// knownIndicators - справочник известных показателей
var knownIndicators = map[string]IndicatorInfo{
	// ===== ВИТАМИНЫ =====
	"VITD": {
		DisplayName: "Витамин D",
		Names: []string{
			// Специфичные названия ПЕРВЫМИ (более длинные)
			"витамин d суммарный",
			"25-oh d2 и d3",
			"витамин d (25-oh)",
			"25-oh витамин d",
			"витамин d общий",
			"общий результат",
			// Потом более общие
			"витамин d",
			"витамин д",
			"vitamin d",
			"d общий",
		},
		Category:    "Витамины",
		Priority:    100,
		MinValue:    1,
		MaxValue:    200,
		DefaultUnit: "нг/мл",
	},
	"B12": {
		DisplayName: "Витамин B12",
		Names: []string{
			"витамин b12", "витамин в12", "b12", "в12",
			"кобаламин", "цианокобаламин",
		},
		Category:    "Витамины",
		Priority:    95,
		MinValue:    50,
		MaxValue:    2000,
		DefaultUnit: "пг/мл",
	},
	"FOLATE": {
		DisplayName: "Фолиевая кислота",
		Names: []string{
			"фолиевая кислота", "фолат", "фолаты",
			"витамин b9", "витамин в9",
		},
		Category:    "Витамины",
		Priority:    95,
		MinValue:    1,
		MaxValue:    50,
		DefaultUnit: "нг/мл",
	},

	// ===== ГОРМОНЫ =====
	"TSH": {
		DisplayName: "ТТГ",
		Names: []string{
			"ттг", "тиреотропный гормон", "tsh",
		},
		Category:    "Гормоны",
		Priority:    90,
		MinValue:    0.01,
		MaxValue:    50,
		DefaultUnit: "мМЕ/л",
	},
	"FT4": {
		DisplayName: "Т4 свободный",
		Names: []string{
			"т4 свободный", "т4 св", "ft4", "тироксин свободный",
		},
		Category:    "Гормоны",
		Priority:    90,
		MinValue:    1,
		MaxValue:    50,
		DefaultUnit: "пмоль/л",
	},
	"FT3": {
		DisplayName: "Т3 свободный",
		Names: []string{
			"т3 свободный", "т3 св", "ft3",
		},
		Category:    "Гормоны",
		Priority:    90,
		MinValue:    1,
		MaxValue:    15,
		DefaultUnit: "пмоль/л",
	},
	"ATPO": {
		DisplayName: "АТ-ТПО",
		Names: []string{
			"ат-тпо", "ат тпо", "антитела к тпо",
			"антитела к тиреопероксидазе",
		},
		Category:    "Гормоны",
		Priority:    85,
		MinValue:    0,
		MaxValue:    1000,
		DefaultUnit: "МЕ/мл",
	},
	"ATG": {
		DisplayName: "АТ-ТГ",
		Names: []string{
			"ат-тг", "ат тг", "антитела к тг",
			"антитела к тиреоглобулину",
		},
		Category:    "Гормоны",
		Priority:    85,
		MinValue:    0,
		MaxValue:    1000,
		DefaultUnit: "МЕ/мл",
	},

	// ===== БИОХИМИЯ =====
	"GLU": {
		DisplayName: "Глюкоза",
		Names: []string{
			"глюкоза", "сахар крови", "сахар",
		},
		Category:    "Биохимия",
		Priority:    80,
		MinValue:    1,
		MaxValue:    40,
		DefaultUnit: "ммоль/л",
	},
	"HBA1C": {
		DisplayName: "Гликированный гемоглобин",
		Names: []string{
			"гликированный гемоглобин", "hba1c",
		},
		Category:    "Биохимия",
		Priority:    80,
		MinValue:    3,
		MaxValue:    20,
		DefaultUnit: "%",
	},
	"CREAT": {
		DisplayName: "Креатинин",
		Names: []string{
			"креатинин", "creatinine",
		},
		Category:    "Биохимия",
		Priority:    80,
		MinValue:    20,
		MaxValue:    500,
		DefaultUnit: "мкмоль/л",
	},
	"UREA": {
		DisplayName: "Мочевина",
		Names: []string{
			"мочевина", "urea",
		},
		Category:    "Биохимия",
		Priority:    80,
		MinValue:    1,
		MaxValue:    50,
		DefaultUnit: "ммоль/л",
	},
	"URIC": {
		DisplayName: "Мочевая кислота",
		Names: []string{
			"мочевая кислота", "uric acid",
		},
		Category:    "Биохимия",
		Priority:    80,
		MinValue:    100,
		MaxValue:    700,
		DefaultUnit: "мкмоль/л",
	},
	"CHOL": {
		DisplayName: "Холестерин общий",
		Names: []string{
			"холестерин общий", "холестерин", "общий холестерин",
		},
		Category:    "Биохимия",
		Priority:    80,
		MinValue:    1,
		MaxValue:    15,
		DefaultUnit: "ммоль/л",
	},
	"TRIG": {
		DisplayName: "Триглицериды",
		Names: []string{
			"триглицериды",
		},
		Category:    "Биохимия",
		Priority:    80,
		MinValue:    0.1,
		MaxValue:    10,
		DefaultUnit: "ммоль/л",
	},
	"HDL": {
		DisplayName: "ЛПВП",
		Names: []string{
			"лпвп", "hdl", "липопротеины высокой плотности",
		},
		Category:    "Биохимия",
		Priority:    80,
		MinValue:    0.3,
		MaxValue:    5,
		DefaultUnit: "ммоль/л",
	},
	"LDL": {
		DisplayName: "ЛПНП",
		Names: []string{
			"лпнп", "ldl", "липопротеины низкой плотности",
		},
		Category:    "Биохимия",
		Priority:    80,
		MinValue:    0.5,
		MaxValue:    10,
		DefaultUnit: "ммоль/л",
	},
	"TP": {
		DisplayName: "Общий белок",
		Names: []string{
			"общий белок", "белок общий",
		},
		Category:    "Биохимия",
		Priority:    80,
		MinValue:    40,
		MaxValue:    120,
		DefaultUnit: "г/л",
	},
	"ALB": {
		DisplayName: "Альбумин",
		Names: []string{
			"альбумин",
		},
		Category:    "Биохимия",
		Priority:    80,
		MinValue:    20,
		MaxValue:    70,
		DefaultUnit: "г/л",
	},
	"AST": {
		DisplayName: "АСТ",
		Names: []string{
			"аст", "асат",
		},
		Category:    "Биохимия",
		Priority:    80,
		MinValue:    0,
		MaxValue:    500,
		DefaultUnit: "Ед/л",
	},
	"ALT": {
		DisplayName: "АЛТ",
		Names: []string{
			"алт", "алат",
		},
		Category:    "Биохимия",
		Priority:    80,
		MinValue:    0,
		MaxValue:    500,
		DefaultUnit: "Ед/л",
	},
	"ALP": {
		DisplayName: "Щелочная фосфатаза",
		Names: []string{
			"щелочная фосфатаза", "щф",
		},
		Category:    "Биохимия",
		Priority:    80,
		MinValue:    10,
		MaxValue:    500,
		DefaultUnit: "Ед/л",
	},
	"GGT": {
		DisplayName: "ГГТ",
		Names: []string{
			"ггт", "гамма-гт",
		},
		Category:    "Биохимия",
		Priority:    80,
		MinValue:    0,
		MaxValue:    300,
		DefaultUnit: "Ед/л",
	},
	"TBIL": {
		DisplayName: "Билирубин общий",
		Names: []string{
			"билирубин общий", "общий билирубин", "билирубин",
		},
		Category:    "Биохимия",
		Priority:    80,
		MinValue:    0,
		MaxValue:    200,
		DefaultUnit: "мкмоль/л",
	},
	"DBIL": {
		DisplayName: "Билирубин прямой",
		Names: []string{
			"билирубин прямой", "прямой билирубин",
		},
		Category:    "Биохимия",
		Priority:    80,
		MinValue:    0,
		MaxValue:    50,
		DefaultUnit: "мкмоль/л",
	},
	"FE": {
		DisplayName: "Железо",
		Names: []string{
			"железо сыворотки", "сывороточное железо", "железо",
		},
		Category:    "Биохимия",
		Priority:    80,
		MinValue:    2,
		MaxValue:    50,
		DefaultUnit: "мкмоль/л",
	},
	"FERR": {
		DisplayName: "Ферритин",
		Names: []string{
			"ферритин",
		},
		Category:    "Биохимия",
		Priority:    80,
		MinValue:    5,
		MaxValue:    1000,
		DefaultUnit: "мкг/л",
	},
	"CRP": {
		DisplayName: "С-реактивный белок",
		Names: []string{
			"с-реактивный белок", "срб",
		},
		Category:    "Биохимия",
		Priority:    80,
		MinValue:    0,
		MaxValue:    200,
		DefaultUnit: "мг/л",
	},
	"HOMOC": {
		DisplayName: "Гомоцистеин",
		Names: []string{
			"гомоцистеин",
		},
		Category:    "Биохимия",
		Priority:    80,
		MinValue:    1,
		MaxValue:    50,
		DefaultUnit: "мкмоль/л",
	},
	"INS": {
		DisplayName: "Инсулин",
		Names: []string{
			"инсулин",
		},
		Category:    "Биохимия",
		Priority:    80,
		MinValue:    0.5,
		MaxValue:    100,
		DefaultUnit: "мкЕд/мл",
	},

	// ===== ОАК =====
	"HGB": {
		DisplayName: "Гемоглобин",
		Names: []string{
			"гемоглобин", "hemoglobin", "hgb",
		},
		Category:    "ОАК",
		Priority:    70,
		MinValue:    50,
		MaxValue:    250,
		DefaultUnit: "г/л",
	},
	"RBC": {
		DisplayName: "Эритроциты",
		Names: []string{
			"эритроциты", "erythrocytes", "rbc",
		},
		Category:    "ОАК",
		Priority:    70,
		MinValue:    1,
		MaxValue:    10,
		DefaultUnit: "×10¹²/л",
	},
	"WBC": {
		DisplayName: "Лейкоциты",
		Names: []string{
			"лейкоциты", "leukocytes", "wbc",
		},
		Category:    "ОАК",
		Priority:    70,
		MinValue:    1,
		MaxValue:    50,
		DefaultUnit: "×10⁹/л",
	},
	"PLT": {
		DisplayName: "Тромбоциты",
		Names: []string{
			"тромбоциты", "platelets", "plt",
		},
		Category:    "ОАК",
		Priority:    70,
		MinValue:    50,
		MaxValue:    800,
		DefaultUnit: "×10⁹/л",
	},
	"HCT": {
		DisplayName: "Гематокрит",
		Names: []string{
			"гематокрит", "hct",
		},
		Category:    "ОАК",
		Priority:    70,
		MinValue:    15,
		MaxValue:    70,
		DefaultUnit: "%",
	},
	"MCV": {
		DisplayName: "MCV",
		Names: []string{
			"mcv", "средний объем эритроцита",
		},
		Category:    "ОАК",
		Priority:    70,
		MinValue:    50,
		MaxValue:    150,
		DefaultUnit: "фл",
	},
	"MCH": {
		DisplayName: "MCH",
		Names: []string{
			"mch", "среднее содержание гемоглобина",
		},
		Category:    "ОАК",
		Priority:    70,
		MinValue:    15,
		MaxValue:    50,
		DefaultUnit: "пг",
	},
	"MCHC": {
		DisplayName: "MCHC",
		Names: []string{
			"mchc", "средняя концентрация гемоглобина",
		},
		Category:    "ОАК",
		Priority:    70,
		MinValue:    200,
		MaxValue:    450,
		DefaultUnit: "г/л",
	},
	"ESR": {
		DisplayName: "СОЭ",
		Names: []string{
			"соэ", "скорость оседания эритроцитов",
		},
		Category:    "ОАК",
		Priority:    70,
		MinValue:    0,
		MaxValue:    100,
		DefaultUnit: "мм/ч",
	},
	"NEUT": {
		DisplayName: "Нейтрофилы",
		Names: []string{
			"нейтрофилы",
		},
		Category:    "ОАК",
		Priority:    70,
		MinValue:    0,
		MaxValue:    100,
		DefaultUnit: "%",
	},
	"LYM": {
		DisplayName: "Лимфоциты",
		Names: []string{
			"лимфоциты",
		},
		Category:    "ОАК",
		Priority:    70,
		MinValue:    0,
		MaxValue:    100,
		DefaultUnit: "%",
	},
	"MON": {
		DisplayName: "Моноциты",
		Names: []string{
			"моноциты",
		},
		Category:    "ОАК",
		Priority:    70,
		MinValue:    0,
		MaxValue:    30,
		DefaultUnit: "%",
	},
	"EO": {
		DisplayName: "Эозинофилы",
		Names: []string{
			"эозинофилы",
		},
		Category:    "ОАК",
		Priority:    70,
		MinValue:    0,
		MaxValue:    30,
		DefaultUnit: "%",
	},
	"BAS": {
		DisplayName: "Базофилы",
		Names: []string{
			"базофилы",
		},
		Category:    "ОАК",
		Priority:    70,
		MinValue:    0,
		MaxValue:    10,
		DefaultUnit: "%",
	},

	// ===== МИНЕРАЛЫ =====
	"MG": {
		DisplayName: "Магний",
		Names: []string{
			"магний",
		},
		Category:    "Минералы",
		Priority:    75,
		MinValue:    0.3,
		MaxValue:    2,
		DefaultUnit: "ммоль/л",
	},
	"ZN": {
		DisplayName: "Цинк",
		Names: []string{
			"цинк",
		},
		Category:    "Минералы",
		Priority:    75,
		MinValue:    5,
		MaxValue:    30,
		DefaultUnit: "мкмоль/л",
	},
	"CA": {
		DisplayName: "Кальций",
		Names: []string{
			"кальций общий", "кальций",
		},
		Category:    "Минералы",
		Priority:    75,
		MinValue:    1,
		MaxValue:    4,
		DefaultUnit: "ммоль/л",
	},
	"K": {
		DisplayName: "Калий",
		Names: []string{
			"калий",
		},
		Category:    "Минералы",
		Priority:    75,
		MinValue:    2,
		MaxValue:    8,
		DefaultUnit: "ммоль/л",
	},
	"NA": {
		DisplayName: "Натрий",
		Names: []string{
			"натрий",
		},
		Category:    "Минералы",
		Priority:    75,
		MinValue:    100,
		MaxValue:    180,
		DefaultUnit: "ммоль/л",
	},
	"CU": {
		DisplayName: "Медь",
		Names: []string{
			"медь",
		},
		Category:    "Минералы",
		Priority:    75,
		MinValue:    5,
		MaxValue:    35,
		DefaultUnit: "мкмоль/л",
	},

	// ===== КОПРОГРАММА =====
	"COP_PH": {
		DisplayName: "pH кала",
		Names: []string{
			"реакция ph",
		},
		Category:    "Копрограмма",
		Priority:    60,
		MinValue:    4,
		MaxValue:    9,
		DefaultUnit: "",
	},
}
