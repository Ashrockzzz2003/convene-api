-- Bill lineage + version (poster-style). Backfill existing rows as v1.

ALTER TABLE "public"."procurement_timeline"
  DROP CONSTRAINT "procurement_timeline_kind_check",
  ADD CONSTRAINT "procurement_timeline_kind_check" CHECK (kind = ANY (ARRAY[
    'CREATED'::text,
    'EDITED'::text,
    'STATUS_CHANGED'::text,
    'COMMENT_ADDED'::text,
    'REVIEW_RECORDED'::text,
    'BILL_ADDED'::text,
    'BILL_EDITED'::text,
    'VERSION_UPLOADED'::text
  ]));

ALTER TABLE "public"."bill_timeline"
  DROP CONSTRAINT "bill_timeline_kind_check",
  ADD CONSTRAINT "bill_timeline_kind_check" CHECK (kind = ANY (ARRAY[
    'CREATED'::text,
    'EDITED'::text,
    'STATUS_CHANGED'::text,
    'REVIEW_RECORDED'::text,
    'VERSION_UPLOADED'::text
  ]));

ALTER TABLE "public"."bill"
  ADD COLUMN "lineage_id" uuid NULL,
  ADD COLUMN "version" integer NULL;

UPDATE "public"."bill"
SET
  "lineage_id" = "id",
  "version" = 1
WHERE "lineage_id" IS NULL;

ALTER TABLE "public"."bill"
  ALTER COLUMN "lineage_id" SET NOT NULL,
  ALTER COLUMN "version" SET NOT NULL;

ALTER TABLE "public"."bill"
  ADD CONSTRAINT "bill_lineage_id_version_key" UNIQUE ("lineage_id", "version"),
  ADD CONSTRAINT "bill_version_positive" CHECK ("version" >= 1);

CREATE INDEX "bill__lineage_id__idx" ON "public"."bill" ("lineage_id");
CREATE INDEX "bill__procurement_id__lineage_id__version__idx"
  ON "public"."bill" ("procurement_id", "lineage_id", "version" DESC);
