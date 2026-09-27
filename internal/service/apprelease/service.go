package apprelease

import (
	"context"

	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/apprelease"
	"github.com/IAmRiteshKoushik/convene-platform/internal/service/auth"
)

type Service interface {
	Stop() error
	AuthService() auth.Service

	Check(ctx context.Context, query models.CheckUpdateQuery) (models.CheckUpdateResponse, error)
	Upsert(ctx context.Context, principal authmodels.AuthenticatedPrincipal, req *models.UpsertAppReleaseRequest) (models.AppReleaseDTO, error)
}
