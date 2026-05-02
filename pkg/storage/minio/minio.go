// pkg/storage/minio/minio.go

package minio

import (
	"context"
	"fmt"
	"io"
	"time"

	"email-service-app/pkg/config"

	miniogo "github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// Client wraps the MinIO SDK client.
type Client struct {
	mc         *miniogo.Client
	bucketName string
}

// UploadResult is returned after a successful upload.
type UploadResult struct {
	FileID    string `json:"file_id"`
	Bucket    string `json:"bucket"`
	ObjectKey string `json:"object_key"`
	FileName  string `json:"filename"`
	Size      int64  `json:"size"`
}

// InitMinio creates a MinIO client and ensures the default bucket exists.
func InitMinio() (*Client, error) {
	cfg := config.GetConfig()

	mc, err := miniogo.New(cfg.Minio.Endpoint, &miniogo.Options{
		Creds:  credentials.NewStaticV4(cfg.Minio.AccessKeyID, cfg.Minio.SecretAccessKey, ""),
		Secure: cfg.Minio.UseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("minio init: %w", err)
	}

	client := &Client{mc: mc, bucketName: cfg.Minio.BucketName}

	// Ensure the bucket exists
	ctx := context.Background()
	exists, err := mc.BucketExists(ctx, cfg.Minio.BucketName)
	if err != nil {
		return nil, fmt.Errorf("minio bucket check: %w", err)
	}
	if !exists {
		if err := mc.MakeBucket(ctx, cfg.Minio.BucketName, miniogo.MakeBucketOptions{}); err != nil {
			return nil, fmt.Errorf("minio make bucket: %w", err)
		}
	}

	return client, nil
}

// UploadFile streams a file to MinIO under the given object key.
// The objectKey should follow the convention: "campaign_<id>/<uuid>_<filename>"
func (c *Client) UploadFile(ctx context.Context, objectKey, contentType string, reader io.Reader, size int64) (*UploadResult, error) {
	info, err := c.mc.PutObject(ctx, c.bucketName, objectKey, reader, size,
		miniogo.PutObjectOptions{ContentType: contentType},
	)
	if err != nil {
		return nil, fmt.Errorf("minio upload: %w", err)
	}

	return &UploadResult{
		FileID:    info.ETag,
		Bucket:    c.bucketName,
		ObjectKey: objectKey,
		Size:      info.Size,
	}, nil
}

// DownloadFile streams a file from MinIO.
// The caller is responsible for closing the returned ReadCloser.
func (c *Client) DownloadFile(ctx context.Context, objectKey string) (io.ReadCloser, int64, error) {
	obj, err := c.mc.GetObject(ctx, c.bucketName, objectKey, miniogo.GetObjectOptions{})
	if err != nil {
		return nil, 0, fmt.Errorf("minio download: %w", err)
	}
	stat, err := obj.Stat()
	if err != nil {
		obj.Close()
		return nil, 0, fmt.Errorf("minio stat: %w", err)
	}
	return obj, stat.Size, nil
}

// DeleteFile removes a file from MinIO.
func (c *Client) DeleteFile(ctx context.Context, objectKey string) error {
	return c.mc.RemoveObject(ctx, c.bucketName, objectKey, miniogo.RemoveObjectOptions{})
}

// PresignedURL returns a temporary pre-signed GET URL for direct download.
func (c *Client) PresignedURL(ctx context.Context, objectKey string, expiry time.Duration) (string, error) {
	u, err := c.mc.PresignedGetObject(ctx, c.bucketName, objectKey, expiry, nil)
	if err != nil {
		return "", fmt.Errorf("minio presign: %w", err)
	}
	return u.String(), nil
}

// BucketName returns the configured bucket name.
func (c *Client) BucketName() string { return c.bucketName }
