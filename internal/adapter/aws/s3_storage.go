package assets

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"os"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// S3Storage implements the ports.Storage interface
type S3Storage struct {
	client           *minio.Client
	endpoint         string
	publicEndpoint   string
	bucket           string
	accessKey        string
	secretKey        string
	useSSL           bool
	urlExpirySeconds int
}

// NewS3Storage creates a new S3Storage
func NewS3Storage(endpoint, bucket, accessKey, secretKey string, useSSL bool) (*S3Storage, error) {
	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, err
	}

	// Use the public endpoint if specified in environment, otherwise use the internal endpoint
	publicEndpoint := os.Getenv("PUBLIC_S3_ENDPOINT")
	if publicEndpoint == "" {
		publicEndpoint = endpoint
	}

	// Set default URL expiry time to 7 days
	urlExpirySeconds := 7 * 24 * 60 * 60

	return &S3Storage{
		client:           client,
		endpoint:         endpoint,
		publicEndpoint:   publicEndpoint,
		bucket:           bucket,
		accessKey:        accessKey,
		secretKey:        secretKey,
		useSSL:           useSSL,
		urlExpirySeconds: urlExpirySeconds,
	}, nil
}

// UploadFile uploads a file to S3
func (s *S3Storage) UploadFile(ctx context.Context, key string, data io.Reader) (string, error) {
	bucket := s.bucket
	// Check if bucket exists, create it if not
	exists, errBucketExists := s.client.BucketExists(ctx, bucket)
	if errBucketExists != nil {
		return "", fmt.Errorf("error checking bucket: %w", errBucketExists)
	}

	if !exists {
		err := s.client.MakeBucket(ctx, bucket, minio.MakeBucketOptions{})
		if err != nil {
			return "", fmt.Errorf("error creating bucket: %w", err)
		}

		// Set bucket policy to allow public read
		policy := `{
			"Version": "2012-10-17",
			"Statement": [
				{
					"Action": ["s3:GetObject"],
					"Effect": "Allow",
					"Principal": "*",
					"Resource": ["arn:aws:s3:::%s/*"]
				}
			]
		}`
		err = s.client.SetBucketPolicy(ctx, bucket, fmt.Sprintf(policy, bucket))
		if err != nil {
			return "", fmt.Errorf("error setting bucket policy: %w", err)
		}
	}

	// Upload file
	_, err := s.client.PutObject(ctx, bucket, key, data, -1, minio.PutObjectOptions{
		ContentType: "image/jpeg", // Default to JPEG, could be improved with content detection
	})
	if err != nil {
		return "", err
	}

	// Generate a public URL
	protocol := "http"
	if s.useSSL {
		protocol = "https"
	}

	imageURL := fmt.Sprintf("%s://%s/%s/%s", protocol, s.publicEndpoint, bucket, key)
	return imageURL, nil
}

// DownloadFile downloads a file from S3
func (s *S3Storage) DownloadFile(ctx context.Context, bucket string, key string) (io.ReadCloser, error) {
	obj, err := s.client.GetObject(ctx, bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	return obj, nil
}

// DeleteFile deletes a file from S3
func (s *S3Storage) DeleteFile(ctx context.Context, bucket string, key string) error {
	err := s.client.RemoveObject(ctx, bucket, key, minio.RemoveObjectOptions{})
	return err
}

// GetPresignedURL gets a presigned URL for a file
func (s *S3Storage) GetPresignedURL(ctx context.Context, bucket string, key string, expires int) (string, error) {
	reqParams := make(url.Values)
	presignedURL, err := s.client.PresignedGetObject(ctx, bucket, key, time.Duration(expires)*time.Second, reqParams)
	if err != nil {
		return "", err
	}
	return presignedURL.String(), nil
}
