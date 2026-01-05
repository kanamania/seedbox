package sync

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func VerifyArchive(archivePath string) error {
	cmd := exec.Command("7z", "t", archivePath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("archive verification failed: %s, output: %s", err, string(output))
	}
	return nil
}

func ExtractArchive(archivePath, outputDir string) error {
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output dir: %w", err)
	}

	cmd := exec.Command("7z", "x", archivePath, "-o"+outputDir, "-y")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("extraction failed: %s, output: %s", err, string(output))
	}
	return nil
}

func ValidateMedia(filePath string) error {
	ext := strings.ToLower(filepath.Ext(filePath))
	if ext != ".mp4" && ext != ".mkv" && ext != ".avi" && ext != ".mp3" && ext != ".flac" {
		return nil // Skip non-media files
	}

	cmd := exec.Command("ffprobe", "-v", "error", "-i", filePath, "-f", "null", "-")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("media validation failed for %s: %s, output: %s", filePath, err, string(output))
	}
	return nil
}

func ProcessArchive(archivePath string) error {
	// Verify
	if err := VerifyArchive(archivePath); err != nil {
		return err
	}

	// Extract to a dir based on archive name
	outputDir := strings.TrimSuffix(archivePath, filepath.Ext(archivePath))
	if err := ExtractArchive(archivePath, outputDir); err != nil {
		return err
	}

	// Validate media files
	return filepath.Walk(outputDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			if err := ValidateMedia(path); err != nil {
				return err
			}
		}
		return nil
	})
}
