-- Modify "accommodation_allotment" table
ALTER TABLE "public"."accommodation_allotment"
  ADD COLUMN "check_in_at" timestamp NULL,
  ADD COLUMN "check_out_at" timestamp NULL;
UPDATE "public"."accommodation_allotment"
SET
  "check_in_at" = "allotted_at",
  "check_out_at" = "allotted_at" + INTERVAL '2 days'
WHERE "check_in_at" IS NULL;
ALTER TABLE "public"."accommodation_allotment"
  ALTER COLUMN "check_in_at" SET NOT NULL,
  ALTER COLUMN "check_out_at" SET NOT NULL,
  ADD CONSTRAINT "accommodation_allotment_check_out_after_check_in" CHECK (check_out_at > check_in_at);

-- Modify "accommodation_request" table
ALTER TABLE "public"."accommodation_request"
  ADD COLUMN "check_in_at" timestamp NULL,
  ADD COLUMN "check_out_at" timestamp NULL;
UPDATE "public"."accommodation_request"
SET
  "check_in_at" = "created_at",
  "check_out_at" = "created_at" + INTERVAL '2 days'
WHERE "check_in_at" IS NULL;
ALTER TABLE "public"."accommodation_request"
  ALTER COLUMN "check_in_at" SET NOT NULL,
  ALTER COLUMN "check_out_at" SET NOT NULL,
  ADD CONSTRAINT "accommodation_request_check_out_after_check_in" CHECK (check_out_at > check_in_at);
