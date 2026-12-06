-- name: InsertEvent :one
INSERT INTO event (
  id,
  org_id,
  venue_id,
  name,
  description,
  start_at,
  end_at,
  poster_url,
  created_at,
  updated_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $9
)
RETURNING
  id,
  org_id,
  venue_id,
  name,
  description,
  start_at,
  end_at,
  poster_url,
  created_at,
  updated_at;

-- name: GetEventByID :one
SELECT
  id,
  org_id,
  venue_id,
  name,
  description,
  start_at,
  end_at,
  poster_url,
  created_at,
  updated_at
FROM event
WHERE id = $1;

-- name: ListEventsByOrgID :many
SELECT
  e.id,
  e.org_id,
  e.venue_id,
  e.name,
  e.description,
  e.start_at,
  e.end_at,
  e.poster_url,
  e.created_at,
  e.updated_at,
  v.name AS venue_name
FROM event AS e
JOIN venue AS v
  ON v.id = e.venue_id
WHERE e.org_id = $1
  AND (
    sqlc.narg('venue_id')::uuid IS NULL
    OR e.venue_id = sqlc.narg('venue_id')
  )
ORDER BY e.start_at ASC;

-- name: ListEventsByVenueID :many
SELECT
  e.id,
  e.org_id,
  e.venue_id,
  e.name,
  e.description,
  e.start_at,
  e.end_at,
  e.poster_url,
  e.created_at,
  e.updated_at,
  v.name AS venue_name
FROM event AS e
JOIN venue AS v
  ON v.id = e.venue_id
WHERE e.venue_id = $1
ORDER BY e.start_at ASC;

-- name: UpdateEvent :one
UPDATE event
SET
  venue_id = $2,
  name = $3,
  description = $4,
  start_at = $5,
  end_at = $6,
  poster_url = $7,
  updated_at = $8
WHERE id = $1
RETURNING
  id,
  org_id,
  venue_id,
  name,
  description,
  start_at,
  end_at,
  poster_url,
  created_at,
  updated_at;

-- name: DeleteEvent :exec
DELETE FROM event
WHERE id = $1;

-- name: CountEventEntriesByEventID :one
SELECT COUNT(*)::bigint AS count
FROM event_entry
WHERE event_id = $1;

-- name: CountEventSpeakersByEventID :one
SELECT COUNT(*)::bigint AS count
FROM event_speaker
WHERE event_id = $1;

-- name: InsertEventSpeaker :one
INSERT INTO event_speaker (
  id,
  event_id,
  user_id,
  name,
  email,
  title,
  created_at,
  updated_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $7
)
RETURNING
  id,
  event_id,
  user_id,
  name,
  email,
  title,
  created_at,
  updated_at;

-- name: GetEventSpeakerByID :one
SELECT
  id,
  event_id,
  user_id,
  name,
  email,
  title,
  created_at,
  updated_at
FROM event_speaker
WHERE id = $1;

-- name: ListEventSpeakersByEventID :many
SELECT
  id,
  event_id,
  user_id,
  name,
  email,
  title,
  created_at,
  updated_at
FROM event_speaker
WHERE event_id = $1
ORDER BY created_at ASC;

-- name: UpdateEventSpeaker :one
UPDATE event_speaker
SET
  user_id = $2,
  name = $3,
  email = $4,
  title = $5,
  updated_at = $6
WHERE id = $1
RETURNING
  id,
  event_id,
  user_id,
  name,
  email,
  title,
  created_at,
  updated_at;

-- name: DeleteEventSpeaker :exec
DELETE FROM event_speaker
WHERE id = $1;

-- name: InsertEventRegistration :one
INSERT INTO event_registration (
  id,
  event_id,
  name,
  email,
  organization,
  created_at
) VALUES (
  $1, $2, $3, $4, $5, $6
)
RETURNING
  id,
  event_id,
  name,
  email,
  organization,
  created_at;

-- name: GetEventRegistrationByID :one
SELECT
  id,
  event_id,
  name,
  email,
  organization,
  created_at
FROM event_registration
WHERE id = $1;

-- name: ListEventRegistrationsByEventID :many
SELECT
  id,
  event_id,
  name,
  email,
  organization,
  created_at
FROM event_registration
WHERE event_id = $1
ORDER BY created_at ASC;

-- name: InsertEventEntry :one
INSERT INTO event_entry (
  id,
  event_id,
  kind,
  registration_id,
  attendee_name,
  email,
  organization,
  gate_note,
  entered_by,
  entered_at,
  updated_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $10
)
RETURNING
  id,
  event_id,
  kind,
  registration_id,
  attendee_name,
  email,
  organization,
  gate_note,
  entered_by,
  entered_at,
  updated_at;

-- name: GetEventEntryByID :one
SELECT
  id,
  event_id,
  kind,
  registration_id,
  attendee_name,
  email,
  organization,
  gate_note,
  entered_by,
  entered_at,
  updated_at
FROM event_entry
WHERE id = $1;

-- name: ListEventEntriesByEventID :many
SELECT
  id,
  event_id,
  kind,
  registration_id,
  attendee_name,
  email,
  organization,
  gate_note,
  entered_by,
  entered_at,
  updated_at
FROM event_entry
WHERE event_id = $1
ORDER BY entered_at DESC;

-- name: UpdateEventEntry :one
UPDATE event_entry
SET
  attendee_name = $2,
  email = $3,
  organization = $4,
  gate_note = $5,
  updated_at = $6
WHERE id = $1
RETURNING
  id,
  event_id,
  kind,
  registration_id,
  attendee_name,
  email,
  organization,
  gate_note,
  entered_by,
  entered_at,
  updated_at;

-- name: DeleteEventEntry :exec
DELETE FROM event_entry
WHERE id = $1;
