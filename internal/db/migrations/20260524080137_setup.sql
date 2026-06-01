-- +goose Up
CREATE EXTENSION pg_uuidv7;

---
--- 1. CORE USER MANAGEMENT, ACCESS CONTROLS
---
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
  "updatedAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Creating a registry of roles and permissions and then mapping them together 
-- to create a consolidated ABAC system with optional overrides for particular 
CREATE TABLE IF NOT EXISTS "Permission"(
  "id" UUID PRIMARY KEY DEFAULT uuidv7(),
  "action" TEXT NOT NULL UNIQUE,
  "resource" TEXT NOT NULL,
  "desc" TEXT
);

CREATE TABLE IF NOT EXISTS "Role" (
  "id" UUID PRIMARY KEY DEFAULT uuidv7(),
  "name" TEXT NOT NULL UNIQUE,
  "desc" TEXT,
  "isSystem" BOOLEAN NOT NULL DEFAULT FALSE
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

---
--- 2. ACCOMMODATION AND BOOKINGS
---
CREATE TABLE IF NOT EXISTS "AccommodationLocation" (
  "id" UUID PRIMARY KEY DEFAULT uuidv7(),
  "name" TEXT NOT NULL, -- eg: Savitri Hostel, Guest House
  "address_url" TEXT, -- eg: GoogleMaps URL
  "genderPolicy" TEXT NOT NULL DEFAULT 'MIXED', -- MALE_ONLY, FEMALE_ONLY, MIXED
  "isActive" BOOLEAN NOT NULL DEFAULT TRUE,
  "createdAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updatedAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS "AccommodationRoom" (
  "id" UUID PRIMARY KEY DEFAULT uuidv7(),
  "locationId" UUID NOT NULL REFERENCES "AccommodationLocation"("id") ON DELETE RESTRICT,
  "roomNumber" TEXT NOT NULL, -- eg: A-105 (Block A, 1st Floor, 5th Room)
  "roomType" TEXT NOT NULL, -- eg: 1_SHARING, 2_SHARING, 3_SHARING, 4_SHARING
  "genderRestriction" TEXT NOT NULL DEFAULT 'ANY', -- eg: MALE, FEMALE, ANY
  "capacity" INTEGER NOT NULL DEFAULT 1,
  "currentOccupancy" INTEGER NOT NULL DEFAULT 0,
  "isActive" BOOLEAN NOT NULL DEFAULT TRUE,
  "createdAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updatedAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,

  CONSTRAINT "check_room_capacity" CHECK ("currentOccupancy" <= "capacity"),
  CONSTRAINT "check_positive_occupancy" CHECK ("currentOccupancy" >= 0),

  CONSTRAINT "unique_room_location" UNIQUE("locationId", "roomNumber")
);

CREATE TABLE IF NOT EXISTS "AccommodationStay" (
  "id" UUID PRIMARY KEY DEFAULT uuidv7(),
  "userId" UUID NOT NULL REFERENCES "User"("id") ON DELETE CASCADE,
  "roomId" UUID NOT NULL REFERENCES "AccommodationRoom"("id") ON DELETE RESTRICT,
  "checkInAt" TIMESTAMP WITH TIME ZONE,
  "checkOutAt" TIMESTAMP WITH TIME ZONE,
  "notes" TEXT, -- optional remarks
  "createdAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updatedAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

---
--- 3. SUPPORT TICKET SYSTEM
---
CREATE TABLE IF NOT EXISTS "SupportTicket" (
  "id" UUID PRIMARY KEY DEFAULT uuidv7(),
  "creatorId" UUID NOT NULL REFERENCES "User"("id") ON DELETE CASCADE,
  "assigneeId" UUID NOT NULL REFERENCES "User"("id") ON DELETE CASCADE,
  "title" TEXT NOT NULL,
  "category" TEXT NOT NULL,
  "status" TEXT NOT NULL DEFAULT 'OPEN' -- OPEN, IN_PROGRESS, RESOLVED, CLOSED
);

CREATE TABLE IF NOT EXISTS "TicketAttachment" (
  "id" UUID PRIMARY KEY DEFAULT uuidv7(),
  "ticketId" UUID NOT NULL REFERENCES "SupportTicket"("id") ON DELETE CASCADE,
  "fileName" TEXT NOT NULL,
  "fileType" TEXT NOT NULL,
  "storageKey" TEXT NOT NULL UNIQUE,
  "fileSizeInBytes" BIGINT NOT NULL,
  "uploadedById" UUID NOT NULL REFERENCES "User"("id") ON DELETE CASCADE,
  "createdAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- +goose Down
DROP EXTENSION pg_uuidv7;

DROP TABLE "AccommodationStay";
DROP TABLE "AccommodationRoom";
DROP TABLE "AccommodationLocation";

DROP TABLE "UserRoleAssignment";
DROP TABLE "UserPermissionOverride";
DROP TABLE "RolePermission";
DROP TABLE "Role";
DROP TABLE "Permission";
DROP TABLE "Verification";
DROP TABLE "User";
