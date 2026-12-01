-- Development ACL seed: vertical orgs + permission/role catalog.
-- Must stay in lockstep with config/acl/roles.yaml.
--
-- Primary vertical orgs: hall, transport, accommodation, finance, pr, registration
-- Extra seeded orgs (same admin/member roles): design, food, sponsor
-- Roles: admin (ORGANIZATION), member (ORGANIZATION), general_admin (PLATFORM)
-- venue.write is general_admin only (plus super-admin flag bypass).

BEGIN;

-- ---------------------------------------------------------------------------
-- Vertical organizations
-- ---------------------------------------------------------------------------
INSERT INTO org (id, name, slug, state, created_at, updated_at) VALUES
  ('0198c2d1-0000-7000-8000-000000000001', 'Hall', 'hall', 'active', now(), now()),
  ('0198c2d1-0000-7000-8000-000000000002', 'Transport', 'transport', 'active', now(), now()),
  ('0198c2d1-0000-7000-8000-000000000003', 'Accommodation', 'accommodation', 'active', now(), now()),
  ('0198c2d1-0000-7000-8000-000000000004', 'PR', 'pr', 'active', now(), now()),
  ('0198c2d1-0000-7000-8000-000000000005', 'Design', 'design', 'active', now(), now()),
  ('0198c2d1-0000-7000-8000-000000000006', 'Finance', 'finance', 'active', now(), now()),
  ('0198c2d1-0000-7000-8000-000000000007', 'Food', 'food', 'active', now(), now()),
  ('0198c2d1-0000-7000-8000-000000000008', 'Sponsor', 'sponsor', 'active', now(), now()),
  ('0198c2d1-0000-7000-8000-000000000009', 'Registrations', 'registration', 'active', now(), now())
ON CONFLICT (slug) DO UPDATE
SET
  name = EXCLUDED.name,
  state = 'active',
  updated_at = now();

