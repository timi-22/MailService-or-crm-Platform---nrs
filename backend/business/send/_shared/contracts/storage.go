package contracts

import (
	"context"
	"io"
)

// UploadResult is the send feature's domain-shaped view of a stored object: the
// bucket and key the dispatch worker later resolves to fetch the bytes.
type UploadResult struct {
	Bucket    string
	ObjectKey string
	Size      int64
}

// ObjectStore is the upload port the upload-attachments use-case depends on. The
// concrete adapter (the infra objstore wrapper) streams the bytes to the store
// and returns where they landed. Download is intentionally absent here: only the
// worker runtime reads bytes back, and it reaches the store adapter directly.
type ObjectStore interface {
	Upload(ctx context.Context, objectKey, contentType string, r io.Reader, size int64) (UploadResult, error)
}
