package handlers

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"bandao-backend/internal/services"
	"bandao-backend/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// POST /internal/convert/pdf-to-doc
func (h *Handler) ConvertPDFToDoc(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		utils.Fail(c, 400, "file required")
		return
	}

	tempDir := h.Cfg.Convert.TempDir
	uploadDir := filepath.Join(tempDir, "upload")
	outputDir := filepath.Join(tempDir, "output")
	os.MkdirAll(uploadDir, 0755)
	os.MkdirAll(outputDir, 0755)

	id := uuid.New().String()
	ext := filepath.Ext(file.Filename)
	inputPath := filepath.Join(uploadDir, id+ext)
	outputName := id + ".doc"
	outputPath := filepath.Join(outputDir, outputName)

	if err := c.SaveUploadedFile(file, inputPath); err != nil {
		utils.Fail(c, 500, "save file failed")
		return
	}

	task := &services.Task{
		ID:         id,
		Type:       services.TaskPDFToDOC,
		InputPath:  inputPath,
		OutputPath: outputPath,
		Status:     "pending",
		Done:       make(chan struct{}),
	}

	h.Queue.Submit(task)
	<-task.Done

	if task.Status == "failed" {
		utils.Fail(c, 500, "conversion failed: "+task.Error)
		return
	}

	// Serve the file
	c.File(outputPath)

	// Schedule cleanup
	go func() {
		time.Sleep(5 * time.Minute)
		os.Remove(inputPath)
		os.Remove(outputPath)
	}()
}

// POST /internal/convert/image-compress
func (h *Handler) ConvertImageCompress(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		utils.Fail(c, 400, "file required")
		return
	}

	tempDir := h.Cfg.Convert.TempDir
	uploadDir := filepath.Join(tempDir, "upload")
	outputDir := filepath.Join(tempDir, "output")
	os.MkdirAll(uploadDir, 0755)
	os.MkdirAll(outputDir, 0755)

	id := uuid.New().String()
	ext := filepath.Ext(file.Filename)
	inputPath := filepath.Join(uploadDir, id+ext)
	outputPath := filepath.Join(outputDir, id+ext)

	if err := c.SaveUploadedFile(file, inputPath); err != nil {
		utils.Fail(c, 500, "save file failed")
		return
	}

	task := &services.Task{
		ID:         id,
		Type:       services.TaskImageCompress,
		InputPath:  inputPath,
		OutputPath: outputPath,
		Status:     "pending",
		Done:       make(chan struct{}),
	}

	h.Queue.Submit(task)
	<-task.Done

	if task.Status == "failed" {
		utils.Fail(c, 500, "compression failed: "+task.Error)
		return
	}

	// Return compressed file info
	info, _ := os.Stat(outputPath)
	utils.OK(c, gin.H{
		"path":         fmt.Sprintf("/convert/output/%s%s", id, ext),
		"original_size": file.Size,
		"compressed_size": info.Size(),
	})

	// Schedule cleanup
	go func() {
		time.Sleep(5 * time.Minute)
		os.Remove(inputPath)
		os.Remove(outputPath)
	}()
}
