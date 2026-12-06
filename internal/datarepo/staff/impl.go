package staffrepo

import (
	"context"
	"errors"
	"strings"
	"time"

	dbqueries "github.com/IAmRiteshKoushik/convene-platform/internal/infra/db/gen"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type repoImpl struct {
	dbtx dbqueries.DBTX
	log  *logger.Logger
}

func NewRepo(dbtx dbqueries.DBTX, log *logger.Logger) DataRepo {
	return &repoImpl{dbtx: dbtx, log: log.Named(literals.RepoStaff)}
}

func (r *repoImpl) GetUserByID(ctx context.Context, id uuid.UUID) (*User, error) {
	q := dbqueries.New()
	row, err := q.GetUserByID(ctx, r.dbtx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapUserRow(row.ID, row.Name, row.EmailNormalized, row.EmailVerified, row.Phone, row.UserType, row.ConferenceRole, row.Affiliation, row.DemoPassword, row.State, row.IsPlatformAdministrator, row.CreatedAt, row.UpdatedAt), nil
}

func (r *repoImpl) ListUsers(ctx context.Context) ([]User, error) {
	q := dbqueries.New()
	rows, err := q.ListUsers(ctx, r.dbtx)
	if err != nil {
		return nil, err
	}
	out := make([]User, 0, len(rows))
	for _, row := range rows {
		out = append(out, *mapUserRow(row.ID, row.Name, row.EmailNormalized, row.EmailVerified, row.Phone, row.UserType, row.ConferenceRole, row.Affiliation, row.DemoPassword, row.State, row.IsPlatformAdministrator, row.CreatedAt, row.UpdatedAt))
	}
	return out, nil
}

func (r *repoImpl) ListUsersByOrgIDs(ctx context.Context, orgIDs []uuid.UUID) ([]User, error) {
	if len(orgIDs) == 0 {
		return nil, nil
	}
	q := dbqueries.New()
	rows, err := q.ListUsersByOrgIDs(ctx, r.dbtx, orgIDs)
	if err != nil {
		return nil, err
	}
	out := make([]User, 0, len(rows))
	for _, row := range rows {
		out = append(out, *mapUserRow(row.ID, row.Name, row.EmailNormalized, row.EmailVerified, row.Phone, row.UserType, row.ConferenceRole, row.Affiliation, row.DemoPassword, row.State, row.IsPlatformAdministrator, row.CreatedAt, row.UpdatedAt))
	}
	return out, nil
}

func (r *repoImpl) ListUserProfilesByEmails(ctx context.Context, emails []string) ([]UserProfileByEmail, error) {
	if len(emails) == 0 {
		return nil, nil
	}
	q := dbqueries.New()
	rows, err := q.ListUserProfilesByEmails(ctx, r.dbtx, emails)
	if err != nil {
		return nil, err
	}
	out := make([]UserProfileByEmail, 0, len(rows))
	for _, row := range rows {
		p := UserProfileByEmail{
			EmailNormalized: row.EmailNormalized,
			UserType:        row.UserType,
		}
		if row.ConferenceRole.Valid {
			r := row.ConferenceRole.String
			p.ConferenceRole = &r
		}
		out = append(out, p)
	}
	return out, nil
}

func (r *repoImpl) UpdateUserProfile(ctx context.Context, p UpdateProfileParams) (*User, error) {
	q := dbqueries.New()
	row, err := q.UpdateUserProfile(ctx, r.dbtx, &dbqueries.UpdateUserProfileParams{
		ID:                   p.ID,
		UpdatedAt:            pgTimestamp(p.Now),
		Name:                 optionalText(p.Name),
		Phone:                optionalText(p.Phone),
		UserType:             optionalText(p.UserType),
		UpdateConferenceRole: pgtype.Bool{Bool: p.UpdateConferenceRole, Valid: p.UpdateConferenceRole},
		ConferenceRole:       optionalText(p.ConferenceRole),
		UpdateAffiliation:    pgtype.Bool{Bool: p.UpdateAffiliation, Valid: p.UpdateAffiliation},
		Affiliation:          optionalText(p.Affiliation),
		DemoPassword:         optionalBool(p.DemoPassword),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return mapUserRow(row.ID, row.Name, row.EmailNormalized, row.EmailVerified, row.Phone, row.UserType, row.ConferenceRole, row.Affiliation, row.DemoPassword, row.State, row.IsPlatformAdministrator, row.CreatedAt, row.UpdatedAt), nil
}

func (r *repoImpl) SuspendUser(ctx context.Context, userID, suspendedBy uuid.UUID, reason string, now time.Time) error {
	q := dbqueries.New()
	return q.SuspendUserAccount(ctx, r.dbtx, &dbqueries.SuspendUserAccountParams{
		ID:               userID,
		SuspendedAt:      pgTimestamp(now),
		SuspensionReason: pgtype.Text{String: reason, Valid: reason != ""},
		SuspendedBy:      pgtype.UUID{Bytes: suspendedBy, Valid: true},
	})
}

func (r *repoImpl) ListMembershipsForUsers(ctx context.Context, userIDs []uuid.UUID) ([]OrgMembership, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}
	q := dbqueries.New()
	rows, err := q.ListOrgMembershipsForUsers(ctx, r.dbtx, userIDs)
	if err != nil {
		return nil, err
	}
	out := make([]OrgMembership, 0, len(rows))
	for _, row := range rows {
		role := ""
		if row.RoleName.Valid {
			role = row.RoleName.String
		}
		out = append(out, OrgMembership{
			UserID:      row.UserID,
			OrgID:       row.OrgID,
			OrgSlug:     row.OrgSlug,
			Role:        role,
			OrgMemberID: row.OrgMemberID,
		})
	}
	return out, nil
}

func (r *repoImpl) EnsureOrgMembership(ctx context.Context, p EnsureMembershipParams) (uuid.UUID, error) {
	q := dbqueries.New()
	member, err := q.UpsertOrganizationMember(ctx, r.dbtx, &dbqueries.UpsertOrganizationMemberParams{
		ID:        p.MemberID,
		OrgID:     p.OrgID,
		UserID:    p.UserID,
		CreatedAt: pgTimestamp(p.Now),
	})
	if err != nil {
		return uuid.Nil, err
	}
	roleName := strings.TrimSpace(p.Role)
	if roleName == "" {
		roleName = "member"
	}
	role, err := q.GetOrganizationRoleByName(ctx, r.dbtx, roleName)
	if err != nil {
		return uuid.Nil, err
	}
	if err := q.UpsertOrgMemberRole(ctx, r.dbtx, &dbqueries.UpsertOrgMemberRoleParams{
		OrgMemberID: member.ID,
		RoleID:      role.ID,
		CreatedAt:   pgTimestamp(p.Now),
	}); err != nil {
		return uuid.Nil, err
	}
	return member.ID, nil
}

func (r *repoImpl) DetachOrgMembership(ctx context.Context, orgMemberID uuid.UUID, now time.Time) error {
	q := dbqueries.New()
	return q.SoftDeleteOrgMember(ctx, r.dbtx, &dbqueries.SoftDeleteOrgMemberParams{
		ID:        orgMemberID,
		UpdatedAt: pgTimestamp(now),
	})
}

func (r *repoImpl) GetOrgSlug(ctx context.Context, orgID uuid.UUID) (string, error) {
	q := dbqueries.New()
	org, err := q.GetOrganizationByID(ctx, r.dbtx, orgID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}
		return "", err
	}
	return org.Slug, nil
}

func (r *repoImpl) EnsurePlatformRole(ctx context.Context, userID uuid.UUID, roleName string, now time.Time) error {
	var roleID uuid.UUID
	err := r.dbtx.QueryRow(ctx, `
		SELECT id FROM role
		WHERE name = $1 AND scope = 'PLATFORM'
	`, roleName).Scan(&roleID)
	if err != nil {
		return err
	}
	_, err = r.dbtx.Exec(ctx, `
		INSERT INTO legacy_user_role (user_id, role_id, created_at)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id, role_id) DO NOTHING
	`, userID, roleID, now.UTC())
	return err
}

func (r *repoImpl) ListGeneralAdminUserIDs(ctx context.Context, userIDs []uuid.UUID) (map[uuid.UUID]bool, error) {
	out := map[uuid.UUID]bool{}
	if len(userIDs) == 0 {
		return out, nil
	}
	rows, err := r.dbtx.Query(ctx, `
		SELECT lur.user_id
		FROM legacy_user_role AS lur
		JOIN role AS r ON r.id = lur.role_id
		WHERE lur.user_id = ANY($1::uuid[])
		  AND r.name = 'general_admin'
		  AND r.scope = 'PLATFORM'
	`, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

func mapUserRow(
	id uuid.UUID,
	name, email string,
	verified bool,
	phone pgtype.Text,
	userType string,
	conferenceRole pgtype.Text,
	affiliation pgtype.Text,
	demoPassword bool,
	state string,
	isAdmin bool,
	createdAt, updatedAt pgtype.Timestamp,
) *User {
	u := &User{
		ID:                      id,
		Name:                    name,
		EmailNormalized:         email,
		EmailVerified:           verified,
		UserType:                userType,
		DemoPassword:            demoPassword,
		State:                   state,
		IsPlatformAdministrator: isAdmin,
		CreatedAt:               fromPgTime(createdAt),
		UpdatedAt:               fromPgTime(updatedAt),
	}
	if phone.Valid {
		p := phone.String
		u.Phone = &p
	}
	if conferenceRole.Valid {
		r := conferenceRole.String
		u.ConferenceRole = &r
	}
	if affiliation.Valid {
		a := affiliation.String
		u.Affiliation = &a
	}
	return u
}

func pgTimestamp(t time.Time) pgtype.Timestamp {
	return pgtype.Timestamp{Time: t.UTC(), Valid: true}
}

func fromPgTime(t pgtype.Timestamp) time.Time {
	if !t.Valid {
		return time.Time{}
	}
	return t.Time.UTC()
}

func optionalText(v *string) pgtype.Text {
	if v == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *v, Valid: true}
}

func optionalBool(v *bool) pgtype.Bool {
	if v == nil {
		return pgtype.Bool{}
	}
	return pgtype.Bool{Bool: *v, Valid: true}
}
