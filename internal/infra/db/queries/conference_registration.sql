-- name: ListConferenceRegistrations :many
SELECT
  email_normalized,
  name,
  phone,
  affiliation,
  category,
  status,
  registration_transaction_ids,
  papers,
  arrival_date,
  departure_date,
  needs_accommodation,
  group_id,
  group_institution,
  group_coordinator_name,
  group_coordinator_email,
  present_at,
  present_by_user_id,
  kit_issued_at,
  kit_issued_by_user_id,
  synced_at
FROM conference_registration
WHERE (
    sqlc.narg('status')::text IS NULL
    OR status = sqlc.narg('status')::text
  )
  AND (
    sqlc.narg('q')::text IS NULL
    OR strpos(lower(name), lower(sqlc.narg('q')::text)) > 0
    OR strpos(lower(email_normalized), lower(sqlc.narg('q')::text)) > 0
    OR strpos(lower(affiliation), lower(sqlc.narg('q')::text)) > 0
    OR strpos(lower(category), lower(sqlc.narg('q')::text)) > 0
    OR strpos(lower(coalesce(phone, '')), lower(sqlc.narg('q')::text)) > 0
    OR strpos(lower(array_to_string(registration_transaction_ids, ' ')), lower(sqlc.narg('q')::text)) > 0
    OR (
      sqlc.arg('match_papers')::boolean
      AND EXISTS (
        SELECT 1
        FROM jsonb_array_elements(papers) AS paper
        WHERE strpos(lower(paper->>'paper_id'), lower(sqlc.narg('q')::text)) > 0
          OR strpos(lower(coalesce(paper->>'title', '')), lower(sqlc.narg('q')::text)) > 0
      )
    )
  )
  AND (
    sqlc.narg('present')::boolean IS NULL
    OR (present_at IS NOT NULL) = sqlc.narg('present')::boolean
  )
  AND (
    sqlc.narg('kit_issued')::boolean IS NULL
    OR (kit_issued_at IS NOT NULL) = sqlc.narg('kit_issued')::boolean
  )
ORDER BY
  lower(name),
  email_normalized;

-- name: GetConferenceRegistrationByEmail :one
SELECT
  email_normalized,
  name,
  phone,
  affiliation,
  category,
  status,
  registration_transaction_ids,
  papers,
  arrival_date,
  departure_date,
  needs_accommodation,
  group_id,
  group_institution,
  group_coordinator_name,
  group_coordinator_email,
  present_at,
  present_by_user_id,
  kit_issued_at,
  kit_issued_by_user_id,
  synced_at
FROM conference_registration
WHERE email_normalized = $1;

-- name: UpdateConferenceRegistrationDesk :one
UPDATE conference_registration
SET
  present_at = $2,
  present_by_user_id = $3,
  kit_issued_at = $4,
  kit_issued_by_user_id = $5
WHERE email_normalized = $1
RETURNING
  email_normalized,
  name,
  phone,
  affiliation,
  category,
  status,
  registration_transaction_ids,
  papers,
  arrival_date,
  departure_date,
  needs_accommodation,
  group_id,
  group_institution,
  group_coordinator_name,
  group_coordinator_email,
  present_at,
  present_by_user_id,
  kit_issued_at,
  kit_issued_by_user_id,
  synced_at;

-- name: DeleteConferenceRegistrationsMissingEmails :exec
DELETE FROM conference_registration
WHERE NOT (email_normalized = ANY(sqlc.arg('emails')::text[]));

-- name: UpsertConferenceRegistration :exec
INSERT INTO conference_registration (
  email_normalized,
  name,
  phone,
  affiliation,
  category,
  status,
  registration_transaction_ids,
  papers,
  arrival_date,
  departure_date,
  needs_accommodation,
  group_id,
  group_institution,
  group_coordinator_name,
  group_coordinator_email,
  synced_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16
)
ON CONFLICT (email_normalized) DO UPDATE
SET
  name = EXCLUDED.name,
  phone = EXCLUDED.phone,
  affiliation = EXCLUDED.affiliation,
  category = EXCLUDED.category,
  status = EXCLUDED.status,
  registration_transaction_ids = EXCLUDED.registration_transaction_ids,
  papers = EXCLUDED.papers,
  arrival_date = EXCLUDED.arrival_date,
  departure_date = EXCLUDED.departure_date,
  needs_accommodation = EXCLUDED.needs_accommodation,
  group_id = EXCLUDED.group_id,
  group_institution = EXCLUDED.group_institution,
  group_coordinator_name = EXCLUDED.group_coordinator_name,
  group_coordinator_email = EXCLUDED.group_coordinator_email,
  synced_at = EXCLUDED.synced_at;

-- name: GetConferenceRevenue :one
SELECT
  id,
  payload,
  synced_at
FROM conference_revenue
WHERE id = 'current';

-- name: UpsertConferenceRevenue :exec
INSERT INTO conference_revenue (
  id,
  payload,
  synced_at
) VALUES (
  'current',
  $1,
  $2
)
ON CONFLICT (id) DO UPDATE
SET
  payload = EXCLUDED.payload,
  synced_at = EXCLUDED.synced_at;
