package accommodation

import (
	"context"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/accommodation"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
)

// PartnerGetAllocationByEmail returns the guest's current bed (PENDING hold or
// CONFIRMED allotment), including staff-created ones. A lapsed PENDING hold is
// reported as EXPIRED. No row → 404.
func (s *impl) PartnerGetAllocationByEmail(ctx context.Context, guestEmail string) (models.PartnerAllocationDTO, error) {
	email := textutils.NormalizeEmail(guestEmail)
	a, err := s.store.GetAccommodationRepo().GetActiveAllotmentByGuestEmail(ctx, email)
	if err != nil {
		return models.PartnerAllocationDTO{}, internalErr(err)
	}
	if a == nil {
		return models.PartnerAllocationDTO{}, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST).
			SetCustAppError(custerr.SetMessage("no allocation for this email"))
	}
	return s.partnerAllocationDTO(ctx, a, "", nowUTC())
}
