-- Cached ACM Compute roster and revenue. POST /users/sync is the only writer.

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
  "synced_at" TIMESTAMP NOT NULL
);

CREATE INDEX "conference_registration__status__idx"
  ON "conference_registration" ("status");

CREATE TABLE "conference_revenue" (
  "id" TEXT PRIMARY KEY NOT NULL,
  "payload" JSONB NOT NULL,
  "synced_at" TIMESTAMP NOT NULL,

  CONSTRAINT "conference_revenue__singleton_check" CHECK ("id" = 'current')
);
