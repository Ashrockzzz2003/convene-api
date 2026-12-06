-- Modify "poster_timeline" table
ALTER TABLE "public"."poster_timeline"
  DROP CONSTRAINT "poster_timeline_kind_check",
  ADD CONSTRAINT "poster_timeline_kind_check" CHECK (
    kind = ANY (ARRAY[
      'CREATED'::text,
      'EDITED'::text,
      'VERSION_UPLOADED'::text,
      'STATUS_CHANGED'::text,
      'COMMENT_ADDED'::text,
      'REVIEW_RECORDED'::text
    ])
  );
-- Create "poster_reviewer" table
CREATE TABLE "public"."poster_reviewer" (
  "id" uuid NOT NULL,
  "lineage_id" uuid NOT NULL,
  "user_id" uuid NOT NULL,
  "kind" text NOT NULL,
  "status" text NOT NULL,
  "reason" text NULL,
  "decided_at" timestamp NULL,
  "created_at" timestamp NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "poster_reviewer_lineage_id_user_id_key" UNIQUE ("lineage_id", "user_id"),
  CONSTRAINT "poster_reviewer_kind_check" CHECK (kind = ANY (ARRAY['PR_ADMIN'::text, 'OPTIONAL'::text])),
  CONSTRAINT "poster_reviewer_status_check" CHECK (status = ANY (ARRAY['PENDING'::text, 'APPROVED'::text, 'REJECTED'::text])),
  CONSTRAINT "poster_reviewer_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create index "poster_reviewer__lineage_id__idx" to table: "poster_reviewer"
CREATE INDEX "poster_reviewer__lineage_id__idx" ON "public"."poster_reviewer" ("lineage_id");
-- Create index "poster_reviewer__user_id__idx" to table: "poster_reviewer"
CREATE INDEX "poster_reviewer__user_id__idx" ON "public"."poster_reviewer" ("user_id");
