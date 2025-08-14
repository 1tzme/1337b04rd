package ports

import (
	"context"
	"io"
)

// Storage defines the interface for S3 operations
type Storage interface {
	// Upload a file to S3
	UploadFile(ctx context.Context, bucket string, key string, data io.Reader) (string, error)

	// Download a file from S3
	DownloadFile(ctx context.Context, bucket string, key string) (io.ReadCloser, error)

	// Delete a file from S3
	DeleteFile(ctx context.Context, bucket string, key string) error

	// Get a presigned URL for a file
	GetPresignedURL(ctx context.Context, bucket string, key string, expires int) (string, error)
}
