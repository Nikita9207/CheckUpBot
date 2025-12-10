package report

import (
	"fmt"
	"time"

	"github.com/xuri/excelize/v2"

	"CheckUpBot/internal/domain"
)

type ExcelReportGenerator struct{}

func NewExcelReportGenerator() *ExcelReportGenerator {
	return &ExcelReportGenerator{}
}

func (g *ExcelReportGenerator) Generate(report *domain.AnalysisReport, outputPath string) error {
	f := excelize.NewFile()
	defer f.Close()

	sheetName := "Результаты анализа"
	index, _ := f.NewSheet(sheetName)
	f.DeleteSheet("Sheet1")
	f.SetActiveSheet(index)

	// === СТИЛИ ===
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 11, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"4472C4"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
		},
	})

	titleStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 16},
		Alignment: &excelize.Alignment{Horizontal: "center"},
	})

	subtitleStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 12},
		Alignment: &excelize.Alignment{Horizontal: "left"},
	})

	normalStyle, _ := f.NewStyle(&excelize.Style{
		Fill: excelize.Fill{Type: "pattern", Color: []string{"C6EFCE"}, Pattern: 1},
		Font: &excelize.Font{Color: "006100"},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
		},
		Alignment: &excelize.Alignment{WrapText: true, Vertical: "center"},
	})

	lowStyle, _ := f.NewStyle(&excelize.Style{
		Fill: excelize.Fill{Type: "pattern", Color: []string{"FFEB9C"}, Pattern: 1},
		Font: &excelize.Font{Color: "9C5700"},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
		},
		Alignment: &excelize.Alignment{WrapText: true, Vertical: "center"},
	})

	highStyle, _ := f.NewStyle(&excelize.Style{
		Fill: excelize.Fill{Type: "pattern", Color: []string{"FFC7CE"}, Pattern: 1},
		Font: &excelize.Font{Color: "9C0006"},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
		},
		Alignment: &excelize.Alignment{WrapText: true, Vertical: "center"},
	})

	criticalStyle, _ := f.NewStyle(&excelize.Style{
		Fill: excelize.Fill{Type: "pattern", Color: []string{"FF0000"}, Pattern: 1},
		Font: &excelize.Font{Bold: true, Color: "FFFFFF"},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
		},
		Alignment: &excelize.Alignment{WrapText: true, Vertical: "center"},
	})

	defaultStyle, _ := f.NewStyle(&excelize.Style{
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
		},
		Alignment: &excelize.Alignment{WrapText: true, Vertical: "center"},
	})

	// === ЗАГОЛОВОК ===
	f.SetCellValue(sheetName, "A1", "РАСШИФРОВКА АНАЛИЗА КРОВИ")
	f.MergeCell(sheetName, "A1", "H1")
	f.SetCellStyle(sheetName, "A1", "H1", titleStyle)
	f.SetRowHeight(sheetName, 1, 30)

	// === ИНФОРМАЦИЯ О ПАЦИЕНТЕ ===
	row := 3
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Информация о пациенте:")
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), subtitleStyle)
	row++

	gender := "Не указан"
	if report.PatientInfo.Gender == domain.GenderMale {
		gender = "Мужской"
	} else if report.PatientInfo.Gender == domain.GenderFemale {
		gender = "Женский"
	}

	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Пол:")
	f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), gender)
	row++

	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Возраст:")
	f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), fmt.Sprintf("%d лет", report.PatientInfo.Age))
	row++

	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Дата отчёта:")
	f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), time.Now().Format("02.01.2006 15:04"))
	row++

	// === СВОДКА ===
	row += 2
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Сводка:")
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), subtitleStyle)
	row++

	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Всего распознано показателей:")
	f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), report.Summary.TotalFound)
	row++

	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Сопоставлено с нормами:")
	f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), report.Summary.TotalMatched)
	row++

	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "В норме:")
	f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), report.Summary.Normal)
	row++

	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Ниже нормы:")
	f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), report.Summary.Low)
	row++

	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Выше нормы:")
	f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), report.Summary.High)
	row++

	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Критические отклонения:")
	f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), report.Summary.Critical)
	row++

	// === ТАБЛИЦА РЕЗУЛЬТАТОВ ===
	row += 2
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Результаты анализа:")
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), subtitleStyle)
	row++

	// Заголовки таблицы
	headers := []string{"Показатель", "Результат", "Ед. изм.", "Мин. норма", "Макс. норма", "Статус", "Отклонение", "Рекомендация"}
	for i, h := range headers {
		cell := fmt.Sprintf("%c%d", 'A'+i, row)
		f.SetCellValue(sheetName, cell, h)
		f.SetCellStyle(sheetName, cell, cell, headerStyle)
	}

	// Ширина колонок
	f.SetColWidth(sheetName, "A", "A", 25)
	f.SetColWidth(sheetName, "B", "B", 12)
	f.SetColWidth(sheetName, "C", "C", 12)
	f.SetColWidth(sheetName, "D", "D", 12)
	f.SetColWidth(sheetName, "E", "E", 12)
	f.SetColWidth(sheetName, "F", "F", 15)
	f.SetColWidth(sheetName, "G", "G", 12)
	f.SetColWidth(sheetName, "H", "H", 50)

	f.SetRowHeight(sheetName, row, 25)
	row++

	// Данные
	for _, r := range report.Results {
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), r.Name)
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), r.Value)
		f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), r.Unit)
		f.SetCellValue(sheetName, fmt.Sprintf("D%d", row), r.RefMin)
		f.SetCellValue(sheetName, fmt.Sprintf("E%d", row), r.RefMax)

		statusText := "Норма"
		style := normalStyle
		switch r.Status {
		case domain.StatusLow:
			statusText = "↓ Ниже нормы"
			style = lowStyle
		case domain.StatusHigh:
			statusText = "↑ Выше нормы"
			style = highStyle
		case domain.StatusCritical:
			statusText = "⚠ КРИТИЧНО"
			style = criticalStyle
		}

		f.SetCellValue(sheetName, fmt.Sprintf("F%d", row), statusText)

		if r.Deviation > 0 {
			f.SetCellValue(sheetName, fmt.Sprintf("G%d", row), fmt.Sprintf("%.1f%%", r.Deviation))
		} else {
			f.SetCellValue(sheetName, fmt.Sprintf("G%d", row), "-")
		}

		f.SetCellValue(sheetName, fmt.Sprintf("H%d", row), r.Recommendation)

		// Применяем стиль
		f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("H%d", row), style)
		f.SetRowHeight(sheetName, row, 35)
		row++
	}

	// === НЕРАСПОЗНАННЫЕ ПОКАЗАТЕЛИ ===
	if len(report.UnmatchedItems) > 0 {
		row += 2
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Нераспознанные показатели:")
		f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), subtitleStyle)
		row++

		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Название")
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), "Значение")
		f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), "Ед. изм.")
		f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row), headerStyle)
		row++

		for _, u := range report.UnmatchedItems {
			f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), u.OriginalName)
			f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), u.Value)
			f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), u.Unit)
			f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row), defaultStyle)
			row++
		}
	}

	// === ПРЕДУПРЕЖДЕНИЯ ===
	if len(report.Warnings) > 0 {
		row += 2
		warningStyle, _ := f.NewStyle(&excelize.Style{
			Font: &excelize.Font{Bold: true, Color: "FF0000", Size: 11},
		})

		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "ВАЖНЫЕ ПРЕДУПРЕЖДЕНИЯ:")
		f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), warningStyle)
		row++

		for _, w := range report.Warnings {
			f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), w)
			f.MergeCell(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("H%d", row))
			row++
		}
	}

	// === ДИСКЛЕЙМЕР ===
	row += 2
	disclaimer := "ВНИМАНИЕ: Данный отчёт носит информационный характер и НЕ является медицинским диагнозом. " +
		"При наличии отклонений от нормы рекомендуется консультация квалифицированного врача. " +
		"Референсные значения могут отличаться в зависимости от лаборатории и методов исследования."

	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), disclaimer)
	f.MergeCell(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("H%d", row))

	disclaimerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Italic: true, Size: 10, Color: "666666"},
		Alignment: &excelize.Alignment{WrapText: true},
	})
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("H%d", row), disclaimerStyle)
	f.SetRowHeight(sheetName, row, 50)

	return f.SaveAs(outputPath)
}
