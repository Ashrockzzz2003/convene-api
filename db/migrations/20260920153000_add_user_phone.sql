-- Add nullable phone on user for staff directory.
ALTER TABLE "public"."user" ADD COLUMN "phone" text NULL;
