// Package storage provides interfaces and implementations for file storage operations,
// allowing the application to save and delete files (e.g., post images) locally or in the cloud.
package storage

import (
	"context"
	"io"
)

//--------------------------------------------------------------------------------------|

// Storage defines the interface for file storage operations.
type Storage interface {
	// Save stores the content from the reader using the provided filename and returns the public URL/path.
	Save(ctx context.Context, filename string, content io.Reader) (string, error)
	// Delete removes the file at the specified path from the storage.
	Delete(ctx context.Context, path string) error
}
