-- Modify "transport_request" table
ALTER TABLE "public"."transport_request" ADD COLUMN "guest_email" text NULL;
UPDATE "public"."transport_request" AS tr
SET "guest_email" = u."email_normalized"
FROM "public"."user" AS u
WHERE tr."requester_user_id" = u."id"
  AND tr."guest_email" IS NULL;
UPDATE "public"."transport_request"
SET "guest_email" = 'legacy-desk@invalid.local'
WHERE "guest_email" IS NULL;
ALTER TABLE "public"."transport_request" ALTER COLUMN "guest_email" SET NOT NULL;
