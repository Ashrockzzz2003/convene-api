package registrationrepo

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	dbqueries "github.com/IAmRiteshKoushik/convene-platform/internal/infra/db/gen"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type repoImpl struct {
	dbtx dbqueries.DBTX
	log  *logger.Logger
}

func NewRepo(dbtx dbqueries.DBTX, log *logger.Logger) DataRepo {
	return &repoImpl{dbtx: dbtx, log: log.Named(literals.RepoRegistration)}
}

func (r *repoImpl) List(ctx context.Context, p ListParams) ([]Registration, error) {
	rows, err := dbqueries.New().ListConferenceRegistrations(ctx, r.dbtx, &dbqueries.ListConferenceRegistrationsParams{
		Status:      optionalText(p.Status),
		Q:           optionalText(p.Q),
		MatchPapers: p.MatchPapers,
		Present:     optionalBool(p.Present),
		KitIssued:   optionalBool(p.KitIssued),
		Mentee:      optionalBool(p.Mentee),
	})
	if err != nil {
		return nil, err
	}
	out := make([]Registration, 0, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		mapped, err := mapListRow(row)
		if err != nil {
			return nil, err
		}
		out = append(out, mapped)
	}
	return out, nil
}

func (r *repoImpl) ListMentees(ctx context.Context, q string) ([]Mentee, error) {
	rows, err := dbqueries.New().ListConferenceMentees(ctx, r.dbtx, optionalText(q))
	if err != nil {
		return nil, err
	}
	out := make([]Mentee, 0, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		out = append(out, mapMenteeRow(row))
	}
	return out, nil
}

func (r *repoImpl) GetByEmail(ctx context.Context, emailNormalized string) (*Registration, error) {
	row, err := dbqueries.New().GetConferenceRegistrationByEmail(ctx, r.dbtx, emailNormalized)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	if row == nil {
		return nil, nil
	}
	mapped, err := mapGetRow(row)
	if err != nil {
		return nil, err
	}
	return &mapped, nil
}

