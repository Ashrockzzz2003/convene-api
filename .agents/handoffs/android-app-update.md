# Android — app update check

Poll this on every cold/warm app open (background). No auth required.

## Endpoint

`GET {BASE}/api/v1/apprelease/check?platform=android&version_code={BuildConfig.VERSION_CODE}`

Example (hosted):

`GET https://convene-api-u4i6xemyda-uc.a.run.app/api/v1/apprelease/check?platform=android&version_code=12`

## Response (`data`)

```json
{
  "update_available": true,
  "force_update": false,
  "latest_version_code": 15,
  "latest_version_name": "1.3.0",
  "download_url": "https://example.com/convene.apk",
  "message": "Transport pickup/drop legs and other fixes — please update."
}
```

| Field | Meaning |
| --- | --- |
| `update_available` | Client `version_code` < server `latest_version_code` (or force) |
| `force_update` | Client `version_code` < `min_supported_version_code` — block usage until update |
| `download_url` | Store / APK / Play link to open |
| `message` | Optional alert body |

If no release row is configured yet, both flags are `false` and version fields are zero/empty.

## Client behaviour

1. Call on app open (and optionally resume).
2. If `force_update` → blocking dialog; only CTA opens `download_url`.
3. Else if `update_available` → dismissible “Update available” with `message` + download CTA.
4. Ignore failures (network) — do not block the app.

## Publishing an update (ops)

Platform administrator session + JSON:

```http
PUT {BASE}/api/v1/apprelease
Content-Type: application/json
Authorization: Bearer <token>

{
  "platform": "android",
  "latest_version_code": 15,
  "latest_version_name": "1.3.0",
  "min_supported_version_code": 12,
  "download_url": "https://example.com/convene.apk",
  "message": "New transport features — please update."
}
```

Or insert/update the `app_release` row in Neon directly.
