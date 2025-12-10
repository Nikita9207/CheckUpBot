package report

import (
	"CheckUpBot/internal/domain"
)

type ReportGenerator interface {
	Generate(report *domain.AnalysisReport, outputPath string) error
}

// GenerateReports создаёт оба формата отчёта
func GenerateReports(report *domain.AnalysisReport, excelPath, pdfPath string) error {
	// Генерируем Excel
	excelGen := NewExcelReportGenerator()
	if err := excelGen.Generate(report, excelPath); err != nil {
		return err
	}

	// Генерируем PDF
	pdfGen := NewPDFReportGenerator()
	if err := pdfGen.Generate(report, pdfPath); err != nil {
		return err
	}

	return nil
}
