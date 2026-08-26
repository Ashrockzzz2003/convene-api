-- Create "AccommodationLocation" table
CREATE TABLE "public"."AccommodationLocation" (
  "id" uuid NOT NULL,
  "name" text NOT NULL,
  "address_url" text NULL,
  "genderPolicy" text NOT NULL DEFAULT 'MIXED',
  "isActive" boolean NOT NULL DEFAULT true,
  "createdAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updatedAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("id")
);
-- Create "StatusUpdate" table
CREATE TABLE "public"."StatusUpdate" (
  "id" uuid NOT NULL,
  "title" text NULL,
  "message" text NOT NULL,
  "category" text NULL,
  "severity" text NULL DEFAULT 'INFO',
  "meta" jsonb NULL,
  "createdAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updatedAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("id")
);
-- Create "Verification" table
CREATE TABLE "public"."Verification" (
  "id" uuid NOT NULL,
  "otp" text NOT NULL,
  "expiresAt" timestamptz NOT NULL,
  "createdAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updatedAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("id")
);
-- Create "AccommodationRoom" table
CREATE TABLE "public"."AccommodationRoom" (
  "id" uuid NOT NULL,
  "locationId" uuid NOT NULL,
  "roomNumber" text NOT NULL,
  "roomType" text NOT NULL,
  "genderRestriction" text NOT NULL DEFAULT 'ANY',
  "capacity" integer NOT NULL DEFAULT 1,
  "currentOccupancy" integer NOT NULL DEFAULT 0,
  "isActive" boolean NOT NULL DEFAULT true,
  "createdAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updatedAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("id"),
  CONSTRAINT "unique_room_location" UNIQUE ("locationId", "roomNumber"),
  CONSTRAINT "AccommodationRoom_locationId_fkey" FOREIGN KEY ("locationId") REFERENCES "public"."AccommodationLocation" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT,
  CONSTRAINT "check_positive_occupancy" CHECK ("currentOccupancy" >= 0),
  CONSTRAINT "check_room_capacity" CHECK ("currentOccupancy" <= capacity)
);
-- Create "User" table
CREATE TABLE "public"."User" (
  "id" uuid NOT NULL,
  "name" text NOT NULL,
  "email" text NOT NULL,
  "emailVerified" boolean NOT NULL,
  "isActive" boolean NOT NULL DEFAULT true,
  "phone" text NOT NULL,
  "department" text NULL,
  "orgName" text NOT NULL,
  "isMale" boolean NOT NULL DEFAULT true,
  "passwordHash" text NULL,
  "createdAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updatedAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("id"),
  CONSTRAINT "User_email_key" UNIQUE ("email")
);
-- Create "AccommodationStay" table
CREATE TABLE "public"."AccommodationStay" (
  "id" uuid NOT NULL,
  "userId" uuid NOT NULL,
  "roomId" uuid NOT NULL,
  "checkInAt" timestamptz NULL,
  "checkOutAt" timestamptz NULL,
  "notes" text NULL,
  "createdAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updatedAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("id"),
  CONSTRAINT "AccommodationStay_roomId_fkey" FOREIGN KEY ("roomId") REFERENCES "public"."AccommodationRoom" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT,
  CONSTRAINT "AccommodationStay_userId_fkey" FOREIGN KEY ("userId") REFERENCES "public"."User" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT
);
-- Create "Bill" table
CREATE TABLE "public"."Bill" (
  "id" uuid NOT NULL,
  "fileName" text NOT NULL,
  "fileType" text NOT NULL,
  "storageKey" text NULL,
  "fileSizeInBytes" bigint NOT NULL,
  "uploadedById" uuid NOT NULL,
  "uploadStatus" text NOT NULL DEFAULT 'PENDING',
  "createdAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updatedAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("id"),
  CONSTRAINT "Bill_uploadedById_fkey" FOREIGN KEY ("uploadedById") REFERENCES "public"."User" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT
);
-- Create "Event" table
CREATE TABLE "public"."Event" (
  "id" uuid NOT NULL,
  "name" text NOT NULL,
  "blurb" text NULL,
  "description" text NULL,
  "posterUrl" text NULL,
  "pricingEnabled" boolean NULL DEFAULT false,
  "totalSeats" integer NOT NULL,
  "seatsFilled" integer NOT NULL DEFAULT 0,
  "createdAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updatedAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("id")
);
-- Create "EventAdHocEntry" table
CREATE TABLE "public"."EventAdHocEntry" (
  "id" uuid NOT NULL,
  "eventId" uuid NOT NULL,
  "createdBy" uuid NOT NULL,
  "userId" uuid NULL,
  "name" text NOT NULL,
  "email" text NULL,
  "phone" text NULL,
  "note" text NULL,
  "meta" jsonb NULL,
  "createdAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updatedAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("id"),
  CONSTRAINT "EventAdHocEntry_createdBy_fkey" FOREIGN KEY ("createdBy") REFERENCES "public"."User" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT,
  CONSTRAINT "EventAdHocEntry_eventId_fkey" FOREIGN KEY ("eventId") REFERENCES "public"."Event" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT,
  CONSTRAINT "EventAdHocEntry_userId_fkey" FOREIGN KEY ("userId") REFERENCES "public"."User" ("id") ON UPDATE NO ACTION ON DELETE SET NULL
);
-- Create "EventPricing" table
CREATE TABLE "public"."EventPricing" (
  "id" uuid NOT NULL,
  "eventId" uuid NOT NULL,
  "name" text NOT NULL,
  "price" integer NOT NULL DEFAULT 0,
  "isActive" boolean NOT NULL DEFAULT true,
  "createdAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updatedAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("id"),
  CONSTRAINT "EventPricing_eventId_fkey" FOREIGN KEY ("eventId") REFERENCES "public"."Event" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT
);
-- Create "Venue" table
CREATE TABLE "public"."Venue" (
  "id" uuid NOT NULL,
  "name" text NOT NULL,
  "description" text NULL,
  "venueType" text NULL,
  "meta" jsonb NULL,
  "isHidden" boolean NOT NULL DEFAULT true,
  "createdAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updatedAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("id")
);
-- Create "EventVenue" table
CREATE TABLE "public"."EventVenue" (
  "id" uuid NOT NULL,
  "eventId" uuid NOT NULL,
  "venueId" uuid NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "EventVenue_eventId_fkey" FOREIGN KEY ("eventId") REFERENCES "public"."Event" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT,
  CONSTRAINT "EventVenue_venueId_fkey" FOREIGN KEY ("venueId") REFERENCES "public"."Venue" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT
);
-- Create "FinanceLedger" table
CREATE TABLE "public"."FinanceLedger" (
  "id" uuid NOT NULL,
  "createdBy" uuid NOT NULL,
  "amount" integer NOT NULL,
  "reason" text NULL,
  "purchaseType" text NOT NULL,
  "isApproved" boolean NOT NULL DEFAULT false,
  "createdAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updatedAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("id"),
  CONSTRAINT "FinanceLedger_createdBy_fkey" FOREIGN KEY ("createdBy") REFERENCES "public"."User" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT
);
-- Create index "idx_FinanceLedger_createdBy" to table: "FinanceLedger"
CREATE INDEX "idx_FinanceLedger_createdBy" ON "public"."FinanceLedger" ("createdBy");
-- Create "FinanceApproval" table
CREATE TABLE "public"."FinanceApproval" (
  "id" uuid NOT NULL,
  "approverId" uuid NOT NULL,
  "financeLedgerId" uuid NOT NULL,
  "isApproved" boolean NOT NULL DEFAULT false,
  "approvedAt" timestamptz NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "FinanceApproval_approverId_fkey" FOREIGN KEY ("approverId") REFERENCES "public"."User" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT,
  CONSTRAINT "FinanceApproval_financeLedgerId_fkey" FOREIGN KEY ("financeLedgerId") REFERENCES "public"."FinanceLedger" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT
);
-- Create index "idx_financeApproval_approverId" to table: "FinanceApproval"
CREATE INDEX "idx_financeApproval_approverId" ON "public"."FinanceApproval" ("approverId");
-- Create index "idx_financeApproval_financeLedgerId" to table: "FinanceApproval"
CREATE INDEX "idx_financeApproval_financeLedgerId" ON "public"."FinanceApproval" ("financeLedgerId");
-- Create "FinanceLedgerBillMapping" table
CREATE TABLE "public"."FinanceLedgerBillMapping" (
  "id" uuid NOT NULL,
  "billId" uuid NOT NULL,
  "financeLedgerId" uuid NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "uq_financeLedgerBillMapping_bill_ledger" UNIQUE ("billId", "financeLedgerId"),
  CONSTRAINT "FinanceLedgerBillMapping_billId_fkey" FOREIGN KEY ("billId") REFERENCES "public"."Bill" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT,
  CONSTRAINT "FinanceLedgerBillMapping_financeLedgerId_fkey" FOREIGN KEY ("financeLedgerId") REFERENCES "public"."FinanceLedger" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT
);
-- Create index "idx_financeLedgeBillMapping_financeLedgerId" to table: "FinanceLedgerBillMapping"
CREATE INDEX "idx_financeLedgeBillMapping_financeLedgerId" ON "public"."FinanceLedgerBillMapping" ("financeLedgerId");
-- Create "Poster" table
CREATE TABLE "public"."Poster" (
  "id" uuid NOT NULL,
  "creatorId" uuid NOT NULL,
  "parentId" uuid NULL,
  "fileName" text NOT NULL,
  "fileType" text NOT NULL,
  "storageKey" text NULL,
  "fileSizeInBytes" bigint NOT NULL,
  "version" integer NOT NULL DEFAULT 1,
  "isHidden" boolean NOT NULL DEFAULT true,
  "createdAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updatedAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("id"),
  CONSTRAINT "Poster_creatorId_fkey" FOREIGN KEY ("creatorId") REFERENCES "public"."User" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT,
  CONSTRAINT "Poster_parentId_fkey" FOREIGN KEY ("parentId") REFERENCES "public"."Poster" ("id") ON UPDATE NO ACTION ON DELETE SET NULL
);
-- Create index "idx_poster_creatorId" to table: "Poster"
CREATE INDEX "idx_poster_creatorId" ON "public"."Poster" ("creatorId");
-- Create index "idx_poster_parentId" to table: "Poster"
CREATE INDEX "idx_poster_parentId" ON "public"."Poster" ("parentId");
-- Create "PosterApproval" table
CREATE TABLE "public"."PosterApproval" (
  "id" uuid NOT NULL,
  "approverId" uuid NOT NULL,
  "posterId" uuid NOT NULL,
  "isApproved" boolean NOT NULL DEFAULT false,
  "createdAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "approvedAt" timestamptz NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "PosterApproval_approverId_fkey" FOREIGN KEY ("approverId") REFERENCES "public"."User" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT,
  CONSTRAINT "PosterApproval_posterId_fkey" FOREIGN KEY ("posterId") REFERENCES "public"."Poster" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT
);
-- Create index "idx_posterApproval_approverId" to table: "PosterApproval"
CREATE INDEX "idx_posterApproval_approverId" ON "public"."PosterApproval" ("approverId");
-- Create index "idx_posterApproval_posterId" to table: "PosterApproval"
CREATE INDEX "idx_posterApproval_posterId" ON "public"."PosterApproval" ("posterId");
-- Create "PosterComment" table
CREATE TABLE "public"."PosterComment" (
  "id" uuid NOT NULL,
  "posterId" uuid NOT NULL,
  "commenterId" uuid NOT NULL,
  "comment" text NULL,
  "createdAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updatedAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "deletedAt" timestamptz NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "PosterComment_commenterId_fkey" FOREIGN KEY ("commenterId") REFERENCES "public"."User" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT,
  CONSTRAINT "PosterComment_posterId_fkey" FOREIGN KEY ("posterId") REFERENCES "public"."Poster" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT
);
-- Create index "idx_posterComment_commenterId" to table: "PosterComment"
CREATE INDEX "idx_posterComment_commenterId" ON "public"."PosterComment" ("commenterId");
-- Create index "idx_posterComment_posterId" to table: "PosterComment"
CREATE INDEX "idx_posterComment_posterId" ON "public"."PosterComment" ("posterId");
-- Create "Procurement" table
CREATE TABLE "public"."Procurement" (
  "id" uuid NOT NULL,
  "requestedBy" uuid NOT NULL,
  "title" text NULL,
  "description" text NULL,
  "selfApproved" boolean NULL DEFAULT false,
  "venueId" uuid NULL,
  "eventId" uuid NULL,
  "createdAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updatedAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("id"),
  CONSTRAINT "Procurement_eventId_fkey" FOREIGN KEY ("eventId") REFERENCES "public"."Event" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT,
  CONSTRAINT "Procurement_requestedBy_fkey" FOREIGN KEY ("requestedBy") REFERENCES "public"."User" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT,
  CONSTRAINT "Procurement_venueId_fkey" FOREIGN KEY ("venueId") REFERENCES "public"."Venue" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT
);
-- Create index "idx_Procurement_eventId" to table: "Procurement"
CREATE INDEX "idx_Procurement_eventId" ON "public"."Procurement" ("eventId");
-- Create index "idx_Procurement_venueId" to table: "Procurement"
CREATE INDEX "idx_Procurement_venueId" ON "public"."Procurement" ("venueId");
-- Create "ProcurementApproval" table
CREATE TABLE "public"."ProcurementApproval" (
  "id" uuid NOT NULL,
  "procurementId" uuid NOT NULL,
  "approverId" uuid NOT NULL,
  "isApproved" boolean NOT NULL DEFAULT false,
  "approvedAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("id"),
  CONSTRAINT "ProcurementApproval_approverId_fkey" FOREIGN KEY ("approverId") REFERENCES "public"."User" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT,
  CONSTRAINT "ProcurementApproval_procurementId_fkey" FOREIGN KEY ("procurementId") REFERENCES "public"."Procurement" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT
);
-- Create index "idx_procurementApproval_procurementId" to table: "ProcurementApproval"
CREATE INDEX "idx_procurementApproval_procurementId" ON "public"."ProcurementApproval" ("procurementId");
-- Create "ProcurementFinanceLedgerMapping" table
CREATE TABLE "public"."ProcurementFinanceLedgerMapping" (
  "id" uuid NOT NULL,
  "procurementId" uuid NOT NULL,
  "financeLedgerId" uuid NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "uq_procurementFinanceLedgerMapping_procurementId_financeLedgerI" UNIQUE ("procurementId", "financeLedgerId"),
  CONSTRAINT "ProcurementFinanceLedgerMapping_financeLedgerId_fkey" FOREIGN KEY ("financeLedgerId") REFERENCES "public"."FinanceLedger" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT,
  CONSTRAINT "ProcurementFinanceLedgerMapping_procurementId_fkey" FOREIGN KEY ("procurementId") REFERENCES "public"."Procurement" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT
);
-- Create index "idx_procurementFinanceLedgerMapping_financeLedgerId" to table: "ProcurementFinanceLedgerMapping"
CREATE INDEX "idx_procurementFinanceLedgerMapping_financeLedgerId" ON "public"."ProcurementFinanceLedgerMapping" ("financeLedgerId");
-- Create "Permission" table
CREATE TABLE "public"."Permission" (
  "id" uuid NOT NULL,
  "action" text NOT NULL,
  "resource" text NOT NULL,
  "desc" text NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "Permission_action_key" UNIQUE ("action")
);
-- Create "Role" table
CREATE TABLE "public"."Role" (
  "id" uuid NOT NULL,
  "name" text NOT NULL,
  "desc" text NULL,
  "isSystem" boolean NOT NULL DEFAULT false,
  PRIMARY KEY ("id"),
  CONSTRAINT "Role_name_key" UNIQUE ("name")
);
-- Create "RolePermission" table
CREATE TABLE "public"."RolePermission" (
  "roleId" uuid NOT NULL,
  "permissionId" uuid NOT NULL,
  PRIMARY KEY ("roleId", "permissionId"),
  CONSTRAINT "RolePermission_permissionId_fkey" FOREIGN KEY ("permissionId") REFERENCES "public"."Permission" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT,
  CONSTRAINT "RolePermission_roleId_fkey" FOREIGN KEY ("roleId") REFERENCES "public"."Role" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT
);
-- Create "SupportTicket" table
CREATE TABLE "public"."SupportTicket" (
  "id" uuid NOT NULL,
  "creatorId" uuid NOT NULL,
  "assigneeId" uuid NOT NULL,
  "title" text NOT NULL,
  "category" text NOT NULL,
  "status" text NOT NULL DEFAULT 'OPEN',
  PRIMARY KEY ("id"),
  CONSTRAINT "SupportTicket_assigneeId_fkey" FOREIGN KEY ("assigneeId") REFERENCES "public"."User" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT,
  CONSTRAINT "SupportTicket_creatorId_fkey" FOREIGN KEY ("creatorId") REFERENCES "public"."User" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT
);
-- Create "TicketAttachment" table
CREATE TABLE "public"."TicketAttachment" (
  "id" uuid NOT NULL,
  "ticketId" uuid NOT NULL,
  "fileName" text NOT NULL,
  "fileType" text NOT NULL,
  "storageKey" text NULL,
  "fileSizeInBytes" bigint NOT NULL,
  "uploadedById" uuid NOT NULL,
  "createdAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("id"),
  CONSTRAINT "TicketAttachment_ticketId_fkey" FOREIGN KEY ("ticketId") REFERENCES "public"."SupportTicket" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT,
  CONSTRAINT "TicketAttachment_uploadedById_fkey" FOREIGN KEY ("uploadedById") REFERENCES "public"."User" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT
);
-- Create "UserPermissionOverride" table
CREATE TABLE "public"."UserPermissionOverride" (
  "id" uuid NOT NULL,
  "userId" uuid NOT NULL,
  "permissionId" uuid NOT NULL,
  "isAllowed" boolean NOT NULL DEFAULT false,
  "createdAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updatedAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("id"),
  CONSTRAINT "unique_user_permission_override_ctx" UNIQUE NULLS NOT DISTINCT ("userId", "permissionId"),
  CONSTRAINT "UserPermissionOverride_permissionId_fkey" FOREIGN KEY ("permissionId") REFERENCES "public"."Permission" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT,
  CONSTRAINT "UserPermissionOverride_userId_fkey" FOREIGN KEY ("userId") REFERENCES "public"."User" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT
);
-- Create "UserRoleAssignment" table
CREATE TABLE "public"."UserRoleAssignment" (
  "userId" uuid NOT NULL,
  "roleId" uuid NOT NULL,
  "assignedAt" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("userId", "roleId"),
  CONSTRAINT "UserRoleAssignment_roleId_fkey" FOREIGN KEY ("roleId") REFERENCES "public"."Role" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT,
  CONSTRAINT "UserRoleAssignment_userId_fkey" FOREIGN KEY ("userId") REFERENCES "public"."User" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT
);
-- Create index "idx_user_role_assignment_userid" to table: "UserRoleAssignment"
CREATE INDEX "idx_user_role_assignment_userid" ON "public"."UserRoleAssignment" ("userId");
