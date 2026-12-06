-- Create "venue" table
CREATE TABLE "public"."venue" (
  "id" uuid NOT NULL,
  "org_id" uuid NOT NULL,
  "name" text NOT NULL,
  "description" text NULL,
  "meta" jsonb NULL,
  "is_hidden" boolean NOT NULL DEFAULT false,
  "created_at" timestamp NOT NULL,
  "updated_at" timestamp NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "venue_org_id_fkey" FOREIGN KEY ("org_id") REFERENCES "public"."org" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create index "venue__org_id__idx" to table: "venue"
CREATE INDEX "venue__org_id__idx" ON "public"."venue" ("org_id");
-- Create index "venue__org_id__is_hidden__idx" to table: "venue"
CREATE INDEX "venue__org_id__is_hidden__idx" ON "public"."venue" ("org_id", "is_hidden");
