-- Modify "conference_registration" table
ALTER TABLE "public"."conference_registration" ADD COLUMN "group_id" text NULL, ADD COLUMN "group_institution" text NOT NULL DEFAULT '', ADD COLUMN "group_coordinator_name" text NOT NULL DEFAULT '', ADD COLUMN "group_coordinator_email" text NOT NULL DEFAULT '';
