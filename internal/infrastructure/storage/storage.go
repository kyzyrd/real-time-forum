package storage

import (
	"context"
	"io"
)

//--------------------------------------------------------------------------------------|

// Storage defines the interface for file storage operations.
type Storage interface {
	Save(ctx context.Context, filename string, content io.Reader) (string, error)
	Delete(ctx context.Context, path string) error
}
