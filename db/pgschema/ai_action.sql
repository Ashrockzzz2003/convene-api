-- atlas:import auth.sql

-- AI-proposed write actions with strict human-in-the-loop (HITL) approval.
-- Rows are retained permanently as an audit log of AI-assisted writes,
-- including the conversation context_link.

CREATE TABLE "ai_action" (
  "id" UUID PRIMARY KEY NOT NULL,
  "tool_name" TEXT NOT NULL,
  "http_method" TEXT NOT NULL,
  "request_path" TEXT NOT NULL,
  "request_query" JSONB NOT NULL DEFAULT '{}',
  "request_body" JSONB,
  "body_sha256" TEXT NOT NULL DEFAULT '',
  "destructive" BOOLEAN NOT NULL DEFAULT FALSE,
  "summary" TEXT NOT NULL,
  "context_link" TEXT NOT NULL DEFAULT '',
  "status" TEXT NOT NULL,
  "proposer_user_id" UUID NOT NULL,
  "decided_by_user_id" UUID,
  "decision_note" TEXT,
  "decided_at" TIMESTAMP,
  "expires_at" TIMESTAMP NOT NULL,
  "executed_status_code" INTEGER,
  "executed_response_body" TEXT,
  "executed_at" TIMESTAMP,
  "created_at" TIMESTAMP NOT NULL DEFAULT now(),

  FOREIGN KEY ("proposer_user_id") REFERENCES "user"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("decided_by_user_id") REFERENCES "user"("id") ON DELETE NO ACTION,
  CONSTRAINT "ai_action_method_check" CHECK ("http_method" IN (
    'POST', 'PATCH', 'PUT', 'DELETE'
  )),
  CONSTRAINT "ai_action_status_check" CHECK ("status" IN (
    'PENDING', 'EXECUTING', 'EXECUTED', 'FAILED', 'REJECTED', 'EXPIRED', 'CANCELLED'
  ))
);

CREATE INDEX "ai_action__proposer_created__idx"
  ON "ai_action" ("proposer_user_id", "created_at" DESC);

CREATE INDEX "ai_action__status_expires__idx"
  ON "ai_action" ("status", "expires_at");

CREATE INDEX "ai_action__tool_created__idx"
  ON "ai_action" ("tool_name", "created_at" DESC);

-- Chat attachments dumped from the agent turn (bytes live in object storage).
CREATE TABLE "agent_upload" (
  "id" UUID PRIMARY KEY NOT NULL,
  "uploaded_by" UUID NOT NULL,
  "thread_id" TEXT NOT NULL,
  "original_name" TEXT NOT NULL,
  "content_type" TEXT NOT NULL,
  "storage_key" TEXT NOT NULL,
  "size_bytes" BIGINT NOT NULL,
  "created_at" TIMESTAMP NOT NULL,

  FOREIGN KEY ("uploaded_by") REFERENCES "user"("id") ON DELETE NO ACTION,
  CONSTRAINT "agent_upload__uploader_thread_name__key"
    UNIQUE ("uploaded_by", "thread_id", "original_name")
);

CREATE INDEX "agent_upload__uploaded_by__thread_id__idx"
  ON "agent_upload" ("uploaded_by", "thread_id");

CREATE INDEX "agent_upload__uploaded_by__original_name__idx"
  ON "agent_upload" ("uploaded_by", "original_name");
