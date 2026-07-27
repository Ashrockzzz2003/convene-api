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
  "updatedAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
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
  "roleId" UUID NOT NULL REFERENCES "Role"("id") ON DELETE RESTRICT,
  "permissionId" UUID NOT NULL REFERENCES "Permission"("id") ON DELETE RESTRICT,

  PRIMARY KEY("roleId", "permissionId")
);

CREATE TABLE IF NOT EXISTS "UserPermissionOverride" (
  "id" UUID PRIMARY KEY DEFAULT uuidv7(),
  "userId" UUID NOT NULL REFERENCES "User"("id") ON DELETE RESTRICT,
  "permissionId" UUID NOT NULL REFERENCES "Permission"("id") ON DELETE RESTRICT,
  "isAllowed" BOOLEAN NOT NULL DEFAULT FALSE, -- Grant and Revoke System
  "createdAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updatedAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,

  -- Prevent duplicate override rules for the exact same permissoin
  CONSTRAINT "unique_user_permission_override_ctx"
  UNIQUE NULLS NOT DISTINCT ("userId", "permissionId")
);

CREATE TABLE IF NOT EXISTS "UserRoleAssignment" (
  "userId" UUID NOT NULL REFERENCES "User"("id") ON DELETE RESTRICT,
  "roleId" UUID NOT NULL REFERENCES "Role"("id") ON DELETE RESTRICT,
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
  "userId" UUID NOT NULL REFERENCES "User"("id") ON DELETE RESTRICT,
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
  "creatorId" UUID NOT NULL REFERENCES "User"("id") ON DELETE RESTRICT,
  "assigneeId" UUID NOT NULL REFERENCES "User"("id") ON DELETE RESTRICT,
  "title" TEXT NOT NULL,
  "category" TEXT NOT NULL,
  "status" TEXT NOT NULL DEFAULT 'OPEN' -- OPEN, IN_PROGRESS, RESOLVED, CLOSED
);

