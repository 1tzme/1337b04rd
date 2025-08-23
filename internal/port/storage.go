package port

import (
	"context"
	"io"
)

// Storage defines the interface for S3 operations
type Storage interface {
	UploadFile(ctx context.Context, bucket string, key string, data io.Reader) (string, error)
	DownloadFile(ctx context.Context, bucket string, key string) (io.ReadCloser, error)
	DeleteFile(ctx context.Context, bucket string, key string) error
	GetPresignedURL(ctx context.Context, bucket string, key string, expires int) (string, error)
}
