-- app_release was declared in pgschema (apprelease service) but never migrated.
-- Create "app_release" table
CREATE TABLE "public"."app_release" (
  "platform" text NOT NULL,
  "latest_version_code" integer NOT NULL,
  "latest_version_name" text NOT NULL,
  "min_supported_version_code" integer NOT NULL,
  "download_url" text NOT NULL,
  "message" text NULL,
  "updated_at" timestamp NOT NULL DEFAULT now(),
  PRIMARY KEY ("platform"),
  CONSTRAINT "app_release__platform_check" CHECK (platform = ANY (ARRAY['android'::text, 'ios'::text])),
  CONSTRAINT "app_release__version_codes_check" CHECK ((latest_version_code > 0) AND (min_supported_version_code > 0) AND (min_supported_version_code <= latest_version_code))
);
