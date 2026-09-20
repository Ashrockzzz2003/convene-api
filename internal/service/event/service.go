package event

import (
	"context"

	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/event"
	"github.com/IAmRiteshKoushik/convene-platform/internal/service/auth"
	"github.com/google/uuid"
)

type Service interface {
	Stop() error
	AuthService() auth.Service

	List(ctx context.Context, principal authmodels.AuthenticatedPrincipal, query models.ListEventsQuery) (models.ListEventsResponse, error)
	Create(ctx context.Context, principal authmodels.AuthenticatedPrincipal, req *models.CreateEventRequest) (models.EventDTO, error)
	Get(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID) (models.EventDTO, error)
	Update(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID, req *models.UpdateEventRequest) (models.EventDTO, error)
	Delete(ctx context.Context, principal authmodels.AuthenticatedPrincipal, id uuid.UUID) error

	ListSpeakers(ctx context.Context, principal authmodels.AuthenticatedPrincipal, eventID uuid.UUID) (models.ListSpeakersResponse, error)
	CreateSpeaker(ctx context.Context, principal authmodels.AuthenticatedPrincipal, eventID uuid.UUID, req *models.CreateSpeakerRequest) (models.SpeakerDTO, error)
	UpdateSpeaker(ctx context.Context, principal authmodels.AuthenticatedPrincipal, eventID, speakerID uuid.UUID, req *models.UpdateSpeakerRequest) (models.SpeakerDTO, error)
	DeleteSpeaker(ctx context.Context, principal authmodels.AuthenticatedPrincipal, eventID, speakerID uuid.UUID) error

	ListRegistrations(ctx context.Context, principal authmodels.AuthenticatedPrincipal, eventID uuid.UUID) (models.ListRegistrationsResponse, error)
	CreateRegistration(ctx context.Context, principal authmodels.AuthenticatedPrincipal, eventID uuid.UUID, req *models.CreateRegistrationRequest) (models.RegistrationDTO, error)

	ListEntries(ctx context.Context, principal authmodels.AuthenticatedPrincipal, eventID uuid.UUID) (models.ListEntriesResponse, error)
	CreateEntries(ctx context.Context, principal authmodels.AuthenticatedPrincipal, eventID uuid.UUID, req *models.CreateEntryRequest) (models.ListEntriesResponse, error)
	UpdateEntry(ctx context.Context, principal authmodels.AuthenticatedPrincipal, eventID, entryID uuid.UUID, req *models.UpdateEntryRequest) (models.EntryDTO, error)
	DeleteEntry(ctx context.Context, principal authmodels.AuthenticatedPrincipal, eventID, entryID uuid.UUID) error
}
