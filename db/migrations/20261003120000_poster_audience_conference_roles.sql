-- Expand ID-card audience_type to the same flat catalog as staff type + conference_role.

ALTER TABLE "public"."poster"
  DROP CONSTRAINT "poster_audience_type_check",
  ADD CONSTRAINT "poster_audience_type_check" CHECK (
    ("audience_type" IS NULL) OR ("audience_type" = ANY (ARRAY[
      'STUDENT'::text,
      'FACULTY'::text,
      'INDUSTRY'::text,
      'OTHER'::text,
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
