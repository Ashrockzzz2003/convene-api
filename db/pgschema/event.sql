-- atlas:import org.sql
-- atlas:import auth.sql
-- atlas:import venue.sql

CREATE TABLE "event" (
  "id" UUID PRIMARY KEY NOT NULL,
  "org_id" UUID NOT NULL,
  "venue_id" UUID NOT NULL,
  "name" TEXT NOT NULL,
  "description" TEXT NOT NULL DEFAULT '',
  "start_at" TIMESTAMP NOT NULL,
  "end_at" TIMESTAMP NOT NULL,
  "poster_url" TEXT,
  "created_at" TIMESTAMP NOT NULL,
  "updated_at" TIMESTAMP NOT NULL DEFAULT now(),

  FOREIGN KEY ("org_id") REFERENCES "org"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("venue_id") REFERENCES "venue"("id") ON DELETE NO ACTION,
  CONSTRAINT "event_end_after_start" CHECK ("end_at" > "start_at")
);

CREATE INDEX "event__org_id__idx" ON "event"("org_id");
CREATE INDEX "event__venue_id__idx" ON "event"("venue_id");
CREATE INDEX "event__org_id__start_at__idx" ON "event"("org_id", "start_at");

CREATE TABLE "event_speaker" (
  "id" UUID PRIMARY KEY NOT NULL,
  "event_id" UUID NOT NULL,
  "user_id" UUID NOT NULL,
  "name" TEXT NOT NULL,
  "email" TEXT NOT NULL,
  "title" TEXT,
  "created_at" TIMESTAMP NOT NULL,
  "updated_at" TIMESTAMP NOT NULL DEFAULT now(),

  FOREIGN KEY ("event_id") REFERENCES "event"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("user_id") REFERENCES "user"("id") ON DELETE NO ACTION,
  UNIQUE ("event_id", "email")
);

CREATE INDEX "event_speaker__event_id__idx" ON "event_speaker"("event_id");
CREATE INDEX "event_speaker__user_id__idx" ON "event_speaker"("user_id");

CREATE TABLE "event_registration" (
  "id" UUID PRIMARY KEY NOT NULL,
  "event_id" UUID NOT NULL,
  "name" TEXT NOT NULL,
  "email" TEXT NOT NULL,
  "organization" TEXT,
  "created_at" TIMESTAMP NOT NULL,

  FOREIGN KEY ("event_id") REFERENCES "event"("id") ON DELETE NO ACTION,
  UNIQUE ("event_id", "email")
);

CREATE INDEX "event_registration__event_id__idx" ON "event_registration"("event_id");

CREATE TABLE "event_entry" (
  "id" UUID PRIMARY KEY NOT NULL,
  "event_id" UUID NOT NULL,
  "kind" TEXT NOT NULL,
  "registration_id" UUID,
  "attendee_name" TEXT NOT NULL,
  "email" TEXT,
  "organization" TEXT,
  "gate_note" TEXT,
  "entered_by" UUID NOT NULL,
  "entered_at" TIMESTAMP NOT NULL,
  "updated_at" TIMESTAMP NOT NULL DEFAULT now(),

  FOREIGN KEY ("event_id") REFERENCES "event"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("registration_id") REFERENCES "event_registration"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("entered_by") REFERENCES "user"("id") ON DELETE NO ACTION
);

CREATE INDEX "event_entry__event_id__idx" ON "event_entry"("event_id");
CREATE UNIQUE INDEX "event_entry__event_id__registration_id__key"
  ON "event_entry"("event_id", "registration_id")
  WHERE ("registration_id" IS NOT NULL);
