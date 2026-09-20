-- name: InsertTransportRequest :one
INSERT INTO transport_request (
  id,
  org_id,
  status,
  requester_user_id,
  guest_name,
  guest_email,
  notes,
  pickup_location,
  pickup_maps_url,
  expected_at,
  fleet_registration,
  fleet_driver_name,
  fleet_driver_contact,
  fleet_car_model,
  cancellation_reason,
  created_at,
  updated_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $16
)
RETURNING
  id,
  org_id,
  status,
  requester_user_id,
  guest_name,
  guest_email,
  notes,
  pickup_location,
  pickup_maps_url,
  expected_at,
  fleet_registration,
  fleet_driver_name,
  fleet_driver_contact,
  fleet_car_model,
  cancellation_reason,
  created_at,
  updated_at;

-- name: GetTransportRequestByID :one
SELECT
  id,
  org_id,
  status,
  requester_user_id,
  guest_name,
  guest_email,
  notes,
  pickup_location,
  pickup_maps_url,
  expected_at,
  fleet_registration,
  fleet_driver_name,
  fleet_driver_contact,
  fleet_car_model,
  cancellation_reason,
  created_at,
  updated_at
FROM transport_request
WHERE id = $1;

-- name: ListTransportRequestsByOrgID :many
SELECT
  id,
  org_id,
  status,
  requester_user_id,
  guest_name,
  guest_email,
  notes,
  pickup_location,
  pickup_maps_url,
  expected_at,
  fleet_registration,
  fleet_driver_name,
  fleet_driver_contact,
  fleet_car_model,
  cancellation_reason,
  created_at,
  updated_at
FROM transport_request
WHERE org_id = $1
  AND (
    sqlc.narg('status')::text IS NULL
    OR status = sqlc.narg('status')
  )
ORDER BY expected_at ASC;

-- name: GetActiveTransportRequestByRequester :one
SELECT
  id,
  org_id,
  status,
  requester_user_id,
  guest_name,
  guest_email,
  notes,
  pickup_location,
  pickup_maps_url,
  expected_at,
  fleet_registration,
  fleet_driver_name,
  fleet_driver_contact,
  fleet_car_model,
  cancellation_reason,
  created_at,
  updated_at
FROM transport_request
WHERE requester_user_id = $1
  AND status IN ('NEW', 'ALLOTTED')
ORDER BY created_at DESC
LIMIT 1;

-- name: UpdateTransportRequest :one
UPDATE transport_request
SET
  status = $2,
  fleet_registration = $3,
  fleet_driver_name = $4,
  fleet_driver_contact = $5,
  fleet_car_model = $6,
  cancellation_reason = $7,
  updated_at = $8
WHERE id = $1
RETURNING
  id,
  org_id,
  status,
  requester_user_id,
  guest_name,
  guest_email,
  notes,
  pickup_location,
  pickup_maps_url,
  expected_at,
  fleet_registration,
  fleet_driver_name,
  fleet_driver_contact,
  fleet_car_model,
  cancellation_reason,
  created_at,
  updated_at;

-- name: InsertTransportNotification :one
INSERT INTO transport_notification (
  id,
  request_id,
  audience,
  subject,
  message,
  extras,
  sent_by,
  sent_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8
)
RETURNING
  id,
  request_id,
  audience,
  subject,
  message,
  extras,
  sent_by,
  sent_at;

-- name: ListTransportNotificationsByRequestID :many
SELECT
  id,
  request_id,
  audience,
  subject,
  message,
  extras,
  sent_by,
  sent_at
FROM transport_notification
WHERE request_id = $1
ORDER BY sent_at DESC;
