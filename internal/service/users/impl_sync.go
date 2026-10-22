package users

import (
	"context"

	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/acmcompute"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/users"
)

func (s *impl) SyncRegistrations(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
) (models.SyncReportDTO, error) {
	out := models.SyncReportDTO{
		Registrations: []models.RegistrationDTO{},
		Revenue:       emptyRevenue(),
	}
	if err := s.assertStaffWrite(principal); err != nil {
		return out, err
	}

	list, err := s.loadRegistrations(ctx, models.ListRegistrationsQuery{})
	if err != nil {
		return out, err
	}
	out.Registrations = list.Registrations
	out.Total = len(list.Registrations)
	for _, dto := range list.Registrations {
		switch dto.Status {
		case acmcompute.StatusPending:
			out.Pending++
		case acmcompute.StatusDone:
			out.Done++
		}
	}
	rev, err := s.loadRevenue(ctx)
	if err != nil {
		return out, err
	}
	out.Revenue = rev
	return out, nil
}
