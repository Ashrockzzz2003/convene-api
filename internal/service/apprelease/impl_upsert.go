package apprelease

import (
	"context"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/apprelease"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/apprelease"
)

func (s *impl) Upsert(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	req *models.UpsertAppReleaseRequest,
) (models.AppReleaseDTO, error) {
	var out models.AppReleaseDTO
	if !principal.IsPlatformAdministrator {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN)
	}
	if req.MinSupportedVersionCode > req.LatestVersionCode {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
			SetCustAppError(custerr.SetMessage("min_supported_version_code cannot exceed latest_version_code"))
	}

	row, err := s.store.GetAppReleaseRepo().Upsert(ctx, repo.UpsertParams{
		Platform:                req.Platform,
		LatestVersionCode:       req.LatestVersionCode,
		LatestVersionName:       req.LatestVersionName,
		MinSupportedVersionCode: req.MinSupportedVersionCode,
		DownloadURL:             req.DownloadURL,
		Message:                 req.Message,
		UpdatedAt:               time.Now().UTC(),
	})
	if err != nil {
		return out, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	return models.AppReleaseDTO{
		Platform:                row.Platform,
		LatestVersionCode:       row.LatestVersionCode,
		LatestVersionName:       row.LatestVersionName,
		MinSupportedVersionCode: row.MinSupportedVersionCode,
		DownloadURL:             row.DownloadURL,
		Message:                 row.Message,
		UpdatedAt:               row.UpdatedAt,
	}, nil
}