-- ---------------------------------------------------------------------------
-- Permissions (resource, action) — ids stable for role_permission links
-- ---------------------------------------------------------------------------
INSERT INTO permission (id, resource, action, description, created_at) VALUES
  ('0198c2d2-0000-7000-8000-000000000001', 'venue', 'read', NULL, now()),
  ('0198c2d2-0000-7000-8000-000000000002', 'venue', 'write', NULL, now()),
  ('0198c2d2-0000-7000-8000-000000000003', 'venue', 'notify', NULL, now()),
  ('0198c2d2-0000-7000-8000-000000000004', 'venue', 'status.write', NULL, now()),
  ('0198c2d2-0000-7000-8000-000000000005', 'venue', 'staff.write', NULL, now()),
  ('0198c2d2-0000-7000-8000-000000000006', 'event', 'read', NULL, now()),
  ('0198c2d2-0000-7000-8000-000000000007', 'event', 'write', NULL, now()),
  ('0198c2d2-0000-7000-8000-000000000008', 'event', 'notify', NULL, now()),
  ('0198c2d2-0000-7000-8000-000000000009', 'event', 'status.write', NULL, now()),
  ('0198c2d2-0000-7000-8000-00000000000a', 'event', 'staff.write', NULL, now()),
  ('0198c2d2-0000-7000-8000-00000000000b', 'event', 'entry.write', NULL, now()),
  ('0198c2d2-0000-7000-8000-00000000000c', 'staff', 'read', NULL, now()),
  ('0198c2d2-0000-7000-8000-00000000000d', 'staff', 'write', NULL, now()),
  ('0198c2d2-0000-7000-8000-00000000000e', 'status', 'read', NULL, now()),
  ('0198c2d2-0000-7000-8000-00000000000f', 'status', 'write', NULL, now()),
  ('0198c2d2-0000-7000-8000-000000000010', 'notify', 'send', NULL, now()),
  ('0198c2d2-0000-7000-8000-000000000011', 'notify', 'read', NULL, now()),
  ('0198c2d2-0000-7000-8000-000000000012', 'transport', 'read', NULL, now()),
  ('0198c2d2-0000-7000-8000-000000000013', 'transport', 'request', NULL, now()),
  ('0198c2d2-0000-7000-8000-000000000014', 'transport', 'allot', NULL, now()),
  ('0198c2d2-0000-7000-8000-000000000015', 'transport', 'notify', NULL, now()),
  ('0198c2d2-0000-7000-8000-000000000016', 'accommodation', 'pool.read', NULL, now()),
  ('0198c2d2-0000-7000-8000-000000000017', 'accommodation', 'pool.write', NULL, now()),
  ('0198c2d2-0000-7000-8000-000000000018', 'accommodation', 'room.write', NULL, now()),
  ('0198c2d2-0000-7000-8000-000000000024', 'accommodation', 'room.move', NULL, now()),
  ('0198c2d2-0000-7000-8000-000000000019', 'accommodation', 'allot', NULL, now()),
  ('0198c2d2-0000-7000-8000-00000000001a', 'accommodation', 'request', NULL, now()),
  ('0198c2d2-0000-7000-8000-00000000001b', 'procurement', 'read', NULL, now()),
  ('0198c2d2-0000-7000-8000-00000000001c', 'procurement', 'write', NULL, now()),
  ('0198c2d2-0000-7000-8000-00000000001d', 'procurement', 'approve', NULL, now()),
  ('0198c2d2-0000-7000-8000-00000000001e', 'procurement', 'comment', NULL, now()),
  ('0198c2d2-0000-7000-8000-00000000001f', 'bill', 'read', NULL, now()),
  ('0198c2d2-0000-7000-8000-000000000020', 'bill', 'write', NULL, now()),
  ('0198c2d2-0000-7000-8000-000000000021', 'poster', 'read', NULL, now()),
  ('0198c2d2-0000-7000-8000-000000000022', 'poster', 'write', NULL, now()),
  ('0198c2d2-0000-7000-8000-000000000023', 'poster', 'review', NULL, now()),
  ('0198c2d2-0000-7000-8000-000000000025', 'registration', 'read', NULL, now()),
  ('0198c2d2-0000-7000-8000-000000000026', 'registration', 'detail', NULL, now()),
  ('0198c2d2-0000-7000-8000-000000000027', 'registration', 'sync', NULL, now()),
  ('0198c2d2-0000-7000-8000-000000000028', 'registration', 'desk', NULL, now())
ON CONFLICT (resource, action) DO NOTHING;

-- ---------------------------------------------------------------------------
-- Roles
-- ---------------------------------------------------------------------------
INSERT INTO role (id, name, scope, org_id, description, created_at) VALUES
  (
    '0198c2d3-0000-7000-8000-000000000001',
    'admin',
    'ORGANIZATION',
    NULL,
    'Vertical admin — full ops within one vertical org',
    now()
  ),
  (
    '0198c2d3-0000-7000-8000-000000000002',
    'member',
    'ORGANIZATION',
    NULL,
    'Vertical member — read and limited write within one vertical org',
    now()
  ),
  (
    '0198c2d3-0000-7000-8000-000000000003',
    'general_admin',
    'PLATFORM',
    NULL,
    'Cross-vertical ops admin — all admin permissions in any org',
    now()
  )
ON CONFLICT (name, scope) DO UPDATE
SET
  description = EXCLUDED.description;

-- ---------------------------------------------------------------------------
-- role_permission (replace so re-seed drops stale grants like admin+venue.write)
-- admin  = union of vertical ops, NO venue.write (venue CUD)
-- general_admin = admin set + venue.write
-- member = limited vertical ops, NO venue.write / allot / approve / room CRUD
-- ---------------------------------------------------------------------------
DELETE FROM role_permission
WHERE role_id IN (
  SELECT id FROM role WHERE name IN ('admin', 'member', 'general_admin')
);

