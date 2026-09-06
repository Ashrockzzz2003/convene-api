CREATE TABLE "org" (
  "id" TEXT PRIMARY KEY NOT NULL,
  "name" TEXT NOT NULL,
  "slug" TEXT NOT NULL UNIQUE,
  "logo" TEXT,
  "metadata" JSONB,
  "created_at" TIMESTAMP NOT NULL
);

CREATE TABLE "org_member" (
  "id" text PRIMARY KEY NOT NULL,
  "org_id" text NOT NULL,
  "user_id" text NOT NULL,
  "created_at" timestamp NOT NULL,

  FOREIGN KEY ("org_id") REFERENCES "org"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("user_id") REFERENCES "user"("id") ON DELETE NO ACTION
);
CREATE INDEX "org_member__org_id__idx" ON "org_member"("org_id");
-- This above index effective does this: 
-- CREATE INDEX "org_member__org_id__idx" ON "org_member" USING BTREE ("org_id" ASC NULLS LAST);

CREATE TABLE "org_invite" (
  "id" text PRIMARY KEY NOT NULL,
  "org_id" text NOT NULL,
  "email" text NOT NULL,
  "role" text,
  "status" text DEFAULT 'pending' NOT NULL,
  "expires_at" timestamp NOT NULL,
  "created_at" timestamp NOT NULL,
  "inviter_id" text NOT NULL,

  FOREIGN KEY ("org_id") REFERENCES "org"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("inviter_id") REFERENCES "user"("id") ON DELETE NO ACTION
);
