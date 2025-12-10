package parser

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/ledongthuc/pdf"

	"CheckUpBot/pkg/logger"
)

var tesseractAvailable bool
var tesseractChecked bool

func checkTesseract() {
	if tesseractChecked {
		return
	}
	tesseractChecked = true
	_, err := exec.LookPath("tesseract")
	tesseractAvailable = err == nil
	logger.Log.Infof("Tesseract available: %v", tesseractAvailable)
}

// ExtractText извлекает текст из файла
func ExtractText(filePath string) (string, error) {
	checkTesseract()

	info, err := os.Stat(filePath)
	if err != nil {
		return "", fmt.Errorf("file not found: %s", filePath)
	}

	if info.Size() == 0 {
		return "", fmt.Errorf("file is empty: %s", filePath)
	}

	logger.Log.Infof("Extracting text from: %s (size: %d bytes)", filePath, info.Size())

	ext := strings.ToLower(filepath.Ext(filePath))

	switch ext {
	case ".pdf":
		text, err := extractFromPDF(filePath)
		if err != nil {
			logger.Log.Warnf("PDF text extraction failed: %v", err)
			// Пробуем OCR если PDF сканированный
			if tesseractAvailable {
				logger.Log.Info("Trying OCR for scanned PDF...")
				return extractFromPDFWithOCR(filePath)
			}
			return "", err
		}
		return text, nil
	case ".jpg", ".jpeg", ".png", ".bmp", ".tiff", ".webp":
		return extractFromImage(filePath)
	default:
		return "", fmt.Errorf("unsupported file format: %s", ext)
	}
}

// extractFromPDF извлекает текст из PDF
func extractFromPDF(filePath string) (string, error) {
	f, r, err := pdf.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to open PDF: %w", err)
	}
	defer f.Close()

	var buf bytes.Buffer

	totalPages := r.NumPage()
	logger.Log.Infof("PDF has %d pages", totalPages)

	for pageNum := 1; pageNum <= totalPages; pageNum++ {
		page := r.Page(pageNum)
		if page.V.IsNull() {
			continue
		}

		text, err := page.GetPlainText(nil)
		if err != nil {
			logger.Log.Warnf("Failed to extract text from page %d: %v", pageNum, err)
			continue
		}

		buf.WriteString(text)
		buf.WriteString("\n")
	}

	result := buf.String()
	logger.Log.Infof("Extracted %d characters from PDF", len(result))

	// Проверяем, что текст не пустой и содержит осмысленные данные
	cleanText := strings.TrimSpace(result)
	if len(cleanText) < 50 {
		return "", fmt.Errorf("PDF contains very little text (%d chars), may be scanned", len(cleanText))
	}

	return result, nil
}

// extractFromPDFWithOCR конвертирует PDF в изображения и применяет OCR
func extractFromPDFWithOCR(filePath string) (string, error) {
	// Проверяем наличие pdftoppm (часть poppler-utils)
	_, err := exec.LookPath("pdftoppm")
	if err != nil {
		return "", fmt.Errorf("pdftoppm not found, cannot OCR PDF")
	}

	// Создаем временную директорию для изображений
	tmpDir, err := os.MkdirTemp("", "pdf-ocr-*")
	if err != nil {
		return "", fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	// Конвертируем PDF в изображения
	outputPrefix := filepath.Join(tmpDir, "page")
	cmd := exec.Command("pdftoppm", "-png", "-r", "300", filePath, outputPrefix)
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("failed to convert PDF to images: %w", err)
	}

	// Ищем созданные изображения
	files, err := filepath.Glob(filepath.Join(tmpDir, "page-*.png"))
	if err != nil || len(files) == 0 {
		return "", fmt.Errorf("no images generated from PDF")
	}

	logger.Log.Infof("Generated %d images from PDF for OCR", len(files))

	// Применяем OCR к каждому изображению
	var allText strings.Builder
	for _, imgFile := range files {
		text, err := extractFromImage(imgFile)
		if err != nil {
			logger.Log.Warnf("OCR failed for %s: %v", imgFile, err)
			continue
		}
		allText.WriteString(text)
		allText.WriteString("\n")
	}

	result := allText.String()
	if len(strings.TrimSpace(result)) < 20 {
		return "", fmt.Errorf("OCR produced no readable text")
	}

	return result, nil
}

// extractFromImage извлекает текст через Tesseract OCR
func extractFromImage(filePath string) (string, error) {
	checkTesseract()

	if !tesseractAvailable {
		return "", fmt.Errorf("Tesseract OCR not installed")
	}

	info, err := os.Stat(filePath)
	if err != nil {
		return "", fmt.Errorf("image file not found: %s", filePath)
	}

	if info.Size() == 0 {
		return "", fmt.Errorf("image file is empty")
	}

	var stdout, stderr bytes.Buffer

	// Пробуем с русским и английским
	cmd := exec.Command("tesseract", filePath, "stdout", "-l", "rus+eng", "--psm", "6")
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()
	if err != nil {
		logger.Log.Warnf("Tesseract rus+eng failed: %v, stderr: %s", err, stderr.String())

		// Пробуем только с русским
		stdout.Reset()
		stderr.Reset()

		cmd = exec.Command("tesseract", filePath, "stdout", "-l", "rus", "--psm", "6")
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr

		err = cmd.Run()
		if err != nil {
			// Пробуем только с английским
			stdout.Reset()
			stderr.Reset()

			cmd = exec.Command("tesseract", filePath, "stdout", "-l", "eng", "--psm", "6")
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr

			err = cmd.Run()
			if err != nil {
				return "", fmt.Errorf("OCR failed: %v", err)
			}
		}
	}

	text := stdout.String()
	logger.Log.Infof("OCR extracted %d characters", len(text))

	if len(strings.TrimSpace(text)) < 10 {
		return "", fmt.Errorf("could not recognize text in the image")
	}

	return text, nil
}

// IsSupported проверяет, поддерживается ли формат файла
func IsSupported(filename string) bool {
	checkTesseract()

	ext := strings.ToLower(filepath.Ext(filename))

	if ext == ".pdf" {
		return true
	}

	if tesseractAvailable {
		imageExts := []string{".jpg", ".jpeg", ".png", ".bmp", ".tiff", ".webp"}
		for _, s := range imageExts {
			if ext == s {
				return true
			}
		}
	}

	return false
}

// IsTesseractAvailable возвращает true, если Tesseract установлен
func IsTesseractAvailable() bool {
	checkTesseract()
	return tesseractAvailable
}
