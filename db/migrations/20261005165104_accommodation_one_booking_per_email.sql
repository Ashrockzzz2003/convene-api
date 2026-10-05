-- Modify "accommodation_allotment" table
ALTER TABLE "public"."accommodation_allotment" DROP CONSTRAINT "accommodation_allotment__guest_email__dates__excl";
-- Create index "accommodation_allotment__guest_email__active__key" to table: "accommodation_allotment"
CREATE UNIQUE INDEX "accommodation_allotment__guest_email__active__key" ON "public"."accommodation_allotment" ("guest_email") WHERE (status = ANY (ARRAY['PENDING'::text, 'CONFIRMED'::text]));
