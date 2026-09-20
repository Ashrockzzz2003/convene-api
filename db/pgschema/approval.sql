-- atlas:import org.sql
-- atlas:import iam.sql
-- atlas:import auth.sql

CREATE TABLE "approval_case" (
  "id" UUID PRIMARY KEY NOT NULL,
  "subject_type" TEXT NOT NULL,
  "subject_id" UUID NOT NULL,
  "policy_key" TEXT NOT NULL,
  "proposer_user_id" UUID NOT NULL,
  "status" TEXT NOT NULL,
  "created_at" TIMESTAMP NOT NULL,
  "updated_at" TIMESTAMP NOT NULL DEFAULT now(),

  FOREIGN KEY ("proposer_user_id") REFERENCES "user"("id") ON DELETE NO ACTION,
  UNIQUE ("subject_type", "subject_id"),
  CONSTRAINT "approval_case_subject_type_check" CHECK ("subject_type" IN (
    'POSTER', 'PROCUREMENT', 'BILL'
  )),
  CONSTRAINT "approval_case_status_check" CHECK ("status" IN (
    'OPEN', 'APPROVED', 'REJECTED', 'CANCELLED'
  ))
);

CREATE INDEX "approval_case__subject_type__subject_id__idx"
  ON "approval_case"("subject_type", "subject_id");
CREATE INDEX "approval_case__proposer_user_id__idx"
  ON "approval_case"("proposer_user_id");

CREATE TABLE "approval_assignee" (
  "id" UUID PRIMARY KEY NOT NULL,
  "case_id" UUID NOT NULL,
  "stage" INTEGER,
  "kind" TEXT NOT NULL,
  "org_id" UUID,
  "role_id" UUID,
  "user_id" UUID,
  "required" BOOLEAN NOT NULL DEFAULT TRUE,
  "skipped" BOOLEAN NOT NULL DEFAULT FALSE,
  "status" TEXT NOT NULL,
  "reason" TEXT,
  "decided_at" TIMESTAMP,
  "created_at" TIMESTAMP NOT NULL,

  FOREIGN KEY ("case_id") REFERENCES "approval_case"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("org_id") REFERENCES "org"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("role_id") REFERENCES "role"("id") ON DELETE NO ACTION,
  FOREIGN KEY ("user_id") REFERENCES "user"("id") ON DELETE NO ACTION,
  CONSTRAINT "approval_assignee_kind_check" CHECK ("kind" IN ('MANDATORY', 'OPTIONAL')),
  CONSTRAINT "approval_assignee_status_check" CHECK ("status" IN (
    'PENDING', 'APPROVED', 'REJECTED', 'SKIPPED'
  )),
  CONSTRAINT "approval_assignee_mandatory_org_role_check" CHECK (
    ("kind" = 'OPTIONAL')
    OR ("org_id" IS NOT NULL AND "role_id" IS NOT NULL AND "stage" IS NOT NULL)
  )
);

CREATE UNIQUE INDEX "approval_assignee__case_id__stage__uidx"
  ON "approval_assignee"("case_id", "stage")
  WHERE "stage" IS NOT NULL;
CREATE UNIQUE INDEX "approval_assignee__case_id__optional_user__uidx"
  ON "approval_assignee"("case_id", "user_id")
  WHERE "user_id" IS NOT NULL AND "kind" = 'OPTIONAL';
CREATE INDEX "approval_assignee__case_id__idx" ON "approval_assignee"("case_id");
CREATE INDEX "approval_assignee__user_id__idx" ON "approval_assignee"("user_id");
