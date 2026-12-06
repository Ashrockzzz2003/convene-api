-- atlas:import org.sql

CREATE TABLE "permission" (
  "id" UUID PRIMARY KEY NOT NULL,
  "resource" TEXT NOT NULL,
  "action" TEXT NOT NULL,
  "description" TEXT,
  "created_at" TIMESTAMP NOT NULL,

  UNIQUE ("resource", "action")
);

CREATE TABLE "role" (
  "id" UUID PRIMARY KEY NOT NULL,
  "name" TEXT NOT NULL,
  "scope" TEXT NOT NULL, -- possible values: PLATFORM, ORGANIZATION
  "org_id" UUID,
  "description" TEXT,
  "created_at" TIMESTAMP NOT NULL,

  UNIQUE ("name", "scope"),
  FOREIGN KEY ("org_id") REFERENCES "org"("id") ON DELETE NO ACTION
);

CREATE TABLE "role_permission" (
  "role_id" UUID NOT NULL,
  "permission_id" UUID NOT NULL,

  PRIMARY KEY ("role_id", "permission_id"),
  FOREIGN KEY ("role_id") REFERENCES "role"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("permission_id") REFERENCES "permission"("id") ON DELETE NO ACTION
);

CREATE TABLE "legacy_user_role" (
  "user_id" UUID NOT NULL,
  "role_id" UUID NOT NULL,
  "created_at" TIMESTAMP NOT NULL,

  PRIMARY KEY ("user_id", "role_id"),
  FOREIGN KEY ("user_id") REFERENCES "user"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("role_id") REFERENCES "role"("id") ON DELETE NO ACTION
);

CREATE TABLE "legacy_user_permission_override" (
  "user_id" UUID NOT NULL,
  "permission_id" UUID NOT NULL,
  "is_allowed" BOOLEAN NOT NULL,
  "created_at" TIMESTAMP NOT NULL,
  "updated_at" TIMESTAMP NOT NULL,

  PRIMARY KEY ("user_id", "permission_id"),

  FOREIGN KEY ("user_id") REFERENCES "user"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("permission_id") REFERENCES "permission"("id") ON DELETE NO ACTION
);

CREATE TABLE "org_member_role" (
  "org_member_id" UUID PRIMARY KEY NOT NULL,
  "role_id" UUID NOT NULL,
  "created_at" TIMESTAMP NOT NULL,

  FOREIGN KEY ("org_member_id") REFERENCES "org_member"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("role_id") REFERENCES "role"("id") ON DELETE NO ACTION
);
