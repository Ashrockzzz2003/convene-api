-- Modify "auth_identity" table
ALTER TABLE "public"."auth_identity" DROP COLUMN "email_normalized";
-- Modify "user" table
ALTER TABLE "public"."user" RENAME COLUMN "email" TO "email_normalized";
