-- Create "accommodation_pool" table
CREATE TABLE "public"."accommodation_pool" (
  "id" uuid NOT NULL,
  "org_id" uuid NOT NULL,
  "name" text NOT NULL,
  "location" text NOT NULL,
  "created_at" timestamp NOT NULL,
  "updated_at" timestamp NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "accommodation_pool_org_id_fkey" FOREIGN KEY ("org_id") REFERENCES "public"."org" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create index "accommodation_pool__org_id__idx" to table: "accommodation_pool"
CREATE INDEX "accommodation_pool__org_id__idx" ON "public"."accommodation_pool" ("org_id");
-- Create "accommodation_room" table
CREATE TABLE "public"."accommodation_room" (
  "id" uuid NOT NULL,
  "pool_id" uuid NOT NULL,
  "number" text NOT NULL,
  "floor" text NOT NULL,
  "room_type" text NOT NULL,
  "capacity" integer NOT NULL,
  "notes" text NULL,
  "created_at" timestamp NOT NULL,
  "updated_at" timestamp NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "accommodation_room_capacity_positive" CHECK (capacity > 0),
  CONSTRAINT "accommodation_room_pool_id_number_key" UNIQUE ("pool_id", "number"),
  CONSTRAINT "accommodation_room_pool_id_fkey" FOREIGN KEY ("pool_id") REFERENCES "public"."accommodation_pool" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create index "accommodation_room__pool_id__idx" to table: "accommodation_room"
CREATE INDEX "accommodation_room__pool_id__idx" ON "public"."accommodation_room" ("pool_id");
-- Create "accommodation_allotment" table
CREATE TABLE "public"."accommodation_allotment" (
  "id" uuid NOT NULL,
  "room_id" uuid NOT NULL,
  "user_id" uuid NOT NULL,
  "guest_name" text NOT NULL,
  "guest_email" text NOT NULL,
  "notes" text NULL,
  "allotted_at" timestamp NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "accommodation_allotment_room_id_guest_email_key" UNIQUE ("room_id", "guest_email"),
  CONSTRAINT "accommodation_allotment_room_id_fkey" FOREIGN KEY ("room_id") REFERENCES "public"."accommodation_room" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "accommodation_allotment_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create index "accommodation_allotment__guest_email__idx" to table: "accommodation_allotment"
CREATE INDEX "accommodation_allotment__guest_email__idx" ON "public"."accommodation_allotment" ("guest_email");
-- Create index "accommodation_allotment__room_id__idx" to table: "accommodation_allotment"
CREATE INDEX "accommodation_allotment__room_id__idx" ON "public"."accommodation_allotment" ("room_id");
-- Create index "accommodation_allotment__user_id__idx" to table: "accommodation_allotment"
CREATE INDEX "accommodation_allotment__user_id__idx" ON "public"."accommodation_allotment" ("user_id");
-- Create "accommodation_request" table
CREATE TABLE "public"."accommodation_request" (
  "id" uuid NOT NULL,
  "org_id" uuid NOT NULL,
  "user_id" uuid NOT NULL,
  "status" text NOT NULL DEFAULT 'REQUESTED',
  "created_at" timestamp NOT NULL,
  "updated_at" timestamp NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "accommodation_request_org_id_fkey" FOREIGN KEY ("org_id") REFERENCES "public"."org" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "accommodation_request_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create index "accommodation_request__user_id__status__idx" to table: "accommodation_request"
CREATE INDEX "accommodation_request__user_id__status__idx" ON "public"."accommodation_request" ("user_id", "status");
-- Create index "accommodation_request__user_id__requested__key" to table: "accommodation_request"
CREATE UNIQUE INDEX "accommodation_request__user_id__requested__key" ON "public"."accommodation_request" ("user_id") WHERE (status = 'REQUESTED'::text);
