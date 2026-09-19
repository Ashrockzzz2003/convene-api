-- Modify "org" table
ALTER TABLE "public"."org" ADD COLUMN "state" text NOT NULL DEFAULT 'draft', ADD COLUMN "updated_at" timestamp NOT NULL DEFAULT now();
-- Modify "org_member" table
ALTER TABLE "public"."org_member" ADD COLUMN "state" text NOT NULL DEFAULT 'active', ADD COLUMN "updated_at" timestamp NOT NULL DEFAULT now(), ADD CONSTRAINT "org_member_org_id_user_id_key" UNIQUE ("org_id", "user_id");
-- Create "org_head" table
CREATE TABLE "public"."org_head" (
  "org_id" uuid NOT NULL,
  "org_member_id" uuid NOT NULL,
  "appointed_at" timestamp NOT NULL,
  "appointed_by" uuid NULL,
  PRIMARY KEY ("org_id"),
  CONSTRAINT "org_head_org_member_id_key" UNIQUE ("org_member_id"),
  CONSTRAINT "org_head_appointed_by_fkey" FOREIGN KEY ("appointed_by") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE SET NULL,
  CONSTRAINT "org_head_org_id_fkey" FOREIGN KEY ("org_id") REFERENCES "public"."org" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "org_head_org_member_id_fkey" FOREIGN KEY ("org_member_id") REFERENCES "public"."org_member" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Modify "org_invite" table
ALTER TABLE "public"."org_invite" RENAME COLUMN "email" TO "email_normalized";
UPDATE "public"."org_invite"
SET "email_normalized" = lower("email_normalized");
ALTER TABLE "public"."org_invite" RENAME COLUMN "status" TO "state";
ALTER TABLE "public"."org_invite" ADD COLUMN "accepted_at" timestamp NULL, ADD COLUMN "updated_at" timestamp NOT NULL DEFAULT now();
-- Create index "org_invite__org_id__email_normalized__pending__key" to table: "org_invite"
CREATE UNIQUE INDEX "org_invite__org_id__email_normalized__pending__key" ON "public"."org_invite" ("org_id", "email_normalized") WHERE (state = 'pending'::text);
-- Create "org_member_state_history" table
CREATE TABLE "public"."org_member_state_history" (
  "id" uuid NOT NULL,
  "org_member_id" uuid NOT NULL,
  "state" text NOT NULL,
  "changed_at" timestamp NOT NULL,
  "changed_by" uuid NULL,
  "reason" text NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "org_member_state_history_changed_by_fkey" FOREIGN KEY ("changed_by") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE SET NULL,
  CONSTRAINT "org_member_state_history_org_member_id_fkey" FOREIGN KEY ("org_member_id") REFERENCES "public"."org_member" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create index "org_member_state_history__org_member_id__changed_at__idx" to table: "org_member_state_history"
CREATE INDEX "org_member_state_history__org_member_id__changed_at__idx" ON "public"."org_member_state_history" ("org_member_id", "changed_at");
-- Create "org_state_history" table
CREATE TABLE "public"."org_state_history" (
  "id" uuid NOT NULL,
  "org_id" uuid NOT NULL,
  "state" text NOT NULL,
  "changed_at" timestamp NOT NULL,
  "changed_by" uuid NULL,
  "reason" text NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "org_state_history_changed_by_fkey" FOREIGN KEY ("changed_by") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE SET NULL,
  CONSTRAINT "org_state_history_org_id_fkey" FOREIGN KEY ("org_id") REFERENCES "public"."org" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create index "org_state_history__org_id__changed_at__idx" to table: "org_state_history"
CREATE INDEX "org_state_history__org_id__changed_at__idx" ON "public"."org_state_history" ("org_id", "changed_at");
