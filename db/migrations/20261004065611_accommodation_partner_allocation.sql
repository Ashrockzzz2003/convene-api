-- Partner accommodation API: room category (gender / ac / attached_bathroom) and
-- allotment lifecycle (PENDING hold -> CONFIRMED | EXPIRED) with payment fields.

-- Modify "accommodation_allotment" table
ALTER TABLE "public"."accommodation_allotment"
  DROP CONSTRAINT "accommodation_allotment_room_id_guest_email_key",
  ADD CONSTRAINT "accommodation_allotment_guest_gender_check" CHECK ((guest_gender IS NULL) OR (guest_gender = ANY (ARRAY['MALE'::text, 'FEMALE'::text]))),
  ADD CONSTRAINT "accommodation_allotment_pending_expires_check" CHECK ((status <> 'PENDING'::text) OR (expires_at IS NOT NULL)),
  ADD CONSTRAINT "accommodation_allotment_source_check" CHECK (source = ANY (ARRAY['STAFF'::text, 'PARTNER'::text])),
  ADD CONSTRAINT "accommodation_allotment_status_check" CHECK (status = ANY (ARRAY['PENDING'::text, 'CONFIRMED'::text, 'EXPIRED'::text])),
  ADD COLUMN "guest_phone" text NULL,
  ADD COLUMN "guest_gender" text NULL,
  ADD COLUMN "status" text NOT NULL DEFAULT 'CONFIRMED',
  ADD COLUMN "source" text NOT NULL DEFAULT 'STAFF',
  ADD COLUMN "partner_ref" text NULL,
  ADD COLUMN "registration_transaction_ids" text[] NOT NULL DEFAULT '{}',
  ADD COLUMN "payment_transaction_id" text NULL,
  ADD COLUMN "payment_amount" numeric(12,2) NULL,
  ADD COLUMN "paid_at" timestamp NULL,
  ADD COLUMN "expires_at" timestamp NULL,
  ADD COLUMN "confirmed_at" timestamp NULL,
  ADD COLUMN "updated_at" timestamp NOT NULL DEFAULT now();
-- Create index "accommodation_allotment__guest_email__active__key" to table: "accommodation_allotment"
CREATE UNIQUE INDEX "accommodation_allotment__guest_email__active__key" ON "public"."accommodation_allotment" ("guest_email") WHERE (status = ANY (ARRAY['PENDING'::text, 'CONFIRMED'::text]));
-- Create index "accommodation_allotment__status__expires_at__idx" to table: "accommodation_allotment"
CREATE INDEX "accommodation_allotment__status__expires_at__idx" ON "public"."accommodation_allotment" ("status", "expires_at");
-- Modify "accommodation_room" table
ALTER TABLE "public"."accommodation_room"
  ADD CONSTRAINT "accommodation_room_gender_check" CHECK (gender = ANY (ARRAY['MALE'::text, 'FEMALE'::text])),
  ADD COLUMN "gender" text NOT NULL,
  ADD COLUMN "ac" boolean NOT NULL DEFAULT false,
  ADD COLUMN "attached_bathroom" boolean NOT NULL DEFAULT true;
-- Create index "accommodation_room__category__idx" to table: "accommodation_room"
CREATE INDEX "accommodation_room__category__idx" ON "public"."accommodation_room" ("gender", "ac", "attached_bathroom");
