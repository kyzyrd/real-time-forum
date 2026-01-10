// Package storage provides interfaces and implementations for file storage operations,
// allowing the application to save and delete files (e.g., post images) locally or in the cloud.
package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

//--------------------------------------------------------------------------------------|

type localStorage struct {
	uploadDir string
	urlPrefix string
}

//--------------------------------------------------------------------------------------|

// NewLocalStorage creates a new local file storage.
func NewLocalStorage(uploadDir, urlPrefix string) Storage {
	return &localStorage{
		uploadDir: uploadDir,
		urlPrefix: urlPrefix,
	}
}

//--------------------------------------------------------------------------------------|

// Save stores a file on the local file system and returns its URL path.
func (s *localStorage) Save(ctx context.Context, filename string, content io.Reader) (string, error) {
	// Ensure directory exists
	if _, err := os.Stat(s.uploadDir); os.IsNotExist(err) {
		if err := os.MkdirAll(s.uploadDir, 0755); err != nil {
			return "", fmt.Errorf("failed to create upload directory: %w", err)
		}
	}

	filePath := filepath.Join(s.uploadDir, filename)
	dst, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, content); err != nil {
		return "", fmt.Errorf("failed to save file: %w", err)
	}

	return s.urlPrefix + filename, nil
}

//--------------------------------------------------------------------------------------|

// Delete is currently a placeholder for the local storage implementation.
func (s *localStorage) Delete(ctx context.Context, path string) error {
	// Extract filename from URL path if necessary, but here we expect the relative path or full path
	// For simplicity, we'll assume the path is relative to the urlPrefix or is just the filename
	// In our current implementation, results are like "/static/uploads/file.png"
	// So we need to strip s.urlPrefix

	// Actually, it's safer to pass the filename specifically or let the storage handle the URL conversion.
	// For now, let's keep it simple.
	return nil // To be implemented if needed
}
