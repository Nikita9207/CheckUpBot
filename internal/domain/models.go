package domain

// Gender - пол пациента
type Gender string

const (
	GenderMale    Gender = "male"
	GenderFemale  Gender = "female"
	GenderUnknown Gender = "unknown"
)

// Status - статус показателя
type Status string

const (
	StatusNormal   Status = "normal"
	StatusLow      Status = "low"
	StatusHigh     Status = "high"
	StatusCritical Status = "critical"
)

// ReferenceValue - референсное значение из Excel
type ReferenceValue struct {
	Code        string   // Код показателя
	Name        string   // Название
	Aliases     []string // Альтернативные названия для поиска
	Unit        string   // Единица измерения
	MaleMin     float64
	MaleMax     float64
	FemaleMin   float64
	FemaleMax   float64
	Description string // Описание показателя
	LowAdvice   string // Рекомендация при низком значении
	HighAdvice  string // Рекомендация при высоком значении
	Category    string // Категория (Общий анализ, Биохимия и т.д.)
}

// ExtractedIndicator - извлечённый показатель из файла
type ExtractedIndicator struct {
	Name         string  // Название показателя
	OriginalName string  // Оригинальное название из файла
	Code         string  // Код показателя (например, "WBC")
	Value        float64 // Значение
	Unit         string  // Единица измерения
	Source       string  // Исходный текст
	Priority     int     // Приоритет для сортировки
	Category     string  // Категория (кровь, биохимия и т.д.)
}

// AnalysisResult - результат анализа показателя
type AnalysisResult struct {
	Code           string
	Name           string
	OriginalName   string // Как было в документе
	Value          float64
	Unit           string
	RefMin         float64
	RefMax         float64
	Status         Status
	Deviation      float64 // Отклонение в %
	Description    string
	Recommendation string
}

// AnalysisReport - полный отчёт
type AnalysisReport struct {
	PatientInfo    PatientInfo
	AnalysisDate   string
	Results        []AnalysisResult
	UnmatchedItems []ExtractedIndicator // Показатели, не найденные в справочнике
	Summary        ReportSummary
	Warnings       []string
}

// ReportSummary - сводка по отчёту
type ReportSummary struct {
	TotalFound   int
	TotalMatched int
	Normal       int
	Low          int
	High         int
	Critical     int
}

// PatientInfo - информация о пациенте
type PatientInfo struct {
	Gender Gender
	Age    int
}
