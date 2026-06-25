// Package uploadattachments is the attachment-upload use-case behind
// POST /api/v1/send-email/upload-attachments. Each already-opened file is
// streamed to object storage under a unique key (attachments/<user>/<nano>_<name>)
// and its metadata persisted, so a later dispatch can reference the bytes by id.
// The worker sends the bytes inline, never as links.
package uploadattachments

import (
	"context"
	"fmt"
	"time"

	"email-service-app/business/_cores/models"
	"email-service-app/business/send/_shared/contracts"
)

type UseCase struct {
	Store       contracts.ObjectStore
	Attachments contracts.AttachmentRepo
}

func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	var results []Result

	for _, f := range in.Files {
		objectKey := fmt.Sprintf("attachments/%s/%d_%s", in.UserID, time.Now().UnixNano(), f.FileName)
		contentType := f.ContentType
		if contentType == "" {
			contentType = "application/octet-stream"
		}

		up, err := uc.Store.Upload(ctx, objectKey, contentType, f.Content, f.Size)
		if err != nil {
			return Output{}, fmt.Errorf("upload %s to MinIO: %w", f.FileName, err)
		}

		att := &models.Attachment{
			CampaignID:  in.JobID, // may be empty for pre-upload; linked at dispatch
			UserID:      in.UserID,
			Bucket:      up.Bucket,
			ObjectKey:   up.ObjectKey,
			FileName:    f.FileName,
			FileSize:    f.Size,
			ContentType: contentType,
		}
		if err := uc.Attachments.Create(ctx, att); err != nil {
			return Output{}, fmt.Errorf("save attachment metadata: %w", err)
		}

		results = append(results, Result{
			ID:        att.ID,
			FileName:  att.FileName,
			FileSize:  att.FileSize,
			ObjectKey: att.ObjectKey,
		})
	}

	return Output{Results: results}, nil
}
