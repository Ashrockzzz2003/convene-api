-- name: GetAppReleaseByPlatform :one
SELECT
  platform,
  latest_version_code,
  latest_version_name,
  min_supported_version_code,
  download_url,
  message,
  updated_at
FROM app_release
WHERE platform = $1;

-- name: UpsertAppRelease :one
INSERT INTO app_release (
  platform,
  latest_version_code,
  latest_version_name,
  min_supported_version_code,
  download_url,
  message,
  updated_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7
)
ON CONFLICT (platform) DO UPDATE
SET
  latest_version_code = EXCLUDED.latest_version_code,
  latest_version_name = EXCLUDED.latest_version_name,
  min_supported_version_code = EXCLUDED.min_supported_version_code,
  download_url = EXCLUDED.download_url,
  message = EXCLUDED.message,
  updated_at = EXCLUDED.updated_at
RETURNING
  platform,
  latest_version_code,
  latest_version_name,
  min_supported_version_code,
  download_url,
  message,
  updated_at;
