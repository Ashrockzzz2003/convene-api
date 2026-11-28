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
ORDER BY
  lower(name),
  email_normalized;

-- name: DeleteConferenceRegistrations :exec
DELETE FROM conference_registration;

-- name: InsertConferenceRegistration :exec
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
  synced_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12
);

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
