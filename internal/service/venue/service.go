package venue

import (
	"context"

	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/venue"
	"github.com/IAmRiteshKoushik/convene-platform/internal/service/auth"
	"github.com/google/uuid"
)

type Service interface {
	Stop() error
	AuthService() auth.Service

	ListVenues(ctx context.Context, principal authmodels.AuthenticatedPrincipal, query models.ListVenuesQuery) (models.ListVenuesResponse, error)
	GetVenue(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID) (models.VenueDTO, error)
	CreateVenue(ctx context.Context, principal authmodels.AuthenticatedPrincipal, req *models.CreateVenueRequest) (models.VenueDTO, error)
	UpdateVenue(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID, req *models.UpdateVenueRequest) (models.VenueDTO, error)
	DeleteVenue(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID) (models.VenueDTO, error)
}
