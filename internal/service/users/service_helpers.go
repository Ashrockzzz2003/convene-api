package users

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/acl"
	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	accrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/accommodation"
	regrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/registration"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/acmcompute"
	accmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/accommodation"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/users"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
	"github.com/google/uuid"
)

func toACLPrincipal(p authmodels.AuthenticatedPrincipal) acl.Principal {
	ms := make([]acl.Membership, 0, len(p.Memberships))
	for _, m := range p.Memberships {
		ms = append(ms, acl.Membership{
			OrgID:   m.OrgID,
			OrgSlug: m.OrgSlug,
			Role:    m.Role,
		})
	}
	return acl.Principal{
		UserID:                  p.UserID,
		IsPlatformAdministrator: p.IsPlatformAdministrator,
		IsGeneralAdmin:          p.IsGeneralAdmin,
		Memberships:             ms,
	}
}

func (s *impl) registrationOrgID(ctx context.Context) (uuid.UUID, error) {
	org, err := s.store.GetAccommodationRepo().GetOrganizationBySlug(ctx, models.OrgSlugRegistration)
	if err != nil {
		return uuid.Nil, internalErr(err)
	}
	if org == nil {
		return uuid.Nil, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetMessage("registration org is not configured"))
	}
	return org.ID, nil
}

func (s *impl) allowRegistration(principal authmodels.AuthenticatedPrincipal, permission string, orgID uuid.UUID) error {
	catalog := acl.Global()
	if catalog == nil {
		return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL)
	}
	if catalog.Authorize(toACLPrincipal(principal), permission, &orgID) {
		return nil
	}
	return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN)
}

func (s *impl) authorizeRegistration(ctx context.Context, principal authmodels.AuthenticatedPrincipal, permission string) error {
	orgID, err := s.registrationOrgID(ctx)
	if err != nil {
		return err
	}
	return s.allowRegistration(principal, permission, orgID)
}

func internalErr(err error) error {
	return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
		SetCustAppError(custerr.SetErr(err))
}

func acmUnavailable() error {
	return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_SERVICE_UNAVAILABLE).
		SetCustAppError(custerr.SetMessage("acm compute database is not configured"))
}

func snapshotMissing() error {
	return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_SERVICE_UNAVAILABLE).
		SetCustAppError(custerr.SetMessage("registrations have not been synced"))
}

func (s *impl) stayByEmail(ctx context.Context) (map[string]*accrepo.Allotment, error) {
	out := map[string]*accrepo.Allotment{}
	org, err := s.store.GetAccommodationRepo().GetOrganizationBySlug(ctx, accmodels.OrgSlugAccommodation)
	if err != nil {
		return nil, internalErr(err)
	}
	if org == nil {
		return out, nil
	}
	lives, err := s.store.GetAccommodationRepo().ListActiveAllotmentsByOrgID(ctx, org.ID, time.Now().UTC())
	if err != nil {
		return nil, internalErr(err)
	}
	for i := range lives {
		email := textutils.NormalizeEmail(lives[i].GuestEmail)
		if email == "" {
			continue
		}
		out[email] = &lives[i]
	}
	return out, nil
}

func registrationDTO(row regrepo.Registration, stay *accrepo.Allotment, detail bool) models.RegistrationDTO {
	papers := make([]models.RegistrationPaperDTO, 0, len(row.Papers))
	for _, paper := range row.Papers {
		papers = append(papers, models.RegistrationPaperDTO{
			PaperID: paper.PaperID,
			Title:   paper.Title,
		})
	}
	dto := models.RegistrationDTO{
		Email:       row.EmailNormalized,
		Name:        row.Name,
		Phone:       row.Phone,
		Affiliation: row.Affiliation,
		Category:    row.Category,
		Status:      row.Status,
		Present:     row.PresentAt != nil,
		PresentAt:   row.PresentAt,
		PresentBy:   deskMarkerDTO(row.PresentBy),
		KitIssued:   row.KitIssuedAt != nil,
		KitIssuedAt: row.KitIssuedAt,
		KitIssuedBy: deskMarkerDTO(row.KitIssuedBy),
		Mentee:      row.IsMentee,
	}
	if !detail {
		return dto
	}
	dto.Papers = papers
	ids := row.RegistrationTransactionIDs
	if ids == nil {
		ids = []string{}
	}
	dto.RegistrationTransactionIDs = ids
	if stay != nil {
		dto.Stay = &models.RegistrationStayDTO{
			AllotmentID: stay.ID,
			RoomID:      stay.RoomID,
			Status:      stay.Status,
			Source:      stay.Source,
			CheckInAt:   stay.CheckInAt,
			CheckOutAt:  stay.CheckOutAt,
		}
	}
	dto.ComplimentaryStay = complimentaryStay(row.ArrivalDate, row.DepartureDate)
	dto.Group = registrationGroupDTO(row.EmailNormalized, row.Group)
	return dto.AsDetail()
}

