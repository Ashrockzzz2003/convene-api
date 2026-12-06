package users

import (
	"context"
	"encoding/json"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/datarepo"
	regrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/registration"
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
	if err := s.authorizeRegistration(ctx, principal, models.PermRegistrationSync); err != nil {
		return out, err
	}
	if !acmcompute.Configured() {
		return out, acmUnavailable()
	}
	attendees, err := acmcompute.Global().ListAttendees(ctx)
	if err != nil {
		return out, internalErr(err)
	}
	acmMentees, err := acmcompute.Global().ListMentees(ctx)
	if err != nil {
		return out, internalErr(err)
	}
	rev, err := acmcompute.Global().Revenue(ctx)
	if err != nil {
		return out, internalErr(err)
	}
	dto := revenueDTO(rev)
	payload, err := json.Marshal(dto)
	if err != nil {
		return out, internalErr(err)
	}
	menteeByEmail := make(map[string]regrepo.Mentee, len(acmMentees))
	mentees := make([]regrepo.Mentee, 0, len(acmMentees))
	for _, item := range acmMentees {
		mentee := mapACMMentee(item)
		mentees = append(mentees, mentee)
		menteeByEmail[mentee.EmailNormalized] = mentee
	}
	rows := make([]regrepo.Registration, 0, len(attendees))
	for _, att := range attendees {
		ids := att.RegistrationTxnIDs
		if ids == nil {
			ids = []string{}
		}
		papers := make([]regrepo.Paper, 0, len(att.Papers))
		for _, paper := range att.Papers {
			papers = append(papers, regrepo.Paper{
				PaperID: paper.PaperID,
				Title:   paper.Title,
			})
		}
		var group *regrepo.Group
		if att.Group != nil && att.Group.ID != "" {
			group = &regrepo.Group{
				ID:               att.Group.ID,
				Institution:      att.Group.Institution,
				CoordinatorName:  att.Group.CoordinatorName,
				CoordinatorEmail: att.Group.CoordinatorEmail,
			}
		}
		_, isMentee := menteeByEmail[att.Email]
		rows = append(rows, regrepo.Registration{
			EmailNormalized:            att.Email,
			Name:                       att.Name,
			Phone:                      att.Phone,
			Affiliation:                att.Affiliation,
			Category:                   att.Category,
			Status:                     att.Status,
			RegistrationTransactionIDs: ids,
			Papers:                     papers,
			ArrivalDate:                att.ArrivalDate,
			DepartureDate:              att.DepartureDate,
			NeedsAccommodation:         att.NeedsAccommodation,
			Group:                      group,
			IsMentee:                   isMentee,
		})
	}
	now := time.Now().UTC()
	err = s.store.InTx(ctx, func(tx *datarepo.DataStore) error {
		return tx.GetRegistrationRepo().ReplaceSnapshot(ctx, rows, mentees, payload, now)
	})
	if err != nil {
		return out, internalErr(err)
	}
	return s.syncReport(ctx)
}

func (s *impl) syncReport(ctx context.Context) (models.SyncReportDTO, error) {
	out := models.SyncReportDTO{
		Registrations: []models.RegistrationDTO{},
		Revenue:       emptyRevenue(),
	}
	list, err := s.loadRegistrations(ctx, models.ListRegistrationsQuery{}, true, true)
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
