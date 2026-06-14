package services

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"bandao-backend/internal/config"
)

var ErrUnsupportedTask = errors.New("unsupported task type")

func convertPDFToDOC(inputPath, outputPath string) error {
	outputDir := filepath.Dir(outputPath)
	cmd := exec.Command("libreoffice",
		"--headless",
		"--convert-to", "doc",
		"--outdir", outputDir,
		inputPath,
	)
	return cmd.Run()
}

// convertWithLibreOffice calls local or remote LibreOffice based on config.
// If cfg.Convert.LibreOfficeAPIURL is set, uses HTTP API; otherwise uses local exec.Command.
func convertWithLibreOffice(cfg *config.Config, inputPath, outputFormat, outputPath string) error {
	if cfg.Convert.LibreOfficeAPIURL != "" {
		return convertViaHTTP(cfg, inputPath, outputFormat, outputPath)
	}
	return convertLocal(cfg, inputPath, outputFormat, outputPath)
}

func convertLocal(cfg *config.Config, inputPath, outputFormat, outputPath string) error {
	outputDir := filepath.Dir(outputPath)
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, cfg.Convert.LibreOfficePath,
		"--headless",
		"--convert-to", outputFormat,
		"--outdir", outputDir,
		inputPath,
	)
	return cmd.Run()
}

func convertViaHTTP(cfg *config.Config, inputPath, outputFormat, outputPath string) error {
	fileData, err := os.ReadFile(inputPath)
	if err != nil {
		return fmt.Errorf("read file: %w", err)
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	part, err := writer.CreateFormFile("file", filepath.Base(inputPath))
	if err != nil {
		return fmt.Errorf("create form file: %w", err)
	}
	if _, err := part.Write(fileData); err != nil {
		return fmt.Errorf("write file: %w", err)
	}

	if err := writer.WriteField("target_format", outputFormat); err != nil {
		return fmt.Errorf("write field: %w", err)
	}
	writer.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	url := cfg.Convert.LibreOfficeAPIURL + "/convert"
	req, err := http.NewRequestWithContext(ctx, "POST", url, &body)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if cfg.Convert.LibreOfficeSecret != "" {
		req.Header.Set("X-Convert-Secret", cfg.Convert.LibreOfficeSecret)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("remote error (%d): %s", resp.StatusCode, string(respBody))
	}

	outFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("create output: %w", err)
	}
	defer outFile.Close()

	if _, err := io.Copy(outFile, resp.Body); err != nil {
		return fmt.Errorf("save output: %w", err)
	}

	return nil
}

// OutputExt returns the file extension for a given LibreOffice output format.
func OutputExt(format string) string {
	switch format {
	case "doc", "docx":
		return "." + format
	case "pdf":
		return ".pdf"
	case "html", "htm":
		return ".html"
	case "rtf":
		return ".rtf"
	case "txt":
		return ".txt"
	case "odt":
		return ".odt"
	case "ods":
		return ".ods"
	case "odp":
		return ".odp"
	case "xlsx":
		return ".xlsx"
	case "pptx":
		return ".pptx"
	case "csv":
		return ".csv"
	default:
		return "." + format
	}
}
