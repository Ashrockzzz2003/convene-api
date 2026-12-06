-- poster_type ID_CARD + nullable audience_type (required iff ID_CARD).

ALTER TABLE "public"."poster"
  DROP CONSTRAINT "poster_type_check",
  ADD CONSTRAINT "poster_type_check" CHECK ("poster_type" = ANY (ARRAY[
    'BANNER'::text,
    'FLEX'::text,
    'STANDEE'::text,
    'BACKDROP'::text,
    'DIGITAL_DISPLAY'::text,
    'SOCIAL'::text,
    'BADGE'::text,
    'SIGNAGE'::text,
    'ID_CARD'::text
  ]));

ALTER TABLE "public"."poster"
  ADD COLUMN "audience_type" text NULL;

ALTER TABLE "public"."poster"
  ADD CONSTRAINT "poster_audience_type_check" CHECK (
    ("audience_type" IS NULL) OR ("audience_type" = ANY (ARRAY[
      'STUDENT'::text,
      'FACULTY'::text,
      'INDUSTRY'::text,
      'OTHER'::text
    ]))
  ),
  ADD CONSTRAINT "poster_audience_for_id_card_check" CHECK (
    (("poster_type" = 'ID_CARD'::text) AND ("audience_type" IS NOT NULL))
    OR (("poster_type" <> 'ID_CARD'::text) AND ("audience_type" IS NULL))
  );
