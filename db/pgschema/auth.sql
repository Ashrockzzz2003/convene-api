CREATE TABLE "user" (
  "id" UUID PRIMARY KEY NOT NULL,
  "name" TEXT NOT NULL,
  "email_normalized" TEXT NOT NULL,
  "email_verified" boolean DEFAULT false NOT NULL,
  "avatar_url" TEXT,
  "phone" TEXT,
  "user_type" TEXT NOT NULL DEFAULT 'OTHER',
  "conference_role" TEXT,
  "affiliation" TEXT,
  "demo_password" BOOLEAN NOT NULL DEFAULT false,
  "is_platform_administrator" BOOLEAN NOT NULL DEFAULT false,
  "state" TEXT NOT NULL DEFAULT 'active',
  "suspended_at" TIMESTAMP,
  "suspension_reason" TEXT,
  "suspended_by" UUID,
  "created_at" TIMESTAMP DEFAULT now() NOT NULL,
  "updated_at" TIMESTAMP DEFAULT now() NOT NULL,
  FOREIGN KEY ("suspended_by") REFERENCES "user"("id") ON DELETE SET NULL,
  CONSTRAINT "user_user_type_check" CHECK ("user_type" IN (
    'STUDENT', 'FACULTY', 'INDUSTRY', 'OTHER'
  )),
  CONSTRAINT "user_conference_role_check" CHECK (
    "conference_role" IS NULL OR "conference_role" IN (
      'PAPER_AUTHOR',
      'WORKING_GROUP',
      'KEYNOTE_SPEAKER',
      'CONFERENCE_CHAIR',
      'PROGRAM_CHAIR',
      'LOCAL_ORGANIZING_CHAIR',
      'PUBLICATION_CHAIR',
      'SPONSORSHIP_INDUSTRY_CHAIR',
      'WORKSHOP_CHAIR',
      'WORKING_GROUP_CHAIR',
      'POSTERS_CHAIR',
      'WEBSITE_CHAIR',
      'OUTREACH_SOCIAL_MEDIA_CHAIR',
      'LOCAL_ORGANIZING_COMMITTEE',
      'STEERING_COMMITTEE'
    )
  )
);

CREATE TABLE "verification" (
  "id" UUID PRIMARY KEY NOT NULL,
  "user_id" UUID NOT NULL,
  "email_normalized" TEXT NOT NULL,
  "identifier" TEXT NOT NULL,
  "purpose" TEXT NOT NULL,
  "value" TEXT NOT NULL UNIQUE,
  "expires_at" TIMESTAMP NOT NULL,
  "consumed_at" TIMESTAMP,
  "invalidated_at" TIMESTAMP,
  "invalidation_reason" TEXT,
  "created_at" TIMESTAMP DEFAULT now() NOT NULL,
  "updated_at" TIMESTAMP DEFAULT now() NOT NULL,
  FOREIGN KEY ("user_id") REFERENCES "user"("id") ON DELETE CASCADE
);
CREATE INDEX "verification__user_id__purpose__idx" ON "verification" ("user_id", "purpose");

CREATE TABLE "session" (
  "id" UUID PRIMARY KEY NOT NULL,
  "user_id" UUID NOT NULL,
  "identifier" TEXT NOT NULL,
  "token" TEXT NOT NULL UNIQUE,
  "audience" TEXT NOT NULL, -- web, web:admin, web:admin:impersonation, mobile, mobile:admin, etc...
  "ip_address" TEXT,
  "user_agent" TEXT,
  "parent_session_id" UUID,
  "impersonated_by" TEXT,
  "idle_expires_at" TIMESTAMP NOT NULL,
  "expires_at" TIMESTAMP NOT NULL,
  "last_seen_at" TIMESTAMP NOT NULL,
  "revoked_at" TIMESTAMP,
  "revocation_reason" TEXT,
  "created_at" TIMESTAMP DEFAULT now() NOT NULL,
  "updated_at" TIMESTAMP NOT NULL,
  FOREIGN KEY ("user_id") REFERENCES "user"("id") ON DELETE CASCADE,
  FOREIGN KEY ("parent_session_id") REFERENCES "session"("id") ON DELETE SET NULL
);
CREATE INDEX IF NOT EXISTS "session__user_id__idx" ON "session" ("user_id");
CREATE INDEX IF NOT EXISTS "session__parent_session_id__idx" ON "session" ("parent_session_id");

CREATE TABLE "idempotency_record" (
  "id" UUID PRIMARY KEY NOT NULL,
  "actor_user_id" UUID,
  "operation" TEXT NOT NULL,
  "idempotency_key_hash" TEXT NOT NULL,
  "request_payload_hash" TEXT NOT NULL,
  "completed_at" TIMESTAMP,
  "expires_at" TIMESTAMP NOT NULL,
  "created_at" TIMESTAMP DEFAULT now() NOT NULL,
  FOREIGN KEY ("actor_user_id") REFERENCES "user"("id") ON DELETE SET NULL,
  UNIQUE ("operation", "idempotency_key_hash")
);
CREATE INDEX "idempotency_record__actor_user_id__idx" ON "idempotency_record" ("actor_user_id");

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
	"password_hash" TEXT,
	"created_at" TIMESTAMP NOT NULL DEFAULT now(),
	"updated_at" TIMESTAMP NOT NULL DEFAULT now(),

	FOREIGN KEY ("user_id") REFERENCES "user" ("id") ON DELETE CASCADE
);
