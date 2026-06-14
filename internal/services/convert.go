package services

import (
	"errors"
	"os/exec"
	"path/filepath"
)

var ErrUnsupportedTask = errors.New("unsupported task type")

func convertPDFToDOC(inputPath, outputPath string) error {
	// Use LibreOffice headless to convert PDF to DOC
	outputDir := filepath.Dir(outputPath)

	cmd := exec.Command("libreoffice",
		"--headless",
		"--convert-to", "doc",
		"--outdir", outputDir,
		inputPath,
	)
	return cmd.Run()
}
