-- Modify "session" table
ALTER TABLE "public"."session" ADD COLUMN "idle_expires_at" timestamp NOT NULL, ADD COLUMN "last_seen_at" timestamp NOT NULL, ADD COLUMN "revoked_at" timestamp NULL, ADD COLUMN "revocation_reason" text NULL;
-- Create "idempotency_record" table
CREATE TABLE "public"."idempotency_record" (
  "id" uuid NOT NULL,
  "actor_user_id" uuid NULL,
  "operation" text NOT NULL,
  "idempotency_key_hash" text NOT NULL,
  "request_payload_hash" text NOT NULL,
  "completed_at" timestamp NULL,
  "expires_at" timestamp NOT NULL,
  "created_at" timestamp NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "idempotency_record_operation_idempotency_key_hash_key" UNIQUE ("operation", "idempotency_key_hash"),
  CONSTRAINT "idempotency_record_actor_user_id_fkey" FOREIGN KEY ("actor_user_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE SET NULL
);
-- Create index "idempotency_record__actor_user_id__idx" to table: "idempotency_record"
CREATE INDEX "idempotency_record__actor_user_id__idx" ON "public"."idempotency_record" ("actor_user_id");
-- Drop index "verification__identifier__idx" from table: "verification"
DROP INDEX "public"."verification__identifier__idx";
-- Modify "verification" table
ALTER TABLE "public"."verification" ADD COLUMN "user_id" uuid NOT NULL, ADD COLUMN "email_normalized" text NOT NULL, ADD COLUMN "purpose" text NOT NULL, ADD COLUMN "consumed_at" timestamp NULL, ADD COLUMN "invalidated_at" timestamp NULL, ADD COLUMN "invalidation_reason" text NULL, ADD CONSTRAINT "verification_value_key" UNIQUE ("value"), ADD CONSTRAINT "verification_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE CASCADE;
-- Create index "verification__user_id__purpose__idx" to table: "verification"
CREATE INDEX "verification__user_id__purpose__idx" ON "public"."verification" ("user_id", "purpose");
