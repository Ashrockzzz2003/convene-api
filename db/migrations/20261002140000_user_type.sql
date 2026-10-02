-- Add user_type (COLLEGE | STUDENT | OTHER) for staff directory classification.

ALTER TABLE "public"."user"
  ADD COLUMN "user_type" text NOT NULL DEFAULT 'OTHER';

ALTER TABLE "public"."user"
  ADD CONSTRAINT "user_user_type_check" CHECK (user_type = ANY (ARRAY[
    'COLLEGE'::text,
    'STUDENT'::text,
    'OTHER'::text
  ]));
