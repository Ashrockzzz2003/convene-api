-- Modify "conference_registration" table
ALTER TABLE "public"."conference_registration" ADD COLUMN "is_mentee" boolean NOT NULL DEFAULT false;
-- Create "conference_mentee" table
CREATE TABLE "public"."conference_mentee" (
  "email_normalized" text NOT NULL,
  "name" text NOT NULL DEFAULT '',
  "whatsapp" text NOT NULL DEFAULT '',
  "country" text NULL,
  "state" text NULL,
  "city" text NULL,
  "first_time" boolean NOT NULL,
  "affiliation" text NOT NULL DEFAULT '',
  "role" text NOT NULL DEFAULT '',
  "goal" text NOT NULL DEFAULT '',
  "requested_at" timestamp NULL,
  "request_updated_at" timestamp NULL,
  "synced_at" timestamp NOT NULL,
  PRIMARY KEY ("email_normalized")
);
