-- Add campus-side location on each transport leg (guest default COLLEGE; desk may refine).

ALTER TABLE "public"."transport_request"
  ADD COLUMN "pickup_campus_location" text NULL,
  ADD COLUMN "drop_campus_location" text NULL;

UPDATE "public"."transport_request"
SET
  "pickup_campus_location" = 'COLLEGE'
WHERE "pickup_status" IS NOT NULL
  AND "pickup_campus_location" IS NULL;

UPDATE "public"."transport_request"
SET
  "drop_campus_location" = 'COLLEGE'
WHERE "drop_status" IS NOT NULL
  AND "drop_campus_location" IS NULL;
