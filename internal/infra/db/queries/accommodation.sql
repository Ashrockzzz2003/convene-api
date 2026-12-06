-- name: InsertAccommodationPool :one
INSERT INTO accommodation_pool (
  id,
  org_id,
  name,
  location,
  created_at,
  updated_at
) VALUES (
  $1, $2, $3, $4, $5, $5
)
RETURNING
  id,
  org_id,
  name,
  location,
  created_at,
  updated_at;

-- name: GetAccommodationPoolByID :one
SELECT
  id,
  org_id,
  name,
  location,
  created_at,
  updated_at
FROM accommodation_pool
WHERE id = $1;

-- name: ListAccommodationPoolsByOrgID :many
SELECT
  id,
  org_id,
  name,
  location,
  created_at,
  updated_at
FROM accommodation_pool
WHERE org_id = $1
ORDER BY name ASC;

-- name: UpdateAccommodationPool :one
UPDATE accommodation_pool
SET
  name = $2,
  location = $3,
  updated_at = $4
WHERE id = $1
RETURNING
  id,
  org_id,
  name,
  location,
  created_at,
  updated_at;

-- name: DeleteAccommodationPool :exec
DELETE FROM accommodation_pool
WHERE id = $1;

-- name: CountAccommodationRoomsByPoolID :one
SELECT COUNT(*)::bigint AS count
FROM accommodation_room
WHERE pool_id = $1;

-- name: InsertAccommodationRoom :one
INSERT INTO accommodation_room (
  id,
  pool_id,
  number,
  floor,
  room_type,
  capacity,
  gender,
  ac,
  attached_bathroom,
  notes,
  created_at,
  updated_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $11
)
RETURNING
  id,
  pool_id,
  number,
  floor,
  room_type,
  capacity,
  gender,
  ac,
  attached_bathroom,
  notes,
  created_at,
  updated_at;

-- name: GetAccommodationRoomByID :one
SELECT
  id,
  pool_id,
  number,
  floor,
  room_type,
  capacity,
  gender,
  ac,
  attached_bathroom,
  notes,
  created_at,
  updated_at
FROM accommodation_room
WHERE id = $1;

-- name: GetAccommodationRoomByIDForUpdate :one
SELECT
  id,
  pool_id,
  number,
  floor,
  room_type,
  capacity,
  gender,
  ac,
  attached_bathroom,
  notes,
  created_at,
  updated_at
FROM accommodation_room
WHERE id = $1
FOR UPDATE;

-- name: ListAccommodationRoomsByPoolID :many
SELECT
  id,
  pool_id,
  number,
  floor,
  room_type,
  capacity,
  gender,
  ac,
  attached_bathroom,
  notes,
  created_at,
  updated_at
FROM accommodation_room
WHERE pool_id = $1
ORDER BY number ASC;

-- name: ListAccommodationRoomsWithOccupancyByOrgID :many
SELECT
  r.id,
  r.pool_id,
  p.name AS pool_name,
  p.location AS pool_location,
  r.number,
  r.floor,
  r.room_type,
  r.capacity,
  r.gender,
  r.ac,
  r.attached_bathroom,
  r.notes,
  r.created_at,
  r.updated_at,
  (
    SELECT COUNT(*)::int
    FROM accommodation_allotment AS a
    WHERE a.room_id = r.id
      AND (
        a.status = 'CONFIRMED'
        OR (a.status = 'PENDING' AND a.expires_at > sqlc.arg('now')::timestamp)
      )
      AND a.check_in_at < sqlc.arg('check_out')::timestamp
      AND a.check_out_at > sqlc.arg('check_in')::timestamp
  ) AS occupied
FROM accommodation_room AS r
JOIN accommodation_pool AS p
  ON p.id = r.pool_id
WHERE p.org_id = sqlc.arg('org_id')
  AND (sqlc.narg('gender')::text IS NULL OR r.gender = sqlc.narg('gender')::text)
  AND (sqlc.narg('ac')::boolean IS NULL OR r.ac = sqlc.narg('ac')::boolean)
  AND (sqlc.narg('attached_bathroom')::boolean IS NULL OR r.attached_bathroom = sqlc.narg('attached_bathroom')::boolean)
  AND (sqlc.narg('sharing')::boolean IS NULL OR (r.capacity > 1) = sqlc.narg('sharing')::boolean)
ORDER BY occupied DESC, p.name ASC, r.floor ASC, r.number ASC;

-- name: UpdateAccommodationRoom :one
UPDATE accommodation_room
SET
  number = $2,
  floor = $3,
  room_type = $4,
  capacity = $5,
  gender = $6,
  ac = $7,
  attached_bathroom = $8,
  notes = $9,
  updated_at = $10
