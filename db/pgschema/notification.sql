-- atlas:import auth.sql
-- Already created by 20261005172058_add_notification.sql. Kept here so later
-- schema diffs do not drop it.

CREATE TABLE "notification" (
  "id" UUID PRIMARY KEY NOT NULL,
  "channel" TEXT NOT NULL DEFAULT 'email',
  "recipient" TEXT NOT NULL,
  "subject" TEXT NOT NULL,
  "body" TEXT NOT NULL,
  "status" TEXT NOT NULL DEFAULT 'PENDING',
  "error" TEXT,
  "created_by" UUID,
  "sent_at" TIMESTAMP,
  "created_at" TIMESTAMP NOT NULL DEFAULT now(),
  "updated_at" TIMESTAMP NOT NULL DEFAULT now(),

  FOREIGN KEY ("created_by") REFERENCES "user"("id") ON DELETE SET NULL,
  CONSTRAINT "notification_channel_check" CHECK ("channel" = 'email'),
  CONSTRAINT "notification_status_check" CHECK ("status" IN ('PENDING', 'SENT', 'FAILED'))
);

CREATE INDEX "notification__created_at__idx"
  ON "notification" ("created_at" DESC);
CREATE INDEX "notification__recipient__idx"
  ON "notification" ("recipient");
CREATE INDEX "notification__status__created_at__idx"
  ON "notification" ("status", "created_at" DESC);
