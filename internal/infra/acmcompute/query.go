package acmcompute

// Sync budget for POST /users/sync: ListAttendees (1) + Revenue (3) +
// ListMentees (1) = 5 ACM queries. Do not fold mentees into the attendee join.

const listAttendeesSQL = `
SELECT
  u.id AS user_id,
  u.name,
  u.email,
  u.phone_number,
  u.university_name,
  u.company_name,
  r.category,
  r.status,
  p.txn_id AS registration_txn_id,
  p.txn_status AS registration_txn_status,
  pap.paper_id AS paper_public_id,
  pap.title AS paper_title,
  r.arrival_date,
  r.departure_date,
  COALESCE(r.needs_accommodation, false) AS needs_accommodation,
  rg.id AS group_id,
  rg.institution AS group_institution,
  cu.name AS group_coordinator_name,
  cu.email AS group_coordinator_email
FROM registration r
JOIN "user" u
  ON u.id = r.user_id
LEFT JOIN payment p
  ON p.registration_id = r.id
 AND p.purpose = 'registration'
LEFT JOIN paper pap
  ON pap.id = r.paper_id
LEFT JOIN registration_group rg
  ON rg.id = r.group_id
LEFT JOIN "user" cu
  ON cu.id = rg.coordinator_user_id
ORDER BY u.email ASC, p.txn_id ASC
`

const revenueByPurposeSQL = `
SELECT
  purpose,
  txn_status,
  currency,
  COUNT(*)::bigint AS payments,
  COALESCE(SUM(amount), 0)::bigint AS amount,
  COALESCE(SUM(gst_amount), 0)::bigint AS gst,
  COALESCE(SUM(amount_with_gst), 0)::bigint AS amount_with_gst
FROM payment
WHERE txn_status IN ('succeeded', 'failed')
GROUP BY purpose, txn_status, currency
ORDER BY purpose ASC, txn_status ASC
`

const revenueByCategorySQL = `
SELECT
  COALESCE(NULLIF(TRIM(r.category), ''), 'Unknown') AS category,
  COUNT(*)::bigint AS payments,
  COALESCE(SUM(p.amount), 0)::bigint AS amount,
  COALESCE(SUM(p.gst_amount), 0)::bigint AS gst,
  COALESCE(SUM(p.amount_with_gst), 0)::bigint AS amount_with_gst
FROM payment p
LEFT JOIN registration r
  ON r.id = p.registration_id
WHERE p.txn_status = 'succeeded'
  AND p.purpose = 'registration'
GROUP BY 1
ORDER BY amount_with_gst DESC, category ASC
`

// revenueReceiptsSQL is one succeeded payment. Category is the fee type
// on the registration; accommodation payments have no registration, so
// they fall back to the user's profile category.
const revenueReceiptsSQL = `
SELECT
  p.purpose,
  COALESCE(
    NULLIF(TRIM(r.category), ''),
    NULLIF(TRIM(u.category), ''),
    'Unknown'
  ) AS category,
  COALESCE(NULLIF(TRIM(u.name), ''), NULLIF(TRIM(p.payer_name), ''), '') AS name,
  COALESCE(NULLIF(TRIM(u.email), ''), NULLIF(TRIM(p.payer_email), ''), '') AS email,
  COALESCE(NULLIF(TRIM(u.phone_number), ''), NULLIF(TRIM(p.payer_phone), '')) AS phone,
  p.txn_id,
  p.amount::bigint AS amount,
  p.gst_amount::bigint AS gst,
  p.amount_with_gst::bigint AS amount_with_gst,
  COALESCE(p.paid_at, p.created_at) AS paid_at
FROM payment p
LEFT JOIN registration r
  ON r.id = p.registration_id
LEFT JOIN "user" u
  ON u.id = p.user_id
WHERE p.txn_status = 'succeeded'
ORDER BY p.paid_at DESC, email ASC, p.txn_id ASC
`

const listMenteesSQL = `
SELECT
  m.user_id,
  COALESCE(NULLIF(TRIM(u.name), ''), '') AS name,
  COALESCE(u.email, '') AS user_email,
  m.email AS form_email,
  m.whatsapp,
  m.country,
  m.state,
  m.city,
  m.first_time,
  m.affiliation,
  m.role,
  m.goal,
  m.created_at,
  m.updated_at
FROM mentorship_request m
JOIN "user" u
  ON u.id = m.user_id
ORDER BY u.email ASC
`
