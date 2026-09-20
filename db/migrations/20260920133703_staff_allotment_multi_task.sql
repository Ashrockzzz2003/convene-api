-- Modify "staff_allotment" table
ALTER TABLE "public"."staff_allotment" DROP CONSTRAINT "staff_allotment_target_type_target_id_key", ALTER COLUMN "title" SET NOT NULL, ADD COLUMN "description" text NULL;
-- Create index "staff_allotment__target_type__target_id__idx" to table: "staff_allotment"
CREATE INDEX "staff_allotment__target_type__target_id__idx" ON "public"."staff_allotment" ("target_type", "target_id");
