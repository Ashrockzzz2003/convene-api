package auth

import (
	"time"

	authrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/idutils"
)

func newVerificationChallenge(recipient string) (models.VerificationDelivery, authrepo.VerificationChallenge, error) {
	secret, err := pkg.GenerateOpaqueToken()
	if err != nil {
		return models.VerificationDelivery{}, authrepo.VerificationChallenge{}, err
	}

	expiresAt := time.Now().Add(verificationChallengeLifetime).UTC()
	return models.VerificationDelivery{
			Recipient:  recipient,
			Identifier: authrepo.ChallengeIdentifierMagicLink,
			Purpose:    authrepo.ChallengePurposeVerification,
			Secret:     secret,
			ExpiresAt:  expiresAt,
		}, authrepo.VerificationChallenge{
			ID:         idutils.NewUUID(),
			Identifier: authrepo.ChallengeIdentifierMagicLink,
			Purpose:    authrepo.ChallengePurposeVerification,
			Value:      pkg.HashOpaqueToken(secret),
			ExpiresAt:  expiresAt,
		}, nil
}

func newPasswordResetChallenge(recipient string) (models.VerificationDelivery, authrepo.VerificationChallenge, error) {
	code, err := pkg.GenerateDigits(6)
	if err != nil {
		return models.VerificationDelivery{}, authrepo.VerificationChallenge{}, err
	}

	expiresAt := time.Now().Add(passwordResetLifetime).UTC()
	return models.VerificationDelivery{
			Recipient:  recipient,
			Identifier: authrepo.ChallengeIdentifierOtp,
			Purpose:    authrepo.ChallengePurposePasswordReset,
			Secret:     code,
			ExpiresAt:  expiresAt,
		}, authrepo.VerificationChallenge{
			ID:         idutils.NewUUID(),
			Identifier: authrepo.ChallengeIdentifierOtp,
			Purpose:    authrepo.ChallengePurposePasswordReset,
			Value:      passwordResetCodeHash(recipient, code),
			ExpiresAt:  expiresAt,
		}, nil
}

func passwordResetCodeHash(email, code string) string {
	return pkg.HashOpaqueToken(email + ":" + code)
}

func newInitialSession(issuedAt time.Time) (models.IssuedSession, authrepo.InitialSession, error) {
	secret, err := pkg.GenerateOpaqueToken()
	if err != nil {
		return models.IssuedSession{}, authrepo.InitialSession{}, err
	}

	idleExpiresAt := issuedAt.Add(sessionIdleLifetime)
	expiresAt := issuedAt.Add(sessionAbsoluteLifetime)
	sessionID := idutils.NewUUID()
	identifier := idutils.NewUUID().String()
	return models.IssuedSession{
			ID:            sessionID,
			Identifier:    identifier,
			Token:         secret,
			Audience:      authrepo.SessionAudienceMobile,
			IdleExpiresAt: idleExpiresAt,
			ExpiresAt:     expiresAt,
		}, authrepo.InitialSession{
			ID:            sessionID,
			Identifier:    identifier,
			TokenHash:     pkg.HashOpaqueToken(secret),
			Audience:      authrepo.SessionAudienceMobile,
			IdleExpiresAt: idleExpiresAt,
			ExpiresAt:     expiresAt,
		}, nil
}
