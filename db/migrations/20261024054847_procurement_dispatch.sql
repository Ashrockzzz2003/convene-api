-- Store a dispatched amount on an approved procurement and record it on the timeline.

ALTER TABLE "public"."procurement"
  ADD COLUMN "dispatched_cents" bigint NULL,
  ADD COLUMN "dispatched_at" timestamp NULL,
  ADD CONSTRAINT "procurement_dispatched_cents_check" CHECK (("dispatched_cents" IS NULL) OR ("dispatched_cents" >= 0));

ALTER TABLE "public"."procurement_timeline"
  DROP CONSTRAINT "procurement_timeline_kind_check",
  ADD CONSTRAINT "procurement_timeline_kind_check" CHECK (kind = ANY (ARRAY[
    'CREATED'::text,
    'EDITED'::text,
    'STATUS_CHANGED'::text,
    'COMMENT_ADDED'::text,
    'REVIEW_RECORDED'::text,
    'BILL_ADDED'::text,
    'BILL_EDITED'::text,
    'VERSION_UPLOADED'::text,
    'DISPATCHED'::text,
    'UNDISPATCHED'::text
  ]));
