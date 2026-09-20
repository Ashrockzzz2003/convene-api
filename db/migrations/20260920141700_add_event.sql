-- Create "event" table
CREATE TABLE "public"."event" (
  "id" uuid NOT NULL,
  "org_id" uuid NOT NULL,
  "venue_id" uuid NOT NULL,
  "name" text NOT NULL,
  "description" text NOT NULL DEFAULT '',
  "start_at" timestamp NOT NULL,
  "end_at" timestamp NOT NULL,
  "poster_url" text NULL,
  "created_at" timestamp NOT NULL,
  "updated_at" timestamp NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "event_end_after_start" CHECK (end_at > start_at),
  CONSTRAINT "event_org_id_fkey" FOREIGN KEY ("org_id") REFERENCES "public"."org" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "event_venue_id_fkey" FOREIGN KEY ("venue_id") REFERENCES "public"."venue" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
CREATE INDEX "event__org_id__idx" ON "public"."event" ("org_id");
CREATE INDEX "event__venue_id__idx" ON "public"."event" ("venue_id");
CREATE INDEX "event__org_id__start_at__idx" ON "public"."event" ("org_id", "start_at");

-- Create "event_speaker" table
CREATE TABLE "public"."event_speaker" (
  "id" uuid NOT NULL,
  "event_id" uuid NOT NULL,
  "user_id" uuid NOT NULL,
  "name" text NOT NULL,
  "email" text NOT NULL,
  "title" text NULL,
  "created_at" timestamp NOT NULL,
  "updated_at" timestamp NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "event_speaker_event_id_email_key" UNIQUE ("event_id", "email"),
  CONSTRAINT "event_speaker_event_id_fkey" FOREIGN KEY ("event_id") REFERENCES "public"."event" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "event_speaker_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
CREATE INDEX "event_speaker__event_id__idx" ON "public"."event_speaker" ("event_id");
CREATE INDEX "event_speaker__user_id__idx" ON "public"."event_speaker" ("user_id");

-- Create "event_registration" table
CREATE TABLE "public"."event_registration" (
  "id" uuid NOT NULL,
  "event_id" uuid NOT NULL,
  "name" text NOT NULL,
  "email" text NOT NULL,
  "organization" text NULL,
  "created_at" timestamp NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "event_registration_event_id_email_key" UNIQUE ("event_id", "email"),
  CONSTRAINT "event_registration_event_id_fkey" FOREIGN KEY ("event_id") REFERENCES "public"."event" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
CREATE INDEX "event_registration__event_id__idx" ON "public"."event_registration" ("event_id");

-- Create "event_entry" table
CREATE TABLE "public"."event_entry" (
  "id" uuid NOT NULL,
  "event_id" uuid NOT NULL,
  "kind" text NOT NULL,
  "registration_id" uuid NULL,
  "attendee_name" text NOT NULL,
  "email" text NULL,
  "organization" text NULL,
  "gate_note" text NULL,
  "entered_by" uuid NOT NULL,
  "entered_at" timestamp NOT NULL,
  "updated_at" timestamp NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "event_entry_event_id_fkey" FOREIGN KEY ("event_id") REFERENCES "public"."event" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "event_entry_registration_id_fkey" FOREIGN KEY ("registration_id") REFERENCES "public"."event_registration" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "event_entry_entered_by_fkey" FOREIGN KEY ("entered_by") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
CREATE INDEX "event_entry__event_id__idx" ON "public"."event_entry" ("event_id");
CREATE UNIQUE INDEX "event_entry__event_id__registration_id__key" ON "public"."event_entry" ("event_id", "registration_id") WHERE (registration_id IS NOT NULL);
