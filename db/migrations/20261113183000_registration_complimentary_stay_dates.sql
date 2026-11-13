-- Modify "conference_registration" table
ALTER TABLE "public"."conference_registration"
  ADD COLUMN "arrival_date" date NULL,
  ADD COLUMN "departure_date" date NULL,
  ADD COLUMN "needs_accommodation" boolean NOT NULL DEFAULT FALSE;
