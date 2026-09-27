# Handoff: Direct client uploads (bill + poster attachment)

**Backend status:** Landing on convene-platform (local Tx/upload/logging work). Multipart product uploads removed.

**Canonical Android copy:** `android/convene/.agents/handoffs/direct-upload-api.md`

## Kickoff (paste into Android-scoped chat)

> Read `.agents/handoffs/direct-upload-api.md`. Replace multipart bill/poster uploads with presign → client PUT → confirm. Keep download/refresh paths. Update Retrofit, services, ViewModels, and `HttpApiJourneyTest`. Keep `USE_MOCK_API` working for mocks.

## Breaking API surface

| Removed | Replacement |
| --- | --- |
| `POST /procurement/:id/bills` multipart | `POST …/bills/presign` → PUT object → `POST …/bills/confirm` |
| `POST /poster/:id/attachment` multipart | `POST …/attachment/presign` → PUT object → `POST …/attachment/confirm` |

All other procurement/poster routes unchanged. Auth cookie + `Content-Type: application/json` on API calls (not on the S3 PUT).

## Ship rule

Do not point Android at a backend that has this change until the app is updated (or keep multipart temporarily on API — currently **not** kept).
