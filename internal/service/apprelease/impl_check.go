package apprelease

import (
	"context"

	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/apprelease"
)

func (s *impl) Check(ctx context.Context, query models.CheckUpdateQuery) (models.CheckUpdateResponse, error) {
	var out models.CheckUpdateResponse
	row, err := s.store.GetAppReleaseRepo().GetByPlatform(ctx, query.Platform)
	if err != nil {
		return out, err
	}
	if row == nil {
		return models.CheckUpdateResponse{
			UpdateAvailable: false,
			ForceUpdate:     false,
		}, nil
	}

	force := query.VersionCode < row.MinSupportedVersionCode
	available := force || query.VersionCode < row.LatestVersionCode
	return models.CheckUpdateResponse{
		UpdateAvailable:   available,
		ForceUpdate:       force,
		LatestVersionCode: row.LatestVersionCode,
		LatestVersionName: row.LatestVersionName,
		DownloadURL:       row.DownloadURL,
		Message:           row.Message,
	}, nil
}
