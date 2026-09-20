package poster

import (
	"context"
	"fmt"
	"io"
	"path"
	"strings"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/poster"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/poster"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/idutils"
	"github.com/google/uuid"
)

func (s *impl) UploadAttachment(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	lineageID uuid.UUID,
	name, kind, contentType string,
	sizeBytes int64,
	dimensions *string,
	body io.Reader,
) (models.PosterDTO, error) {
	var out models.PosterDTO
	head, err := s.requireHead(ctx, lineageID)
	if err != nil {
		return out, err
	}
	if err := s.authorize(principal, "poster.write", &head.OrgID); err != nil {
		return out, err
	}
	if !canEditStatus(head.Status) {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("poster cannot be edited in current status"))
	}
	kind = strings.ToUpper(strings.TrimSpace(kind))
	if err := models.ValidateAttachmentKind(kind); err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage(err.Error()))
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = "attachment"
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	now := nowUTC()
	newRowID := idutils.NewUUID()
	ext := path.Ext(name)
	objectKey := fmt.Sprintf("poster/%s/v%d/%s%s", head.LineageID.String(), head.Version+1, newRowID.String(), ext)

	storageKey, err := s.store.GetPosterRepo().UploadObject(ctx, objectKey, contentType, body)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}

	row, err := s.store.GetPosterRepo().InsertPoster(ctx, repo.InsertPosterParams{
		ID:                newRowID,
		LineageID:         head.LineageID,
		Version:           head.Version + 1,
		OrgID:             head.OrgID,
		VenueID:           head.VenueID,
		EventID:           head.EventID,
		Title:             head.Title,
		Details:           head.Details,
		PosterType:        head.PosterType,
		Status:            head.Status,
		VenueName:         head.VenueName,
		EventName:         head.EventName,
		RequestedByUserID: head.RequestedByUserID,
		AssignedDesigner:  head.AssignedDesigner,
		RejectionReason:   head.RejectionReason,
		DueAt:             head.DueAt,
		CreatedAt:         now,
	})
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}

	if err := s.copyAttachmentsFrom(ctx, head.ID, row.ID, principal.UserID, now); err != nil {
		return out, err
	}

	var sizePtr *int64
	if sizeBytes > 0 {
		sizePtr = &sizeBytes
	}
	if _, err := s.store.GetPosterRepo().InsertAttachment(ctx, repo.InsertAttachmentParams{
		ID:         idutils.NewUUID(),
		PosterID:   row.ID,
		Name:       name,
		Kind:       kind,
		StorageKey: storageKey,
		SizeBytes:  sizePtr,
		Dimensions: dimensions,
		UploadedBy: principal.UserID,
		CreatedAt:  now,
	}); err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}

	if err := s.appendTimeline(ctx, row.ID, models.TimelineVersionUploaded, "Attachment uploaded", ptr(name), principal.UserID, now); err != nil {
		return out, err
	}
	return s.enrichDetail(ctx, row)
}

func (s *impl) GetAttachmentDownload(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	lineageID, attachmentID uuid.UUID,
) (models.AttachmentDownloadDTO, error) {
	var out models.AttachmentDownloadDTO
	head, err := s.requireHead(ctx, lineageID)
	if err != nil {
		return out, err
	}
	if err := s.authorizeRead(ctx, principal, head); err != nil {
		return out, err
	}
	att, err := s.store.GetPosterRepo().GetAttachmentByIDAndLineage(ctx, attachmentID, lineageID)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if att == nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}
	url, exp, err := s.store.GetPosterRepo().PresignDownload(ctx, att.StorageKey)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	return models.AttachmentDownloadDTO{
		ID:          att.ID,
		Name:        att.Name,
		Kind:        att.Kind,
		DownloadURL: url,
		ExpiresAt:   exp,
	}, nil
}