WHERE id = $1
RETURNING
  id,
  pool_id,
  number,
  floor,
  room_type,
  capacity,
  gender,
  ac,
  attached_bathroom,
  notes,
  created_at,
  updated_at;

-- name: UpdateAccommodationRoomPoolID :one
UPDATE accommodation_room
SET
  pool_id = $2,
  updated_at = $3
WHERE id = $1
RETURNING
  id,
  pool_id,
  number,
  floor,
  room_type,
  capacity,
  gender,
  ac,
  attached_bathroom,
  notes,
  created_at,
  updated_at;

-- name: DeleteAccommodationRoom :exec
DELETE FROM accommodation_room
WHERE id = $1;

-- Active = occupies a bed: CONFIRMED, or PENDING whose hold has not lapsed.

-- name: CountActiveAccommodationAllotmentsByRoomID :one
SELECT COUNT(*)::bigint AS count
FROM accommodation_allotment
WHERE room_id = $1
  AND (
    status = 'CONFIRMED'
    OR (status = 'PENDING' AND expires_at > sqlc.arg('now')::timestamp)
  )
  AND check_in_at < sqlc.arg('check_out')::timestamp
  AND check_out_at > sqlc.arg('check_in')::timestamp;

-- name: InsertAccommodationAllotment :one
INSERT INTO accommodation_allotment (
  id,
  room_id,
  user_id,
  guest_name,
  guest_email,
  guest_phone,
  guest_gender,
  status,
  source,
  partner_ref,
  registration_transaction_ids,
  notes,
  check_in_at,
  check_out_at,
  expires_at,
  confirmed_at,
  allotted_at,
  updated_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $17
)
RETURNING
  id,
  room_id,
  user_id,
  guest_name,
  guest_email,
  guest_phone,
  guest_gender,
  status,
  source,
  partner_ref,
  registration_transaction_ids,
  payment_transaction_id,
  payment_amount,
  paid_at,
  notes,
  check_in_at,
  check_out_at,
  expires_at,
  confirmed_at,
  allotted_at,
  updated_at;

-- name: GetAccommodationAllotmentByID :one
SELECT
  id,
  room_id,
  user_id,
  guest_name,
  guest_email,
  guest_phone,
  guest_gender,
  status,
  source,
  partner_ref,
  registration_transaction_ids,
  payment_transaction_id,
  payment_amount,
  paid_at,
  notes,
  check_in_at,
  check_out_at,
  expires_at,
  confirmed_at,
  allotted_at,
  updated_at
FROM accommodation_allotment
WHERE id = $1;

-- name: GetAccommodationAllotmentByIDForUpdate :one
SELECT
  id,
  room_id,
  user_id,
  guest_name,
  guest_email,
  guest_phone,
  guest_gender,
  status,
  source,
  partner_ref,
  registration_transaction_ids,
  payment_transaction_id,
  payment_amount,
  paid_at,
  notes,
  check_in_at,
  check_out_at,
  expires_at,
  confirmed_at,
  allotted_at,
  updated_at
FROM accommodation_allotment
WHERE id = $1
FOR UPDATE;

-- name: ListActiveAccommodationAllotmentsByGuestEmail :many
SELECT
  id,
  room_id,
  user_id,
  guest_name,
  guest_email,
  guest_phone,
  guest_gender,
  status,
  source,
  partner_ref,
  registration_transaction_ids,
  payment_transaction_id,
  payment_amount,
  paid_at,
  notes,
  check_in_at,
  check_out_at,
  expires_at,
  confirmed_at,
  allotted_at,
  updated_at
FROM accommodation_allotment
WHERE guest_email = $1
  AND (
    status = 'CONFIRMED'
    OR (status = 'PENDING' AND expires_at > sqlc.arg('now')::timestamp)
  )
ORDER BY check_in_at ASC;

-- name: ListActiveAccommodationAllotmentsByRoomID :many
SELECT
  id,
  room_id,
  user_id,
  guest_name,
  guest_email,
  guest_phone,
  guest_gender,
  status,
  source,
  partner_ref,
  registration_transaction_ids,
  payment_transaction_id,
  payment_amount,
  paid_at,
  notes,
  check_in_at,
  check_out_at,
  expires_at,
  confirmed_at,
  allotted_at,
  updated_at
FROM accommodation_allotment
WHERE room_id = $1
  AND (
    status = 'CONFIRMED'
    OR (status = 'PENDING' AND expires_at > sqlc.arg('now')::timestamp)
  )
ORDER BY allotted_at ASC;

-- name: GetActiveAccommodationAllotmentByUserID :one
SELECT
  id,
  room_id,
  user_id,
  guest_name,
  guest_email,
  guest_phone,
  guest_gender,
  status,
  source,
  partner_ref,
  registration_transaction_ids,
  payment_transaction_id,
  payment_amount,
  paid_at,
  notes,
  check_in_at,
  check_out_at,
  expires_at,
  confirmed_at,
  allotted_at,
  updated_at
