-- atlas:import org.sql
-- atlas:import auth.sql

CREATE TABLE "transport_request" (
  "id" UUID PRIMARY KEY NOT NULL,
  "org_id" UUID NOT NULL,
  "requester_user_id" UUID,
  "guest_name" TEXT NOT NULL,
  "guest_email" TEXT NOT NULL,
  "notes" TEXT,

  "pickup_status" TEXT,
  "pickup_location" TEXT,
  "pickup_campus_location" TEXT,
  "pickup_maps_url" TEXT,
  "pickup_expected_at" TIMESTAMP,
  "pickup_fleet_registration" TEXT,
  "pickup_fleet_driver_name" TEXT,
  "pickup_fleet_driver_contact" TEXT,
  "pickup_fleet_car_model" TEXT,
  "pickup_cab_type" TEXT,
  "pickup_distance_km" DECIMAL(8,2),
  "pickup_cancellation_reason" TEXT,
  "pickup_change_intent" TEXT,
  "pickup_change_message" TEXT,
  "pickup_change_proposed_location" TEXT,
  "pickup_change_proposed_maps_url" TEXT,
  "pickup_change_proposed_expected_at" TIMESTAMP,
  "pickup_change_requested_at" TIMESTAMP,

  "drop_status" TEXT,
  "drop_location" TEXT,
  "drop_campus_location" TEXT,
  "drop_maps_url" TEXT,
  "drop_expected_at" TIMESTAMP,
  "drop_fleet_registration" TEXT,
  "drop_fleet_driver_name" TEXT,
  "drop_fleet_driver_contact" TEXT,
  "drop_fleet_car_model" TEXT,
  "drop_cab_type" TEXT,
  "drop_distance_km" DECIMAL(8,2),
  "drop_cancellation_reason" TEXT,
  "drop_change_intent" TEXT,
  "drop_change_message" TEXT,
  "drop_change_proposed_location" TEXT,
  "drop_change_proposed_maps_url" TEXT,
  "drop_change_proposed_expected_at" TIMESTAMP,
  "drop_change_requested_at" TIMESTAMP,

  "created_at" TIMESTAMP NOT NULL,
  "updated_at" TIMESTAMP NOT NULL DEFAULT now(),

  FOREIGN KEY ("org_id") REFERENCES "org"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("requester_user_id") REFERENCES "user"("id") ON DELETE NO ACTION
);

CREATE INDEX "transport_request__org_id__idx"
  ON "transport_request"("org_id");
CREATE INDEX "transport_request__requester_user_id__idx"
  ON "transport_request"("requester_user_id");

CREATE TABLE "transport_notification" (
  "id" UUID PRIMARY KEY NOT NULL,
  "request_id" UUID NOT NULL,
  "audience" TEXT NOT NULL,
  "subject" TEXT,
  "message" TEXT NOT NULL,
  "extras" JSONB,
  "sent_by" UUID NOT NULL,
  "sent_at" TIMESTAMP NOT NULL,

  FOREIGN KEY ("request_id") REFERENCES "transport_request"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("sent_by") REFERENCES "user"("id") ON DELETE NO ACTION
);

CREATE INDEX "transport_notification__request_id__idx"
  ON "transport_notification"("request_id");
