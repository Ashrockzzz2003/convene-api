-- Rename a column from "image" to "avatar_url"
ALTER TABLE "public"."user" RENAME COLUMN "image" TO "avatar_url";
-- Modify "auth_identity" table
ALTER TABLE "public"."auth_identity" DROP CONSTRAINT "auth_identity_user_id_fkey", ADD CONSTRAINT "auth_identity_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION;
-- Create "org" table
CREATE TABLE "public"."org" (
  "id" text NOT NULL,
  "name" text NOT NULL,
  "slug" text NOT NULL,
  "logo" text NULL,
  "created_at" timestamp NOT NULL,
  "metadata" jsonb NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "org_slug_key" UNIQUE ("slug")
);
-- Create "org_invite" table
CREATE TABLE "public"."org_invite" (
  "id" text NOT NULL,
  "org_id" text NOT NULL,
  "email" text NOT NULL,
  "role" text NULL,
  "status" text NOT NULL DEFAULT 'pending',
  "expires_at" timestamp NOT NULL,
  "created_at" timestamp NOT NULL,
  "inviter_id" text NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "org_invite_inviter_id_fkey" FOREIGN KEY ("inviter_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "org_invite_org_id_fkey" FOREIGN KEY ("org_id") REFERENCES "public"."org" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create "org_member" table
CREATE TABLE "public"."org_member" (
  "id" text NOT NULL,
  "org_id" text NOT NULL,
  "user_id" text NOT NULL,
  "role" text NOT NULL DEFAULT 'member',
  "created_at" timestamp NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "org_member_org_id_fkey" FOREIGN KEY ("org_id") REFERENCES "public"."org" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "org_member_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create index "org_member__org_id__idx" to table: "org_member"
CREATE INDEX "org_member__org_id__idx" ON "public"."org_member" ("org_id");
