-- Create "status_update" table
CREATE TABLE "public"."status_update" (
  "id" uuid NOT NULL,
  "org_id" uuid NOT NULL,
  "target_type" text NOT NULL,
  "target_id" uuid NOT NULL,
  "title" text NULL,
  "message" text NOT NULL,
  "category" text NOT NULL DEFAULT 'INFO',
  "severity" text NOT NULL DEFAULT 'LOW',
  "source" text NOT NULL DEFAULT 'MANUAL',
  "author_user_id" uuid NOT NULL,
  "meta" jsonb NULL,
  "created_at" timestamp NOT NULL,
  "updated_at" timestamp NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "status_update_author_user_id_fkey" FOREIGN KEY ("author_user_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "status_update_org_id_fkey" FOREIGN KEY ("org_id") REFERENCES "public"."org" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create index "status_update__org_id__idx" to table: "status_update"
CREATE INDEX "status_update__org_id__idx" ON "public"."status_update" ("org_id");
-- Create index "status_update__target_type__target_id__created_at__idx" to table: "status_update"
CREATE INDEX "status_update__target_type__target_id__created_at__idx" ON "public"."status_update" ("target_type", "target_id", "created_at" DESC);
