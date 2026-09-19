CREATE TABLE "user" (
  "id" UUID PRIMARY KEY NOT NULL,
  "name" TEXT NOT NULL,
  "email" TEXT NOT NULL,
  "email_verified" boolean DEFAULT false NOT NULL,
  "avatar_url" TEXT,
  "state" TEXT NOT NULL DEFAULT 'active',
  "suspended_at" TIMESTAMP,
  "suspension_reason" TEXT,
  "suspended_by" UUID,
  "created_at" TIMESTAMP DEFAULT now() NOT NULL,
  "updated_at" TIMESTAMP DEFAULT now() NOT NULL,
  FOREIGN KEY ("suspended_by") REFERENCES "user"("id") ON DELETE SET NULL
);

-- !Move to Redis if plugged-in
-- Possible values / formats for verification.identifier
-- =====================================================
-- Email verification OTP:    email-verification-otp-user@example.com
-- Email sign-in OTP:         sign-in-otp-user@example.com
-- Forgot-password OTP:       forget-password-otp-user@example.com
-- Change-email OTP:          change-email-otp-user@example.com
-- Password-reset link/token: reset-password:<token>
-- Phone-number OTP:          +919876543210
CREATE TABLE "verification" (
  "id" UUID PRIMARY KEY NOT NULL,
  "identifier" TEXT NOT NULL,
  "value" TEXT NOT NULL,
  "expires_at" TIMESTAMP NOT NULL,
  "created_at" TIMESTAMP DEFAULT now() NOT NULL,
  "updated_at" TIMESTAMP DEFAULT now() NOT NULL
);
CREATE INDEX IF NOT EXISTS "verification__identifier__idx" ON "verification" ("identifier");

-- Move to Redis if plugged-in
CREATE TABLE "session" (
  "id" UUID PRIMARY KEY NOT NULL,
  "user_id" UUID NOT NULL,
  "identifier" TEXT NOT NULL,
  "token" TEXT NOT NULL UNIQUE,
  "audience" TEXT NOT NULL, -- web, web:admin, web:admin:impersonation, mobile, mobile:admin, etc...
  "ip_address" TEXT,
  "user_agent" TEXT,
  "parent_session_id" UUID, -- Session-lineage flows related to audit/revocation
  "impersonated_by" TEXT,
  "expires_at" TIMESTAMP NOT NULL,
  "created_at" TIMESTAMP DEFAULT now() NOT NULL,
  "updated_at" TIMESTAMP NOT NULL,
  FOREIGN KEY ("user_id") REFERENCES "user"("id") ON DELETE CASCADE,
  FOREIGN KEY ("parent_session_id") REFERENCES "session"("id") ON DELETE SET NULL
);
CREATE INDEX IF NOT EXISTS "session__user_id__idx" ON "session" ("user_id");
CREATE INDEX IF NOT EXISTS "session__parent_session_id__idx" ON "session" ("parent_session_id");

CREATE TABLE "auth_identity" (
	"id" UUID PRIMARY KEY NOT NULL,
	"user_id" UUID NOT NULL UNIQUE,
	"issuer" TEXT,
	"account_id" TEXT,
	"provider_id" TEXT,
	"access_token" TEXT,
	"refresh_token" TEXT,
	"access_token_expires_at" TIMESTAMPTZ,
	"refresh_token_expires_at" TIMESTAMPTZ,
	"scope" TEXT,
	"id_token" TEXT,
	"email_normalized" TEXT UNIQUE,
	"password_hash" TEXT,
	"created_at" TIMESTAMP NOT NULL DEFAULT now(),
	"updated_at" TIMESTAMP NOT NULL DEFAULT now(),

	FOREIGN KEY ("user_id") REFERENCES "user" ("id") ON DELETE CASCADE
);
