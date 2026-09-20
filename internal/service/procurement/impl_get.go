package procurement

import (
	"context"

	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/procurement"
	"github.com/google/uuid"
)

func (s *impl) Get(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	id uuid.UUID,
) (models.ProcurementDTO, error) {
	row, err := s.requireProcurement(ctx, id)
	if err != nil {
		return models.ProcurementDTO{}, err
	}
	if err := s.authorizeRead(principal, row); err != nil {
		return models.ProcurementDTO{}, err
	}
	return s.enrichProcurement(ctx, row)
}

func (s *impl) List(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
) ([]models.ProcurementDTO, error) {
	if !s.anyMembership(principal) {
		return nil, nil
	}
	rows, err := s.store.GetProcurementRepo().ListProcurements(ctx, 100, 0)
	if err != nil {
		return nil, err
	}
	out := make([]models.ProcurementDTO, 0, len(rows))
	for i := range rows {
		if err := s.authorizeRead(principal, &rows[i]); err != nil {
			continue
		}
		dto, err := s.enrichProcurement(ctx, &rows[i])
		if err != nil {
			return nil, err
		}
		out = append(out, dto)
	}
	return out, nil
}
