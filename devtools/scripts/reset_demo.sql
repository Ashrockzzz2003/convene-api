-- Wipe all demo/application data, then leave only the platform super-admin
-- identity. Run ACL seed after this (seed_acl_verticals.sql).
-- Does not touch atlas_schema_revisions.

BEGIN;

TRUNCATE TABLE
  approval_assignee,
  approval_case,
  bill_timeline,
  bill,
  procurement_comment,
  procurement_timeline,
  procurement,
  poster_attachment,
  poster_comment,
  poster_timeline,
  poster,
  staff_allotment,
  status_update,
  transport_notification,
  transport_request,
  agent_upload,
  accommodation_allotment,
  accommodation_request,
  accommodation_room,
  accommodation_pool,
  event_entry,
  event_registration,
  event_speaker,
  event,
  venue,
  org_member_role,
  org_member_state_history,
  org_member,
  org_invite,
  org_head,
  org_state_history,
  org,
  role_permission,
  legacy_user_permission_override,
  legacy_user_role,
  role,
  permission,
  referral_step_completion,
  referrals,
  referral_code,
  referral_flow_step,
  referral_flow,
  idempotency_record,
  verification,
  session,
  auth_identity,
  "user"
RESTART IDENTITY CASCADE;

COMMIT;
