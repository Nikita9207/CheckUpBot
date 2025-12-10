package analyzer

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"CheckUpBot/internal/domain"
	"CheckUpBot/internal/reference"
)

type Analyzer struct {
	refLoader *reference.ReferenceLoader
}

func NewAnalyzer(refLoader *reference.ReferenceLoader) *Analyzer {
	return &Analyzer{
		refLoader: refLoader,
	}
}

// Analyze анализирует извлечённые показатели
func (a *Analyzer) Analyze(indicators []domain.ExtractedIndicator, patientInfo domain.PatientInfo) *domain.AnalysisReport {
	var results []domain.AnalysisResult
	var unmatched []domain.ExtractedIndicator
	var warnings []string

	for _, ind := range indicators {
		// Ищем референсное значение
		ref, found := a.refLoader.FindReference(ind.OriginalName)
		if !found {
			unmatched = append(unmatched, ind)
			continue
		}

		// Получаем референс в зависимости от пола
		var refMin, refMax float64
		switch patientInfo.Gender {
		case domain.GenderMale:
			refMin = ref.MaleMin
			refMax = ref.MaleMax
		case domain.GenderFemale:
			refMin = ref.FemaleMin
			refMax = ref.FemaleMax
		default:
			// Если пол не указан, берём среднее
			refMin = (ref.MaleMin + ref.FemaleMin) / 2
			refMax = (ref.MaleMax + ref.FemaleMax) / 2
		}

		// Определяем статус
		status := a.determineStatus(ind.Value, refMin, refMax)

		// Рассчитываем отклонение
		deviation := a.calculateDeviation(ind.Value, refMin, refMax)

		// Формируем рекомендацию
		recommendation := a.getRecommendation(ref, status)

		// Используем единицу измерения из референса, если не найдена в документе
		unit := ind.Unit
		if unit == "" {
			unit = ref.Unit
		}

		result := domain.AnalysisResult{
			Code:           ref.Code,
			Name:           ref.Name,
			OriginalName:   ind.OriginalName,
			Value:          ind.Value,
			Unit:           unit,
			RefMin:         refMin,
			RefMax:         refMax,
			Status:         status,
			Deviation:      deviation,
			Description:    ref.Description,
			Recommendation: recommendation,
		}

		results = append(results, result)

		// Добавляем предупреждения для критических значений
		if status == domain.StatusCritical {
			warnings = append(warnings,
				fmt.Sprintf("⚠️ Критическое отклонение: %s = %.2f (норма: %.2f-%.2f)", ref.Name, ind.Value, refMin, refMax))
		}
	}

	// Сортируем результаты по статусу (критические первые)
	sort.Slice(results, func(i, j int) bool {
		return statusPriority(results[i].Status) > statusPriority(results[j].Status)
	})

	// Формируем сводку
	summary := a.calculateSummary(results, len(indicators))

	return &domain.AnalysisReport{
		PatientInfo:    patientInfo,
		Results:        results,
		UnmatchedItems: unmatched,
		Summary:        summary,
		Warnings:       warnings,
	}
}

func (a *Analyzer) determineStatus(value, min, max float64) domain.Status {
	// Критические отклонения - более 50% от границы нормы
	criticalLowThreshold := min * 0.5
	criticalHighThreshold := max * 1.5

	if min > 0 && value < criticalLowThreshold {
		return domain.StatusCritical
	}
	if value > criticalHighThreshold {
		return domain.StatusCritical
	}
	if value < min {
		return domain.StatusLow
	}
	if value > max {
		return domain.StatusHigh
	}
	return domain.StatusNormal
}

func (a *Analyzer) calculateDeviation(value, min, max float64) float64 {
	if value >= min && value <= max {
		return 0
	}
	if value < min && min > 0 {
		return math.Round(((min-value)/min)*100*10) / 10
	}
	if value > max && max > 0 {
		return math.Round(((value-max)/max)*100*10) / 10
	}
	return 0
}

