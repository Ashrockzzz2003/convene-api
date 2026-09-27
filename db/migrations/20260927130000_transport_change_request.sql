-- Guest change-of-plans flags on allotted legs (desk resolves via PATCH/allot).

ALTER TABLE "public"."transport_request"
  ADD COLUMN "pickup_change_intent" text NULL,
  ADD COLUMN "pickup_change_message" text NULL,
  ADD COLUMN "pickup_change_proposed_location" text NULL,
  ADD COLUMN "pickup_change_proposed_maps_url" text NULL,
  ADD COLUMN "pickup_change_proposed_expected_at" timestamp NULL,
  ADD COLUMN "pickup_change_requested_at" timestamp NULL,
  ADD COLUMN "drop_change_intent" text NULL,
  ADD COLUMN "drop_change_message" text NULL,
  ADD COLUMN "drop_change_proposed_location" text NULL,
  ADD COLUMN "drop_change_proposed_maps_url" text NULL,
  ADD COLUMN "drop_change_proposed_expected_at" timestamp NULL,
  ADD COLUMN "drop_change_requested_at" timestamp NULL;
