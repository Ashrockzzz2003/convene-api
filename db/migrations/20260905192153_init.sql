-- Create "user" table
CREATE TABLE "public"."user" (
  "id" text NOT NULL,
  "name" text NOT NULL,
  "email" text NOT NULL,
  "email_verified" boolean NOT NULL DEFAULT false,
  "image" text NULL,
  "created_at" timestamp NOT NULL DEFAULT now(),
  "updated_at" timestamp NOT NULL DEFAULT now(),
  "role" text NULL,
  "banned" boolean NULL DEFAULT false,
  "ban_reason" text NULL,
  "ban_expires" timestamp NULL,
  PRIMARY KEY ("id")
);
-- Create "verification" table
CREATE TABLE "public"."verification" (
  "id" text NOT NULL,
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
  "id" text NOT NULL,
  "user_id" text NOT NULL,
  "issuer" text NOT NULL,
  "account_id" text NOT NULL,
  "provider_id" text NOT NULL,
  "access_token" text NULL,
  "refresh_token" text NULL,
  "access_token_expires_at" timestamptz NULL,
  "refresh_token_expires_at" timestamptz NULL,
  "scope" text NULL,
  "id_token" text NULL,
  "password" text NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "auth_identity_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "auth_identity__user_id__idx" to table: "auth_identity"
CREATE INDEX "auth_identity__user_id__idx" ON "public"."auth_identity" ("user_id");
-- Create "session" table
CREATE TABLE "public"."session" (
  "id" text NOT NULL,
  "user_id" text NOT NULL,
  "identifier" text NOT NULL,
  "token" text NOT NULL,
  "ip_address" text NULL,
  "user_address" text NULL,
  "impersonated_by" text NULL,
  "expires_at" timestamp NOT NULL,
  "created_at" timestamp NOT NULL DEFAULT now(),
  "updated_at" timestamp NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "session_token_key" UNIQUE ("token"),
  CONSTRAINT "session_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "session__user_id__idx" to table: "session"
CREATE INDEX "session__user_id__idx" ON "public"."session" ("user_id");
