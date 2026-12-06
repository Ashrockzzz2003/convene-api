-- Create "approval_case" table
CREATE TABLE "public"."approval_case" (
  "id" uuid NOT NULL,
  "subject_type" text NOT NULL,
  "subject_id" uuid NOT NULL,
  "policy_key" text NOT NULL,
  "proposer_user_id" uuid NOT NULL,
  "status" text NOT NULL,
  "created_at" timestamp NOT NULL,
  "updated_at" timestamp NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "approval_case_subject_type_subject_id_key" UNIQUE ("subject_type", "subject_id"),
  CONSTRAINT "approval_case_subject_type_check" CHECK (subject_type = ANY (ARRAY['POSTER'::text, 'PROCUREMENT'::text, 'BILL'::text])),
  CONSTRAINT "approval_case_status_check" CHECK (status = ANY (ARRAY['OPEN'::text, 'APPROVED'::text, 'REJECTED'::text, 'CANCELLED'::text])),
  CONSTRAINT "approval_case_proposer_user_id_fkey" FOREIGN KEY ("proposer_user_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
CREATE INDEX "approval_case__subject_type__subject_id__idx" ON "public"."approval_case" ("subject_type", "subject_id");
CREATE INDEX "approval_case__proposer_user_id__idx" ON "public"."approval_case" ("proposer_user_id");

-- Create "approval_assignee" table
CREATE TABLE "public"."approval_assignee" (
  "id" uuid NOT NULL,
  "case_id" uuid NOT NULL,
  "stage" integer NULL,
  "kind" text NOT NULL,
  "org_id" uuid NULL,
  "role_id" uuid NULL,
  "user_id" uuid NULL,
  "required" boolean NOT NULL DEFAULT true,
  "skipped" boolean NOT NULL DEFAULT false,
  "status" text NOT NULL,
  "reason" text NULL,
  "decided_at" timestamp NULL,
  "created_at" timestamp NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "approval_assignee_kind_check" CHECK (kind = ANY (ARRAY['MANDATORY'::text, 'OPTIONAL'::text])),
  CONSTRAINT "approval_assignee_status_check" CHECK (status = ANY (ARRAY['PENDING'::text, 'APPROVED'::text, 'REJECTED'::text, 'SKIPPED'::text])),
  CONSTRAINT "approval_assignee_mandatory_org_role_check" CHECK ((kind = 'OPTIONAL'::text) OR ((org_id IS NOT NULL) AND (role_id IS NOT NULL) AND (stage IS NOT NULL))),
  CONSTRAINT "approval_assignee_case_id_fkey" FOREIGN KEY ("case_id") REFERENCES "public"."approval_case" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "approval_assignee_org_id_fkey" FOREIGN KEY ("org_id") REFERENCES "public"."org" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "approval_assignee_role_id_fkey" FOREIGN KEY ("role_id") REFERENCES "public"."role" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "approval_assignee_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
CREATE UNIQUE INDEX "approval_assignee__case_id__stage__uidx" ON "public"."approval_assignee" ("case_id", "stage") WHERE (stage IS NOT NULL);
CREATE UNIQUE INDEX "approval_assignee__case_id__user_id__uidx" ON "public"."approval_assignee" ("case_id", "user_id") WHERE (user_id IS NOT NULL);
CREATE INDEX "approval_assignee__case_id__idx" ON "public"."approval_assignee" ("case_id");
CREATE INDEX "approval_assignee__user_id__idx" ON "public"."approval_assignee" ("user_id");

-- Migrate poster_reviewer into approval_* (one case per lineage)
INSERT INTO "public"."approval_case" (
  "id", "subject_type", "subject_id", "policy_key", "proposer_user_id", "status", "created_at", "updated_at"
)
SELECT
  gen_random_uuid(),
  'POSTER',
  p.lineage_id,
  'poster_default',
  p.requested_by_user_id,
  CASE
    WHEN p.status = 'APPROVED' THEN 'APPROVED'
    WHEN p.status = 'REJECTED' THEN 'REJECTED'
    WHEN p.status = 'CANCELLED' THEN 'CANCELLED'
    ELSE 'OPEN'
  END,
  p.created_at,
  p.updated_at
FROM (
  SELECT DISTINCT ON (lineage_id)
    lineage_id, requested_by_user_id, status, created_at, updated_at
  FROM "public"."poster"
  ORDER BY lineage_id, version DESC
) p
WHERE EXISTS (
  SELECT 1 FROM "public"."poster_reviewer" pr WHERE pr.lineage_id = p.lineage_id
);

INSERT INTO "public"."approval_assignee" (
  "id", "case_id", "stage", "kind", "org_id", "role_id", "user_id",
  "required", "skipped", "status", "reason", "decided_at", "created_at"
)
SELECT
  pr.id,
  ac.id,
  CASE WHEN pr.kind = 'PR_ADMIN' THEN 0 ELSE NULL END,
  CASE WHEN pr.kind = 'PR_ADMIN' THEN 'MANDATORY' ELSE 'OPTIONAL' END,
  CASE WHEN pr.kind = 'PR_ADMIN' THEN head.org_id ELSE NULL END,
  CASE WHEN pr.kind = 'PR_ADMIN' THEN admin_role.id ELSE NULL END,
  pr.user_id,
  pr.kind = 'PR_ADMIN',
  false,
  pr.status,
  pr.reason,
  pr.decided_at,
  pr.created_at
FROM "public"."poster_reviewer" pr
JOIN "public"."approval_case" ac
  ON ac.subject_type = 'POSTER' AND ac.subject_id = pr.lineage_id
JOIN LATERAL (
  SELECT org_id FROM "public"."poster"
  WHERE lineage_id = pr.lineage_id
  ORDER BY version DESC
  LIMIT 1
) head ON true
LEFT JOIN "public"."role" admin_role
  ON admin_role.name = 'admin' AND admin_role.scope = 'ORGANIZATION';

-- Ensure every IN_REVIEW/APPROVED/REJECTED poster lineage has a mandatory stage even without prior reviewer row
INSERT INTO "public"."approval_case" (
  "id", "subject_type", "subject_id", "policy_key", "proposer_user_id", "status", "created_at", "updated_at"
)
SELECT
  gen_random_uuid(),
  'POSTER',
  p.lineage_id,
  'poster_default',
  p.requested_by_user_id,
  CASE
    WHEN p.status = 'APPROVED' THEN 'APPROVED'
    WHEN p.status = 'REJECTED' THEN 'REJECTED'
    WHEN p.status = 'CANCELLED' THEN 'CANCELLED'
    ELSE 'OPEN'
  END,
  p.created_at,
  p.updated_at
FROM (
  SELECT DISTINCT ON (lineage_id)
    lineage_id, requested_by_user_id, status, created_at, updated_at, org_id
  FROM "public"."poster"
  ORDER BY lineage_id, version DESC
) p
WHERE p.status IN ('IN_REVIEW', 'APPROVED', 'REJECTED')
  AND NOT EXISTS (
    SELECT 1 FROM "public"."approval_case" ac
    WHERE ac.subject_type = 'POSTER' AND ac.subject_id = p.lineage_id
  );

INSERT INTO "public"."approval_assignee" (
  "id", "case_id", "stage", "kind", "org_id", "role_id", "user_id",
  "required", "skipped", "status", "reason", "decided_at", "created_at"
)
SELECT
  gen_random_uuid(),
  ac.id,
  0,
  'MANDATORY',
  p.org_id,
  admin_role.id,
  NULL,
  true,
  false,
  CASE WHEN ac.status = 'APPROVED' THEN 'APPROVED'
       WHEN ac.status = 'REJECTED' THEN 'REJECTED'
       ELSE 'PENDING' END,
  NULL,
  CASE WHEN ac.status IN ('APPROVED', 'REJECTED') THEN ac.updated_at ELSE NULL END,
  ac.created_at
FROM "public"."approval_case" ac
JOIN LATERAL (
  SELECT org_id FROM "public"."poster"
  WHERE lineage_id = ac.subject_id
  ORDER BY version DESC
  LIMIT 1
) p ON true
JOIN "public"."role" admin_role
  ON admin_role.name = 'admin' AND admin_role.scope = 'ORGANIZATION'
WHERE ac.subject_type = 'POSTER'
  AND NOT EXISTS (
    SELECT 1 FROM "public"."approval_assignee" aa
    WHERE aa.case_id = ac.id AND aa.kind = 'MANDATORY' AND aa.stage = 0
  );

DROP TABLE "public"."poster_reviewer";

-- Create procurement + bill
CREATE TABLE "public"."procurement" (
  "id" uuid NOT NULL,
  "org_id" uuid NOT NULL,
  "vertical_org_id" uuid NOT NULL,
  "venue_id" uuid NULL,
  "event_id" uuid NULL,
  "title" text NOT NULL,
  "description" text NOT NULL DEFAULT '',
  "amount_cents" bigint NULL,
  "status" text NOT NULL,
  "requested_by_user_id" uuid NOT NULL,
  "rejection_reason" text NULL,
  "created_at" timestamp NOT NULL,
  "updated_at" timestamp NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "procurement_status_check" CHECK (status = ANY (ARRAY['DRAFT'::text, 'IN_REVIEW'::text, 'APPROVED'::text, 'REJECTED'::text, 'CANCELLED'::text])),
  CONSTRAINT "procurement_org_id_fkey" FOREIGN KEY ("org_id") REFERENCES "public"."org" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "procurement_vertical_org_id_fkey" FOREIGN KEY ("vertical_org_id") REFERENCES "public"."org" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "procurement_venue_id_fkey" FOREIGN KEY ("venue_id") REFERENCES "public"."venue" ("id") ON UPDATE NO ACTION ON DELETE SET NULL,
  CONSTRAINT "procurement_event_id_fkey" FOREIGN KEY ("event_id") REFERENCES "public"."event" ("id") ON UPDATE NO ACTION ON DELETE SET NULL,
  CONSTRAINT "procurement_requested_by_user_id_fkey" FOREIGN KEY ("requested_by_user_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
CREATE INDEX "procurement__org_id__idx" ON "public"."procurement" ("org_id");
CREATE INDEX "procurement__vertical_org_id__idx" ON "public"."procurement" ("vertical_org_id");
CREATE INDEX "procurement__venue_id__idx" ON "public"."procurement" ("venue_id");
CREATE INDEX "procurement__event_id__idx" ON "public"."procurement" ("event_id");
CREATE INDEX "procurement__requested_by_user_id__idx" ON "public"."procurement" ("requested_by_user_id");

CREATE TABLE "public"."procurement_comment" (
  "id" uuid NOT NULL,
  "procurement_id" uuid NOT NULL,
  "author_user_id" uuid NOT NULL,
  "body" text NOT NULL,
  "created_at" timestamp NOT NULL,
  "deleted_at" timestamp NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "procurement_comment_procurement_id_fkey" FOREIGN KEY ("procurement_id") REFERENCES "public"."procurement" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "procurement_comment_author_user_id_fkey" FOREIGN KEY ("author_user_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
CREATE INDEX "procurement_comment__procurement_id__idx" ON "public"."procurement_comment" ("procurement_id");

CREATE TABLE "public"."procurement_timeline" (
  "id" uuid NOT NULL,
  "procurement_id" uuid NOT NULL,
  "kind" text NOT NULL,
  "message" text NOT NULL,
  "detail" text NULL,
  "actor_user_id" uuid NOT NULL,
  "occurred_at" timestamp NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "procurement_timeline_kind_check" CHECK (kind = ANY (ARRAY['CREATED'::text, 'EDITED'::text, 'STATUS_CHANGED'::text, 'COMMENT_ADDED'::text, 'REVIEW_RECORDED'::text, 'BILL_ADDED'::text])),
  CONSTRAINT "procurement_timeline_procurement_id_fkey" FOREIGN KEY ("procurement_id") REFERENCES "public"."procurement" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "procurement_timeline_actor_user_id_fkey" FOREIGN KEY ("actor_user_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
CREATE INDEX "procurement_timeline__procurement_id__occurred_at__idx" ON "public"."procurement_timeline" ("procurement_id", "occurred_at" DESC);

CREATE TABLE "public"."bill" (
  "id" uuid NOT NULL,
  "procurement_id" uuid NOT NULL,
  "org_id" uuid NOT NULL,
  "vertical_org_id" uuid NOT NULL,
  "file_name" text NOT NULL,
  "file_type" text NOT NULL,
  "storage_key" text NOT NULL,
  "size_bytes" bigint NULL,
  "amount_cents" bigint NULL,
  "status" text NOT NULL,
  "uploaded_by_user_id" uuid NOT NULL,
  "rejection_reason" text NULL,
  "created_at" timestamp NOT NULL,
  "updated_at" timestamp NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "bill_status_check" CHECK (status = ANY (ARRAY['DRAFT'::text, 'IN_REVIEW'::text, 'APPROVED'::text, 'REJECTED'::text, 'CANCELLED'::text])),
  CONSTRAINT "bill_procurement_id_fkey" FOREIGN KEY ("procurement_id") REFERENCES "public"."procurement" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "bill_org_id_fkey" FOREIGN KEY ("org_id") REFERENCES "public"."org" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "bill_vertical_org_id_fkey" FOREIGN KEY ("vertical_org_id") REFERENCES "public"."org" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "bill_uploaded_by_user_id_fkey" FOREIGN KEY ("uploaded_by_user_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
CREATE INDEX "bill__procurement_id__idx" ON "public"."bill" ("procurement_id");
CREATE INDEX "bill__org_id__idx" ON "public"."bill" ("org_id");
CREATE INDEX "bill__uploaded_by_user_id__idx" ON "public"."bill" ("uploaded_by_user_id");
