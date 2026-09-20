-- atlas:import org.sql
-- atlas:import venue.sql

CREATE TABLE "staff_allotment" (
  "id" UUID PRIMARY KEY NOT NULL,
  "org_id" UUID NOT NULL,
  "org_member_id" UUID NOT NULL,
  "target_type" TEXT NOT NULL,
  "target_id" UUID NOT NULL,
  "venue_id" UUID,
  "title" TEXT NOT NULL,
  "description" TEXT,
  "status" TEXT NOT NULL DEFAULT 'upcoming',
  "start_at" TIMESTAMP,
  "end_at" TIMESTAMP,
  "created_at" TIMESTAMP NOT NULL,
  "updated_at" TIMESTAMP NOT NULL DEFAULT now(),

  FOREIGN KEY ("org_id") REFERENCES "org"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("org_member_id") REFERENCES "org_member"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("venue_id") REFERENCES "venue"("id") ON DELETE SET NULL
);

CREATE INDEX "staff_allotment__org_member_id__idx" ON "staff_allotment"("org_member_id");
CREATE INDEX "staff_allotment__org_id__target_type__idx" ON "staff_allotment"("org_id", "target_type");
CREATE INDEX "staff_allotment__venue_id__idx" ON "staff_allotment"("venue_id");
CREATE INDEX "staff_allotment__target_type__target_id__idx"
  ON "staff_allotment"("target_type", "target_id");
