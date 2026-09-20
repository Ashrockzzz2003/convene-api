-- atlas:import org.sql
-- atlas:import auth.sql

CREATE TABLE "transport_request" (
  "id" UUID PRIMARY KEY NOT NULL,
  "org_id" UUID NOT NULL,
  "status" TEXT NOT NULL DEFAULT 'NEW',
  "requester_user_id" UUID,
  "guest_name" TEXT NOT NULL,
  "guest_email" TEXT NOT NULL,
  "notes" TEXT,
  "pickup_location" TEXT NOT NULL,
  "pickup_maps_url" TEXT,
  "expected_at" TIMESTAMP NOT NULL,
  "fleet_registration" TEXT,
  "fleet_driver_name" TEXT,
  "fleet_driver_contact" TEXT,
  "fleet_car_model" TEXT,
  "cancellation_reason" TEXT,
  "created_at" TIMESTAMP NOT NULL,
  "updated_at" TIMESTAMP NOT NULL DEFAULT now(),

  FOREIGN KEY ("org_id") REFERENCES "org"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("requester_user_id") REFERENCES "user"("id") ON DELETE NO ACTION
);

CREATE INDEX "transport_request__org_id__status__idx"
  ON "transport_request"("org_id", "status");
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
