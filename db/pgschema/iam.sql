-- atlas:import org.sql

CREATE TABLE "permission" (
  "id" TEXT PRIMARY KEY NOT NULL,
  "resource" TEXT NOT NULL,
  "action" TEXT NOT NULL,
  "description" TEXT,
  "created_at" TIMESTAMP NOT NULL,

  UNIQUE ("resource", "action")
);

CREATE TABLE "role" (
  "id" TEXT PRIMARY KEY NOT NULL,
  "name" TEXT NOT NULL,
  "scope" TEXT NOT NULL, -- possible values: PLATFORM, ORGANIZATION
  "org_id" TEXT,
  "description" TEXT,
  "created_at" TIMESTAMP NOT NULL,

  UNIQUE ("name", "scope"),
  FOREIGN KEY ("org_id") REFERENCES "org"("id") ON DELETE NO ACTION
);

CREATE TABLE "role_permission" (
  "role_id" TEXT NOT NULL,
  "permission_id" TEXT NOT NULL,

  PRIMARY KEY ("role_id", "permission_id"),
  FOREIGN KEY ("role_id") REFERENCES "role"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("permission_id") REFERENCES "permission"("id") ON DELETE NO ACTION
);

CREATE TABLE "user_role" (
  "user_id" TEXT NOT NULL,
  "role_id" TEXT NOT NULL,
  "created_at" TIMESTAMP NOT NULL,

  PRIMARY KEY ("user_id", "role_id"),
  FOREIGN KEY ("user_id") REFERENCES "user"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("role_id") REFERENCES "role"("id") ON DELETE NO ACTION
);

CREATE TABLE "user_permission_override" (
  "user_id" TEXT NOT NULL,
  "permission_id" TEXT NOT NULL,
  "is_allowed" BOOLEAN NOT NULL,
  "created_at" TIMESTAMP NOT NULL,
  "updated_at" TIMESTAMP NOT NULL,

  PRIMARY KEY ("user_id", "permission_id"),

  FOREIGN KEY ("user_id") REFERENCES "user"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("permission_id") REFERENCES "permission"("id") ON DELETE NO ACTION
);
