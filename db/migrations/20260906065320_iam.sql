-- Modify "org_member" table
ALTER TABLE "public"."org_member" DROP COLUMN "role";
-- Rename a column from "user_address" to "user_agent"
ALTER TABLE "public"."session" RENAME COLUMN "user_address" TO "user_agent";
-- Modify "session" table
ALTER TABLE "public"."session" ADD COLUMN "audience" text NOT NULL, ADD COLUMN "parent_session_id" text NULL, ADD CONSTRAINT "session_parent_session_id_fkey" FOREIGN KEY ("parent_session_id") REFERENCES "public"."session" ("id") ON UPDATE NO ACTION ON DELETE SET NULL;
-- Create index "session__parent_session_id__idx" to table: "session"
CREATE INDEX "session__parent_session_id__idx" ON "public"."session" ("parent_session_id");
-- Create "role" table
CREATE TABLE "public"."role" (
  "id" text NOT NULL,
  "name" text NOT NULL,
  "scope" text NOT NULL,
  "org_id" text NULL,
  "description" text NULL,
  "created_at" timestamp NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "role_name_scope_key" UNIQUE ("name", "scope"),
  CONSTRAINT "role_org_id_fkey" FOREIGN KEY ("org_id") REFERENCES "public"."org" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create "permission" table
CREATE TABLE "public"."permission" (
  "id" text NOT NULL,
  "resource" text NOT NULL,
  "action" text NOT NULL,
  "description" text NULL,
  "created_at" timestamp NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "permission_resource_action_key" UNIQUE ("resource", "action")
);
-- Create "role_permission" table
CREATE TABLE "public"."role_permission" (
  "role_id" text NOT NULL,
  "permission_id" text NOT NULL,
  PRIMARY KEY ("role_id", "permission_id"),
  CONSTRAINT "role_permission_permission_id_fkey" FOREIGN KEY ("permission_id") REFERENCES "public"."permission" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "role_permission_role_id_fkey" FOREIGN KEY ("role_id") REFERENCES "public"."role" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create "user_permission_override" table
CREATE TABLE "public"."user_permission_override" (
  "user_id" text NOT NULL,
  "permission_id" text NOT NULL,
  "is_allowed" boolean NOT NULL,
  "created_at" timestamp NOT NULL,
  "updated_at" timestamp NOT NULL,
  PRIMARY KEY ("user_id", "permission_id"),
  CONSTRAINT "user_permission_override_permission_id_fkey" FOREIGN KEY ("permission_id") REFERENCES "public"."permission" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "user_permission_override_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create "user_role" table
CREATE TABLE "public"."user_role" (
  "user_id" text NOT NULL,
  "role_id" text NOT NULL,
  "created_at" timestamp NOT NULL,
  PRIMARY KEY ("user_id", "role_id"),
  CONSTRAINT "user_role_role_id_fkey" FOREIGN KEY ("role_id") REFERENCES "public"."role" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "user_role_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
