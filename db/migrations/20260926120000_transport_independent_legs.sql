-- Transport independent pickup/drop legs.
-- Backfill existing single-status rows onto pickup_*; then drop legacy columns.

ALTER TABLE "public"."transport_request"
  ADD COLUMN "pickup_status" text NULL,
  ADD COLUMN "pickup_expected_at" timestamp NULL,
  ADD COLUMN "pickup_fleet_registration" text NULL,
  ADD COLUMN "pickup_fleet_driver_name" text NULL,
  ADD COLUMN "pickup_fleet_driver_contact" text NULL,
  ADD COLUMN "pickup_fleet_car_model" text NULL,
  ADD COLUMN "pickup_cab_type" text NULL,
  ADD COLUMN "pickup_distance_km" numeric(8,2) NULL,
  ADD COLUMN "pickup_cancellation_reason" text NULL,
  ADD COLUMN "drop_status" text NULL,
  ADD COLUMN "drop_location" text NULL,
  ADD COLUMN "drop_maps_url" text NULL,
  ADD COLUMN "drop_expected_at" timestamp NULL,
  ADD COLUMN "drop_fleet_registration" text NULL,
  ADD COLUMN "drop_fleet_driver_name" text NULL,
  ADD COLUMN "drop_fleet_driver_contact" text NULL,
  ADD COLUMN "drop_fleet_car_model" text NULL,
  ADD COLUMN "drop_cab_type" text NULL,
  ADD COLUMN "drop_distance_km" numeric(8,2) NULL,
  ADD COLUMN "drop_cancellation_reason" text NULL;

UPDATE "public"."transport_request"
SET
  "pickup_status" = CASE "status"
    WHEN 'NEW' THEN 'SCHEDULED'
    ELSE "status"
  END,
  "pickup_expected_at" = "expected_at",
  "pickup_fleet_registration" = "fleet_registration",
  "pickup_fleet_driver_name" = "fleet_driver_name",
  "pickup_fleet_driver_contact" = "fleet_driver_contact",
  "pickup_fleet_car_model" = "fleet_car_model",
  "pickup_cancellation_reason" = "cancellation_reason";

ALTER TABLE "public"."transport_request"
  ALTER COLUMN "pickup_location" DROP NOT NULL;

DROP INDEX IF EXISTS "public"."transport_request__org_id__status__idx";

ALTER TABLE "public"."transport_request"
  DROP COLUMN "status",
  DROP COLUMN "expected_at",
  DROP COLUMN "fleet_registration",
  DROP COLUMN "fleet_driver_name",
  DROP COLUMN "fleet_driver_contact",
  DROP COLUMN "fleet_car_model",
  DROP COLUMN "cancellation_reason";

CREATE INDEX "transport_request__org_id__idx"
  ON "public"."transport_request" ("org_id");
