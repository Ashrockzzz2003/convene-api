-- Modify "user" table
ALTER TABLE "public"."user" ADD COLUMN "is_platform_administrator" boolean NOT NULL DEFAULT false;
-- Retain records whose organization scope cannot be determined.
ALTER TABLE "public"."user_role" RENAME TO "legacy_user_role";
ALTER TABLE "public"."legacy_user_role" RENAME CONSTRAINT "user_role_pkey" TO "legacy_user_role_pkey";
ALTER TABLE "public"."legacy_user_role" RENAME CONSTRAINT "user_role_role_id_fkey" TO "legacy_user_role_role_id_fkey";
ALTER TABLE "public"."legacy_user_role" RENAME CONSTRAINT "user_role_user_id_fkey" TO "legacy_user_role_user_id_fkey";
ALTER TABLE "public"."user_permission_override" RENAME TO "legacy_user_permission_override";
ALTER TABLE "public"."legacy_user_permission_override" RENAME CONSTRAINT "user_permission_override_pkey" TO "legacy_user_permission_override_pkey";
ALTER TABLE "public"."legacy_user_permission_override" RENAME CONSTRAINT "user_permission_override_permission_id_fkey" TO "legacy_user_permission_override_permission_id_fkey";
ALTER TABLE "public"."legacy_user_permission_override" RENAME CONSTRAINT "user_permission_override_user_id_fkey" TO "legacy_user_permission_override_user_id_fkey";
-- Create "org_member_role" table
CREATE TABLE "public"."org_member_role" (
  "org_member_id" uuid NOT NULL,
  "role_id" uuid NOT NULL,
  "created_at" timestamp NOT NULL,
  PRIMARY KEY ("org_member_id"),
  CONSTRAINT "org_member_role_org_member_id_fkey" FOREIGN KEY ("org_member_id") REFERENCES "public"."org_member" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "org_member_role_role_id_fkey" FOREIGN KEY ("role_id") REFERENCES "public"."role" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
