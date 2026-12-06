package procurement

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/procurement"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/procurement"
)

func (s *impl) Summary(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
) (models.PoolSummaryDTO, error) {
	var out models.PoolSummaryDTO
	financeOrgID, err := s.store.GetProcurementRepo().GetOrganizationBySlug(ctx, models.OrgSlugFinance)
	if err != nil {
		return out, internalErr(err)
	}
	if err := s.authorize(principal, "procurement.read", &financeOrgID); err != nil {
		return out, err
	}
	income, pendingPaise, dispatchedPaise, err := s.registrationPool(ctx)
	if err != nil {
		return out, err
	}
	out.IncomeRupees = income
	out.PendingDispatchRupees = pendingPaise / 100
	out.DispatchedRupees = dispatchedPaise / 100
	out.AvailableRupees = income - out.DispatchedRupees
	return out, nil
}

func (s *impl) registrationPool(ctx context.Context) (incomeRupees, pendingPaise, dispatchedPaise int64, err error) {
	snap, err := s.store.GetRegistrationRepo().GetRevenue(ctx)
	if err != nil {
		return 0, 0, 0, internalErr(err)
	}
	if snap == nil {
		return 0, 0, 0, snapshotMissing()
	}
	var payload struct {
		Earned struct {
			AmountWithGST int64 `json:"amount_with_gst"`
		} `json:"earned"`
	}
	if err := json.Unmarshal(snap.Payload, &payload); err != nil {
		return 0, 0, 0, internalErr(err)
	}
	rows, err := s.store.GetProcurementRepo().ListApprovedProcurementPools(ctx)
	if err != nil {
		return 0, 0, 0, internalErr(err)
	}
	for _, row := range rows {
		class := Classify(snapshotFromPool(row))
		pendingPaise += class.PoolPendingCents
		dispatchedPaise += class.PoolDispatchedCents
	}
	return payload.Earned.AmountWithGST, pendingPaise, dispatchedPaise, nil
}

func snapshotFromPool(row repo.ProcurementPool) SpendSnapshot {
	return SpendSnapshot{
		Status:            models.StatusApproved,
		AmountCents:       row.AmountCents,
		DispatchedCents:   row.DispatchedCents,
		ReceiptTotalCents: row.ReceiptTotalCents,
		BillHeadCount:     row.BillHeadCount,
	}
}

func snapshotFromRow(row *repo.Procurement, receipt int64, heads int) SpendSnapshot {
	return SpendSnapshot{
		Status:            row.Status,
		AmountCents:       row.AmountCents,
		DispatchedCents:   row.DispatchedCents,
		ReceiptTotalCents: receipt,
		BillHeadCount:     heads,
	}
}

func receiptFromHeads(bills []repo.Bill) (total int64, heads int) {
	for i := range bills {
		if bills[i].Status == models.StatusCancelled {
			continue
		}
		heads++
		if bills[i].AmountCents != nil {
			total += *bills[i].AmountCents
		}
	}
	return total, heads
}

func applySettlement(dto *models.ProcurementDTO, row *repo.Procurement, receipt int64, heads int) {
	class := Classify(snapshotFromRow(row, receipt, heads))
	dto.Settlement = class.Settlement
	dto.BillCoverage = class.BillCoverage
	dto.DispatchedCents = class.DispatchedCents
	dto.PendingDispatchCents = class.PendingDispatchCents
	dto.ReceiptTotalCents = class.ReceiptTotalCents
}

func hasStoredDispatch(row *repo.Procurement) bool {
	return row != nil && row.DispatchedCents != nil && *row.DispatchedCents > 0
}

func conflictErr(message string) error {
	return custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_CONFLICT, custerr.ERR_KIND_CONFLICT).
		SetCustAppError(custerr.SetMessage(message))
}

func invalidErr(message string) error {
	return custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
		SetCustAppError(custerr.SetMessage(message))
}

func internalErr(err error) error {
	return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
		SetCustAppError(custerr.SetErr(err))
}

func snapshotMissing() error {
	return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_SERVICE_UNAVAILABLE).
		SetCustAppError(custerr.SetMessage("registrations have not been synced"))
}

func belowDispatchMessage(next *int64, floor int64) string {
	shown := "null"
	if next != nil {
		shown = fmt.Sprintf("%d", *next)
	}
	return fmt.Sprintf("new amount is below dispatched amount: amount_cents=%s dispatched_cents=%d", shown, floor)
}

func incomeCapMessage() string {
	return "spend exceeds registration income"
}
