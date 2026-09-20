package auth

import (
	"context"
	"errors"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/acl"
	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg"
	"github.com/jackc/pgx/v5"
)

func (s *impl) ValidateSession(ctx context.Context, token string) (models.AuthenticatedPrincipal, error) {
	var (
		resp   = models.AuthenticatedPrincipal{}
		appErr = custerr.AppError{
			Kind: custerr.ERR_KIND_INTERNAL,
			Code: custerr.ERR_CODE_DEF_INTERNAL,
		}
	)

	session, err := s.store.GetAuthRepo().GetActiveSessionByTokenHash(ctx, pkg.HashOpaqueToken(token), time.Now().UTC())
	if errors.Is(err, pgx.ErrNoRows) {
		return resp, appErr
	}
	if err != nil {
		return models.AuthenticatedPrincipal{}, err
	}
	resp.UserID = session.UserID
	resp.SessionID = session.ID
	resp.Audience = session.Audience
	resp.Email = session.EmailNormalized
	resp.IsPlatformAdministrator = session.IsPlatformAdministrator

	if err := s.attachGrants(ctx, &resp); err != nil {
		appErr.Err = err
		return models.AuthenticatedPrincipal{}, appErr
	}

	return resp, nil
}

func (s *impl) attachGrants(ctx context.Context, principal *models.AuthenticatedPrincipal) error {
	roles, err := s.store.GetPermsRepo().ListPlatformRoleNames(ctx, principal.UserID)
	if err != nil {
		return err
	}
	for _, name := range roles {
		if name == acl.RoleGeneralAdmin {
			principal.IsGeneralAdmin = true
			break
		}
	}

	memberships, err := s.store.GetPermsRepo().ListOrgMemberships(ctx, principal.UserID)
	if err != nil {
		return err
	}
	principal.Memberships = make([]models.OrgMembershipDTO, 0, len(memberships))
	for _, m := range memberships {
		principal.Memberships = append(principal.Memberships, models.OrgMembershipDTO{
			OrgID:   m.OrgID,
			OrgSlug: m.OrgSlug,
			Role:    m.Role,
		})
	}
	return nil
}