FROM accommodation_allotment
WHERE user_id = $1
  AND (
    status = 'CONFIRMED'
    OR (status = 'PENDING' AND expires_at > sqlc.arg('now')::timestamp)
  )
ORDER BY allotted_at DESC
LIMIT 1;

-- name: UpdateAccommodationAllotment :one
UPDATE accommodation_allotment
SET
  room_id = $2,
  notes = $3,
  check_in_at = $4,
  check_out_at = $5,
  updated_at = $6
WHERE id = $1
RETURNING
  id,
  room_id,
  user_id,
  guest_name,
  guest_email,
  guest_phone,
  guest_gender,
  status,
  source,
  partner_ref,
  registration_transaction_ids,
  payment_transaction_id,
  payment_amount,
  paid_at,
  notes,
  check_in_at,
  check_out_at,
  expires_at,
  confirmed_at,
  allotted_at,
  updated_at;

-- name: ConfirmAccommodationAllotment :one
UPDATE accommodation_allotment
SET
  status = 'CONFIRMED',
  payment_transaction_id = $2,
  payment_amount = $3,
  paid_at = $4,
  confirmed_at = $5,
  updated_at = $5
WHERE id = $1
  AND status = 'PENDING'
RETURNING
  id,
  room_id,
  user_id,
  guest_name,
  guest_email,
  guest_phone,
  guest_gender,
  status,
  source,
  partner_ref,
  registration_transaction_ids,
  payment_transaction_id,
  payment_amount,
  paid_at,
  notes,
  check_in_at,
  check_out_at,
  expires_at,
  confirmed_at,
  allotted_at,
  updated_at;

-- name: ExpireStaleAccommodationAllotments :execrows
UPDATE accommodation_allotment
SET
  status = 'EXPIRED',
  updated_at = sqlc.arg('now')::timestamp
WHERE status = 'PENDING'
  AND expires_at <= sqlc.arg('now')::timestamp;

-- name: DeleteAccommodationAllotment :exec
DELETE FROM accommodation_allotment
WHERE id = $1;

-- name: PatchAccommodationAllotmentSyncFields :one
UPDATE accommodation_allotment
SET
  registration_transaction_ids = $2,
  updated_at = $3
WHERE id = $1
RETURNING
  id,
  room_id,
  user_id,
  guest_name,
  guest_email,
  guest_phone,
  guest_gender,
  status,
  source,
  partner_ref,
  registration_transaction_ids,
  payment_transaction_id,
  payment_amount,
  paid_at,
  notes,
  check_in_at,
  check_out_at,
  expires_at,
  confirmed_at,
  allotted_at,
  updated_at;

-- name: ListActiveAccommodationAllotmentsByOrgID :many
SELECT
  a.id,
  a.room_id,
  a.user_id,
  a.guest_name,
  a.guest_email,
  a.guest_phone,
  a.guest_gender,
  a.status,
  a.source,
  a.partner_ref,
  a.registration_transaction_ids,
  a.payment_transaction_id,
  a.payment_amount,
  a.paid_at,
  a.notes,
  a.check_in_at,
  a.check_out_at,
  a.expires_at,
  a.confirmed_at,
  a.allotted_at,
  a.updated_at
FROM accommodation_allotment a
JOIN accommodation_room r
  ON r.id = a.room_id
JOIN accommodation_pool p
  ON p.id = r.pool_id
WHERE p.org_id = sqlc.arg('org_id')
  AND (
    a.status = 'CONFIRMED'
    OR (a.status = 'PENDING' AND a.expires_at > sqlc.arg('now')::timestamp)
  )
ORDER BY a.guest_email ASC;

-- name: InsertAccommodationRequest :one
INSERT INTO accommodation_request (
  id,
  org_id,
  user_id,
  status,
  check_in_at,
  check_out_at,
  created_at,
  updated_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $7
)
RETURNING
  id,
  org_id,
  user_id,
  status,
  check_in_at,
  check_out_at,
  created_at,
  updated_at;

-- name: GetOpenAccommodationRequestByUserID :one
SELECT
  id,
  org_id,
  user_id,
  status,
  check_in_at,
  check_out_at,
  created_at,
  updated_at
FROM accommodation_request
WHERE user_id = $1
  AND status = 'REQUESTED'
LIMIT 1;

-- name: CancelAccommodationRequestByUserID :exec
UPDATE accommodation_request
SET
  status = 'CANCELLED',
  updated_at = $2
WHERE user_id = $1
  AND status = 'REQUESTED';
