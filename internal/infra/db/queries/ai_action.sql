-- name: InsertAIAction :exec
INSERT INTO ai_action (
  id,
  tool_name,
  http_method,
  request_path,
  request_query,
  request_body,
  body_sha256,
  destructive,
  summary,
  context_link,
  status,
  proposer_user_id,
  expires_at,
  created_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14
);

-- name: GetAIActionByID :one
SELECT
  a.id,
  a.tool_name,
  a.http_method,
  a.request_path,
  a.request_query,
  a.request_body,
  a.body_sha256,
  a.destructive,
  a.summary,
  a.context_link,
  a.status,
  a.proposer_user_id,
  p.email_normalized AS proposer_email,
  p.name AS proposer_name,
  a.decided_by_user_id,
  d.email_normalized AS decided_by_email,
  d.name AS decided_by_name,
  a.decision_note,
  a.decided_at,
  a.expires_at,
  a.executed_status_code,
  a.executed_response_body,
  a.executed_at,
  a.created_at
FROM ai_action a
JOIN "user" p
  ON p.id = a.proposer_user_id
LEFT JOIN "user" d
  ON d.id = a.decided_by_user_id
WHERE a.id = $1;

-- name: ListAIActions :many
SELECT
  a.id,
  a.tool_name,
  a.http_method,
  a.request_path,
  a.request_query,
  a.request_body,
  a.body_sha256,
  a.destructive,
  a.summary,
  a.context_link,
  a.status,
  a.proposer_user_id,
  p.email_normalized AS proposer_email,
  p.name AS proposer_name,
  a.decided_by_user_id,
  d.email_normalized AS decided_by_email,
  d.name AS decided_by_name,
  a.decision_note,
  a.decided_at,
  a.expires_at,
  a.executed_status_code,
  a.executed_response_body,
  a.executed_at,
  a.created_at
FROM ai_action a
JOIN "user" p
  ON p.id = a.proposer_user_id
LEFT JOIN "user" d
  ON d.id = a.decided_by_user_id
WHERE (
    sqlc.narg('proposer_user_id')::uuid IS NULL
    OR a.proposer_user_id = sqlc.narg('proposer_user_id')::uuid
  )
  AND (
    sqlc.narg('tool_name')::text IS NULL
    OR a.tool_name = sqlc.narg('tool_name')::text
  )
  AND (
    sqlc.narg('status')::text IS NULL
    OR (
      sqlc.narg('status')::text = 'PENDING'
      AND a.status = 'PENDING'
      AND a.expires_at > sqlc.arg('now_ts')::timestamp
    )
    OR (
      sqlc.narg('status')::text = 'EXPIRED'
      AND (
        a.status = 'EXPIRED'
        OR (a.status = 'PENDING' AND a.expires_at <= sqlc.arg('now_ts')::timestamp)
      )
    )
    OR (
      sqlc.narg('status')::text NOT IN ('PENDING', 'EXPIRED')
      AND a.status = sqlc.narg('status')::text
    )
  )
ORDER BY
  a.created_at DESC,
  a.id DESC
LIMIT sqlc.arg('limit_rows')::integer
OFFSET sqlc.arg('offset_rows')::integer;

-- name: ClaimAIActionForExecution :one
UPDATE ai_action
SET
  status = 'EXECUTING',
  decided_by_user_id = sqlc.arg('decided_by_user_id'),
  decision_note = sqlc.narg('decision_note'),
  decided_at = sqlc.arg('decided_at')
WHERE id = sqlc.arg('id')
  AND proposer_user_id = sqlc.arg('proposer_user_id')
  AND status = 'PENDING'
  AND expires_at > sqlc.arg('decided_at')
RETURNING
  id,
  tool_name,
  http_method,
  request_path,
  request_query,
  request_body,
  body_sha256,
  destructive,
  summary,
  context_link,
  status,
  proposer_user_id,
  decided_by_user_id,
  decision_note,
  decided_at,
  expires_at,
  executed_status_code,
  executed_response_body,
  executed_at,
  created_at;

-- name: CompleteAIActionExecution :execrows
UPDATE ai_action
SET
  status = sqlc.arg('status'),
  executed_status_code = sqlc.arg('executed_status_code'),
  executed_response_body = sqlc.arg('executed_response_body'),
  executed_at = sqlc.arg('executed_at')
WHERE id = sqlc.arg('id')
  AND status = 'EXECUTING';

-- name: RejectAIAction :execrows
UPDATE ai_action
SET
  status = 'REJECTED',
  decided_by_user_id = sqlc.arg('decided_by_user_id'),
  decision_note = sqlc.narg('decision_note'),
  decided_at = sqlc.arg('decided_at')
WHERE id = sqlc.arg('id')
  AND status = 'PENDING'
  AND expires_at > sqlc.arg('decided_at');

-- name: CancelAIAction :execrows
UPDATE ai_action
SET
  status = 'CANCELLED',
  decided_by_user_id = sqlc.arg('decided_by_user_id'),
  decision_note = sqlc.narg('decision_note'),
  decided_at = sqlc.arg('decided_at')
WHERE id = sqlc.arg('id')
  AND proposer_user_id = sqlc.arg('proposer_user_id')
  AND status = 'PENDING'
  AND expires_at > sqlc.arg('decided_at');
