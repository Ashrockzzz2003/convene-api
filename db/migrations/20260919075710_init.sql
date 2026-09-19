-- Create "user" table
CREATE TABLE "public"."user" (
  "id" uuid NOT NULL,
  "name" text NOT NULL,
  "email" text NOT NULL,
  "email_verified" boolean NOT NULL DEFAULT false,
  "avatar_url" text NULL,
  "state" text NOT NULL DEFAULT 'active',
  "suspended_at" timestamp NULL,
  "suspension_reason" text NULL,
  "suspended_by" uuid NULL,
  "created_at" timestamp NOT NULL DEFAULT now(),
  "updated_at" timestamp NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "user_suspended_by_fkey" FOREIGN KEY ("suspended_by") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE SET NULL
);
-- Create "verification" table
CREATE TABLE "public"."verification" (
  "id" uuid NOT NULL,
  "identifier" text NOT NULL,
  "value" text NOT NULL,
  "expires_at" timestamp NOT NULL,
  "created_at" timestamp NOT NULL DEFAULT now(),
  "updated_at" timestamp NOT NULL DEFAULT now(),
  PRIMARY KEY ("id")
);
-- Create index "verification__identifier__idx" to table: "verification"
CREATE INDEX "verification__identifier__idx" ON "public"."verification" ("identifier");
-- Create "auth_identity" table
CREATE TABLE "public"."auth_identity" (
  "id" uuid NOT NULL,
  "user_id" uuid NOT NULL,
  "issuer" text NULL,
  "account_id" text NULL,
  "provider_id" text NULL,
  "access_token" text NULL,
  "refresh_token" text NULL,
  "access_token_expires_at" timestamptz NULL,
  "refresh_token_expires_at" timestamptz NULL,
  "scope" text NULL,
  "id_token" text NULL,
  "email_normalized" text NULL,
  "password_hash" text NULL,
  "created_at" timestamp NOT NULL DEFAULT now(),
  "updated_at" timestamp NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "auth_identity_email_normalized_key" UNIQUE ("email_normalized"),
  CONSTRAINT "auth_identity_user_id_key" UNIQUE ("user_id"),
  CONSTRAINT "auth_identity_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create "org" table
CREATE TABLE "public"."org" (
  "id" uuid NOT NULL,
  "name" text NOT NULL,
  "slug" text NOT NULL,
  "logo" text NULL,
  "metadata" jsonb NULL,
  "created_at" timestamp NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "org_slug_key" UNIQUE ("slug")
);
-- Create "org_invite" table
CREATE TABLE "public"."org_invite" (
  "id" uuid NOT NULL,
  "org_id" uuid NOT NULL,
  "email" text NOT NULL,
  "role" text NULL,
  "status" text NOT NULL DEFAULT 'pending',
  "expires_at" timestamp NOT NULL,
  "created_at" timestamp NOT NULL,
  "inviter_id" uuid NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "org_invite_inviter_id_fkey" FOREIGN KEY ("inviter_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "org_invite_org_id_fkey" FOREIGN KEY ("org_id") REFERENCES "public"."org" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create "org_member" table
CREATE TABLE "public"."org_member" (
  "id" uuid NOT NULL,
  "org_id" uuid NOT NULL,
  "user_id" uuid NOT NULL,
  "created_at" timestamp NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "org_member_org_id_fkey" FOREIGN KEY ("org_id") REFERENCES "public"."org" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "org_member_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create index "org_member__org_id__idx" to table: "org_member"
CREATE INDEX "org_member__org_id__idx" ON "public"."org_member" ("org_id");
-- Create "referral_flow" table
CREATE TABLE "public"."referral_flow" (
  "id" uuid NOT NULL,
  "name" text NOT NULL,
  "version" integer NOT NULL,
  "is_active" boolean NOT NULL DEFAULT false,
  "created_at" timestamp NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "referral_flow_name_version_key" UNIQUE ("name", "version")
);
-- Create "referral_code" table
CREATE TABLE "public"."referral_code" (
  "id" uuid NOT NULL,
  "user_id" uuid NOT NULL,
  "code" text NOT NULL,
  "referral_flow_id" uuid NOT NULL,
  "created_at" timestamp NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "referral_code_code_key" UNIQUE ("code"),
  CONSTRAINT "referral_code_user_id_key" UNIQUE ("user_id"),
  CONSTRAINT "referral_code_referral_flow_id_fkey" FOREIGN KEY ("referral_flow_id") REFERENCES "public"."referral_flow" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "referral_code_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create "referral_flow_step" table
CREATE TABLE "public"."referral_flow_step" (
  "id" uuid NOT NULL,
  "referral_flow_id" uuid NOT NULL,
  "requirement" text NOT NULL,
  "sequence" integer NOT NULL,
  "created_at" timestamp NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "referral_flow_step_referral_flow_id_requirement_key" UNIQUE ("referral_flow_id", "requirement"),
  CONSTRAINT "referral_flow_step_referral_flow_id_sequence_key" UNIQUE ("referral_flow_id", "sequence"),
  CONSTRAINT "referral_flow_step_referral_flow_id_fkey" FOREIGN KEY ("referral_flow_id") REFERENCES "public"."referral_flow" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create "referrals" table
CREATE TABLE "public"."referrals" (
  "id" uuid NOT NULL,
  "referrer_user_id" uuid NOT NULL,
  "referred_user_id" uuid NOT NULL,
  "referral_code_id" uuid NOT NULL,
  "referral_flow_id" uuid NOT NULL,
  "status" text NOT NULL DEFAULT 'pending',
  "completed_at" timestamp NULL,
  "created_at" timestamp NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "referrals_referred_user_id_key" UNIQUE ("referred_user_id"),
  CONSTRAINT "referrals_referral_code_id_fkey" FOREIGN KEY ("referral_code_id") REFERENCES "public"."referral_code" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "referrals_referral_flow_id_fkey" FOREIGN KEY ("referral_flow_id") REFERENCES "public"."referral_flow" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "referrals_referred_user_id_fkey" FOREIGN KEY ("referred_user_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "referrals_referrer_user_id_fkey" FOREIGN KEY ("referrer_user_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create index "referrals__referral_flow_id__idx" to table: "referrals"
CREATE INDEX "referrals__referral_flow_id__idx" ON "public"."referrals" ("referral_flow_id");
-- Create index "referrals__referred_user_id__idx" to table: "referrals"
CREATE INDEX "referrals__referred_user_id__idx" ON "public"."referrals" ("referred_user_id");
-- Create index "referrals__referrer_user_id__idx" to table: "referrals"
CREATE INDEX "referrals__referrer_user_id__idx" ON "public"."referrals" ("referrer_user_id");
-- Create "referral_step_completion" table
CREATE TABLE "public"."referral_step_completion" (
  "id" uuid NOT NULL,
  "referral_id" uuid NOT NULL,
  "step" text NOT NULL,
  "completion_key" text NOT NULL,
  "metadata" jsonb NULL,
  "completed_at" timestamp NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "referral_step_completion_completion_key_key" UNIQUE ("completion_key"),
  CONSTRAINT "referral_step_completion_referral_id_fkey" FOREIGN KEY ("referral_id") REFERENCES "public"."referrals" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create "role" table
CREATE TABLE "public"."role" (
  "id" uuid NOT NULL,
  "name" text NOT NULL,
  "scope" text NOT NULL,
  "org_id" uuid NULL,
  "description" text NULL,
  "created_at" timestamp NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "role_name_scope_key" UNIQUE ("name", "scope"),
  CONSTRAINT "role_org_id_fkey" FOREIGN KEY ("org_id") REFERENCES "public"."org" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create "permission" table
CREATE TABLE "public"."permission" (
  "id" uuid NOT NULL,
  "resource" text NOT NULL,
  "action" text NOT NULL,
  "description" text NULL,
  "created_at" timestamp NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "permission_resource_action_key" UNIQUE ("resource", "action")
);
-- Create "role_permission" table
CREATE TABLE "public"."role_permission" (
  "role_id" uuid NOT NULL,
  "permission_id" uuid NOT NULL,
  PRIMARY KEY ("role_id", "permission_id"),
  CONSTRAINT "role_permission_permission_id_fkey" FOREIGN KEY ("permission_id") REFERENCES "public"."permission" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "role_permission_role_id_fkey" FOREIGN KEY ("role_id") REFERENCES "public"."role" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create "session" table
CREATE TABLE "public"."session" (
  "id" uuid NOT NULL,
  "user_id" uuid NOT NULL,
  "identifier" text NOT NULL,
  "token" text NOT NULL,
  "audience" text NOT NULL,
  "ip_address" text NULL,
  "user_agent" text NULL,
  "parent_session_id" uuid NULL,
  "impersonated_by" text NULL,
  "expires_at" timestamp NOT NULL,
  "created_at" timestamp NOT NULL DEFAULT now(),
  "updated_at" timestamp NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "session_token_key" UNIQUE ("token"),
  CONSTRAINT "session_parent_session_id_fkey" FOREIGN KEY ("parent_session_id") REFERENCES "public"."session" ("id") ON UPDATE NO ACTION ON DELETE SET NULL,
  CONSTRAINT "session_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "session__parent_session_id__idx" to table: "session"
CREATE INDEX "session__parent_session_id__idx" ON "public"."session" ("parent_session_id");
-- Create index "session__user_id__idx" to table: "session"
CREATE INDEX "session__user_id__idx" ON "public"."session" ("user_id");
-- Create "user_permission_override" table
CREATE TABLE "public"."user_permission_override" (
  "user_id" uuid NOT NULL,
  "permission_id" uuid NOT NULL,
  "is_allowed" boolean NOT NULL,
  "created_at" timestamp NOT NULL,
  "updated_at" timestamp NOT NULL,
  PRIMARY KEY ("user_id", "permission_id"),
  CONSTRAINT "user_permission_override_permission_id_fkey" FOREIGN KEY ("permission_id") REFERENCES "public"."permission" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "user_permission_override_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create "user_role" table
CREATE TABLE "public"."user_role" (
  "user_id" uuid NOT NULL,
  "role_id" uuid NOT NULL,
  "created_at" timestamp NOT NULL,
  PRIMARY KEY ("user_id", "role_id"),
  CONSTRAINT "user_role_role_id_fkey" FOREIGN KEY ("role_id") REFERENCES "public"."role" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "user_role_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
