-- name: InsertProcurement :one
INSERT INTO procurement (
  id,
  org_id,
  vertical_org_id,
  venue_id,
  event_id,
  title,
  description,
  amount_cents,
  status,
  requested_by_user_id,
  rejection_reason,
  created_at,
  updated_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13
) RETURNING
  id,
  org_id,
  vertical_org_id,
  venue_id,
  event_id,
  title,
  description,
  amount_cents,
  status,
  requested_by_user_id,
  rejection_reason,
  created_at,
  updated_at;

-- name: GetProcurementByID :one
SELECT
  id,
  org_id,
  vertical_org_id,
  venue_id,
  event_id,
  title,
  description,
  amount_cents,
  status,
  requested_by_user_id,
  rejection_reason,
  created_at,
  updated_at
FROM procurement
WHERE id = $1;

-- name: ListProcurements :many
SELECT
  id,
  org_id,
  vertical_org_id,
  venue_id,
  event_id,
  title,
  description,
  amount_cents,
  status,
  requested_by_user_id,
  rejection_reason,
  created_at,
  updated_at
FROM procurement
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: UpdateProcurement :one
UPDATE procurement
SET
  title = $2,
  description = $3,
  amount_cents = $4,
  venue_id = $5,
  event_id = $6,
  updated_at = $7
WHERE id = $1
  AND status = 'DRAFT'
RETURNING
  id,
  org_id,
  vertical_org_id,
  venue_id,
  event_id,
  title,
  description,
  amount_cents,
  status,
  requested_by_user_id,
  rejection_reason,
  created_at,
  updated_at;

-- name: UpdateProcurementStatus :one
UPDATE procurement
SET
  status = $2,
  rejection_reason = $3,
  updated_at = $4
WHERE id = $1
  AND status = sqlc.arg(from_status)
RETURNING
  id,
  org_id,
  vertical_org_id,
  venue_id,
  event_id,
  title,
  description,
  amount_cents,
  status,
  requested_by_user_id,
  rejection_reason,
  created_at,
  updated_at;

-- name: InsertProcurementComment :one
INSERT INTO procurement_comment (
  id,
  procurement_id,
  author_user_id,
  body,
  created_at
) VALUES (
  $1, $2, $3, $4, $5
) RETURNING
  id,
  procurement_id,
  author_user_id,
  body,
  created_at,
  deleted_at;

-- name: ListProcurementComments :many
SELECT
  id,
  procurement_id,
  author_user_id,
  body,
  created_at,
  deleted_at
FROM procurement_comment
WHERE procurement_id = $1
  AND deleted_at IS NULL
ORDER BY created_at ASC;

-- name: SoftDeleteProcurementComment :execrows
UPDATE procurement_comment
SET deleted_at = $3
WHERE id = $1
  AND procurement_id = $2
  AND deleted_at IS NULL;

-- name: InsertProcurementTimeline :one
INSERT INTO procurement_timeline (
  id,
  procurement_id,
  kind,
  message,
  detail,
  actor_user_id,
  occurred_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7
) RETURNING
  id,
  procurement_id,
  kind,
  message,
  detail,
  actor_user_id,
  occurred_at;

-- name: ListProcurementTimeline :many
SELECT
  id,
  procurement_id,
  kind,
  message,
  detail,
  actor_user_id,
  occurred_at
FROM procurement_timeline
WHERE procurement_id = $1
ORDER BY occurred_at DESC;

-- name: InsertBillTimeline :one
INSERT INTO bill_timeline (
  id,
  bill_id,
  kind,
  message,
  detail,
  actor_user_id,
  occurred_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7
) RETURNING
  id,
  bill_id,
  kind,
  message,
  detail,
  actor_user_id,
  occurred_at;

-- name: ListBillTimeline :many
SELECT
  id,
  bill_id,
  kind,
  message,
  detail,
  actor_user_id,
  occurred_at
FROM bill_timeline
WHERE bill_id = $1
ORDER BY occurred_at DESC;

-- name: InsertBill :one
INSERT INTO bill (
  id,
  procurement_id,
  org_id,
  vertical_org_id,
  file_name,
  file_type,
  storage_key,
  size_bytes,
  amount_cents,
  status,
  uploaded_by_user_id,
  rejection_reason,
  created_at,
  updated_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14
) RETURNING
  id,
  procurement_id,
  org_id,
  vertical_org_id,
  file_name,
  file_type,
  storage_key,
  size_bytes,
  amount_cents,
  status,
  uploaded_by_user_id,
  rejection_reason,
  created_at,
  updated_at;

-- name: GetBillByID :one
SELECT
  id,
  procurement_id,
  org_id,
  vertical_org_id,
  file_name,
  file_type,
  storage_key,
  size_bytes,
  amount_cents,
  status,
  uploaded_by_user_id,
  rejection_reason,
  created_at,
  updated_at
FROM bill
WHERE id = $1;

-- name: ListBillsByProcurementID :many
SELECT
  id,
  procurement_id,
  org_id,
  vertical_org_id,
  file_name,
  file_type,
  storage_key,
  size_bytes,
  amount_cents,
  status,
  uploaded_by_user_id,
  rejection_reason,
  created_at,
  updated_at
FROM bill
WHERE procurement_id = $1
ORDER BY created_at DESC;

-- name: ListBills :many
SELECT
  id,
  procurement_id,
  org_id,
  vertical_org_id,
  file_name,
  file_type,
  storage_key,
  size_bytes,
  amount_cents,
  status,
  uploaded_by_user_id,
  rejection_reason,
  created_at,
  updated_at
FROM bill
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: UpdateBillStatus :one
UPDATE bill
SET
  status = $2,
  rejection_reason = $3,
  updated_at = $4
WHERE id = $1
  AND status = sqlc.arg(from_status)
RETURNING
  id,
  procurement_id,
  org_id,
  vertical_org_id,
  file_name,
  file_type,
  storage_key,
  size_bytes,
  amount_cents,
  status,
  uploaded_by_user_id,
  rejection_reason,
  created_at,
  updated_at;

-- name: UpdateBillAmount :one
UPDATE bill
SET
  amount_cents = $2,
  updated_at = $3
WHERE id = $1
RETURNING
  id,
  procurement_id,
  org_id,
  vertical_org_id,
  file_name,
  file_type,
  storage_key,
  size_bytes,
  amount_cents,
  status,
  uploaded_by_user_id,
  rejection_reason,
  created_at,
  updated_at;

-- name: DeleteBill :execrows
DELETE FROM bill
WHERE id = $1
  AND status = 'DRAFT';
