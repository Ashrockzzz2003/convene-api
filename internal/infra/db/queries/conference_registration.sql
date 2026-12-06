-- name: ListConferenceRegistrations :many
SELECT
  r.email_normalized,
  r.name,
  r.phone,
  r.affiliation,
  r.category,
  r.status,
  r.registration_transaction_ids,
  r.papers,
  r.arrival_date,
  r.departure_date,
  r.needs_accommodation,
  r.group_id,
  r.group_institution,
  r.group_coordinator_name,
  r.group_coordinator_email,
  r.present_at,
  r.present_by_user_id,
  present_by.email_normalized AS present_by_email,
  present_by.name AS present_by_name,
  r.kit_issued_at,
  r.kit_issued_by_user_id,
  kit_by.email_normalized AS kit_issued_by_email,
  kit_by.name AS kit_issued_by_name,
  r.is_mentee,
  r.synced_at
FROM conference_registration AS r
LEFT JOIN "user" AS present_by
  ON present_by.id = r.present_by_user_id
LEFT JOIN "user" AS kit_by
  ON kit_by.id = r.kit_issued_by_user_id
WHERE (
    sqlc.narg('status')::text IS NULL
    OR r.status = sqlc.narg('status')::text
  )
  AND (
    sqlc.narg('q')::text IS NULL
    OR strpos(lower(r.name), lower(sqlc.narg('q')::text)) > 0
    OR strpos(lower(r.email_normalized), lower(sqlc.narg('q')::text)) > 0
    OR strpos(lower(r.affiliation), lower(sqlc.narg('q')::text)) > 0
    OR strpos(lower(r.category), lower(sqlc.narg('q')::text)) > 0
    OR strpos(lower(coalesce(r.phone, '')), lower(sqlc.narg('q')::text)) > 0
    OR strpos(lower(array_to_string(r.registration_transaction_ids, ' ')), lower(sqlc.narg('q')::text)) > 0
    OR (
      sqlc.arg('match_papers')::boolean
      AND EXISTS (
        SELECT 1
        FROM jsonb_array_elements(r.papers) AS paper
        WHERE strpos(lower(paper->>'paper_id'), lower(sqlc.narg('q')::text)) > 0
          OR strpos(lower(coalesce(paper->>'title', '')), lower(sqlc.narg('q')::text)) > 0
      )
    )
  )
  AND (
    sqlc.narg('present')::boolean IS NULL
    OR (r.present_at IS NOT NULL) = sqlc.narg('present')::boolean
  )
  AND (
    sqlc.narg('kit_issued')::boolean IS NULL
    OR (r.kit_issued_at IS NOT NULL) = sqlc.narg('kit_issued')::boolean
  )
  AND (
    sqlc.narg('mentee')::boolean IS NULL
    OR r.is_mentee = sqlc.narg('mentee')::boolean
  )
ORDER BY
  lower(r.name),
  r.email_normalized;

-- name: GetConferenceRegistrationByEmail :one
SELECT
  r.email_normalized,
  r.name,
  r.phone,
  r.affiliation,
  r.category,
  r.status,
  r.registration_transaction_ids,
  r.papers,
  r.arrival_date,
  r.departure_date,
  r.needs_accommodation,
  r.group_id,
  r.group_institution,
  r.group_coordinator_name,
  r.group_coordinator_email,
  r.present_at,
  r.present_by_user_id,
  present_by.email_normalized AS present_by_email,
  present_by.name AS present_by_name,
  r.kit_issued_at,
  r.kit_issued_by_user_id,
  kit_by.email_normalized AS kit_issued_by_email,
  kit_by.name AS kit_issued_by_name,
  r.is_mentee,
  r.synced_at
FROM conference_registration AS r
LEFT JOIN "user" AS present_by
  ON present_by.id = r.present_by_user_id
LEFT JOIN "user" AS kit_by
  ON kit_by.id = r.kit_issued_by_user_id
WHERE r.email_normalized = $1;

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
  is_mentee,
  synced_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17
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
  is_mentee = EXCLUDED.is_mentee,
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
