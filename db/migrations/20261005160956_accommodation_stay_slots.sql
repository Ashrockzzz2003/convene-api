-- Neon / local Postgres: GiST equality on text needs btree_gist.
CREATE EXTENSION IF NOT EXISTS btree_gist;
-- Drop index "accommodation_allotment__guest_email__active__key" from table: "accommodation_allotment"
DROP INDEX "public"."accommodation_allotment__guest_email__active__key";
-- Modify "accommodation_allotment" table
ALTER TABLE "public"."accommodation_allotment" ADD CONSTRAINT "accommodation_allotment__guest_email__dates__excl" EXCLUDE USING GIST ("guest_email" WITH =, (tsrange(check_in_at, check_out_at, '[)'::text)) WITH &&) WHERE (status = ANY (ARRAY['PENDING'::text, 'CONFIRMED'::text]));
