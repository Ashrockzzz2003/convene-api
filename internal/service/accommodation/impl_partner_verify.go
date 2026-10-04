package accommodation

import (
	"context"
	"strings"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/accommodation"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/accommodation"
	"github.com/google/uuid"
)

// PartnerVerify moves a PENDING hold to CONFIRMED once the partner reports a
// successful payment. Re-sending the same transaction id is idempotent;
// anything else on a non-PENDING row is a conflict.
func (s *impl) PartnerVerify(ctx context.Context, allotID uuid.UUID, req *models.PartnerVerifyRequest) (models.PartnerAllocationDTO, error) {
	var out models.PartnerAllocationDTO
	txnID := strings.TrimSpace(req.TransactionID)

	err := s.inTx(ctx, func(txs *impl) error {
		arepo := txs.store.GetAccommodationRepo()
		now := nowUTC()
		if _, err := arepo.ExpireStaleAllotments(ctx, now); err != nil {
			return internalErr(err)
		}
		a, err := arepo.GetAllotmentByIDForUpdate(ctx, allotID)
		if err != nil {
			return internalErr(err)
		}
		if a == nil || a.Source != models.AllotmentSourcePartner {
			return custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
		}

		switch effectiveStatus(a, now) {
		case models.AllotmentStatusPending:
			paidAt := now
			if req.PaidAt != nil {
				paidAt = req.PaidAt.UTC()
			}
			row, err := arepo.ConfirmAllotment(ctx, repo.ConfirmAllotmentParams{
				ID:                   a.ID,
				PaymentTransactionID: txnID,
				PaymentAmount:        req.Amount,
				PaidAt:               &paidAt,
				ConfirmedAt:          now,
			})
			if err != nil {
				return internalErr(err)
			}
			if row == nil {
				return conflictErr("allocation is no longer pending", map[string]any{"allocation_id": a.ID})
			}
			out, err = txs.partnerAllocationDTO(ctx, row, "", now)
			return err

		case models.AllotmentStatusConfirmed:
			if a.PaymentTransactionID != nil && *a.PaymentTransactionID == txnID {
				out, err = txs.partnerAllocationDTO(ctx, a, "", now)
				return err
			}
			return conflictErr("allocation already confirmed with a different transaction", map[string]any{
				"allocation_id": a.ID,
				"status":        a.Status,
			})

		default:
			return conflictErr("hold expired; the bed has been released", map[string]any{
				"allocation_id": a.ID,
				"status":        models.AllotmentStatusExpired,
				"expired_at":    a.ExpiresAt,
			})
		}
	})
	return out, err
}

// PartnerGetAllocation is a read-only re-sync endpoint. It does not sweep; a
// lapsed PENDING hold is simply presented as EXPIRED.
func (s *impl) PartnerGetAllocation(ctx context.Context, allotID uuid.UUID) (models.PartnerAllocationDTO, error) {
	a, err := s.store.GetAccommodationRepo().GetAllotmentByID(ctx, allotID)
	if err != nil {
		return models.PartnerAllocationDTO{}, internalErr(err)
	}
	if a == nil || a.Source != models.AllotmentSourcePartner {
		return models.PartnerAllocationDTO{}, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}
	return s.partnerAllocationDTO(ctx, a, "", nowUTC())
}
