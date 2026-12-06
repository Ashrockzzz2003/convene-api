package accommodation

import (
	"context"

	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/accommodation"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
)

// PartnerGetAllocationByEmail returns every live stay (unexpired PENDING or
// CONFIRMED) for the guest, including staff-created ones. Empty list is a
// successful 200 so the partner can show "no stays".
func (s *impl) PartnerGetAllocationByEmail(ctx context.Context, guestEmail string) (models.PartnerAllocationsResponse, error) {
	email := textutils.NormalizeEmail(guestEmail)
	now := nowUTC()
	rows, err := s.store.GetAccommodationRepo().ListActiveAllotmentsByGuestEmail(ctx, email, now)
	if err != nil {
		return models.PartnerAllocationsResponse{}, internalErr(err)
	}
	out := models.PartnerAllocationsResponse{
		Allocations: make([]models.PartnerAllocationDTO, 0, len(rows)),
	}
	for i := range rows {
		dto, err := s.partnerAllocationDTO(ctx, &rows[i], "", now)
		if err != nil {
			return models.PartnerAllocationsResponse{}, err
		}
		out.Allocations = append(out.Allocations, dto)
	}
	return out, nil
}
