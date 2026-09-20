-- atlas:import org.sql
-- atlas:import auth.sql

CREATE TABLE "status_update" (
  "id" UUID PRIMARY KEY NOT NULL,
  "org_id" UUID NOT NULL,
  "target_type" TEXT NOT NULL,
  "target_id" UUID NOT NULL,
  "title" TEXT,
  "message" TEXT NOT NULL,
  "category" TEXT NOT NULL DEFAULT 'INFO',
  "severity" TEXT NOT NULL DEFAULT 'LOW',
  "source" TEXT NOT NULL DEFAULT 'MANUAL',
  "author_user_id" UUID NOT NULL,
  "meta" JSONB,
  "created_at" TIMESTAMP NOT NULL,
  "updated_at" TIMESTAMP NOT NULL DEFAULT now(),

  FOREIGN KEY ("org_id") REFERENCES "org"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("author_user_id") REFERENCES "user"("id") ON DELETE NO ACTION
);

CREATE INDEX "status_update__target_type__target_id__created_at__idx"
  ON "status_update"("target_type", "target_id", "created_at" DESC);
CREATE INDEX "status_update__org_id__idx" ON "status_update"("org_id");
