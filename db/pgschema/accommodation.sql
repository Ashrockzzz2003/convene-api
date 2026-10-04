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

-- Room category = gender + ac + attached_bathroom (+ sharing derived from capacity > 1).
CREATE TABLE "accommodation_room" (
  "id" UUID PRIMARY KEY NOT NULL,
  "pool_id" UUID NOT NULL,
  "number" TEXT NOT NULL,
  "floor" TEXT NOT NULL,
  "room_type" TEXT NOT NULL,
  "capacity" INTEGER NOT NULL,
  "gender" TEXT NOT NULL,
  "ac" BOOLEAN NOT NULL DEFAULT false,
  "attached_bathroom" BOOLEAN NOT NULL DEFAULT true,
  "notes" TEXT,
  "created_at" TIMESTAMP NOT NULL,
  "updated_at" TIMESTAMP NOT NULL DEFAULT now(),

  FOREIGN KEY ("pool_id") REFERENCES "accommodation_pool"("id") ON DELETE NO ACTION,
  UNIQUE ("pool_id", "number"),
  CONSTRAINT "accommodation_room_capacity_positive" CHECK ("capacity" > 0),
  CONSTRAINT "accommodation_room_gender_check"
    CHECK ("gender" IN ('MALE', 'FEMALE'))
);

CREATE INDEX "accommodation_room__pool_id__idx"
  ON "accommodation_room"("pool_id");
CREATE INDEX "accommodation_room__category__idx"
  ON "accommodation_room"("gender", "ac", "attached_bathroom");

-- status: PENDING (partner hold, blocks a bed until expires_at) -> CONFIRMED (payment
-- verified) | EXPIRED (hold lapsed; bed freed). Staff allotments are CONFIRMED on insert.
CREATE TABLE "accommodation_allotment" (
  "id" UUID PRIMARY KEY NOT NULL,
  "room_id" UUID NOT NULL,
  "user_id" UUID NOT NULL,
  "guest_name" TEXT NOT NULL,
  "guest_email" TEXT NOT NULL,
  "guest_phone" TEXT,
  "guest_gender" TEXT,
  "status" TEXT NOT NULL DEFAULT 'CONFIRMED',
  "source" TEXT NOT NULL DEFAULT 'STAFF',
  "partner_ref" TEXT,
  "registration_transaction_ids" TEXT[] NOT NULL DEFAULT '{}',
  "payment_transaction_id" TEXT,
  "payment_amount" NUMERIC(12, 2),
  "paid_at" TIMESTAMP,
  "notes" TEXT,
  "check_in_at" TIMESTAMP NOT NULL,
  "check_out_at" TIMESTAMP NOT NULL,
  "expires_at" TIMESTAMP,
  "confirmed_at" TIMESTAMP,
  "allotted_at" TIMESTAMP NOT NULL,
  "updated_at" TIMESTAMP NOT NULL DEFAULT now(),

  FOREIGN KEY ("room_id") REFERENCES "accommodation_room"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("user_id") REFERENCES "user"("id") ON DELETE NO ACTION,
  CONSTRAINT "accommodation_allotment_check_out_after_check_in"
    CHECK ("check_out_at" > "check_in_at"),
  CONSTRAINT "accommodation_allotment_status_check"
    CHECK ("status" IN ('PENDING', 'CONFIRMED', 'EXPIRED')),
  CONSTRAINT "accommodation_allotment_source_check"
    CHECK ("source" IN ('STAFF', 'PARTNER')),
  CONSTRAINT "accommodation_allotment_guest_gender_check"
    CHECK ("guest_gender" IS NULL OR "guest_gender" IN ('MALE', 'FEMALE')),
  CONSTRAINT "accommodation_allotment_pending_expires_check"
    CHECK ("status" <> 'PENDING' OR "expires_at" IS NOT NULL)
);

CREATE INDEX "accommodation_allotment__room_id__idx"
  ON "accommodation_allotment"("room_id");
CREATE INDEX "accommodation_allotment__user_id__idx"
  ON "accommodation_allotment"("user_id");
CREATE INDEX "accommodation_allotment__guest_email__idx"
  ON "accommodation_allotment"("guest_email");
CREATE INDEX "accommodation_allotment__status__expires_at__idx"
  ON "accommodation_allotment"("status", "expires_at");
-- One live bed per guest across all rooms (expired holds do not count).
CREATE UNIQUE INDEX "accommodation_allotment__guest_email__active__key"
  ON "accommodation_allotment"("guest_email")
  WHERE ("status" IN ('PENDING', 'CONFIRMED'));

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
