package services

import (
	"log"
	"os"
	"path/filepath"
	"time"
)

func StartCleanup(tempDir string, maxAgeHours int) {
	go func() {
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()

		for range ticker.C {
			cleanupTempFiles(tempDir, maxAgeHours)
		}
	}()
}

func cleanupTempFiles(dir string, maxAgeHours int) {
	threshold := time.Now().Add(-time.Duration(maxAgeHours) * time.Hour)

	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}

	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if info.ModTime().Before(threshold) {
			path := filepath.Join(dir, entry.Name())
			if err := os.RemoveAll(path); err != nil {
				log.Printf("cleanup: failed to remove %s: %v", path, err)
			} else {
				log.Printf("cleanup: removed %s", path)
			}
		}
	}
}
