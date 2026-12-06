-- Create "conference_registration" table
CREATE TABLE "public"."conference_registration" (
  "email_normalized" text NOT NULL,
  "name" text NOT NULL,
  "phone" text NULL,
  "category" text NOT NULL,
  "status" text NOT NULL,
  "registration_transaction_ids" text[] NOT NULL DEFAULT '{}',
  "synced_at" timestamp NOT NULL,
  PRIMARY KEY ("email_normalized")
);
-- Create index "conference_registration__status__idx" to table: "conference_registration"
CREATE INDEX "conference_registration__status__idx" ON "public"."conference_registration" ("status");
-- Create "conference_revenue" table
CREATE TABLE "public"."conference_revenue" (
  "id" text NOT NULL,
  "payload" jsonb NOT NULL,
  "synced_at" timestamp NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "conference_revenue__singleton_check" CHECK (id = 'current'::text)
);
