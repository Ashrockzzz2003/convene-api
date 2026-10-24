-- atlas:import org.sql
-- atlas:import auth.sql
-- atlas:import venue.sql
-- atlas:import event.sql

CREATE TABLE "procurement" (
  "id" UUID PRIMARY KEY NOT NULL,
  "org_id" UUID NOT NULL,
  "vertical_org_id" UUID NOT NULL,
  "venue_id" UUID,
  "event_id" UUID,
  "title" TEXT NOT NULL,
  "description" TEXT NOT NULL DEFAULT '',
  "amount_cents" BIGINT,
  "dispatched_cents" BIGINT,
  "dispatched_at" TIMESTAMP,
  "status" TEXT NOT NULL,
  "requested_by_user_id" UUID NOT NULL,
  "rejection_reason" TEXT,
  "created_at" TIMESTAMP NOT NULL,
  "updated_at" TIMESTAMP NOT NULL DEFAULT now(),

  FOREIGN KEY ("org_id") REFERENCES "org"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("vertical_org_id") REFERENCES "org"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("venue_id") REFERENCES "venue"("id") ON DELETE SET NULL,
  FOREIGN KEY ("event_id") REFERENCES "event"("id") ON DELETE SET NULL,
  FOREIGN KEY ("requested_by_user_id") REFERENCES "user"("id") ON DELETE NO ACTION,
  CONSTRAINT "procurement_status_check" CHECK ("status" IN (
    'DRAFT', 'IN_REVIEW', 'APPROVED', 'REJECTED', 'CANCELLED'
  )),
  CONSTRAINT "procurement_dispatched_cents_check" CHECK (
    "dispatched_cents" IS NULL OR "dispatched_cents" >= 0
  )
);

CREATE INDEX "procurement__org_id__idx" ON "procurement"("org_id");
CREATE INDEX "procurement__vertical_org_id__idx" ON "procurement"("vertical_org_id");
CREATE INDEX "procurement__venue_id__idx" ON "procurement"("venue_id");
CREATE INDEX "procurement__event_id__idx" ON "procurement"("event_id");
CREATE INDEX "procurement__requested_by_user_id__idx" ON "procurement"("requested_by_user_id");

CREATE TABLE "procurement_comment" (
  "id" UUID PRIMARY KEY NOT NULL,
  "procurement_id" UUID NOT NULL,
  "author_user_id" UUID NOT NULL,
  "body" TEXT NOT NULL,
  "created_at" TIMESTAMP NOT NULL,
  "deleted_at" TIMESTAMP,

  FOREIGN KEY ("procurement_id") REFERENCES "procurement"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("author_user_id") REFERENCES "user"("id") ON DELETE NO ACTION
);

CREATE INDEX "procurement_comment__procurement_id__idx" ON "procurement_comment"("procurement_id");

CREATE TABLE "procurement_timeline" (
  "id" UUID PRIMARY KEY NOT NULL,
  "procurement_id" UUID NOT NULL,
  "kind" TEXT NOT NULL,
  "message" TEXT NOT NULL,
  "detail" TEXT,
  "actor_user_id" UUID NOT NULL,
  "occurred_at" TIMESTAMP NOT NULL,

  FOREIGN KEY ("procurement_id") REFERENCES "procurement"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("actor_user_id") REFERENCES "user"("id") ON DELETE NO ACTION,
  CONSTRAINT "procurement_timeline_kind_check" CHECK ("kind" IN (
    'CREATED', 'EDITED', 'STATUS_CHANGED', 'COMMENT_ADDED', 'REVIEW_RECORDED',
    'BILL_ADDED', 'BILL_EDITED', 'VERSION_UPLOADED', 'DISPATCHED', 'UNDISPATCHED'
  ))
);

CREATE INDEX "procurement_timeline__procurement_id__occurred_at__idx"
  ON "procurement_timeline"("procurement_id", "occurred_at" DESC);

CREATE TABLE "bill" (
  "id" UUID PRIMARY KEY NOT NULL,
  "lineage_id" UUID NOT NULL,
  "version" INTEGER NOT NULL,
  "procurement_id" UUID NOT NULL,
  "org_id" UUID NOT NULL,
  "vertical_org_id" UUID NOT NULL,
  "file_name" TEXT NOT NULL,
  "file_type" TEXT NOT NULL,
  "storage_key" TEXT NOT NULL,
  "size_bytes" BIGINT,
  "amount_cents" BIGINT,
  "status" TEXT NOT NULL,
  "uploaded_by_user_id" UUID NOT NULL,
  "rejection_reason" TEXT,
  "created_at" TIMESTAMP NOT NULL,
  "updated_at" TIMESTAMP NOT NULL DEFAULT now(),

  FOREIGN KEY ("procurement_id") REFERENCES "procurement"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("org_id") REFERENCES "org"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("vertical_org_id") REFERENCES "org"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("uploaded_by_user_id") REFERENCES "user"("id") ON DELETE NO ACTION,
  UNIQUE ("lineage_id", "version"),
  CONSTRAINT "bill_version_positive" CHECK ("version" >= 1),
  CONSTRAINT "bill_status_check" CHECK ("status" IN (
    'DRAFT', 'IN_REVIEW', 'APPROVED', 'REJECTED', 'CANCELLED'
  ))
);

CREATE INDEX "bill__procurement_id__idx" ON "bill"("procurement_id");
CREATE INDEX "bill__org_id__idx" ON "bill"("org_id");
CREATE INDEX "bill__uploaded_by_user_id__idx" ON "bill"("uploaded_by_user_id");
CREATE INDEX "bill__lineage_id__idx" ON "bill"("lineage_id");
CREATE INDEX "bill__procurement_id__lineage_id__version__idx"
  ON "bill"("procurement_id", "lineage_id", "version" DESC);

CREATE TABLE "bill_timeline" (
  "id" UUID PRIMARY KEY NOT NULL,
  "bill_id" UUID NOT NULL,
  "kind" TEXT NOT NULL,
  "message" TEXT NOT NULL,
  "detail" TEXT,
  "actor_user_id" UUID NOT NULL,
  "occurred_at" TIMESTAMP NOT NULL,

  FOREIGN KEY ("bill_id") REFERENCES "bill"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("actor_user_id") REFERENCES "user"("id") ON DELETE NO ACTION,
  CONSTRAINT "bill_timeline_kind_check" CHECK ("kind" IN (
    'CREATED', 'EDITED', 'STATUS_CHANGED', 'REVIEW_RECORDED', 'VERSION_UPLOADED'
  ))
);

CREATE INDEX "bill_timeline__bill_id__occurred_at__idx"
  ON "bill_timeline"("bill_id", "occurred_at" DESC);