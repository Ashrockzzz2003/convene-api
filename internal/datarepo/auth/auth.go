package authrepo

import (
	"context"
	"time"

	dbqueries "github.com/IAmRiteshKoushik/convene-platform/internal/infra/db/gen"
	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type repoImpl struct {
	dbtx dbqueries.DBTX
	log  *logger.Logger
}

func NewRepo(dbtx dbqueries.DBTX, log *logger.Logger) DataRepo {
	return &repoImpl{
		dbtx: dbtx,
		log:  log.Named(literals.RepoAuth),
	}
}

func (r *repoImpl) Register(ctx context.Context, registration Registration) error {
	q := dbqueries.New()
	if _, err := q.CreateUserAccount(ctx, r.dbtx, &dbqueries.CreateUserAccountParams{
		ID:    registration.UserID,
		Name:  registration.Name,
		Email: registration.Email,
	}); err != nil {
		return err
	}

	if _, err := q.CreateEmailPasswordIdentity(ctx, r.dbtx, &dbqueries.CreateEmailPasswordIdentityParams{
		ID:              registration.IdentityID,
		UserID:          registration.UserID,
		EmailNormalized: pgtype.Text{String: registration.NormalizedEmail, Valid: true},
		PasswordHash:    pgtype.Text{String: registration.PasswordHash, Valid: true},
	}); err != nil {
		return err
	}

	return r.createEmailVerificationChallenge(ctx, registration.UserID, registration.NormalizedEmail, registration.Challenge)
}

func (r *repoImpl) GetResendEligibility(ctx context.Context, normalizedEmail string) (ResendResult, error) {
	q := dbqueries.New()
	row, err := q.GetUserForEmailVerificationResendByNormalizedEmail(ctx, r.dbtx, pgtype.Text{String: normalizedEmail, Valid: true})
	if err != nil {
		return ResendResult{}, err
	}

	return ResendResult{
		UserID:          row.UserID,
		Email:           row.Email,
		NormalizedEmail: row.EmailNormalized.String,
		Eligible:        row.State == "active" && !row.EmailVerified,
	}, nil
}

func (r *repoImpl) ReplaceEmailVerificationChallenge(ctx context.Context, userID uuid.UUID, normalizedEmail string, challenge VerificationChallenge, replacedAt time.Time) error {
	q := dbqueries.New()
	if err := q.InvalidateUnconsumedVerifications(ctx, r.dbtx, &dbqueries.InvalidateUnconsumedVerificationsParams{
		UserID:             userID,
		Identifier:         challenge.Identifier,
		Purpose:            challenge.Purpose,
		InvalidatedAt:      timestamp(replacedAt),
		InvalidationReason: pgtype.Text{String: "resend", Valid: true},
	}); err != nil {
		return err
	}

	return r.createEmailVerificationChallenge(ctx, userID, normalizedEmail, challenge)
}

func (r *repoImpl) ConsumeEmailVerification(ctx context.Context, challenge VerificationChallenge, consumedAt time.Time) (uuid.UUID, error) {
	q := dbqueries.New()
	row, err := q.ConsumeVerificationByValue(ctx, r.dbtx, &dbqueries.ConsumeVerificationByValueParams{
		Identifier: challenge.Identifier,
		Purpose:    challenge.Purpose,
		Value:      challenge.Value,
		ConsumedAt: timestamp(consumedAt),
	})
	if err != nil {
		return uuid.Nil, err
	}

	if _, err := q.MarkUserEmailVerified(ctx, r.dbtx, &dbqueries.MarkUserEmailVerifiedParams{
		ID:        row.UserID,
		UpdatedAt: timestamp(consumedAt),
	}); err != nil {
		return uuid.Nil, err
	}
	if err := q.InvalidateUnconsumedVerifications(ctx, r.dbtx, &dbqueries.InvalidateUnconsumedVerificationsParams{
		UserID:             row.UserID,
		Identifier:         challenge.Identifier,
		Purpose:            challenge.Purpose,
		InvalidatedAt:      timestamp(consumedAt),
		InvalidationReason: pgtype.Text{String: "email_verified", Valid: true},
	}); err != nil {
		return uuid.Nil, err
	}

	return row.UserID, nil
}

func (r *repoImpl) createEmailVerificationChallenge(ctx context.Context, userID uuid.UUID, normalizedEmail string, challenge VerificationChallenge) error {
	q := dbqueries.New()
	return q.CreateVerification(ctx, r.dbtx, &dbqueries.CreateVerificationParams{
		ID:              challenge.ID,
		UserID:          userID,
		EmailNormalized: normalizedEmail,
		Identifier:      challenge.Identifier,
		Purpose:         challenge.Purpose,
		Value:           challenge.Value,
		ExpiresAt:       timestamp(challenge.ExpiresAt),
	})
}

func timestamp(t time.Time) pgtype.Timestamp {
	return pgtype.Timestamp{Time: t.UTC(), Valid: true}
}

var _ DataRepo = (*repoImpl)(nil)
