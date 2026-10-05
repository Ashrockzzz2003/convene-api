-- Create "notification" table
CREATE TABLE "public"."notification" (
  "id" uuid NOT NULL,
  "channel" text NOT NULL DEFAULT 'email',
  "recipient" text NOT NULL,
  "subject" text NOT NULL,
  "body" text NOT NULL,
  "status" text NOT NULL DEFAULT 'PENDING',
  "error" text NULL,
  "created_by" uuid NULL,
  "sent_at" timestamp NULL,
  "created_at" timestamp NOT NULL DEFAULT now(),
  "updated_at" timestamp NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "notification_created_by_fkey" FOREIGN KEY ("created_by") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE SET NULL,
  CONSTRAINT "notification_channel_check" CHECK (channel = 'email'::text),
  CONSTRAINT "notification_status_check" CHECK (status = ANY (ARRAY['PENDING'::text, 'SENT'::text, 'FAILED'::text]))
);
-- Create index "notification__created_at__idx" to table: "notification"
CREATE INDEX "notification__created_at__idx" ON "public"."notification" ("created_at" DESC);
-- Create index "notification__recipient__idx" to table: "notification"
CREATE INDEX "notification__recipient__idx" ON "public"."notification" ("recipient");
-- Create index "notification__status__created_at__idx" to table: "notification"
CREATE INDEX "notification__status__created_at__idx" ON "public"."notification" ("status", "created_at" DESC);
