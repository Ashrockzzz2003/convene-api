package poster

import (
	"context"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/poster"
	"github.com/google/uuid"
)

func (s *impl) ListVersions(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	lineageID uuid.UUID,
) (models.ListVersionsResponse, error) {
	var out models.ListVersionsResponse
	head, err := s.requireHead(ctx, lineageID)
	if err != nil {
		return out, err
	}
	if err := s.authorizeRead(ctx, principal, head); err != nil {
		return out, err
	}
	rows, err := s.store.GetPosterRepo().ListVersionsByLineageID(ctx, lineageID)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	out.Versions = make([]models.PosterDTO, 0, len(rows))
	for i := range rows {
		dto, err := s.enrichVersion(ctx, &rows[i])
		if err != nil {
			return out, err
		}
		out.Versions = append(out.Versions, dto)
	}
	return out, nil
}

func (s *impl) GetVersion(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	lineageID uuid.UUID,
	version int,
) (models.PosterDTO, error) {
	var out models.PosterDTO
	head, err := s.requireHead(ctx, lineageID)
	if err != nil {
		return out, err
	}
	if err := s.authorizeRead(ctx, principal, head); err != nil {
		return out, err
	}
	row, err := s.store.GetPosterRepo().GetByLineageAndVersion(ctx, lineageID, version)
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if row == nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}
	return s.enrichDetail(ctx, row)
}
