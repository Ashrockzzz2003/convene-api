-- name: InsertApprovalCase :one
INSERT INTO approval_case (
  id,
  subject_type,
  subject_id,
  policy_key,
  proposer_user_id,
  status,
  created_at,
  updated_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8
) RETURNING
  id,
  subject_type,
  subject_id,
  policy_key,
  proposer_user_id,
  status,
  created_at,
  updated_at;

-- name: GetApprovalCaseBySubject :one
SELECT
  id,
  subject_type,
  subject_id,
  policy_key,
  proposer_user_id,
  status,
  created_at,
  updated_at
FROM approval_case
WHERE subject_type = $1
  AND subject_id = $2;

-- name: UpdateApprovalCaseStatus :one
UPDATE approval_case
SET
  status = $2,
  updated_at = $3
WHERE id = $1
  AND status = sqlc.arg(from_status)
RETURNING
  id,
  subject_type,
  subject_id,
  policy_key,
  proposer_user_id,
  status,
  created_at,
  updated_at;

-- name: InsertApprovalAssignee :one
INSERT INTO approval_assignee (
  id,
  case_id,
  stage,
  kind,
  org_id,
  role_id,
  user_id,
  required,
  skipped,
  status,
  reason,
  decided_at,
  created_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13
) RETURNING
  id,
  case_id,
  stage,
  kind,
  org_id,
  role_id,
  user_id,
  required,
  skipped,
  status,
  reason,
  decided_at,
  created_at;

-- name: ListApprovalAssigneesByCaseID :many
SELECT
  a.id,
  a.case_id,
  a.stage,
  a.kind,
  a.org_id,
  a.role_id,
  a.user_id,
  a.required,
  a.skipped,
  a.status,
  a.reason,
  a.decided_at,
  a.created_at,
  o.slug AS org_slug,
  r.name AS role_name,
  u.name AS user_name,
  u.email_normalized AS user_email
FROM approval_assignee a
LEFT JOIN org o
  ON o.id = a.org_id
LEFT JOIN role r
  ON r.id = a.role_id
LEFT JOIN "user" u
  ON u.id = a.user_id
WHERE a.case_id = $1
ORDER BY
  a.kind ASC,
  a.stage ASC NULLS LAST,
  a.created_at ASC;

-- name: GetApprovalAssigneeByID :one
SELECT
  id,
  case_id,
  stage,
  kind,
  org_id,
  role_id,
  user_id,
  required,
  skipped,
  status,
  reason,
  decided_at,
  created_at
FROM approval_assignee
WHERE id = $1;

-- name: UpdateApprovalAssigneeDecision :one
UPDATE approval_assignee
SET
  user_id = COALESCE($2, user_id),
  status = $3,
  reason = $4,
  decided_at = $5,
  skipped = $6
WHERE id = $1
  AND status = 'PENDING'
RETURNING
  id,
  case_id,
  stage,
  kind,
  org_id,
  role_id,
  user_id,
  required,
  skipped,
  status,
  reason,
  decided_at,
  created_at;

-- name: DeleteApprovalAssigneesBySubject :exec
DELETE FROM approval_assignee
WHERE case_id IN (
  SELECT id
  FROM approval_case
  WHERE subject_type = $1
    AND subject_id = $2
);

-- name: DeleteApprovalCaseBySubject :exec
DELETE FROM approval_case
WHERE subject_type = $1
  AND subject_id = $2;

-- name: DeleteApprovalOptionalAssigneePending :execrows
DELETE FROM approval_assignee
WHERE case_id = $1
  AND user_id = $2
  AND kind = 'OPTIONAL'
  AND status = 'PENDING';

-- name: ResetApprovalDecidedAssignees :exec
UPDATE approval_assignee
SET
  status = 'PENDING',
  reason = NULL,
  decided_at = NULL,
  skipped = false
WHERE case_id = $1
  AND skipped = false
  AND status <> 'PENDING';

-- name: ResetApprovalAssigneesByKind :exec
UPDATE approval_assignee
SET
  status = 'PENDING',
  reason = NULL,
  decided_at = NULL,
  skipped = false
WHERE case_id = $1
  AND kind = $2
  AND skipped = false
  AND status <> 'PENDING';

-- name: UserHoldsOrgRole :one
SELECT EXISTS (
  SELECT 1
  FROM org_member om
  JOIN org_member_role omr
    ON omr.org_member_id = om.id
  WHERE om.org_id = $1
    AND om.user_id = $2
    AND omr.role_id = $3
    AND om.state = 'active'
) AS holds;
