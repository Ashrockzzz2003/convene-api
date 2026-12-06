package poster

import (
	"context"
	"fmt"
	"path"
	"strings"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	approvalrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/approval"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/poster"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/poster"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/idutils"
	"github.com/google/uuid"
)

func (s *impl) PresignAttachment(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	lineageID uuid.UUID,
	req *models.PresignAttachmentRequest,
) (models.PresignAttachmentResponse, error) {
	var out models.PresignAttachmentResponse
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
	kind := strings.ToUpper(strings.TrimSpace(req.Kind))
	if kind == "" {
		kind = models.AttachmentImage
	}
	if err := models.ValidateAttachmentKind(kind); err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage(err.Error()))
	}
	name := strings.TrimSpace(req.Name)
	contentType := strings.TrimSpace(req.ContentType)
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	attachmentID := idutils.NewUUID()
	ext := path.Ext(name)
	storageKey := fmt.Sprintf("poster/%s/v%d/%s%s", head.LineageID.String(), head.Version+1, attachmentID.String(), ext)
	url, method, headers, expiresAt, err := s.store.GetPosterRepo().PresignUpload(ctx, storageKey, contentType)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	return models.PresignAttachmentResponse{
		AttachmentID: attachmentID,
		StorageKey:   storageKey,
		URL:          url,
		Method:       method,
		Headers:      headers,
		ExpiresAt:    expiresAt,
		Name:         name,
		Kind:         kind,
		ContentType:  contentType,
		Dimensions:   req.Dimensions,
	}, nil
}

func (s *impl) ConfirmAttachment(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	lineageID uuid.UUID,
	req *models.ConfirmAttachmentRequest,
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
	kind := strings.ToUpper(strings.TrimSpace(req.Kind))
	if err := models.ValidateAttachmentKind(kind); err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage(err.Error()))
	}
	prefix := fmt.Sprintf("poster/%s/", head.LineageID.String())
	if !strings.HasPrefix(req.StorageKey, prefix) {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("storage_key does not match poster"))
	}
	_, sizeBytes, err := s.store.GetPosterRepo().HeadObject(ctx, req.StorageKey)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("uploaded object not found; complete PUT before confirm"))
	}
	if sizeBytes > 25<<20 {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("file too large"))
	}
	now := nowUTC()
	name := strings.TrimSpace(req.Name)
	var sizePtr *int64
	if sizeBytes > 0 {
		sizePtr = &sizeBytes
	}
	nextStatus := head.Status
	if head.Status == models.StatusApproved {
		nextStatus = models.StatusInReview
	}
	err = s.inTx(ctx, func(txs *impl) error {
		row, err := txs.store.GetPosterRepo().InsertPoster(ctx, repo.InsertPosterParams{
			ID:                idutils.NewUUID(),
			LineageID:         head.LineageID,
			Version:           head.Version + 1,
			OrgID:             head.OrgID,
			VenueID:           head.VenueID,
			EventID:           head.EventID,
			Title:             head.Title,
			Details:           head.Details,
			PosterType:        head.PosterType,
			AudienceType:      head.AudienceType,
			Status:            nextStatus,
			VenueName:         head.VenueName,
			EventName:         head.EventName,
			RequestedByUserID: head.RequestedByUserID,
			AssignedDesigner:  head.AssignedDesigner,
			RejectionReason:   nil,
			DueAt:             head.DueAt,
			CreatedAt:         now,
		})
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if err := txs.copyAttachmentsFrom(ctx, head.ID, row.ID, principal.UserID, now); err != nil {
			return err
		}
		if _, err := txs.store.GetPosterRepo().InsertAttachment(ctx, repo.InsertAttachmentParams{
			ID:         req.AttachmentID,
			PosterID:   row.ID,
			Name:       name,
			Kind:       kind,
			StorageKey: req.StorageKey,
			SizeBytes:  sizePtr,
			Dimensions: req.Dimensions,
			UploadedBy: principal.UserID,
			CreatedAt:  now,
		}); err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if err := txs.appendTimeline(ctx, row.ID, models.TimelineVersionUploaded, "Attachment uploaded", ptr(name), principal.UserID, now); err != nil {
			return err
		}
		if head.Status == models.StatusApproved {
			if err := txs.approvalEngine().ReopenCase(ctx, approvalrepo.SubjectPoster, lineageID); err != nil {
				return err
			}
			statusDetail := fmt.Sprintf("%s → %s", models.StatusApproved, models.StatusInReview)
			if err := txs.appendTimeline(ctx, row.ID, models.TimelineStatusChanged, "Status changed", &statusDetail, principal.UserID, now); err != nil {
				return err
			}
		} else if head.Status == models.StatusInReview {
			if err := txs.approvalEngine().ResetOptionalDecisions(ctx, approvalrepo.SubjectPoster, lineageID); err != nil {
				return err
			}
		}
		out, err = txs.enrichDetail(ctx, row)
		return err
	})
	if err == nil {
		s.log.Info(ctx, "poster.attachment.confirm",
			logger.String("operation", "ConfirmAttachment"),
			logger.String("lineage_id", lineageID.String()),
			logger.String("attachment_id", req.AttachmentID.String()),
			logger.String("org_id", head.OrgID.String()),
		)
	}
	return out, err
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