INSERT INTO role_permission (role_id, permission_id)
SELECT r.id, p.id
FROM role AS r
CROSS JOIN permission AS p
WHERE r.name = 'admin'
  AND r.scope = 'ORGANIZATION'
  AND (
    (p.resource, p.action) IN (
      -- hall
      ('venue', 'read'), ('venue', 'notify'),
      ('venue', 'status.write'), ('venue', 'staff.write'),
      ('event', 'read'), ('event', 'write'), ('event', 'notify'),
      ('event', 'status.write'), ('event', 'staff.write'), ('event', 'entry.write'),
      ('staff', 'read'), ('staff', 'write'),
      ('status', 'read'), ('status', 'write'),
      ('notify', 'send'), ('notify', 'read'),
      -- transport
      ('transport', 'read'), ('transport', 'request'), ('transport', 'allot'), ('transport', 'notify'),
      -- accommodation
      ('accommodation', 'pool.read'), ('accommodation', 'pool.write'),
      ('accommodation', 'room.write'), ('accommodation', 'room.move'),
      ('accommodation', 'allot'), ('accommodation', 'request'),
      -- finance
      ('procurement', 'read'), ('procurement', 'write'), ('procurement', 'approve'), ('procurement', 'comment'),
      ('bill', 'read'), ('bill', 'write'),
      -- pr
      ('poster', 'read'), ('poster', 'write'), ('poster', 'review'),
      -- registration
      ('registration', 'read'), ('registration', 'detail'), ('registration', 'sync'), ('registration', 'desk')
    )
  );

INSERT INTO role_permission (role_id, permission_id)
SELECT r.id, p.id
FROM role AS r
CROSS JOIN permission AS p
WHERE r.name = 'general_admin'
  AND r.scope = 'PLATFORM'
  AND (
    (p.resource, p.action) IN (
      ('venue', 'read'), ('venue', 'write'), ('venue', 'notify'),
      ('venue', 'status.write'), ('venue', 'staff.write'),
      ('event', 'read'), ('event', 'write'), ('event', 'notify'),
      ('event', 'status.write'), ('event', 'staff.write'), ('event', 'entry.write'),
      ('staff', 'read'), ('staff', 'write'),
      ('status', 'read'), ('status', 'write'),
      ('notify', 'send'), ('notify', 'read'),
      ('transport', 'read'), ('transport', 'request'), ('transport', 'allot'), ('transport', 'notify'),
      ('accommodation', 'pool.read'), ('accommodation', 'pool.write'),
      ('accommodation', 'room.write'), ('accommodation', 'room.move'),
      ('accommodation', 'allot'), ('accommodation', 'request'),
      ('procurement', 'read'), ('procurement', 'write'), ('procurement', 'approve'), ('procurement', 'comment'),
      ('bill', 'read'), ('bill', 'write'),
      ('poster', 'read'), ('poster', 'write'), ('poster', 'review'),
      ('registration', 'read'), ('registration', 'detail'), ('registration', 'sync'), ('registration', 'desk')
    )
  );

INSERT INTO role_permission (role_id, permission_id)
SELECT r.id, p.id
FROM role AS r
CROSS JOIN permission AS p
WHERE r.name = 'member'
  AND r.scope = 'ORGANIZATION'
  AND (
    (p.resource, p.action) IN (
      -- hall
      ('venue', 'read'), ('venue', 'notify'), ('venue', 'status.write'),
      ('event', 'read'), ('event', 'notify'), ('event', 'status.write'), ('event', 'entry.write'),
      ('staff', 'read'),
      ('status', 'read'), ('status', 'write'),
      ('notify', 'send'), ('notify', 'read'),
      -- transport
      ('transport', 'read'), ('transport', 'notify'),
      -- accommodation
      ('accommodation', 'pool.read'), ('accommodation', 'room.move'),
      -- finance
      ('procurement', 'read'), ('procurement', 'comment'),
      ('bill', 'read'),
      -- pr
      ('poster', 'read'), ('poster', 'write'),
      -- registration
      ('registration', 'read'), ('registration', 'desk')
    )
  );

COMMIT;
