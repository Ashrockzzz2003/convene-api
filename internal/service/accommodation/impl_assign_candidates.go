package accommodation

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	registrationrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/registration"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/accommodation"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
)

func (s *impl) ListAssignCandidates(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
) (models.AssignCandidatesResponse, error) {
	resp := models.AssignCandidatesResponse{Candidates: []models.AssignCandidateDTO{}}
	orgID, err := s.accommodationOrgID(ctx)
	if err != nil {
		return resp, err
	}
	if err := s.authorize(principal, "accommodation.allot", &orgID); err != nil {
		return resp, err
	}
	snap, err := s.store.GetRegistrationRepo().GetRevenue(ctx)
	if err != nil {
		return resp, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if snap == nil {
		return resp, nil
	}
	rows, err := s.store.GetRegistrationRepo().List(ctx, registrationrepo.ListParams{})
	if err != nil {
		return resp, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	taken := map[string]struct{}{}
	lives, err := s.store.GetAccommodationRepo().ListActiveAllotmentsByOrgID(ctx, orgID, time.Now().UTC())
	if err != nil {
		return resp, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	for i := range lives {
		email := textutils.NormalizeEmail(lives[i].GuestEmail)
		if email == "" {
			continue
		}
		taken[email] = struct{}{}
	}
	for _, row := range rows {
		email := textutils.NormalizeEmail(row.EmailNormalized)
		if email == "" {
			continue
		}
		if _, ok := taken[email]; ok {
			continue
		}
		resp.Candidates = append(resp.Candidates, models.AssignCandidateDTO{
			Email:             email,
			Name:              row.Name,
			Category:          row.Category,
			ComplimentaryStay: complimentaryStay(row.ArrivalDate, row.DepartureDate),
		})
	}
	sortAssignCandidates(resp.Candidates)
	return resp, nil
}

func complimentaryStay(arrival, departure *time.Time) *models.ComplimentaryStayDTO {
	if arrival == nil || departure == nil || arrival.IsZero() || departure.IsZero() {
		return nil
	}
	return &models.ComplimentaryStayDTO{
		CheckInAt:  arrival.UTC(),
		CheckOutAt: departure.UTC(),
	}
}

func isOrganizerCategory(category string) bool {
	return strings.EqualFold(strings.TrimSpace(category), "Organizer")
}

func sortAssignCandidates(rows []models.AssignCandidateDTO) {
	sort.SliceStable(rows, func(i, j int) bool {
		io, jo := isOrganizerCategory(rows[i].Category), isOrganizerCategory(rows[j].Category)
		if io != jo {
			return io
		}
		in := strings.ToLower(strings.TrimSpace(rows[i].Name))
		jn := strings.ToLower(strings.TrimSpace(rows[j].Name))
		if in != jn {
			return in < jn
		}
		return rows[i].Email < rows[j].Email
	})
}
