-- Modify "auth_identity" table
ALTER TABLE "public"."auth_identity" ALTER COLUMN "id" TYPE uuid, ALTER COLUMN "user_id" TYPE uuid;
-- Modify "org" table
ALTER TABLE "public"."org" ALTER COLUMN "id" TYPE uuid;
-- Modify "org_invite" table
ALTER TABLE "public"."org_invite" ALTER COLUMN "id" TYPE uuid, ALTER COLUMN "org_id" TYPE uuid, ALTER COLUMN "inviter_id" TYPE uuid;
-- Modify "org_member" table
ALTER TABLE "public"."org_member" ALTER COLUMN "id" TYPE uuid, ALTER COLUMN "org_id" TYPE uuid, ALTER COLUMN "user_id" TYPE uuid;
-- Modify "permission" table
ALTER TABLE "public"."permission" ALTER COLUMN "id" TYPE uuid;
-- Modify "referral_code" table
ALTER TABLE "public"."referral_code" ALTER COLUMN "id" TYPE uuid, ALTER COLUMN "user_id" TYPE uuid, ALTER COLUMN "referral_flow_id" TYPE uuid;
-- Modify "referral_flow" table
ALTER TABLE "public"."referral_flow" ALTER COLUMN "id" TYPE uuid;
-- Modify "referral_flow_step" table
ALTER TABLE "public"."referral_flow_step" ALTER COLUMN "id" TYPE uuid, ALTER COLUMN "referral_flow_id" TYPE uuid;
-- Modify "referral_step_completion" table
ALTER TABLE "public"."referral_step_completion" ALTER COLUMN "id" TYPE uuid, ALTER COLUMN "referral_id" TYPE uuid;
-- Modify "referrals" table
ALTER TABLE "public"."referrals" ALTER COLUMN "id" TYPE uuid, ALTER COLUMN "referrer_user_id" TYPE uuid, ALTER COLUMN "referred_user_id" TYPE uuid, ALTER COLUMN "referral_code_id" TYPE uuid, ALTER COLUMN "referral_flow_id" TYPE uuid;
-- Modify "role" table
ALTER TABLE "public"."role" ALTER COLUMN "id" TYPE uuid, ALTER COLUMN "org_id" TYPE uuid;
-- Modify "role_permission" table
ALTER TABLE "public"."role_permission" ALTER COLUMN "role_id" TYPE uuid, ALTER COLUMN "permission_id" TYPE uuid;
-- Modify "session" table
ALTER TABLE "public"."session" ALTER COLUMN "id" TYPE uuid, ALTER COLUMN "user_id" TYPE uuid, ALTER COLUMN "parent_session_id" TYPE uuid;
-- Modify "user" table
ALTER TABLE "public"."user" ALTER COLUMN "id" TYPE uuid;
-- Modify "user_permission_override" table
ALTER TABLE "public"."user_permission_override" ALTER COLUMN "user_id" TYPE uuid, ALTER COLUMN "permission_id" TYPE uuid;
-- Modify "user_role" table
ALTER TABLE "public"."user_role" ALTER COLUMN "user_id" TYPE uuid, ALTER COLUMN "role_id" TYPE uuid;
-- Modify "verification" table
ALTER TABLE "public"."verification" ALTER COLUMN "id" TYPE uuid;
