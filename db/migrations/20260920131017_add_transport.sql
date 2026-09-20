-- Create "transport_request" table
CREATE TABLE "public"."transport_request" (
  "id" uuid NOT NULL,
  "org_id" uuid NOT NULL,
  "status" text NOT NULL DEFAULT 'NEW',
  "requester_user_id" uuid NULL,
  "guest_name" text NOT NULL,
  "notes" text NULL,
  "pickup_location" text NOT NULL,
  "pickup_maps_url" text NULL,
  "expected_at" timestamp NOT NULL,
  "fleet_registration" text NULL,
  "fleet_driver_name" text NULL,
  "fleet_driver_contact" text NULL,
  "fleet_car_model" text NULL,
  "cancellation_reason" text NULL,
  "created_at" timestamp NOT NULL,
  "updated_at" timestamp NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "transport_request_org_id_fkey" FOREIGN KEY ("org_id") REFERENCES "public"."org" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "transport_request_requester_user_id_fkey" FOREIGN KEY ("requester_user_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create index "transport_request__org_id__status__idx" to table: "transport_request"
CREATE INDEX "transport_request__org_id__status__idx" ON "public"."transport_request" ("org_id", "status");
-- Create index "transport_request__requester_user_id__idx" to table: "transport_request"
CREATE INDEX "transport_request__requester_user_id__idx" ON "public"."transport_request" ("requester_user_id");
-- Create "transport_notification" table
CREATE TABLE "public"."transport_notification" (
  "id" uuid NOT NULL,
  "request_id" uuid NOT NULL,
  "audience" text NOT NULL,
  "subject" text NULL,
  "message" text NOT NULL,
  "extras" jsonb NULL,
  "sent_by" uuid NOT NULL,
  "sent_at" timestamp NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "transport_notification_request_id_fkey" FOREIGN KEY ("request_id") REFERENCES "public"."transport_request" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "transport_notification_sent_by_fkey" FOREIGN KEY ("sent_by") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create index "transport_notification__request_id__idx" to table: "transport_notification"
CREATE INDEX "transport_notification__request_id__idx" ON "public"."transport_notification" ("request_id");
