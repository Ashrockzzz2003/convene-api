-- atlas:import org.sql
-- atlas:import auth.sql
-- atlas:import venue.sql
-- atlas:import event.sql

CREATE TABLE "poster" (
  "id" UUID PRIMARY KEY NOT NULL,
  "lineage_id" UUID NOT NULL,
  "version" INTEGER NOT NULL,
  "org_id" UUID NOT NULL,
  "venue_id" UUID,
  "event_id" UUID,
  "title" TEXT NOT NULL,
  "details" TEXT NOT NULL DEFAULT '',
  "poster_type" TEXT NOT NULL,
  "audience_type" TEXT,
  "status" TEXT NOT NULL,
  "venue_name" TEXT NOT NULL,
  "event_name" TEXT,
  "requested_by_user_id" UUID NOT NULL,
  "assigned_designer" TEXT,
  "rejection_reason" TEXT,
  "due_at" TIMESTAMP,
  "created_at" TIMESTAMP NOT NULL,
  "updated_at" TIMESTAMP NOT NULL DEFAULT now(),

  FOREIGN KEY ("org_id") REFERENCES "org"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("venue_id") REFERENCES "venue"("id") ON DELETE SET NULL,
  FOREIGN KEY ("event_id") REFERENCES "event"("id") ON DELETE SET NULL,
  FOREIGN KEY ("requested_by_user_id") REFERENCES "user"("id") ON DELETE NO ACTION,
  UNIQUE ("lineage_id", "version"),
  CONSTRAINT "poster_version_positive" CHECK ("version" >= 1),
  CONSTRAINT "poster_type_check" CHECK ("poster_type" IN (
    'BANNER', 'FLEX', 'STANDEE', 'BACKDROP', 'DIGITAL_DISPLAY', 'SOCIAL', 'BADGE', 'SIGNAGE', 'ID_CARD'
  )),
  CONSTRAINT "poster_audience_type_check" CHECK (
    "audience_type" IS NULL OR "audience_type" IN (
      'STUDENT', 'FACULTY', 'INDUSTRY', 'OTHER',
      'PAPER_AUTHOR',
      'WORKING_GROUP',
      'KEYNOTE_SPEAKER',
      'CONFERENCE_CHAIR',
      'PROGRAM_CHAIR',
      'LOCAL_ORGANIZING_CHAIR',
      'PUBLICATION_CHAIR',
      'SPONSORSHIP_INDUSTRY_CHAIR',
      'WORKSHOP_CHAIR',
      'WORKING_GROUP_CHAIR',
      'POSTERS_CHAIR',
      'WEBSITE_CHAIR',
      'OUTREACH_SOCIAL_MEDIA_CHAIR',
      'LOCAL_ORGANIZING_COMMITTEE',
      'STEERING_COMMITTEE'
    )
  ),
  CONSTRAINT "poster_audience_for_id_card_check" CHECK (
    ("poster_type" = 'ID_CARD' AND "audience_type" IS NOT NULL)
    OR ("poster_type" <> 'ID_CARD' AND "audience_type" IS NULL)
  ),
  CONSTRAINT "poster_status_check" CHECK ("status" IN (
    'DRAFT', 'IN_REVIEW', 'APPROVED', 'REJECTED', 'CANCELLED'
  ))
);

CREATE INDEX "poster__org_id__lineage_id__version__idx"
  ON "poster"("org_id", "lineage_id", "version" DESC);
CREATE INDEX "poster__venue_id__idx" ON "poster"("venue_id");
CREATE INDEX "poster__event_id__idx" ON "poster"("event_id");
CREATE INDEX "poster__lineage_id__idx" ON "poster"("lineage_id");

CREATE TABLE "poster_attachment" (
  "id" UUID PRIMARY KEY NOT NULL,
  "poster_id" UUID NOT NULL,
  "name" TEXT NOT NULL,
  "kind" TEXT NOT NULL,
  "storage_key" TEXT NOT NULL,
  "size_bytes" BIGINT,
  "dimensions" TEXT,
  "uploaded_by" UUID NOT NULL,
  "created_at" TIMESTAMP NOT NULL,

  FOREIGN KEY ("poster_id") REFERENCES "poster"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("uploaded_by") REFERENCES "user"("id") ON DELETE NO ACTION,
  CONSTRAINT "poster_attachment_kind_check" CHECK ("kind" IN ('IMAGE', 'PDF', 'VECTOR'))
);

CREATE INDEX "poster_attachment__poster_id__idx" ON "poster_attachment"("poster_id");

CREATE TABLE "poster_comment" (
  "id" UUID PRIMARY KEY NOT NULL,
  "poster_id" UUID NOT NULL,
  "author_user_id" UUID NOT NULL,
  "body" TEXT NOT NULL,
  "created_at" TIMESTAMP NOT NULL,
  "deleted_at" TIMESTAMP,

  FOREIGN KEY ("poster_id") REFERENCES "poster"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("author_user_id") REFERENCES "user"("id") ON DELETE NO ACTION
);

CREATE INDEX "poster_comment__poster_id__idx" ON "poster_comment"("poster_id");

CREATE TABLE "poster_timeline" (
  "id" UUID PRIMARY KEY NOT NULL,
  "poster_id" UUID NOT NULL,
  "kind" TEXT NOT NULL,
  "message" TEXT NOT NULL,
  "detail" TEXT,
  "actor_user_id" UUID NOT NULL,
  "occurred_at" TIMESTAMP NOT NULL,

  FOREIGN KEY ("poster_id") REFERENCES "poster"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("actor_user_id") REFERENCES "user"("id") ON DELETE NO ACTION,
  CONSTRAINT "poster_timeline_kind_check" CHECK ("kind" IN (
    'CREATED', 'EDITED', 'VERSION_UPLOADED', 'STATUS_CHANGED', 'COMMENT_ADDED', 'REVIEW_RECORDED'
  ))
);

CREATE INDEX "poster_timeline__poster_id__occurred_at__idx"
  ON "poster_timeline"("poster_id", "occurred_at" DESC);
