// internal/report/pdf_report.go
package report

import (
	"fmt"
	"time"

	"github.com/jung-kurt/gofpdf"

	"CheckUpBot/internal/domain"
)

type PDFReportGenerator struct {
	fontPath string
}

func NewPDFReportGenerator() *PDFReportGenerator {
	return &PDFReportGenerator{}
}

func (g *PDFReportGenerator) Generate(report *domain.AnalysisReport, outputPath string) error {
	pdf := gofpdf.New("P", "mm", "A4", "")

	// Используем встроенные шрифты с поддержкой кириллицы
	pdf.AddUTF8Font("DejaVu", "", "fonts/DejaVuSans.ttf")
	pdf.AddUTF8Font("DejaVu", "B", "fonts/DejaVuSans-Bold.ttf")
	pdf.AddUTF8Font("DejaVu", "I", "fonts/DejaVuSans-Oblique.ttf")

	pdf.SetAutoPageBreak(true, 15)
	pdf.AddPage()

	// Заголовок
	pdf.SetFont("DejaVu", "B", 18)
	pdf.SetTextColor(0, 0, 0)
	pdf.CellFormat(190, 12, "РАСШИФРОВКА АНАЛИЗА КРОВИ", "", 1, "C", false, 0, "")
	pdf.Ln(8)

	// Информация о пациенте
	pdf.SetFont("DejaVu", "B", 12)
	pdf.CellFormat(190, 8, "Информация о пациенте", "", 1, "L", false, 0, "")

	pdf.SetFont("DejaVu", "", 11)
	gender := "Не указан"
	if report.PatientInfo.Gender == domain.GenderMale {
		gender = "Мужской"
	} else if report.PatientInfo.Gender == domain.GenderFemale {
		gender = "Женский"
	}
	pdf.CellFormat(190, 6, fmt.Sprintf("Пол: %s    Возраст: %d лет    Дата: %s",
		gender, report.PatientInfo.Age, time.Now().Format("02.01.2006")), "", 1, "L", false, 0, "")
	pdf.Ln(5)

	// Сводка
	pdf.SetFont("DejaVu", "B", 12)
	pdf.CellFormat(190, 8, "Сводка", "", 1, "L", false, 0, "")

	pdf.SetFont("DejaVu", "", 10)
	pdf.CellFormat(190, 5, fmt.Sprintf("Распознано показателей: %d", report.Summary.TotalFound), "", 1, "L", false, 0, "")
	pdf.CellFormat(190, 5, fmt.Sprintf("Сопоставлено с нормами: %d", report.Summary.TotalMatched), "", 1, "L", false, 0, "")

	// Статистика с цветами
	pdf.SetTextColor(0, 128, 0)
	pdf.CellFormat(50, 5, fmt.Sprintf("В норме: %d", report.Summary.Normal), "", 0, "L", false, 0, "")

	if report.Summary.Low > 0 {
		pdf.SetTextColor(180, 100, 0)
		pdf.CellFormat(50, 5, fmt.Sprintf("Ниже нормы: %d", report.Summary.Low), "", 0, "L", false, 0, "")
	}

	if report.Summary.High > 0 {
		pdf.SetTextColor(200, 0, 0)
		pdf.CellFormat(50, 5, fmt.Sprintf("Выше нормы: %d", report.Summary.High), "", 0, "L", false, 0, "")
	}

	if report.Summary.Critical > 0 {
		pdf.SetTextColor(255, 0, 0)
		pdf.CellFormat(40, 5, fmt.Sprintf("Критические: %d", report.Summary.Critical), "", 0, "L", false, 0, "")
	}
	pdf.Ln(10)

	// Предупреждения
	if len(report.Warnings) > 0 {
		pdf.SetTextColor(255, 0, 0)
		pdf.SetFont("DejaVu", "B", 11)
		pdf.CellFormat(190, 7, "ВАЖНЫЕ ПРЕДУПРЕЖДЕНИЯ:", "", 1, "L", false, 0, "")
		pdf.SetFont("DejaVu", "", 10)
		for _, w := range report.Warnings {
			pdf.MultiCell(190, 5, w, "", "L", false)
		}
		pdf.Ln(5)
	}

	pdf.SetTextColor(0, 0, 0)

	// Таблица результатов
	pdf.SetFont("DejaVu", "B", 12)
	pdf.CellFormat(190, 8, "Результаты анализа", "", 1, "L", false, 0, "")

	// Заголовки таблицы
	pdf.SetFont("DejaVu", "B", 9)
	pdf.SetFillColor(68, 114, 196)
	pdf.SetTextColor(255, 255, 255)

	colWidths := []float64{45, 22, 20, 20, 20, 63}
	headers := []string{"Показатель", "Результат", "Мин", "Макс", "Статус", "Рекомендация"}

	for i, h := range headers {
		pdf.CellFormat(colWidths[i], 8, h, "1", 0, "C", true, 0, "")
	}
	pdf.Ln(-1)

	// Данные таблицы
	pdf.SetFont("DejaVu", "", 8)

	for _, r := range report.Results {
		// Определяем цвет строки
		switch r.Status {
		case domain.StatusNormal:
			pdf.SetFillColor(198, 239, 206)
			pdf.SetTextColor(0, 97, 0)
		case domain.StatusLow:
			pdf.SetFillColor(255, 235, 156)
			pdf.SetTextColor(156, 87, 0)
		case domain.StatusHigh:
			pdf.SetFillColor(255, 199, 206)
			pdf.SetTextColor(156, 0, 6)
		case domain.StatusCritical:
			pdf.SetFillColor(255, 0, 0)
			pdf.SetTextColor(255, 255, 255)
		}

		// Определяем высоту строки
		rowHeight := float64(7)

		// Данные строки
		pdf.CellFormat(colWidths[0], rowHeight, truncate(r.Name, 20), "1", 0, "L", true, 0, "")
		pdf.CellFormat(colWidths[1], rowHeight, fmt.Sprintf("%.2f %s", r.Value, r.Unit), "1", 0, "C", true, 0, "")
		pdf.CellFormat(colWidths[2], rowHeight, fmt.Sprintf("%.1f", r.RefMin), "1", 0, "C", true, 0, "")
		pdf.CellFormat(colWidths[3], rowHeight, fmt.Sprintf("%.1f", r.RefMax), "1", 0, "C", true, 0, "")

		statusText := "Норма"
		switch r.Status {
		case domain.StatusLow:
			statusText = "Ниже"
		case domain.StatusHigh:
			statusText = "Выше"
		case domain.StatusCritical:
			statusText = "КРИТИЧ."
		}
		pdf.CellFormat(colWidths[4], rowHeight, statusText, "1", 0, "C", true, 0, "")
		pdf.CellFormat(colWidths[5], rowHeight, truncate(r.Recommendation, 35), "1", 0, "L", true, 0, "")
		pdf.Ln(-1)
	}

	pdf.SetTextColor(0, 0, 0)

	// Нераспознанные показатели
	if len(report.UnmatchedItems) > 0 {
		pdf.Ln(5)
		pdf.SetFont("DejaVu", "B", 10)
		pdf.CellFormat(190, 7, fmt.Sprintf("Нераспознанные показатели (%d):", len(report.UnmatchedItems)), "", 1, "L", false, 0, "")

		pdf.SetFont("DejaVu", "", 9)
		for _, u := range report.UnmatchedItems {
			pdf.CellFormat(190, 5, fmt.Sprintf("- %s: %.2f %s", u.OriginalName, u.Value, u.Unit), "", 1, "L", false, 0, "")
		}
	}

	// Дисклеймер
	pdf.Ln(10)
	pdf.SetFont("DejaVu", "I", 8)
	pdf.SetTextColor(100, 100, 100)
	disclaimer := "ВНИМАНИЕ: Данный отчёт носит информационный характер и НЕ является медицинским диагнозом. " +
		"При наличии отклонений от нормы рекомендуется консультация квалифицированного врача. " +
		"Референсные значения могут отличаться в зависимости от лаборатории."
	pdf.MultiCell(190, 4, disclaimer, "", "C", false)

	return pdf.OutputFileAndClose(outputPath)
}

func truncate(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen-3]) + "..."
}
