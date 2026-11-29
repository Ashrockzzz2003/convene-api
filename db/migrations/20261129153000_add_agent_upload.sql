-- Create "agent_upload" table
CREATE TABLE "public"."agent_upload" (
  "id" uuid NOT NULL,
  "uploaded_by" uuid NOT NULL,
  "thread_id" text NOT NULL,
  "original_name" text NOT NULL,
  "content_type" text NOT NULL,
  "storage_key" text NOT NULL,
  "size_bytes" bigint NOT NULL,
  "created_at" timestamp NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "agent_upload__uploader_thread_name__key" UNIQUE ("uploaded_by", "thread_id", "original_name"),
  CONSTRAINT "agent_upload_uploaded_by_fkey" FOREIGN KEY ("uploaded_by") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create index "agent_upload__uploaded_by__thread_id__idx" to table: "agent_upload"
CREATE INDEX "agent_upload__uploaded_by__thread_id__idx" ON "public"."agent_upload" ("uploaded_by", "thread_id");
-- Create index "agent_upload__uploaded_by__original_name__idx" to table: "agent_upload"
CREATE INDEX "agent_upload__uploaded_by__original_name__idx" ON "public"."agent_upload" ("uploaded_by", "original_name");
