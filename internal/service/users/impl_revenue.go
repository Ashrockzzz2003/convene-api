package users

import (
	"context"

	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/acmcompute"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/users"
)

func (s *impl) Revenue(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
) (models.RevenueDTO, error) {
	out := emptyRevenue()
	if err := s.assertStaffRead(principal); err != nil {
		return out, err
	}
	return s.loadRevenue(ctx)
}

func (s *impl) loadRevenue(ctx context.Context) (models.RevenueDTO, error) {
	out := emptyRevenue()
	if !acmcompute.Configured() {
		return out, acmUnavailable()
	}
	rev, err := acmcompute.Global().Revenue(ctx)
	if err != nil {
		return out, internalErr(err)
	}
	return revenueDTO(rev), nil
}

func emptyRevenue() models.RevenueDTO {
	return models.RevenueDTO{
		Currency:               "INR",
		ByPurpose:              []models.PurposeRevenueDTO{},
		RegistrationByCategory: []models.CategoryRevenueDTO{},
		Receipts:               []models.RevenueReceiptDTO{},
	}
}

func revenueDTO(rev acmcompute.Revenue) models.RevenueDTO {
	out := emptyRevenue()
	out.Currency = rev.Currency
	out.Earned = moneyDTO(rev.Earned)
	out.Failed = moneyDTO(rev.Failed)
	for _, item := range rev.ByPurpose {
		out.ByPurpose = append(out.ByPurpose, models.PurposeRevenueDTO{
			Purpose:  item.Purpose,
			MoneyDTO: moneyDTO(item.Money),
		})
	}
	for _, item := range rev.RegistrationByCategory {
		out.RegistrationByCategory = append(out.RegistrationByCategory, models.CategoryRevenueDTO{
			Category: item.Category,
			MoneyDTO: moneyDTO(item.Money),
		})
	}
	for _, item := range rev.Receipts {
		out.Receipts = append(out.Receipts, models.RevenueReceiptDTO{
			Purpose:       item.Purpose,
			Category:      item.Category,
			Name:          item.Name,
			Email:         item.Email,
			Phone:         item.Phone,
			TransactionID: item.TransactionID,
			Amount:        item.Amount,
			GST:           item.GST,
			AmountWithGST: item.AmountWithGST,
			PaidAt:        item.PaidAt,
		})
	}
	return out
}

func moneyDTO(m acmcompute.Money) models.MoneyDTO {
	return models.MoneyDTO{
		Payments:      m.Payments,
		Amount:        m.Amount,
		GST:           m.GST,
		AmountWithGST: m.AmountWithGST,
	}
}
