-- Create "ai_action" table
CREATE TABLE "public"."ai_action" (
  "id" uuid NOT NULL,
  "tool_name" text NOT NULL,
  "http_method" text NOT NULL,
  "request_path" text NOT NULL,
  "request_query" jsonb NOT NULL DEFAULT '{}',
  "request_body" jsonb NULL,
  "body_sha256" text NOT NULL DEFAULT '',
  "destructive" boolean NOT NULL DEFAULT false,
  "summary" text NOT NULL,
  "context_link" text NOT NULL DEFAULT '',
  "status" text NOT NULL,
  "proposer_user_id" uuid NOT NULL,
  "decided_by_user_id" uuid NULL,
  "decision_note" text NULL,
  "decided_at" timestamp NULL,
  "expires_at" timestamp NOT NULL,
  "executed_status_code" integer NULL,
  "executed_response_body" text NULL,
  "executed_at" timestamp NULL,
  "created_at" timestamp NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "ai_action_decided_by_user_id_fkey" FOREIGN KEY ("decided_by_user_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "ai_action_proposer_user_id_fkey" FOREIGN KEY ("proposer_user_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "ai_action_method_check" CHECK (http_method = ANY (ARRAY['POST'::text, 'PATCH'::text, 'PUT'::text, 'DELETE'::text])),
  CONSTRAINT "ai_action_status_check" CHECK (status = ANY (ARRAY['PENDING'::text, 'EXECUTING'::text, 'EXECUTED'::text, 'FAILED'::text, 'REJECTED'::text, 'EXPIRED'::text, 'CANCELLED'::text]))
);
-- Create index "ai_action__proposer_created__idx" to table: "ai_action"
CREATE INDEX "ai_action__proposer_created__idx" ON "public"."ai_action" ("proposer_user_id", "created_at" DESC);
-- Create index "ai_action__status_expires__idx" to table: "ai_action"
CREATE INDEX "ai_action__status_expires__idx" ON "public"."ai_action" ("status", "expires_at");
-- Create index "ai_action__tool_created__idx" to table: "ai_action"
CREATE INDEX "ai_action__tool_created__idx" ON "public"."ai_action" ("tool_name", "created_at" DESC);
