// Package objstore owns the connection to our S3-compatible object store (MinIO).
// It is the only place that dials the store; every other package receives the
// opened *Client (usually through the sibling wrapper package). Mirrors the
// postgres/redis connection/wrapper split so the store has one dial site and one
// seam.
//
// Attachment bytes are streamed here at upload time and fetched back by the
// worker at send time; metadata (bucket, key, size) lives in Postgres.
package objstore

import (
	"context"
	"fmt"
	"io"

	"email-service-app/infrastructure/config"

	miniogo "github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// Client wraps the MinIO SDK client and the bucket it serves.
type Client struct {
	mc         *miniogo.Client
	bucketName string
}

// UploadResult is returned after a successful upload.
type UploadResult struct {
	FileID    string
	Bucket    string
	ObjectKey string
	Size      int64
}

// Open builds a MinIO client from configuration and ensures the default bucket
// exists. A failed init or bucket check is a hard error — the composition root
// treats object storage as a required dependency.
func Open(cfg *config.Configuration) (*Client, error) {
	mc, err := miniogo.New(cfg.Minio.Endpoint, &miniogo.Options{
		Creds:  credentials.NewStaticV4(cfg.Minio.AccessKeyID, cfg.Minio.SecretAccessKey, ""),
		Secure: cfg.Minio.UseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("minio init: %w", err)
	}

	c := &Client{mc: mc, bucketName: cfg.Minio.BucketName}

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
	return c, nil
}

// UploadFile streams a file to the store under the given object key.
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

// DownloadFile streams a file back from the store. The caller closes the reader.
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

// BucketName returns the configured bucket name.
func (c *Client) BucketName() string { return c.bucketName }
