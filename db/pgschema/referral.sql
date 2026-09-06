CREATE TABLE "referral_flow" (
  "id" TEXT PRIMARY KEY NOT NULL,
  "name" TEXT NOT NULL,
  "version" INTEGER NOT NULL,
  "is_active" BOOLEAN DEFAULT FALSE NOT NULL,
  "created_at" TIMESTAMP NOT NULL,

  UNIQUE("name", "version")
);

CREATE TABLE "referral_flow_step" (
  "id" TEXT PRIMARY KEY NOT NULL,
  "referral_flow_id" TEXT NOT NULL,
  "requirement" TEXT NOT NULL,
  "sequence" INTEGER NOT NULL,
  "created_at" TIMESTAMP NOT NULL,

  UNIQUE("referral_flow_id", "requirement"),
  UNIQUE("referral_flow_id", "sequence"),

  FOREIGN KEY ("referral_flow_id") REFERENCES "referral_flow"("id") ON DELETE NO ACTION
);

CREATE TABLE "referral_code" (
  "id" TEXT PRIMARY KEY NOT NULL,
  "user_id" TEXT NOT NULL UNIQUE,
  "code" TEXT NOT NULL UNIQUE,
  "referral_flow_id" TEXT NOT NULL,
  "created_at" timestamp DEFAULT now() NOT NULL,

  FOREIGN KEY ("user_id") REFERENCES "user"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("referral_flow_id") REFERENCES "referral_flow"("id") ON DELETE NO ACTION
);

CREATE TABLE "referrals" (
  "id" TEXT PRIMARY KEY NOT NULL,
  "referrer_user_id" TEXT NOT NULL,
  "referred_user_id" TEXT NOT NULL UNIQUE,
  "referral_code_id" TEXT NOT NULL,
  "referral_flow_id" TEXT NOT NULL,
  "status" TEXT DEFAULT 'pending' NOT NULL,
  "completed_at" TIMESTAMP,
  "created_at" TIMESTAMP DEFAULT now() NOT NULL,

  FOREIGN KEY ("referrer_user_id") REFERENCES "user"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("referred_user_id") REFERENCES "user"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("referral_code_id") REFERENCES "referral_code"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("referral_flow_id") REFERENCES "referral_flow"("id") ON DELETE NO ACTION
);
CREATE INDEX "referrals__referrer_user_id__idx" ON "referrals" ("referrer_user_id");
CREATE INDEX "referrals__referred_user_id__idx" ON "referrals" ("referred_user_id");
CREATE INDEX "referrals__referral_flow_id__idx" ON "referrals" ("referral_flow_id");

CREATE TABLE "referral_step_completion" (
  "id" TEXT PRIMARY KEY NOT NULL,
  "referral_id" TEXT NOT NULL,
  "step" TEXT NOT NULL,
  "completion_key" TEXT NOT NULL UNIQUE,
  "metadata" JSONB,
  "completed_at" TIMESTAMP DEFAULT now() NOT NULL,
  FOREIGN KEY ("referral_id") REFERENCES "public"."referrals" ("id") ON DELETE NO ACTION
);
