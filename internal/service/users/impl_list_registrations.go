package users

import (
	"context"
	"strings"

	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/acmcompute"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/users"
)

func (s *impl) ListRegistrations(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	q models.ListRegistrationsQuery,
) (models.ListRegistrationsResponse, error) {
	if err := s.assertStaffRead(principal); err != nil {
		return models.ListRegistrationsResponse{}, err
	}
	return s.loadRegistrations(ctx, q)
}

func (s *impl) loadRegistrations(
	ctx context.Context,
	q models.ListRegistrationsQuery,
) (models.ListRegistrationsResponse, error) {
	out := models.ListRegistrationsResponse{Registrations: []models.RegistrationDTO{}}
	if !acmcompute.Configured() {
		return out, acmUnavailable()
	}

	attendees, err := acmcompute.Global().ListAttendees(ctx)
	if err != nil {
		return out, internalErr(err)
	}
	stayByEmail, err := s.stayByEmail(ctx)
	if err != nil {
		return out, err
	}

	needle := strings.ToLower(strings.TrimSpace(q.Q))
	for _, att := range attendees {
		if q.Status != "" && att.Status != q.Status {
			continue
		}
		dto := registrationDTO(att, stayByEmail[att.Email])
		if needle != "" && !registrationMatches(dto, needle) {
			continue
		}
		out.Registrations = append(out.Registrations, dto)
	}
	return out, nil
}
