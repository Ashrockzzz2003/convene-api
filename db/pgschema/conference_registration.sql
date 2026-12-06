-- Cached ACM Compute roster, mentees, and revenue.
-- POST /users/sync upserts ACM columns and must not overwrite desk flags.
-- PATCH /users/registrations/desk writes present/kit columns.
-- is_mentee is set from mentorship_request emails during the same sync.

CREATE TABLE "conference_registration" (
  "email_normalized" TEXT PRIMARY KEY NOT NULL,
  "name" TEXT NOT NULL,
  "phone" TEXT,
  "affiliation" TEXT NOT NULL DEFAULT '',
  "category" TEXT NOT NULL,
  "status" TEXT NOT NULL,
  "registration_transaction_ids" TEXT[] NOT NULL DEFAULT '{}',
  "papers" JSONB NOT NULL DEFAULT '[]',
  "arrival_date" DATE,
  "departure_date" DATE,
  "needs_accommodation" BOOLEAN NOT NULL DEFAULT FALSE,
  "group_id" TEXT,
  "group_institution" TEXT NOT NULL DEFAULT '',
  "group_coordinator_name" TEXT NOT NULL DEFAULT '',
  "group_coordinator_email" TEXT NOT NULL DEFAULT '',
  "present_at" TIMESTAMP,
  "present_by_user_id" UUID,
  "kit_issued_at" TIMESTAMP,
  "kit_issued_by_user_id" UUID,
  "is_mentee" BOOLEAN NOT NULL DEFAULT FALSE,
  "synced_at" TIMESTAMP NOT NULL,
  FOREIGN KEY ("present_by_user_id") REFERENCES "user"("id") ON DELETE SET NULL,
  FOREIGN KEY ("kit_issued_by_user_id") REFERENCES "user"("id") ON DELETE SET NULL
);

CREATE INDEX "conference_registration__status__idx"
  ON "conference_registration" ("status");

CREATE TABLE "conference_mentee" (
  "email_normalized" TEXT PRIMARY KEY NOT NULL,
  "name" TEXT NOT NULL DEFAULT '',
  "whatsapp" TEXT NOT NULL DEFAULT '',
  "country" TEXT,
  "state" TEXT,
  "city" TEXT,
  "first_time" BOOLEAN NOT NULL,
  "affiliation" TEXT NOT NULL DEFAULT '',
  "role" TEXT NOT NULL DEFAULT '',
  "goal" TEXT NOT NULL DEFAULT '',
  "requested_at" TIMESTAMP,
  "request_updated_at" TIMESTAMP,
  "synced_at" TIMESTAMP NOT NULL
);

CREATE TABLE "conference_revenue" (
  "id" TEXT PRIMARY KEY NOT NULL,
  "payload" JSONB NOT NULL,
  "synced_at" TIMESTAMP NOT NULL,

  CONSTRAINT "conference_revenue__singleton_check" CHECK ("id" = 'current')
);