func (a *Analyzer) getRecommendation(ref *domain.ReferenceValue, status domain.Status) string {
	switch status {
	case domain.StatusLow, domain.StatusCritical:
		if ref.LowAdvice != "" {
			return ref.LowAdvice
		}
		return "Показатель ниже нормы. Рекомендуется консультация врача."
	case domain.StatusHigh:
		if ref.HighAdvice != "" {
			return ref.HighAdvice
		}
		return "Показатель выше нормы. Рекомендуется консультация врача."
	default:
		return "Показатель в пределах нормы."
	}
}

func (a *Analyzer) calculateSummary(results []domain.AnalysisResult, totalExtracted int) domain.ReportSummary {
	summary := domain.ReportSummary{
		TotalFound:   totalExtracted,
		TotalMatched: len(results),
	}

	for _, r := range results {
		switch r.Status {
		case domain.StatusNormal:
			summary.Normal++
		case domain.StatusLow:
			summary.Low++
		case domain.StatusHigh:
			summary.High++
		case domain.StatusCritical:
			summary.Critical++
		}
	}

	return summary
}

func statusPriority(s domain.Status) int {
	switch s {
	case domain.StatusCritical:
		return 4
	case domain.StatusHigh:
		return 3
	case domain.StatusLow:
		return 2
	default:
		return 1
	}
}

// GenerateTextSummary создаёт текстовое резюме для отправки в Telegram
func (a *Analyzer) GenerateTextSummary(report *domain.AnalysisReport) string {
	var sb strings.Builder

	sb.WriteString("📋 *РЕЗУЛЬТАТЫ АНАЛИЗА*\n\n")

	// Сводка
	sb.WriteString("📊 *Сводка:*\n")
	sb.WriteString(fmt.Sprintf("• Распознано показателей: %d\n", report.Summary.TotalFound))
	sb.WriteString(fmt.Sprintf("• Сопоставлено с нормами: %d\n", report.Summary.TotalMatched))
	sb.WriteString(fmt.Sprintf("• ✅ В норме: %d\n", report.Summary.Normal))

	if report.Summary.Low > 0 {
		sb.WriteString(fmt.Sprintf("• 🔽 Ниже нормы: %d\n", report.Summary.Low))
	}
	if report.Summary.High > 0 {
		sb.WriteString(fmt.Sprintf("• 🔼 Выше нормы: %d\n", report.Summary.High))
	}
	if report.Summary.Critical > 0 {
		sb.WriteString(fmt.Sprintf("• 🚨 Критические: %d\n", report.Summary.Critical))
	}

	// Предупреждения
	if len(report.Warnings) > 0 {
		sb.WriteString("\n⚠️ *ВНИМАНИЕ:*\n")
		for _, w := range report.Warnings {
			sb.WriteString(w + "\n")
		}
	}

	// Показатели с отклонениями
	var abnormal []domain.AnalysisResult
	for _, r := range report.Results {
		if r.Status != domain.StatusNormal {
			abnormal = append(abnormal, r)
		}
	}

	if len(abnormal) > 0 {
		sb.WriteString("\n📌 *Отклонения:*\n")
		for _, r := range abnormal {
			icon := "🔽"
			if r.Status == domain.StatusHigh {
				icon = "🔼"
			} else if r.Status == domain.StatusCritical {
				icon = "🚨"
			}
			sb.WriteString(fmt.Sprintf("%s %s: %.2f (норма: %.2f-%.2f)\n",
				icon, r.Name, r.Value, r.RefMin, r.RefMax))
		}
	}

	// Нераспознанные показатели
	if len(report.UnmatchedItems) > 0 {
		sb.WriteString(fmt.Sprintf("\nℹ️ Не удалось сопоставить: %d показателей\n", len(report.UnmatchedItems)))
	}

	sb.WriteString("\n_Подробный отчёт во вложенном файле_ ⬇️")

	return sb.String()
}
