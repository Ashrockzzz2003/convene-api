-- Create "poster" table
CREATE TABLE "public"."poster" (
  "id" uuid NOT NULL,
  "lineage_id" uuid NOT NULL,
  "version" integer NOT NULL,
  "org_id" uuid NOT NULL,
  "venue_id" uuid NULL,
  "event_id" uuid NULL,
  "title" text NOT NULL,
  "details" text NOT NULL DEFAULT '',
  "poster_type" text NOT NULL,
  "status" text NOT NULL,
  "venue_name" text NOT NULL,
  "event_name" text NULL,
  "requested_by_user_id" uuid NOT NULL,
  "assigned_designer" text NULL,
  "rejection_reason" text NULL,
  "due_at" timestamp NULL,
  "created_at" timestamp NOT NULL,
  "updated_at" timestamp NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "poster_lineage_id_version_key" UNIQUE ("lineage_id", "version"),
  CONSTRAINT "poster_version_positive" CHECK (version >= 1),
  CONSTRAINT "poster_type_check" CHECK (poster_type IN (
    'BANNER', 'FLEX', 'STANDEE', 'BACKDROP', 'DIGITAL_DISPLAY', 'SOCIAL', 'BADGE', 'SIGNAGE'
  )),
  CONSTRAINT "poster_status_check" CHECK (status IN (
    'DRAFT', 'IN_REVIEW', 'APPROVED', 'REJECTED', 'CANCELLED'
  )),
  CONSTRAINT "poster_org_id_fkey" FOREIGN KEY ("org_id") REFERENCES "public"."org" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "poster_venue_id_fkey" FOREIGN KEY ("venue_id") REFERENCES "public"."venue" ("id") ON UPDATE NO ACTION ON DELETE SET NULL,
  CONSTRAINT "poster_event_id_fkey" FOREIGN KEY ("event_id") REFERENCES "public"."event" ("id") ON UPDATE NO ACTION ON DELETE SET NULL,
  CONSTRAINT "poster_requested_by_user_id_fkey" FOREIGN KEY ("requested_by_user_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
CREATE INDEX "poster__org_id__lineage_id__version__idx" ON "public"."poster" ("org_id", "lineage_id", "version" DESC);
CREATE INDEX "poster__venue_id__idx" ON "public"."poster" ("venue_id");
CREATE INDEX "poster__event_id__idx" ON "public"."poster" ("event_id");
CREATE INDEX "poster__lineage_id__idx" ON "public"."poster" ("lineage_id");

-- Create "poster_attachment" table
CREATE TABLE "public"."poster_attachment" (
  "id" uuid NOT NULL,
  "poster_id" uuid NOT NULL,
  "name" text NOT NULL,
  "kind" text NOT NULL,
  "storage_key" text NOT NULL,
  "size_bytes" bigint NULL,
  "dimensions" text NULL,
  "uploaded_by" uuid NOT NULL,
  "created_at" timestamp NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "poster_attachment_kind_check" CHECK (kind IN ('IMAGE', 'PDF', 'VECTOR')),
  CONSTRAINT "poster_attachment_poster_id_fkey" FOREIGN KEY ("poster_id") REFERENCES "public"."poster" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "poster_attachment_uploaded_by_fkey" FOREIGN KEY ("uploaded_by") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
CREATE INDEX "poster_attachment__poster_id__idx" ON "public"."poster_attachment" ("poster_id");

-- Create "poster_comment" table
CREATE TABLE "public"."poster_comment" (
  "id" uuid NOT NULL,
  "poster_id" uuid NOT NULL,
  "author_user_id" uuid NOT NULL,
  "body" text NOT NULL,
  "created_at" timestamp NOT NULL,
  "deleted_at" timestamp NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "poster_comment_poster_id_fkey" FOREIGN KEY ("poster_id") REFERENCES "public"."poster" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "poster_comment_author_user_id_fkey" FOREIGN KEY ("author_user_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
CREATE INDEX "poster_comment__poster_id__idx" ON "public"."poster_comment" ("poster_id");

-- Create "poster_timeline" table
CREATE TABLE "public"."poster_timeline" (
  "id" uuid NOT NULL,
  "poster_id" uuid NOT NULL,
  "kind" text NOT NULL,
  "message" text NOT NULL,
  "detail" text NULL,
  "actor_user_id" uuid NOT NULL,
  "occurred_at" timestamp NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "poster_timeline_kind_check" CHECK (kind IN (
    'CREATED', 'EDITED', 'VERSION_UPLOADED', 'STATUS_CHANGED', 'COMMENT_ADDED'
  )),
  CONSTRAINT "poster_timeline_poster_id_fkey" FOREIGN KEY ("poster_id") REFERENCES "public"."poster" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "poster_timeline_actor_user_id_fkey" FOREIGN KEY ("actor_user_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
CREATE INDEX "poster_timeline__poster_id__occurred_at__idx" ON "public"."poster_timeline" ("poster_id", "occurred_at" DESC);
