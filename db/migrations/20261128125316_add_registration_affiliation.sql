-- Modify "conference_registration" table
ALTER TABLE "public"."conference_registration" ADD COLUMN "affiliation" text NOT NULL DEFAULT '';
