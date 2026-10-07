package acmcompute

const listAttendeesSQL = `
SELECT
  u.id AS user_id,
  u.name,
  u.email,
  u.phone_number,
  r.category,
  r.status,
  p.txn_id AS registration_txn_id,
  p.txn_status AS registration_txn_status
FROM registration r
JOIN "user" u
  ON u.id = r.user_id
LEFT JOIN payment p
  ON p.registration_id = r.id
 AND p.purpose = 'registration'
ORDER BY u.email ASC, p.txn_id ASC
`
