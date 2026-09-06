-- Create "referral_flow" table
CREATE TABLE "public"."referral_flow" (
  "id" text NOT NULL,
  "name" text NOT NULL,
  "version" integer NOT NULL,
  "is_active" boolean NOT NULL DEFAULT false,
  "created_at" timestamp NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "referral_flow_name_version_key" UNIQUE ("name", "version")
);
-- Modify "user" table
ALTER TABLE "public"."user" DROP COLUMN "role";
-- Create "referral_code" table
CREATE TABLE "public"."referral_code" (
  "id" text NOT NULL,
  "user_id" text NOT NULL,
  "code" text NOT NULL,
  "referral_flow_id" text NOT NULL,
  "created_at" timestamp NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "referral_code_code_key" UNIQUE ("code"),
  CONSTRAINT "referral_code_user_id_key" UNIQUE ("user_id"),
  CONSTRAINT "referral_code_referral_flow_id_fkey" FOREIGN KEY ("referral_flow_id") REFERENCES "public"."referral_flow" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "referral_code_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create "referral_flow_step" table
CREATE TABLE "public"."referral_flow_step" (
  "id" text NOT NULL,
  "referral_flow_id" text NOT NULL,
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
  "id" text NOT NULL,
  "referrer_user_id" text NOT NULL,
  "referred_user_id" text NOT NULL,
  "referral_code_id" text NOT NULL,
  "referral_flow_id" text NOT NULL,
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
  "id" text NOT NULL,
  "referral_id" text NOT NULL,
  "step" text NOT NULL,
  "completion_key" text NOT NULL,
  "metadata" jsonb NULL,
  "completed_at" timestamp NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "referral_step_completion_completion_key_key" UNIQUE ("completion_key"),
  CONSTRAINT "referral_step_completion_referral_id_fkey" FOREIGN KEY ("referral_id") REFERENCES "public"."referrals" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