func (r *repoImpl) UpdateDesk(
	ctx context.Context,
	emailNormalized string,
	presentAt *time.Time,
	presentBy *uuid.UUID,
	kitIssuedAt *time.Time,
	kitIssuedBy *uuid.UUID,
) (*Registration, error) {
	_, err := dbqueries.New().UpdateConferenceRegistrationDesk(ctx, r.dbtx, &dbqueries.UpdateConferenceRegistrationDeskParams{
		EmailNormalized:   emailNormalized,
		PresentAt:         toPgTimePtr(presentAt),
		PresentByUserID:   optionalUUIDPtr(presentBy),
		KitIssuedAt:       toPgTimePtr(kitIssuedAt),
		KitIssuedByUserID: optionalUUIDPtr(kitIssuedBy),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return r.GetByEmail(ctx, emailNormalized)
}

func (r *repoImpl) GetRevenue(ctx context.Context) (*RevenueSnapshot, error) {
	row, err := dbqueries.New().GetConferenceRevenue(ctx, r.dbtx)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	if row == nil {
		return nil, nil
	}
	return &RevenueSnapshot{
		Payload:  append([]byte(nil), row.Payload...),
		SyncedAt: fromPgTime(row.SyncedAt),
	}, nil
}

func (r *repoImpl) ReplaceSnapshot(ctx context.Context, rows []Registration, mentees []Mentee, payload []byte, syncedAt time.Time) error {
	q := dbqueries.New()
	synced := textutils.ToPgtime(syncedAt)
	emails := make([]string, 0, len(rows))
	for _, row := range rows {
		ids := row.RegistrationTransactionIDs
		if ids == nil {
			ids = []string{}
		}
		papers, err := encodePapers(row.Papers)
		if err != nil {
			return err
		}
		var groupID pgtype.Text
		var groupInstitution, groupCoordinatorName, groupCoordinatorEmail string
		if row.Group != nil && row.Group.ID != "" {
			groupID = optionalText(row.Group.ID)
			groupInstitution = row.Group.Institution
			groupCoordinatorName = row.Group.CoordinatorName
			groupCoordinatorEmail = row.Group.CoordinatorEmail
		}
		if err := q.UpsertConferenceRegistration(ctx, r.dbtx, &dbqueries.UpsertConferenceRegistrationParams{
			EmailNormalized:            row.EmailNormalized,
			Name:                       row.Name,
			Phone:                      optionalTextPtr(row.Phone),
			Affiliation:                row.Affiliation,
			Category:                   row.Category,
			Status:                     row.Status,
			RegistrationTransactionIds: ids,
			Papers:                     papers,
			ArrivalDate:                toPgDate(row.ArrivalDate),
			DepartureDate:              toPgDate(row.DepartureDate),
			NeedsAccommodation:         row.NeedsAccommodation,
			GroupID:                    groupID,
			GroupInstitution:           groupInstitution,
			GroupCoordinatorName:       groupCoordinatorName,
			GroupCoordinatorEmail:      groupCoordinatorEmail,
			IsMentee:                   row.IsMentee,
			SyncedAt:                   synced,
		}); err != nil {
			return err
		}
		emails = append(emails, row.EmailNormalized)
	}
	if emails == nil {
		emails = []string{}
	}
	if err := q.DeleteConferenceRegistrationsMissingEmails(ctx, r.dbtx, emails); err != nil {
		return err
	}
	menteeEmails := make([]string, 0, len(mentees))
	for _, mentee := range mentees {
		if err := q.UpsertConferenceMentee(ctx, r.dbtx, &dbqueries.UpsertConferenceMenteeParams{
			EmailNormalized:  mentee.EmailNormalized,
			Name:             mentee.Name,
			Whatsapp:         mentee.WhatsApp,
			Country:          optionalTextPtr(mentee.Country),
			State:            optionalTextPtr(mentee.State),
			City:             optionalTextPtr(mentee.City),
			FirstTime:        mentee.FirstTime,
			Affiliation:      mentee.Affiliation,
			Role:             mentee.Role,
			Goal:             mentee.Goal,
			RequestedAt:      toPgTimePtr(mentee.RequestedAt),
			RequestUpdatedAt: toPgTimePtr(mentee.RequestUpdatedAt),
			SyncedAt:         synced,
		}); err != nil {
			return err
		}
		menteeEmails = append(menteeEmails, mentee.EmailNormalized)
	}
	if menteeEmails == nil {
		menteeEmails = []string{}
	}
	if err := q.DeleteConferenceMenteesMissingEmails(ctx, r.dbtx, menteeEmails); err != nil {
		return err
	}
	return q.UpsertConferenceRevenue(ctx, r.dbtx, &dbqueries.UpsertConferenceRevenueParams{
		Payload:  payload,
		SyncedAt: synced,
	})
}

func mapListRow(row *dbqueries.ListConferenceRegistrationsRow) (Registration, error) {
	return mapDeskRow(
		row.EmailNormalized,
		row.Name,
		row.Phone,
		row.Affiliation,
		row.Category,
		row.Status,
		row.RegistrationTransactionIds,
		row.Papers,
		row.ArrivalDate,
		row.DepartureDate,
		row.NeedsAccommodation,
		row.GroupID,
		row.GroupInstitution,
		row.GroupCoordinatorName,
		row.GroupCoordinatorEmail,
		row.PresentAt,
		row.PresentByUserID,
		row.PresentByEmail,
		row.PresentByName,
		row.KitIssuedAt,
		row.KitIssuedByUserID,
		row.KitIssuedByEmail,
		row.KitIssuedByName,
		row.IsMentee,
		row.SyncedAt,
	)
}

func mapGetRow(row *dbqueries.GetConferenceRegistrationByEmailRow) (Registration, error) {
	return mapDeskRow(
		row.EmailNormalized,
		row.Name,
		row.Phone,
		row.Affiliation,
		row.Category,
		row.Status,
		row.RegistrationTransactionIds,
		row.Papers,
		row.ArrivalDate,
		row.DepartureDate,
		row.NeedsAccommodation,
		row.GroupID,
		row.GroupInstitution,
		row.GroupCoordinatorName,
		row.GroupCoordinatorEmail,
		row.PresentAt,
		row.PresentByUserID,
		row.PresentByEmail,
		row.PresentByName,
		row.KitIssuedAt,
		row.KitIssuedByUserID,
		row.KitIssuedByEmail,
		row.KitIssuedByName,
		row.IsMentee,
		row.SyncedAt,
	)
}

func mapMenteeRow(row *dbqueries.ListConferenceMenteesRow) Mentee {
	return Mentee{
		EmailNormalized:  row.EmailNormalized,
		Name:             row.Name,
		WhatsApp:         row.Whatsapp,
		Country:          fromPgText(row.Country),
		State:            fromPgText(row.State),
		City:             fromPgText(row.City),
		FirstTime:        row.FirstTime,
		Affiliation:      row.Affiliation,
		Role:             row.Role,
		Goal:             row.Goal,
		RequestedAt:      fromPgTimePtr(row.RequestedAt),
		RequestUpdatedAt: fromPgTimePtr(row.RequestUpdatedAt),
		Status:           textOrEmpty(row.Status),
		PresentAt:        fromPgTimePtr(row.PresentAt),
		PresentBy:        deskPerson(row.PresentByEmail, row.PresentByName),
		KitIssuedAt:      fromPgTimePtr(row.KitIssuedAt),
		KitIssuedBy:      deskPerson(row.KitIssuedByEmail, row.KitIssuedByName),
		SyncedAt:         fromPgTime(row.SyncedAt),
	}
}

func textOrEmpty(t pgtype.Text) string {
	if !t.Valid {
		return ""
	}
	return t.String
}

func mapDeskRow(
	emailNormalized string,
	name string,
	phone pgtype.Text,
	affiliation string,
	category string,
	status string,
	txnIDs []string,
	papersRaw json.RawMessage,
	arrivalDate pgtype.Date,
	departureDate pgtype.Date,
	needsAccommodation bool,
	groupID pgtype.Text,
	groupInstitution string,
	groupCoordinatorName string,
	groupCoordinatorEmail string,
	presentAt pgtype.Timestamp,
	presentByUserID pgtype.UUID,
	presentByEmail pgtype.Text,
	presentByName pgtype.Text,
	kitIssuedAt pgtype.Timestamp,
	kitIssuedByUserID pgtype.UUID,
	kitIssuedByEmail pgtype.Text,
	kitIssuedByName pgtype.Text,
	isMentee bool,
	syncedAt pgtype.Timestamp,
) (Registration, error) {
	ids := txnIDs
	if ids == nil {
		ids = []string{}
	}
	papers, err := decodePapers(papersRaw)
	if err != nil {
		return Registration{}, err
	}
	return Registration{
		EmailNormalized:            emailNormalized,
		Name:                       name,
		Phone:                      fromPgText(phone),
		Affiliation:                affiliation,
		Category:                   category,
		Status:                     status,
		RegistrationTransactionIDs: ids,
		Papers:                     papers,
		ArrivalDate:                fromPgDate(arrivalDate),
		DepartureDate:              fromPgDate(departureDate),
		NeedsAccommodation:         needsAccommodation,
		Group:                      groupFromRow(groupID, groupInstitution, groupCoordinatorName, groupCoordinatorEmail),
		PresentAt:                  fromPgTimePtr(presentAt),
		PresentByUserID:            fromPgUUID(presentByUserID),
		PresentBy:                  deskPerson(presentByEmail, presentByName),
		KitIssuedAt:                fromPgTimePtr(kitIssuedAt),
		KitIssuedByUserID:          fromPgUUID(kitIssuedByUserID),
		KitIssuedBy:                deskPerson(kitIssuedByEmail, kitIssuedByName),
		IsMentee:                   isMentee,
		SyncedAt:                   fromPgTime(syncedAt),
	}, nil
}

func deskPerson(email, name pgtype.Text) *DeskPerson {
	e := ""
	if email.Valid {
		e = email.String
	}
	n := ""
	if name.Valid {
		n = name.String
	}
	if e == "" && n == "" {
		return nil
	}
	return &DeskPerson{Email: e, Name: n}
}

func encodePapers(papers []Paper) (json.RawMessage, error) {
	if papers == nil {
		papers = []Paper{}
	}
	return json.Marshal(papers)
}

func decodePapers(raw json.RawMessage) ([]Paper, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return []Paper{}, nil
	}
	var papers []Paper
	if err := json.Unmarshal(raw, &papers); err != nil {
		return nil, err
	}
	if papers == nil {
		return []Paper{}, nil
	}
	return papers, nil
}

func groupFromRow(id pgtype.Text, institution, coordinatorName, coordinatorEmail string) *Group {
	if !id.Valid || id.String == "" {
		return nil
	}
	return &Group{
		ID:               id.String,
		Institution:      institution,
		CoordinatorName:  coordinatorName,
		CoordinatorEmail: coordinatorEmail,
	}
}

func optionalText(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: s, Valid: true}
}

