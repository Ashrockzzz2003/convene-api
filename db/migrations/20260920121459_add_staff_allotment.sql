-- Create "staff_allotment" table
CREATE TABLE "public"."staff_allotment" (
  "id" uuid NOT NULL,
  "org_id" uuid NOT NULL,
  "org_member_id" uuid NOT NULL,
  "target_type" text NOT NULL,
  "target_id" uuid NOT NULL,
  "venue_id" uuid NULL,
  "title" text NULL,
  "status" text NOT NULL DEFAULT 'upcoming',
  "start_at" timestamp NULL,
  "end_at" timestamp NULL,
  "created_at" timestamp NOT NULL,
  "updated_at" timestamp NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "staff_allotment_target_type_target_id_key" UNIQUE ("target_type", "target_id"),
  CONSTRAINT "staff_allotment_org_id_fkey" FOREIGN KEY ("org_id") REFERENCES "public"."org" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "staff_allotment_org_member_id_fkey" FOREIGN KEY ("org_member_id") REFERENCES "public"."org_member" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "staff_allotment_venue_id_fkey" FOREIGN KEY ("venue_id") REFERENCES "public"."venue" ("id") ON UPDATE NO ACTION ON DELETE SET NULL
);
-- Create index "staff_allotment__org_id__target_type__idx" to table: "staff_allotment"
CREATE INDEX "staff_allotment__org_id__target_type__idx" ON "public"."staff_allotment" ("org_id", "target_type");
-- Create index "staff_allotment__org_member_id__idx" to table: "staff_allotment"
CREATE INDEX "staff_allotment__org_member_id__idx" ON "public"."staff_allotment" ("org_member_id");
-- Create index "staff_allotment__venue_id__idx" to table: "staff_allotment"
CREATE INDEX "staff_allotment__venue_id__idx" ON "public"."staff_allotment" ("venue_id");
