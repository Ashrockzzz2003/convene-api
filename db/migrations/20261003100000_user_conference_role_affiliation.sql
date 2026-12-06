-- user_type → STUDENT|FACULTY|INDUSTRY|OTHER; add conference_role + affiliation.

ALTER TABLE "public"."user"
  DROP CONSTRAINT "user_user_type_check";

UPDATE "public"."user"
SET "user_type" = 'FACULTY'
WHERE "user_type" = 'COLLEGE';

ALTER TABLE "public"."user"
  ADD CONSTRAINT "user_user_type_check" CHECK ("user_type" = ANY (ARRAY[
    'STUDENT'::text,
    'FACULTY'::text,
    'INDUSTRY'::text,
    'OTHER'::text
  ]));

ALTER TABLE "public"."user"
  ADD COLUMN "conference_role" text NULL,
  ADD COLUMN "affiliation" text NULL;

ALTER TABLE "public"."user"
  ADD CONSTRAINT "user_conference_role_check" CHECK (
    ("conference_role" IS NULL) OR ("conference_role" = ANY (ARRAY[
      'PAPER_AUTHOR'::text,
      'WORKING_GROUP'::text,
      'KEYNOTE_SPEAKER'::text,
      'CONFERENCE_CHAIR'::text,
      'PROGRAM_CHAIR'::text,
      'LOCAL_ORGANIZING_CHAIR'::text,
      'PUBLICATION_CHAIR'::text,
      'SPONSORSHIP_INDUSTRY_CHAIR'::text,
      'WORKSHOP_CHAIR'::text,
      'WORKING_GROUP_CHAIR'::text,
      'POSTERS_CHAIR'::text,
      'WEBSITE_CHAIR'::text,
      'OUTREACH_SOCIAL_MEDIA_CHAIR'::text,
      'LOCAL_ORGANIZING_COMMITTEE'::text,
      'STEERING_COMMITTEE'::text
    ]))
  );
