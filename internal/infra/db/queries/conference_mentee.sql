-- name: ListConferenceMentees :many
SELECT
  m.email_normalized,
  m.name,
  m.whatsapp,
  m.country,
  m.state,
  m.city,
  m.first_time,
  m.affiliation,
  m.role,
  m.goal,
  m.requested_at,
  m.request_updated_at,
  m.synced_at,
  r.status,
  r.present_at,
  present_by.email_normalized AS present_by_email,
  present_by.name AS present_by_name,
  r.kit_issued_at,
  kit_by.email_normalized AS kit_issued_by_email,
  kit_by.name AS kit_issued_by_name
FROM conference_mentee AS m
LEFT JOIN conference_registration AS r
  ON r.email_normalized = m.email_normalized
LEFT JOIN "user" AS present_by
  ON present_by.id = r.present_by_user_id
LEFT JOIN "user" AS kit_by
  ON kit_by.id = r.kit_issued_by_user_id
WHERE (
    sqlc.narg('q')::text IS NULL
    OR strpos(lower(m.name), lower(sqlc.narg('q')::text)) > 0
    OR strpos(lower(m.email_normalized), lower(sqlc.narg('q')::text)) > 0
    OR strpos(lower(m.whatsapp), lower(sqlc.narg('q')::text)) > 0
    OR strpos(lower(m.affiliation), lower(sqlc.narg('q')::text)) > 0
    OR strpos(lower(m.role), lower(sqlc.narg('q')::text)) > 0
    OR strpos(lower(m.goal), lower(sqlc.narg('q')::text)) > 0
    OR strpos(lower(coalesce(m.city, '')), lower(sqlc.narg('q')::text)) > 0
    OR strpos(lower(coalesce(m.state, '')), lower(sqlc.narg('q')::text)) > 0
    OR strpos(lower(coalesce(m.country, '')), lower(sqlc.narg('q')::text)) > 0
  )
ORDER BY
  lower(m.name),
  m.email_normalized;

-- name: DeleteConferenceMenteesMissingEmails :exec
DELETE FROM conference_mentee
WHERE NOT (email_normalized = ANY(sqlc.arg('emails')::text[]));

-- name: UpsertConferenceMentee :exec
INSERT INTO conference_mentee (
  email_normalized,
  name,
  whatsapp,
  country,
  state,
  city,
  first_time,
  affiliation,
  role,
  goal,
  requested_at,
  request_updated_at,
  synced_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13
)
ON CONFLICT (email_normalized) DO UPDATE
SET
  name = EXCLUDED.name,
  whatsapp = EXCLUDED.whatsapp,
  country = EXCLUDED.country,
  state = EXCLUDED.state,
  city = EXCLUDED.city,
  first_time = EXCLUDED.first_time,
  affiliation = EXCLUDED.affiliation,
  role = EXCLUDED.role,
  goal = EXCLUDED.goal,
  requested_at = EXCLUDED.requested_at,
  request_updated_at = EXCLUDED.request_updated_at,
  synced_at = EXCLUDED.synced_at;
