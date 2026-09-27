-- Mobile client release channel (Android / iOS update checks).

CREATE TABLE "app_release" (
  "platform" TEXT PRIMARY KEY NOT NULL,
  "latest_version_code" INTEGER NOT NULL,
  "latest_version_name" TEXT NOT NULL,
  "min_supported_version_code" INTEGER NOT NULL,
  "download_url" TEXT NOT NULL,
  "message" TEXT,
  "updated_at" TIMESTAMP NOT NULL DEFAULT now(),

  CONSTRAINT "app_release__platform_check"
    CHECK ("platform" IN ('android', 'ios')),
  CONSTRAINT "app_release__version_codes_check"
    CHECK (
      "latest_version_code" > 0
      AND "min_supported_version_code" > 0
      AND "min_supported_version_code" <= "latest_version_code"
    )
);
