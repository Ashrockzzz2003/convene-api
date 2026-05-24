-- +goose Up
CREATE EXTENSION pg_uuidv7;

-- 1. CORE USER MANAGEMENT, ACCESS CONTROLS
CREATE TABLE IF NOT EXISTS "User"(
  "id" UUID PRIMARY KEY DEFAULT uuidv7(),
  "name" TEXT NOT NULL,
  "email" TEXT UNIQUE NOT NULL,
  "emailVerified" BOOLEAN NOT NULL,
  "isActive" BOOLEAN NOT NULL DEFAULT TRUE,
  "phone" TEXT NOT NULL,
  "department" TEXT,
  "orgName" TEXT NOT NULL,
  "isMale" BOOLEAN NOT NULL DEFAULT TRUE,
  "passwordHash" TEXT,
  "createdAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updatedAt" TIMESTAMP WITH TIME ZONE NOT NULL
);

CREATE TABLE IF NOT EXISTS "Verification" (
  "id" UUID PRIMARY KEY DEFAULT uuidv7(),
  "otp" TEXT NOT NULL,
  "expiresAt" TIMESTAMP WITH TIME ZONE NOT NULL,
  "createdAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updatedAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
);

-- Creating a registry of roles and permissions and then mapping them together 
-- to create a consolidated ABAC system with optional overrides for particular 
CREATE TABLE IF NOT EXISTS "Permission"(
  "id" UUID PRIMARY KEY DEFAULT uuidv7(),
  "action" TEXT NOT NULL UNIQUE,
  "resource" TEXT NOT NULL,
  "desc" TEXT,
);

CREATE TABLE IF NOT EXISTS "Role" (
  "id" UUID PRIMARY KEY DEFAULT uuidv7(),
  "name" TEXT NOT NULL UNIQUE,
  "desc" TEXT,
  "isSystem" BOOLEAN NOT NULL DEFAULT FALSE,
);

CREATE TABLE IF NOT EXISTS "RolePermission" (
  "roleId" UUID NOT NULL REFERENCES "Role"("id") ON DELETE CASCADE,
  "permissionId" UUID NOT NULL REFERENCES "Permission"("id") ON DELETE CASCADE,

  PRIMARY KEY("roleId", "permissionId")
);

CREATE TABLE IF NOT EXISTS "UserPermissionOverride" (
  "id" UUID PRIMARY KEY DEFAULT uuidv7(),
  "userId" UUID NOT NULL REFERENCES "User"("id") ON DELETE CASCADE,
  "permissionId" UUID NOT NULL REFERENCES "Permission"("id") ON DELETE CASCADE,
  "isAllowed" BOOLEAN NOT NULL DEFAULT FALSE, -- Grant and Revoke System
  "createdAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updatedAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,

  -- Prevent duplicate override rules for the exact same permissoin
  CONSTRAINT "unique_user_permission_override_ctx"
  UNIQUE NULLS NOT DISTINCT ("userId", "permissionId")
);

CREATE TABLE IF NOT EXISTS "UserRoleAssignment" (
  "userId" UUID NOT NULL REFERENCES "User"("id") ON DELETE CASCADE,
  "roleId" UUID NOT NULL REFERENCES "Role"("id") ON DELETE CASCADE,
  "assignedAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,

  PRIMARY KEY ("userId", "roleId")
);
CREATE INDEX "idx_user_role_assignment_userid" ON "UserRoleAssignment"("userId");

-- +goose Down
DROP EXTENSION pg_uuidv7;

DROP TABLE "UserPermissionOverride";
DROP TABLE "RolePermission";
DROP TABLE "Role";
DROP TABLE "Permission";
DROP TABLE "Verification";
DROP TABLE "User";
