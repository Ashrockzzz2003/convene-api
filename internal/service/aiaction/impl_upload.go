package aiaction

import (
	"bytes"
	"context"
	"fmt"
	"path"
	"strings"

	"github.com/IAmRiteshKoushik/convene-platform/internal/acl"
	aiactionrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/aiaction"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/aiaction"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	transportmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/transport"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/idutils"
	"github.com/google/uuid"
)

func (s *impl) CreateUpload(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	req models.CreateUploadRequest,
) (models.UploadDTO, error) {
	var out models.UploadDTO
	repo := s.getRepo()
	now := s.now()

	existing, err := repo.GetUploadByUploaderThreadName(ctx, principal.UserID, req.ThreadID, req.Name)
	if err != nil {
		return out, internalErr(err)
	}

	id := idutils.NewUUID()
	storageKey := uploadStorageKey(principal.UserID, req.ThreadID, id, req.Name, req.ContentType)
	if existing != nil {
		id = existing.ID
		storageKey = existing.StorageKey
	}

	if err := repo.UploadObject(ctx, storageKey, req.ContentType, bytes.NewReader(req.Bytes)); err != nil {
		return out, internalErr(err)
	}

	var saved *aiactionrepo.Upload
	if existing != nil {
		saved, err = repo.UpdateUploadObject(ctx, id, req.ContentType, int64(len(req.Bytes)), now)
	} else {
		saved, err = repo.InsertUpload(ctx, aiactionrepo.Upload{
			ID:           id,
			UploadedBy:   principal.UserID,
			ThreadID:     req.ThreadID,
			OriginalName: req.Name,
			ContentType:  req.ContentType,
			StorageKey:   storageKey,
			SizeBytes:    int64(len(req.Bytes)),
			CreatedAt:    now,
		})
	}
	if err != nil {
		return out, internalErr(err)
	}
	if saved == nil {
		return out, notFoundErr("upload not found")
	}
	return toUploadDTO(*saved), nil
}

func (s *impl) ListUploads(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	q models.ListUploadsQuery,
) (models.ListUploadsResponse, error) {
	rows, err := s.getRepo().ListUploadsByUploaderAndThread(ctx, principal.UserID, q.ThreadID)
	if err != nil {
		return models.ListUploadsResponse{}, internalErr(err)
	}
	out := make([]models.UploadDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, toUploadDTO(row))
	}
	return models.ListUploadsResponse{Uploads: out}, nil
}

func (s *impl) GetUpload(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	id uuid.UUID,
) (models.UploadDownloadDTO, error) {
	var out models.UploadDownloadDTO
	row, err := s.getRepo().GetUploadByID(ctx, id)
	if err != nil {
		return out, internalErr(err)
	}
	if row == nil {
		return out, notFoundErr("upload not found")
	}
	if !s.canReadUpload(ctx, principal, *row) {
		return out, forbiddenErr("not allowed to read this upload")
	}
	url, exp, err := s.getRepo().PresignDownload(ctx, row.StorageKey)
	if err != nil {
		return out, internalErr(err)
	}
	return models.UploadDownloadDTO{
		ID:           row.ID,
		OriginalName: row.OriginalName,
		ContentType:  row.ContentType,
		SizeBytes:    row.SizeBytes,
		DownloadURL:  url,
		ExpiresAt:    exp,
	}, nil
}

func (s *impl) canReadUpload(ctx context.Context, principal authmodels.AuthenticatedPrincipal, row aiactionrepo.Upload) bool {
	if row.UploadedBy == principal.UserID {
		return true
	}
	if isAuditAdmin(principal) {
		return true
	}
	if s.store == nil {
		return false
	}
	org, err := s.store.GetTransportRepo().GetOrganizationBySlug(ctx, transportmodels.OrgSlugTransport)
	if err != nil || org == nil {
		return false
	}
	catalog := acl.Global()
	if catalog == nil {
		return false
	}
	return catalog.Authorize(toACLPrincipal(principal), "transport.read", &org.ID)
}

func toACLPrincipal(p authmodels.AuthenticatedPrincipal) acl.Principal {
	ms := make([]acl.Membership, 0, len(p.Memberships))
	for _, m := range p.Memberships {
		ms = append(ms, acl.Membership{
			OrgID:   m.OrgID,
			OrgSlug: m.OrgSlug,
			Role:    m.Role,
		})
	}
	return acl.Principal{
		UserID:                  p.UserID,
		IsPlatformAdministrator: p.IsPlatformAdministrator,
		IsGeneralAdmin:          p.IsGeneralAdmin,
		Memberships:             ms,
	}
}

func toUploadDTO(row aiactionrepo.Upload) models.UploadDTO {
	return models.UploadDTO{
		ID:           row.ID,
		OriginalName: row.OriginalName,
		ContentType:  row.ContentType,
		SizeBytes:    row.SizeBytes,
		CreatedAt:    row.CreatedAt,
	}
}

func uploadStorageKey(userID uuid.UUID, threadID string, uploadID uuid.UUID, name, contentType string) string {
	ext := strings.ToLower(path.Ext(name))
	switch ext {
	case ".png", ".jpg", ".jpeg", ".webp", ".gif", ".pdf":
	default:
		switch contentType {
		case "image/png":
			ext = ".png"
		case "image/jpeg":
			ext = ".jpg"
		case "image/webp":
			ext = ".webp"
		case "image/gif":
			ext = ".gif"
		case "application/pdf":
			ext = ".pdf"
		default:
			ext = ""
		}
	}
	return fmt.Sprintf("agent/%s/%s/%s%s", userID.String(), threadID, uploadID.String(), ext)
}
