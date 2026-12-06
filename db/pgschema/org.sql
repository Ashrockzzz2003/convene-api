-- atlas:import auth.sql

CREATE TABLE "org" (
  "id" UUID PRIMARY KEY NOT NULL,
  "name" TEXT NOT NULL,
  "slug" TEXT NOT NULL UNIQUE,
  "logo" TEXT,
  "metadata" JSONB,
  "state" TEXT NOT NULL DEFAULT 'draft',
  "created_at" TIMESTAMP NOT NULL,
  "updated_at" TIMESTAMP NOT NULL DEFAULT now()
);

CREATE TABLE "org_state_history" (
  "id" UUID PRIMARY KEY NOT NULL,
  "org_id" UUID NOT NULL,
  "state" TEXT NOT NULL,
  "changed_at" TIMESTAMP NOT NULL,
  "changed_by" UUID,
  "reason" TEXT,

  FOREIGN KEY ("org_id") REFERENCES "org"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("changed_by") REFERENCES "user"("id") ON DELETE SET NULL
);
CREATE INDEX "org_state_history__org_id__changed_at__idx"
  ON "org_state_history"("org_id", "changed_at");

CREATE TABLE "org_member" (
  "id" UUID PRIMARY KEY NOT NULL,
  "org_id" UUID NOT NULL,
  "user_id" UUID NOT NULL,
  "state" TEXT NOT NULL DEFAULT 'active',
  "created_at" TIMESTAMP NOT NULL,
  "updated_at" TIMESTAMP NOT NULL DEFAULT now(),

  UNIQUE ("org_id", "user_id"),
  FOREIGN KEY ("org_id") REFERENCES "org"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("user_id") REFERENCES "user"("id") ON DELETE NO ACTION
);
CREATE INDEX "org_member__org_id__idx" ON "org_member"("org_id");

CREATE TABLE "org_member_state_history" (
  "id" UUID PRIMARY KEY NOT NULL,
  "org_member_id" UUID NOT NULL,
  "state" TEXT NOT NULL,
  "changed_at" TIMESTAMP NOT NULL,
  "changed_by" UUID,
  "reason" TEXT,

  FOREIGN KEY ("org_member_id") REFERENCES "org_member"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("changed_by") REFERENCES "user"("id") ON DELETE SET NULL
);
CREATE INDEX "org_member_state_history__org_member_id__changed_at__idx"
  ON "org_member_state_history"("org_member_id", "changed_at");

CREATE TABLE "org_invite" (
  "id" UUID PRIMARY KEY NOT NULL,
  "org_id" UUID NOT NULL,
  "email_normalized" TEXT NOT NULL,
  "role" TEXT,
  "state" TEXT NOT NULL DEFAULT 'pending',
  "expires_at" TIMESTAMP NOT NULL,
  "accepted_at" TIMESTAMP,
  "created_at" TIMESTAMP NOT NULL,
  "updated_at" TIMESTAMP NOT NULL DEFAULT now(),
  "inviter_id" UUID NOT NULL,

  FOREIGN KEY ("org_id") REFERENCES "org"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("inviter_id") REFERENCES "user"("id") ON DELETE NO ACTION
);
CREATE UNIQUE INDEX "org_invite__org_id__email_normalized__pending__key"
  ON "org_invite"("org_id", "email_normalized")
  WHERE "state" = 'pending';

CREATE TABLE "org_head" (
  "org_id" UUID PRIMARY KEY NOT NULL,
  "org_member_id" UUID NOT NULL UNIQUE,
  "appointed_at" TIMESTAMP NOT NULL,
  "appointed_by" UUID,

  FOREIGN KEY ("org_id") REFERENCES "org"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("org_member_id") REFERENCES "org_member"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("appointed_by") REFERENCES "user"("id") ON DELETE SET NULL
);