func optionalTextPtr(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

func optionalBool(v *bool) pgtype.Bool {
	if v == nil {
		return pgtype.Bool{}
	}
	return pgtype.Bool{Bool: *v, Valid: true}
}

func optionalUUIDPtr(id *uuid.UUID) pgtype.UUID {
	if id == nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: *id, Valid: true}
}

func fromPgUUID(v pgtype.UUID) *uuid.UUID {
	if !v.Valid {
		return nil
	}
	id := uuid.UUID(v.Bytes)
	return &id
}

func fromPgText(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	s := t.String
	return &s
}

func fromPgTime(t pgtype.Timestamp) time.Time {
	if !t.Valid {
		return time.Time{}
	}
	return t.Time
}

func fromPgTimePtr(t pgtype.Timestamp) *time.Time {
	if !t.Valid {
		return nil
	}
	x := t.Time
	return &x
}

func toPgTimePtr(t *time.Time) pgtype.Timestamp {
	if t == nil || t.IsZero() {
		return pgtype.Timestamp{}
	}
	return textutils.ToPgtime(*t)
}

func fromPgDate(d pgtype.Date) *time.Time {
	if !d.Valid {
		return nil
	}
	t := time.Date(d.Time.Year(), d.Time.Month(), d.Time.Day(), 0, 0, 0, 0, time.UTC)
	return &t
}

func toPgDate(t *time.Time) pgtype.Date {
	if t == nil || t.IsZero() {
		return pgtype.Date{}
	}
	return pgtype.Date{
		Time:             time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC),
		Valid:            true,
		InfinityModifier: pgtype.Finite,
	}
}
