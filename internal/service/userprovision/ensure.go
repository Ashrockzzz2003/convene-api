package userprovision

import (
	"context"
	"crypto/rand"
	"encoding/base64"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	"github.com/IAmRiteshKoushik/convene-platform/internal/datarepo"
	authrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/auth"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/idutils"
	"github.com/google/uuid"
)

// DemoPassword is the temporary shared password for staff demo_password creates.
const DemoPassword = "acmamrita"

// EnsureVerifiedUser looks up an active user by normalized email, or provisions
// a verified account with a random password. Does not create org membership.
// provisionalPassword is non-empty only when a new account was created.
func EnsureVerifiedUser(
	ctx context.Context,
	store *datarepo.DataStore,
	name, emailNormalized string,
) (userID uuid.UUID, provisionalPassword string, err error) {
	return EnsureVerifiedUserWithPassword(ctx, store, name, emailNormalized, "")
}

// EnsureVerifiedUserWithPassword is like EnsureVerifiedUser, but when
// plainPassword is non-empty it uses that password for new accounts and resets
// the password for existing active accounts (returning plainPassword as
// provisionalPassword in both cases).
func EnsureVerifiedUserWithPassword(
	ctx context.Context,
	store *datarepo.DataStore,
	name, emailNormalized, plainPassword string,
) (userID uuid.UUID, provisionalPassword string, err error) {
	existing, err := store.GetAuthRepo().GetUserByEmailNormalized(ctx, emailNormalized)
	if err != nil {
		return uuid.Nil, "", custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if existing != nil {
		if existing.State != "active" {
			return uuid.Nil, "", custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
				SetCustAppError(custerr.SetMessage("account is not active"))
		}
		if plainPassword == "" {
			return existing.ID, "", nil
		}
		hash, err := pkg.Hash(plainPassword)
		if err != nil {
			return uuid.Nil, "", custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if err := store.GetAuthRepo().UpdatePasswordHash(ctx, existing.ID, hash); err != nil {
			return uuid.Nil, "", custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		return existing.ID, plainPassword, nil
	}

	plain := plainPassword
	if plain == "" {
		plain, err = RandomPassword(16)
		if err != nil {
			return uuid.Nil, "", custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
	}
	hash, err := pkg.Hash(plain)
	if err != nil {
		return uuid.Nil, "", custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	userID = idutils.NewUUID()
	if err := store.GetAuthRepo().ProvisionVerifiedUser(ctx, authrepo.ProvisionVerifiedUserParams{
		UserID:          userID,
		IdentityID:      idutils.NewUUID(),
		Name:            name,
		EmailNormalized: emailNormalized,
		PasswordHash:    hash,
	}); err != nil {
		return uuid.Nil, "", custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	return userID, plain, nil
}

// RandomPassword returns a URL-safe base64 string longer than 12 chars for byteLen >= 12.
func RandomPassword(byteLen int) (string, error) {
	buf := make([]byte, byteLen)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}
