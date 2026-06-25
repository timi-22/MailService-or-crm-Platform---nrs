// Package objstore is the thin wrapper over the raw object-store connection. It
// is the seam where the transport gains the app-shaped Upload method the
// upload-attachments use-case needs (mapping the connection's UploadResult onto
// the business-owned one). The raw *connection.Client is embedded, so its native
// API — notably DownloadFile, used by the worker — stays promoted.
package objstore

import (
	"context"
	"io"

	sendcontracts "email-service-app/business/send/_shared/contracts"
	ext "email-service-app/infrastructure/storage/objstore/connection"
)

// Storage embeds the raw object-store client and adapts the send feature's
// ObjectStore port.
type Storage struct {
	*ext.Client
}

// Compile-time proof the wrapper satisfies the business-owned upload port.
var _ sendcontracts.ObjectStore = (*Storage)(nil)

// Wrap adopts an already-opened object-store client.
func Wrap(c *ext.Client) *Storage { return &Storage{Client: c} }

// Upload streams the bytes to the store and returns the domain-shaped result.
func (s *Storage) Upload(ctx context.Context, objectKey, contentType string, r io.Reader, size int64) (sendcontracts.UploadResult, error) {
	res, err := s.Client.UploadFile(ctx, objectKey, contentType, r, size)
	if err != nil {
		return sendcontracts.UploadResult{}, err
	}
	return sendcontracts.UploadResult{
		Bucket:    res.Bucket,
		ObjectKey: res.ObjectKey,
		Size:      res.Size,
	}, nil
}
