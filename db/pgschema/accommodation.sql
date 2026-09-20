-- atlas:import org.sql
-- atlas:import auth.sql

CREATE TABLE "accommodation_pool" (
  "id" UUID PRIMARY KEY NOT NULL,
  "org_id" UUID NOT NULL,
  "name" TEXT NOT NULL,
  "location" TEXT NOT NULL,
  "created_at" TIMESTAMP NOT NULL,
  "updated_at" TIMESTAMP NOT NULL DEFAULT now(),

  FOREIGN KEY ("org_id") REFERENCES "org"("id") ON DELETE NO ACTION
);

CREATE INDEX "accommodation_pool__org_id__idx"
  ON "accommodation_pool"("org_id");

CREATE TABLE "accommodation_room" (
  "id" UUID PRIMARY KEY NOT NULL,
  "pool_id" UUID NOT NULL,
  "number" TEXT NOT NULL,
  "floor" TEXT NOT NULL,
  "room_type" TEXT NOT NULL,
  "capacity" INTEGER NOT NULL,
  "notes" TEXT,
  "created_at" TIMESTAMP NOT NULL,
  "updated_at" TIMESTAMP NOT NULL DEFAULT now(),

  FOREIGN KEY ("pool_id") REFERENCES "accommodation_pool"("id") ON DELETE NO ACTION,
  UNIQUE ("pool_id", "number"),
  CONSTRAINT "accommodation_room_capacity_positive" CHECK ("capacity" > 0)
);

CREATE INDEX "accommodation_room__pool_id__idx"
  ON "accommodation_room"("pool_id");

CREATE TABLE "accommodation_allotment" (
  "id" UUID PRIMARY KEY NOT NULL,
  "room_id" UUID NOT NULL,
  "user_id" UUID NOT NULL,
  "guest_name" TEXT NOT NULL,
  "guest_email" TEXT NOT NULL,
  "notes" TEXT,
  "check_in_at" TIMESTAMP NOT NULL,
  "check_out_at" TIMESTAMP NOT NULL,
  "allotted_at" TIMESTAMP NOT NULL,

  FOREIGN KEY ("room_id") REFERENCES "accommodation_room"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("user_id") REFERENCES "user"("id") ON DELETE NO ACTION,
  UNIQUE ("room_id", "guest_email"),
  CONSTRAINT "accommodation_allotment_check_out_after_check_in"
    CHECK ("check_out_at" > "check_in_at")
);

CREATE INDEX "accommodation_allotment__room_id__idx"
  ON "accommodation_allotment"("room_id");
CREATE INDEX "accommodation_allotment__user_id__idx"
  ON "accommodation_allotment"("user_id");
CREATE INDEX "accommodation_allotment__guest_email__idx"
  ON "accommodation_allotment"("guest_email");

CREATE TABLE "accommodation_request" (
  "id" UUID PRIMARY KEY NOT NULL,
  "org_id" UUID NOT NULL,
  "user_id" UUID NOT NULL,
  "status" TEXT NOT NULL DEFAULT 'REQUESTED',
  "check_in_at" TIMESTAMP NOT NULL,
  "check_out_at" TIMESTAMP NOT NULL,
  "created_at" TIMESTAMP NOT NULL,
  "updated_at" TIMESTAMP NOT NULL DEFAULT now(),

  FOREIGN KEY ("org_id") REFERENCES "org"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("user_id") REFERENCES "user"("id") ON DELETE NO ACTION,
  CONSTRAINT "accommodation_request_check_out_after_check_in"
    CHECK ("check_out_at" > "check_in_at")
);

CREATE INDEX "accommodation_request__user_id__status__idx"
  ON "accommodation_request"("user_id", "status");
CREATE UNIQUE INDEX "accommodation_request__user_id__requested__key"
  ON "accommodation_request"("user_id")
  WHERE ("status" = 'REQUESTED');