func mapACMMentee(item acmcompute.Mentee) regrepo.Mentee {
	var requestedAt, updatedAt *time.Time
	if !item.CreatedAt.IsZero() {
		t := item.CreatedAt.UTC()
		requestedAt = &t
	}
	if !item.UpdatedAt.IsZero() {
		t := item.UpdatedAt.UTC()
		updatedAt = &t
	}
	return regrepo.Mentee{
		EmailNormalized:  item.Email,
		Name:             item.Name,
		WhatsApp:         item.WhatsApp,
		Country:          item.Country,
		State:            item.State,
		City:             item.City,
		FirstTime:        item.FirstTime,
		Affiliation:      item.Affiliation,
		Role:             item.Role,
		Goal:             item.Goal,
		RequestedAt:      requestedAt,
		RequestUpdatedAt: updatedAt,
	}
}

func menteeDTO(row regrepo.Mentee) models.MenteeDTO {
	return models.MenteeDTO{
		Email:       row.EmailNormalized,
		Name:        row.Name,
		WhatsApp:    row.WhatsApp,
		Country:     row.Country,
		State:       row.State,
		City:        row.City,
		FirstTime:   row.FirstTime,
		Affiliation: row.Affiliation,
		Role:        row.Role,
		Goal:        row.Goal,
		Mentee:      true,
		Status:      row.Status,
		Present:     row.PresentAt != nil,
		PresentAt:   row.PresentAt,
		PresentBy:   deskMarkerDTO(row.PresentBy),
		KitIssued:   row.KitIssuedAt != nil,
		KitIssuedAt: row.KitIssuedAt,
		KitIssuedBy: deskMarkerDTO(row.KitIssuedBy),
	}
}

func deskMarkerDTO(person *regrepo.DeskPerson) *models.DeskMarkerDTO {
	if person == nil {
		return nil
	}
	return &models.DeskMarkerDTO{
		Email: person.Email,
		Name:  person.Name,
	}
}

func registrationGroupDTO(email string, group *regrepo.Group) *models.RegistrationGroupDTO {
	if group == nil || group.ID == "" {
		return nil
	}
	return &models.RegistrationGroupDTO{
		ID:               group.ID,
		Institution:      group.Institution,
		CoordinatorName:  group.CoordinatorName,
		CoordinatorEmail: group.CoordinatorEmail,
		IsCoordinator:    strings.EqualFold(strings.TrimSpace(email), strings.TrimSpace(group.CoordinatorEmail)),
	}
}

func complimentaryStay(arrival, departure *time.Time) *models.RegistrationComplimentaryStayDTO {
	if arrival == nil || departure == nil || arrival.IsZero() || departure.IsZero() {
		return nil
	}
	return &models.RegistrationComplimentaryStayDTO{
		CheckInAt:  arrival.UTC(),
		CheckOutAt: departure.UTC(),
	}
}

func (s *impl) loadRegistrations(
	ctx context.Context,
	q models.ListRegistrationsQuery,
	detail bool,
	desk bool,
) (models.ListRegistrationsResponse, error) {
	out := models.ListRegistrationsResponse{Registrations: []models.RegistrationDTO{}}
	repo := s.store.GetRegistrationRepo()
	snap, err := repo.GetRevenue(ctx)
	if err != nil {
		return out, internalErr(err)
	}
	if snap == nil {
		return out, snapshotMissing()
	}
	present := q.Present
	kit := q.KitIssued
	if !desk {
		present = nil
		kit = nil
	}
	rows, err := repo.List(ctx, regrepo.ListParams{
		Q:           q.Q,
		Status:      q.Status,
		MatchPapers: detail,
		Present:     present,
		KitIssued:   kit,
		Mentee:      q.Mentee,
	})
	if err != nil {
		return out, internalErr(err)
	}
	var stayByEmail map[string]*accrepo.Allotment
	if detail {
		stayByEmail, err = s.stayByEmail(ctx)
		if err != nil {
			return out, err
		}
	}
	for _, row := range rows {
		var stay *accrepo.Allotment
		if stayByEmail != nil {
			stay = stayByEmail[row.EmailNormalized]
		}
		out.Registrations = append(out.Registrations, registrationDTO(row, stay, detail))
	}
	return out, nil
}

func (s *impl) loadRevenue(ctx context.Context) (models.RevenueDTO, error) {
	out := emptyRevenue()
	snap, err := s.store.GetRegistrationRepo().GetRevenue(ctx)
	if err != nil {
		return out, internalErr(err)
	}
	if snap == nil {
		return out, snapshotMissing()
	}
	if err := json.Unmarshal(snap.Payload, &out); err != nil {
		return emptyRevenue(), internalErr(err)
	}
	return normalizeRevenue(out), nil
}

func emptyRevenue() models.RevenueDTO {
	return models.RevenueDTO{
		Currency:               "INR",
		ByPurpose:              []models.PurposeRevenueDTO{},
		RegistrationByCategory: []models.CategoryRevenueDTO{},
		Receipts:               []models.RevenueReceiptDTO{},
	}
}

func normalizeRevenue(in models.RevenueDTO) models.RevenueDTO {
	if in.Currency == "" {
		in.Currency = "INR"
	}
	if in.ByPurpose == nil {
		in.ByPurpose = []models.PurposeRevenueDTO{}
	}
	if in.RegistrationByCategory == nil {
		in.RegistrationByCategory = []models.CategoryRevenueDTO{}
	}
	if in.Receipts == nil {
		in.Receipts = []models.RevenueReceiptDTO{}
	}
	return in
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
