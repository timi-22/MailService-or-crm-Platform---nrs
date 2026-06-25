package uploadattachments

import "io"

type Input struct {
	UserID string
	JobID  string
	Files  []FileUpload
}

// FileUpload is one already-opened multipart file reduced to the transport-free
// shape the use-case needs: its name, declared content type, byte size and a
// reader streamed to object storage. The HTTP handler owns the multipart
// lifecycle (open/close) so this business slice never imports mime/multipart.
type FileUpload struct {
	FileName    string
	ContentType string
	Size        int64
	Content     io.Reader
}

type Output struct {
	Results []Result
}

// Result is the per-file upload outcome echoed back to the caller; the json tags
// are the legacy {id, file_name, file_size, object_key} contract.
type Result struct {
	ID        string `json:"id"`
	FileName  string `json:"file_name"`
	FileSize  int64  `json:"file_size"`
	ObjectKey string `json:"object_key"`
}