CREATE TABLE IF NOT EXISTS "TicketAttachment" (
  "id" UUID PRIMARY KEY DEFAULT uuidv7(),
  "ticketId" UUID NOT NULL REFERENCES "SupportTicket"("id") ON DELETE RESTRICT,
  "fileName" TEXT NOT NULL,
  "fileType" TEXT NOT NULL,
  "storageKey" TEXT,
  "fileSizeInBytes" BIGINT NOT NULL,
  "uploadedById" UUID NOT NULL REFERENCES "User"("id") ON DELETE RESTRICT,
  "createdAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

---
--- 4. POSTER APPROVING AUTHORITY
---
CREATE TABLE IF NOT EXISTS "Poster" (
  "id" UUID PRIMARY KEY DEFAULT uuidv7(),
  "creatorId" UUID NOT NULL REFERENCES "User"("id") ON DELETE RESTRICT,
  "parentId" UUID REFERENCES "Poster"("id") ON DELETE SET NULL,
  "fileName" TEXT NOT NULL,
  "fileType" TEXT NOT NULL,
  "storageKey" TEXT,
  "fileSizeInBytes" BIGINT NOT NULL,
  "version" INTEGER NOT NULL DEFAULT 1,
  "isHidden" BOOLEAN NOT NULL DEFAULT TRUE,
  "createdAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updatedAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS "idx_poster_creatorId" ON "Poster"("creatorId");
CREATE INDEX IF NOT EXISTS "idx_poster_parentId" ON "Poster"("parentId");

CREATE TABLE IF NOT EXISTS "PosterApproval" (
  "id" UUID PRIMARY KEY DEFAULT uuidv7(),
  "approverId" UUID NOT NULL REFERENCES "User"("id") ON DELETE RESTRICT,
  "posterId" UUID NOT NULL REFERENCES "Poster"("id") ON DELETE RESTRICT,
  "isApproved" BOOLEAN NOT NULL DEFAULT FALSE,
  "createdAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "approvedAt" TIMESTAMP WITH TIME ZONE
);
CREATE INDEX IF NOT EXISTS "idx_posterApproval_approverId" ON "PosterApproval"("approverId");
CREATE INDEX IF NOT EXISTS "idx_posterApproval_posterId" ON "PosterApproval"("posterId");

CREATE TABLE IF NOT EXISTS "PosterComment" (
  "id" UUID PRIMARY KEY DEFAULT uuidv7(),
  "posterId" UUID NOT NULL REFERENCES "Poster"("id") ON DELETE RESTRICT,
  "commenterId" UUID NOT NULL REFERENCES "User"("id") ON DELETE RESTRICT,
  "comment" TEXT,
  "createdAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updatedAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "deletedAt" TIMESTAMP WITH TIME ZONE
);
CREATE INDEX IF NOT EXISTS "idx_posterComment_posterId" ON "PosterComment"("posterId");
CREATE INDEX IF NOT EXISTS "idx_posterComment_commenterId" ON "PosterComment"("commenterId");

---
--- 5. VENUE
---
CREATE TABLE IF NOT EXISTS "Venue" (
  "id" UUID PRIMARY KEY DEFAULT uuidv7(),
  "name" TEXT NOT NULL,
  "description" TEXT,
  "venueType" TEXT,
  "meta" JSONB,
  "isHidden" BOOLEAN NOT NULL DEFAULT TRUE,
  "createdAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updatedAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS "Event" (
  "id" UUID PRIMARY KEY DEFAULT uuidv7(),
  "name" TEXT NOT NULL,
  "blurb" TEXT,
  "description" TEXT,
  "posterUrl" TEXT,
  "pricingEnabled" BOOLEAN DEFAULT FALSE,
  "totalSeats" INTEGER NOT NULL,
  "seatsFilled" INTEGER NOT NULL DEFAULT 0,
  "createdAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updatedAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS "EventVenue" (
  "id" UUID PRIMARY KEY DEFAULT uuidv7(),
  "eventId" UUID NOT NULL REFERENCES "Event"("id") ON DELETE RESTRICT,
  "venueId" UUID NOT NULL REFERENCES "Venue"("id") ON DELETE RESTRICT
);

CREATE TABLE IF NOT EXISTS "EventPricing" (
  "id" UUID PRIMARY KEY DEFAULT uuidv7(),
  "eventId" UUID NOT NULL REFERENCES "Event"("id") ON DELETE RESTRICT,
  "name" TEXT NOT NULL,
  "price" INTEGER NOT NULL DEFAULT 0,
  "isActive" BOOLEAN NOT NULL DEFAULT TRUE,
  "createdAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updatedAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS "EventAdHocEntry" (
  "id" UUID PRIMARY KEY DEFAULT uuidv7(),
  "eventId" UUID NOT NULL REFERENCES "Event"("id") ON DELETE RESTRICT,
  "createdBy" UUID NOT NULL REFERENCES "User"("id") ON DELETE RESTRICT,
  "userId" UUID REFERENCES "User"("id") ON DELETE SET NULL,
  "name" TEXT NOT NULL,
  "email" TEXT,
  "phone" TEXT,
  "note" TEXT,
  "meta" JSONB,
  "createdAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updatedAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

---
--- 6. FINANCE, PROCUREMENT AND BILL
---
CREATE TABLE IF NOT EXISTS "Procurement"(
  "id" UUID PRIMARY KEY DEFAULT uuidv7(),
  "requestedBy" UUID NOT NULL REFERENCES "User"("id") ON DELETE RESTRICT,
  "title" TEXT,
  "description" TEXT,
  "selfApproved" BOOLEAN DEFAULT FALSE,
  "venueId" UUID REFERENCES "Venue"("id") ON DELETE RESTRICT,
  "eventId" UUID REFERENCES "Event"("id") ON DELETE RESTRICT,
  "createdAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updatedAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS "idx_Procurement_venueId" ON "Procurement"("venueId");
CREATE INDEX IF NOT EXISTS "idx_Procurement_eventId" ON "Procurement"("eventId");

CREATE TABLE IF NOT EXISTS "ProcurementApproval"(
  "id" UUID PRIMARY KEY DEFAULT uuidv7(),
  "procurementId" UUID NOT NULL REFERENCES "Procurement"("id") ON DELETE RESTRICT,
  "approverId" UUID NOT NULL REFERENCES "User"("id") ON DELETE RESTRICT,
  "isApproved" BOOLEAN NOT NULL DEFAULT FALSE,
  "approvedAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS "idx_procurementApproval_procurementId" ON "ProcurementApproval"("procurementId");

CREATE TABLE IF NOT EXISTS "FinanceLedger" (
  "id" UUID PRIMARY KEY DEFAULT uuidv7(),
  "createdBy" UUID NOT NULL REFERENCES "User"("id") ON DELETE RESTRICT,
  "amount" INTEGER NOT NULL,
  "reason" TEXT,
  "purchaseType" TEXT NOT NULL,
  "isApproved" BOOLEAN NOT NULL DEFAULT FALSE,
  "createdAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updatedAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS "idx_FinanceLedger_createdBy" ON "FinanceLedger"("createdBy");

CREATE TABLE IF NOT EXISTS "FinanceApproval" (
  "id" UUID PRIMARY KEY DEFAULT uuidv7(),
  "approverId" UUID NOT NULL REFERENCES "User"("id") ON DELETE RESTRICT,
  "financeLedgerId" UUID NOT NULL REFERENCES "FinanceLedger"("id") ON DELETE RESTRICT,
  "isApproved" BOOLEAN NOT NULL DEFAULT FALSE,
  "approvedAt" TIMESTAMP WITH TIME ZONE
);
CREATE INDEX IF NOT EXISTS "idx_financeApproval_approverId" ON "FinanceApproval"("approverId");
CREATE INDEX IF NOT EXISTS "idx_financeApproval_financeLedgerId" ON "FinanceApproval"("financeLedgerId");

CREATE TABLE IF NOT EXISTS "ProcurementFinanceLedgerMapping" (
  "id" UUID PRIMARY KEY DEFAULT uuidv7(),
  "procurementId" UUID NOT NULL REFERENCES "Procurement"("id") ON DELETE RESTRICT,
  "financeLedgerId" UUID NOT NULL REFERENCES "FinanceLedger"("id") ON DELETE RESTRICT,

  CONSTRAINT "uq_procurementFinanceLedgerMapping_procurementId_financeLedgerId" UNIQUE("procurementId", "financeLedgerId")
  -- The above index is a composite index. Due to this, we essentially get the 
  -- benefit of querying either:
  -- 1. procurementId ONLY
  -- 2. procurementId && financeLedgerId
  --
  -- However, we do not get the benefit of querying financeLedgerId via the 
  -- index so we are still keeping that index
);
CREATE INDEX IF NOT EXISTS "idx_procurementFinanceLedgerMapping_financeLedgerId" ON "ProcurementFinanceLedgerMapping"("financeLedgerId");

CREATE TABLE IF NOT EXISTS "Bill" (
  "id" UUID PRIMARY KEY DEFAULT uuidv7(),
  "fileName" TEXT NOT NULL,
  "fileType" TEXT NOT NULL,
  "storageKey" TEXT, 
  "fileSizeInBytes" BIGINT NOT NULL,
  "uploadedById" UUID NOT NULL REFERENCES "User"("id") ON DELETE RESTRICT,
  "uploadStatus" TEXT NOT NULL DEFAULT "PENDING",
  "createdAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updatedAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS "FinanceLedgerBillMapping" (
  "id" UUID PRIMARY KEY DEFAULT uuidv7(),
  "billId" UUID NOT NULL REFERENCES "Bill"("id") ON DELETE RESTRICT,
  "financeLedgerId" UUID NOT NULL REFERENCES "FinanceLedger"("id") ON DELETE RESTRICT,

  CONSTRAINT "uq_financeLedgerBillMapping_bill_ledger" UNIQUE ("billId", "financeLedgerId")
  -- The above index is a composite index. Due to this, we essentially get the 
  -- benefit of querying either:
  -- 1. billId ONLY
  -- 2. billId && financeLedgerId
  --
  -- However, we do not get the benefit of querying financeLedgerId via the 
  -- index so we are still keeping that index
);
CREATE INDEX IF NOT EXISTS "idx_financeLedgeBillMapping_financeLedgerId" ON "FinanceLedgerBillMapping"("financeLedgerId");

---
--- 7. TRANSPORTATION
---


---
--- 8. NOTIFICATIONS (does not include email)
---
CREATE TABLE IF NOT EXISTS "StatusUpdate"(
  "id" UUID PRIMARY KEY DEFAULT uuidv7(),
  "title" TEXT,
  "message" TEXT NOT NULL,
  "category" TEXT, -- INFO, WARNING, BLOCKER, FINANCE, ACCOMMODATION, TRANSPORT
  "severity" TEXT DEFAULT "INFO", -- LOW, MEDIUM, HIGH, CRITICAL
  "meta" JSONB,
  "createdAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updatedAt" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- +goose Down
DROP EXTENSION pg_uuidv7;

DROP TABLE "StatusUpdateAudience";
DROP TABLE "StatusUpdate";

DROP TABLE "FinanceLedgerBillMapping";
DROP TABLE "Bill";
DROP TABLE "ProcurementFinanceLedgerMapping";
DROP TABLE "FinanceApproval";
DROP TABLE "FinanceLedger";
DROP TABLE "ProcurementApproval";
DROP TABLE "Procurement";

DROP TABLE "EventAdHocEntry";
DROP TABLE "EventPricing";
DROP TABLE "EventVenue";
DROP TABLE "Event";
DROP TABLE "Venue";

DROP TABLE "PosterComment";
DROP TABLE "PostgerApproval";
DROP TABLE "Poster";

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
