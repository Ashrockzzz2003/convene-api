package perms

import (
	"context"

	"github.com/google/uuid"
)

type OrgMembership struct {
	OrgID   uuid.UUID
	OrgSlug string
	Role    string
}

type DataRepo interface {
	ListPlatformRoleNames(ctx context.Context, userID uuid.UUID) ([]string, error)
	ListOrgMemberships(ctx context.Context, userID uuid.UUID) ([]OrgMembership, error)
}
