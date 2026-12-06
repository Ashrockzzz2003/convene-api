-- Bill-scoped timeline + allow BILL_EDITED on procurement_timeline.

ALTER TABLE "public"."procurement_timeline"
  DROP CONSTRAINT "procurement_timeline_kind_check",
  ADD CONSTRAINT "procurement_timeline_kind_check" CHECK (kind = ANY (ARRAY[
    'CREATED'::text,
    'EDITED'::text,
    'STATUS_CHANGED'::text,
    'COMMENT_ADDED'::text,
    'REVIEW_RECORDED'::text,
    'BILL_ADDED'::text,
    'BILL_EDITED'::text
  ]));

CREATE TABLE "public"."bill_timeline" (
  "id" uuid NOT NULL,
  "bill_id" uuid NOT NULL,
  "kind" text NOT NULL,
  "message" text NOT NULL,
  "detail" text NULL,
  "actor_user_id" uuid NOT NULL,
  "occurred_at" timestamp NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "bill_timeline_kind_check" CHECK (kind = ANY (ARRAY[
    'CREATED'::text,
    'EDITED'::text,
    'STATUS_CHANGED'::text,
    'REVIEW_RECORDED'::text
  ])),
  CONSTRAINT "bill_timeline_bill_id_fkey" FOREIGN KEY ("bill_id") REFERENCES "public"."bill" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "bill_timeline_actor_user_id_fkey" FOREIGN KEY ("actor_user_id") REFERENCES "public"."user" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);

CREATE INDEX "bill_timeline__bill_id__occurred_at__idx" ON "public"."bill_timeline" ("bill_id", "occurred_at" DESC);
