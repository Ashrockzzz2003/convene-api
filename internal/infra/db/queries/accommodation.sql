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
  notes,
  created_at,
  updated_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $8
)
RETURNING
  id,
  pool_id,
  number,
  floor,
  room_type,
  capacity,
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
  notes,
  created_at,
  updated_at
FROM accommodation_room
WHERE id = $1;

-- name: ListAccommodationRoomsByPoolID :many
SELECT
  id,
  pool_id,
  number,
  floor,
  room_type,
  capacity,
  notes,
  created_at,
  updated_at
FROM accommodation_room
WHERE pool_id = $1
ORDER BY number ASC;

-- name: UpdateAccommodationRoom :one
UPDATE accommodation_room
SET
  number = $2,
  floor = $3,
  room_type = $4,
  capacity = $5,
  notes = $6,
  updated_at = $7
WHERE id = $1
RETURNING
  id,
  pool_id,
  number,
  floor,
  room_type,
  capacity,
  notes,
  created_at,
  updated_at;

-- name: DeleteAccommodationRoom :exec
DELETE FROM accommodation_room
WHERE id = $1;

-- name: CountAccommodationAllotmentsByRoomID :one
SELECT COUNT(*)::bigint AS count
FROM accommodation_allotment
WHERE room_id = $1;

-- name: InsertAccommodationAllotment :one
INSERT INTO accommodation_allotment (
  id,
  room_id,
  user_id,
  guest_name,
  guest_email,
  notes,
  check_in_at,
  check_out_at,
  allotted_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9
)
RETURNING
  id,
  room_id,
  user_id,
  guest_name,
  guest_email,
  notes,
  check_in_at,
  check_out_at,
  allotted_at;

-- name: GetAccommodationAllotmentByID :one
SELECT
  id,
  room_id,
  user_id,
  guest_name,
  guest_email,
  notes,
  check_in_at,
  check_out_at,
  allotted_at
FROM accommodation_allotment
WHERE id = $1;

-- name: ListAccommodationAllotmentsByRoomID :many
SELECT
  id,
  room_id,
  user_id,
  guest_name,
  guest_email,
  notes,
  check_in_at,
  check_out_at,
  allotted_at
FROM accommodation_allotment
WHERE room_id = $1
ORDER BY allotted_at ASC;

-- name: ListAccommodationAllotmentsByPoolID :many
SELECT
  a.id,
  a.room_id,
  a.user_id,
  a.guest_name,
  a.guest_email,
  a.notes,
  a.check_in_at,
  a.check_out_at,
  a.allotted_at
FROM accommodation_allotment AS a
JOIN accommodation_room AS r
  ON r.id = a.room_id
WHERE r.pool_id = $1
ORDER BY a.allotted_at ASC;

-- name: GetAccommodationAllotmentByUserID :one
SELECT
  id,
  room_id,
  user_id,
  guest_name,
  guest_email,
  notes,
  check_in_at,
  check_out_at,
  allotted_at
FROM accommodation_allotment
WHERE user_id = $1
ORDER BY allotted_at DESC
LIMIT 1;

-- name: UpdateAccommodationAllotment :one
UPDATE accommodation_allotment
SET
  notes = $2,
  check_in_at = $3,
  check_out_at = $4
WHERE id = $1
RETURNING
  id,
  room_id,
  user_id,
  guest_name,
  guest_email,
  notes,
  check_in_at,
  check_out_at,
  allotted_at;

-- name: DeleteAccommodationAllotment :exec
DELETE FROM accommodation_allotment
WHERE id = $1;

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
