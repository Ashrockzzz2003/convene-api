package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/datarepo"
	authrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/auth"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/idutils"
	"github.com/jackc/pgx/v5"
)

const verificationChallengeLifetime = 15 * time.Minute

var ErrInvalidRegistration = errors.New("invalid registration")

type impl struct {
	store *datarepo.DataStore
	log   *logger.Logger
}

func NewService(store *datarepo.DataStore, log *logger.Logger) Service {
	return &impl{
		store: store,
		log:   log.Named(literals.ServiceAuth),
	}
}

// TODO: Setup graceful shutdown for the service if it is used indepdently as a
// microservice, for now not needed.
func (s *impl) Stop() error {
	return nil
}

func (s *impl) Register(ctx context.Context, req *models.RegisterRequest) (models.RegisterResponse, error) {
	name, email, err := normalizeRegistration(req)
	if err != nil {
		return models.RegisterResponse{}, err
	}

	passwordHash, err := pkg.Hash(req.Password)
	if err != nil {
		return models.RegisterResponse{}, err
	}

	delivery, challenge, err := newVerificationChallenge(email)
	if err != nil {
		return models.RegisterResponse{}, err
	}

	userID := idutils.NewUUID()
	err = s.store.InTx(ctx, func(store *datarepo.DataStore) error {
		return store.GetAuthRepo().Register(ctx, authrepo.Registration{
			UserID:          userID,
			IdentityID:      idutils.NewUUID(),
			Name:            name,
			Email:           email,
			NormalizedEmail: email,
			PasswordHash:    passwordHash,
			Challenge:       challenge,
		})
	})
	if err != nil {
		return models.RegisterResponse{}, err
	}

	return models.RegisterResponse{UserID: userID, Delivery: delivery}, nil
}

func (s *impl) ResendEmailVerification(ctx context.Context, req *models.ResendEmailVerificationRequest) (models.ResendEmailVerificationResponse, error) {
	if req == nil {
		return models.ResendEmailVerificationResponse{}, nil
	}

	email := normalizeEmail(req.Email)
	if email == "" {
		return models.ResendEmailVerificationResponse{}, nil
	}

	var delivery *models.VerificationDelivery
	err := s.store.InTx(ctx, func(store *datarepo.DataStore) error {
		result, err := store.GetAuthRepo().GetResendEligibility(ctx, email)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if !result.Eligible {
			return nil
		}

		candidate, challenge, err := newVerificationChallenge(result.Email)
		if err != nil {
			return err
		}
		if err := store.GetAuthRepo().ReplaceEmailVerificationChallenge(ctx, result.UserID, result.NormalizedEmail, challenge, time.Now()); err != nil {
			return err
		}

		delivery = &candidate
		return nil
	})
	if err != nil {
		return models.ResendEmailVerificationResponse{}, err
	}

	return models.ResendEmailVerificationResponse{Delivery: delivery}, nil
}

func (s *impl) VerifyEmail(ctx context.Context, req *models.VerifyEmailRequest) (models.VerifyEmailResponse, error) {
	if req == nil || req.Secret == "" {
		return models.VerifyEmailResponse{}, pgx.ErrNoRows
	}

	var userID = idutils.NewUUID()
	err := s.store.InTx(ctx, func(store *datarepo.DataStore) error {
		var err error
		userID, err = store.GetAuthRepo().ConsumeEmailVerification(ctx, authrepo.VerificationChallenge{
			Identifier: authrepo.ChallengeIdentifierMagicLink,
			Purpose:    authrepo.ChallengePurposeVerification,
			Value:      hashChallengeSecret(req.Secret),
		}, time.Now())
		return err
	})
	if err != nil {
		return models.VerifyEmailResponse{}, err
	}

	return models.VerifyEmailResponse{UserID: userID}, nil
}

func (s *impl) LoginWithEmailPassword(ctx context.Context, req *models.LoginRequest) (models.LoginResponse, error) {
	return models.LoginResponse{}, nil
}

func (s *impl) Logout(ctx context.Context, req *models.LogoutRequest) (models.LogoutResponse, error) {
	return models.LogoutResponse{}, nil
}

func normalizeRegistration(req *models.RegisterRequest) (string, string, error) {
	if req == nil {
		return "", "", ErrInvalidRegistration
	}

	name := strings.TrimSpace(req.Name)
	email := normalizeEmail(req.Email)
	if name == "" || email == "" || len(req.Password) < 12 {
		return "", "", ErrInvalidRegistration
	}

	return name, email, nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func newVerificationChallenge(recipient string) (models.VerificationDelivery, authrepo.VerificationChallenge, error) {
	rawSecret := make([]byte, 32)
	if _, err := rand.Read(rawSecret); err != nil {
		return models.VerificationDelivery{}, authrepo.VerificationChallenge{}, err
	}

	expiresAt := time.Now().Add(verificationChallengeLifetime).UTC()
	secret := base64.RawURLEncoding.EncodeToString(rawSecret)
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
		Value:      hashChallengeSecret(secret),
		ExpiresAt:  expiresAt,
	}, nil
}

func hashChallengeSecret(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}
