-- atlas:import org.sql

CREATE TABLE "venue" (
  "id" UUID PRIMARY KEY NOT NULL,
  "org_id" UUID NOT NULL,
  "name" TEXT NOT NULL,
  "description" TEXT,
  "meta" JSONB,
  "is_hidden" BOOLEAN NOT NULL DEFAULT false,
  "created_at" TIMESTAMP NOT NULL,
  "updated_at" TIMESTAMP NOT NULL DEFAULT now(),

  FOREIGN KEY ("org_id") REFERENCES "org"("id") ON DELETE NO ACTION
);

CREATE INDEX "venue__org_id__idx" ON "venue"("org_id");
CREATE INDEX "venue__org_id__is_hidden__idx" ON "venue"("org_id", "is_hidden");
