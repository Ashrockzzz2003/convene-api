# Conference App API Routes

Base prefix: `/api/v1`

## Health

- `GET /health` - Liveness/readiness probe for API health checks.

## Auth

- `POST /auth/login` - Authenticate user and issue session/tokens.
- `POST /auth/logout` - Invalidate current session/tokens.
- `POST /auth/refresh` - Rotate/refresh access credentials.
- `POST /auth/forgot-password` - Start password reset flow.
- `POST /auth/reset-password` - Complete password reset with reset token.
- `POST /auth/change-password` - Change password for currently authenticated user.
- `GET /auth/me` - Get currently authenticated user profile.
- `PATCH /auth/me` - Update current user profile fields.

## Users

Note: Department values are stored as plain strings and validated against application-configured allowed values (not a database enum/table).
Note: User activation state is controlled via `isActive`; deactivated users are blocked from login/refresh and existing sessions are revoked on deactivation.

- `GET /users` - List users with optional filtering/pagination (scope-aware by role/department).
- `POST /users` - Create a user (super-admin/admin flow with role + department scope).
- `GET /users/:userId` - Fetch a single user by id.
- `PATCH /users/:userId` - Update user profile, role assignments, and scope metadata.
- `POST /users/:userId/activate` - Activate a provisioned/deactivated user account.
- `POST /users/:userId/deactivate` - Deactivate a user account without deleting history.
- `POST /users/:userId/reset-password` - Trigger admin-initiated password reset flow.
- `GET /users/:userId/roles` - List roles assigned to user.
- `POST /users/:userId/roles` - Assign role(s) to user (policy-controlled by caller role).
- `DELETE /users/:userId/roles/:roleId` - Remove role assignment from user.
- `PUT /users/:userId/department` - Set/replace user's department (string value validated in app layer).
- `DELETE /users/:userId/department` - Clear user's department association.
- `GET /users/:userId/accounts` - List linked account/provider records.
- `POST /users/:userId/accounts` - Link/create an account record for user.
- `GET /users/:userId/sessions` - List active sessions for a user.
- `DELETE /users/:userId/sessions/:sessionId` - Revoke a specific user session.
- `GET /users/:userId/notifications` - List notifications addressed to user.

## Venues

- `GET /venues` - List conference venues.
- `POST /venues` - Create a venue.
- `GET /venues/:venueId` - Fetch venue details.
- `PATCH /venues/:venueId` - Update venue metadata and config.
- `DELETE /venues/:venueId` - Remove/deactivate a venue.
- `GET /venues/:venueId/events` - List events hosted at venue.
- `GET /venues/:venueId/staff-allotments` - List staffing assignments tied to venue.
- `GET /venues/:venueId/procurements` - List procurements associated with venue.

## Accommodation

- `GET /accommodation/locations` - List accommodation locations (guest house/hostel).
- `POST /accommodation/locations` - Create an accommodation location.
- `GET /accommodation/locations/:locationId` - Fetch a location by id.
- `PATCH /accommodation/locations/:locationId` - Update location fields.
- `DELETE /accommodation/locations/:locationId` - Deactivate/remove location.
- `GET /accommodation/locations/:locationId/rooms` - List rooms under location.
- `POST /accommodation/locations/:locationId/rooms` - Create room in location.
- `GET /accommodation/rooms/:roomId` - Fetch room details.
- `PATCH /accommodation/rooms/:roomId` - Update room capacity/sharing settings.
- `DELETE /accommodation/rooms/:roomId` - Remove/deactivate room.
- `GET /accommodation/stays` - List accommodation allocations/stays.
- `POST /accommodation/stays` - Allocate room to a person/user.
- `GET /accommodation/stays/:stayId` - Fetch a stay/allocation record.
- `PATCH /accommodation/stays/:stayId` - Edit stay notes/timing/status.
- `DELETE /accommodation/stays/:stayId` - Cancel/remove allocation.
- `POST /accommodation/stays/:stayId/check-in` - Mark allocated person as checked in.
- `POST /accommodation/stays/:stayId/check-out` - Mark stay as checked out.
- `POST /accommodation/stays/:stayId/cancel` - Cancel an active/pending stay.

## Staff Allotments

- `GET /staff-allotments` - List staffing assignments across conference operations.
- `POST /staff-allotments` - Create a staffing assignment.
- `GET /staff-allotments/:allotmentId` - Fetch assignment details.
- `PATCH /staff-allotments/:allotmentId` - Update assignment role/time/status.
- `DELETE /staff-allotments/:allotmentId` - Remove/cancel assignment.
- `POST /staff-allotments/:allotmentId/reassign` - Reassign assignment to a different user.
- `POST /staff-allotments/:allotmentId/status` - Transition assignment status.

## Events

- `GET /events` - List conference events/sessions.
- `POST /events` - Create an event.
- `GET /events/:eventId` - Fetch event details.
- `PATCH /events/:eventId` - Update event schedule/metadata.
- `DELETE /events/:eventId` - Remove/cancel event.
- `GET /events/:eventId/ad-hoc-entries` - List ad-hoc participant entries for event.
- `POST /events/:eventId/ad-hoc-entries` - Add ad-hoc participant/visitor entry.
- `GET /events/:eventId/ad-hoc-entries/:entryId` - Fetch one ad-hoc entry.
- `PATCH /events/:eventId/ad-hoc-entries/:entryId` - Update ad-hoc entry data.
- `POST /events/:eventId/ad-hoc-entries/:entryId/approve` - Approve a pending ad-hoc entry.
- `POST /events/:eventId/ad-hoc-entries/:entryId/reject` - Reject a pending ad-hoc entry.
- `POST /events/:eventId/ad-hoc-entries/:entryId/check-in` - Mark ad-hoc attendee as checked in.
- `POST /events/:eventId/ad-hoc-entries/:entryId/cancel` - Cancel ad-hoc entry.
- `GET /events/:eventId/status-updates` - List status updates scoped to event.

## Finance Ledgers

- `GET /finance-ledgers` - List finance ledger entries.
- `POST /finance-ledgers` - Create a finance ledger entry.
- `GET /finance-ledgers/:ledgerId` - Fetch ledger entry details.
- `PATCH /finance-ledgers/:ledgerId` - Update amount/reason/type fields.
- `DELETE /finance-ledgers/:ledgerId` - Remove/reverse ledger entry.
- `GET /finance-ledgers/:ledgerId/approvals` - List approvals for a ledger item.
- `POST /finance-ledgers/:ledgerId/approvals` - Create an approval decision record.
- `POST /finance-ledgers/:ledgerId/approvals/:approvalId/approve` - Mark approval as approved.
- `POST /finance-ledgers/:ledgerId/approvals/:approvalId/reject` - Mark approval as rejected.
- `GET /finance-ledgers/:ledgerId/bills` - List bills mapped to ledger entry.
- `POST /finance-ledgers/:ledgerId/bills/:billId/link` - Link bill to ledger entry.
- `DELETE /finance-ledgers/:ledgerId/bills/:billId/link` - Unlink bill from ledger entry.

## Bills

- `GET /bills` - List uploaded bill documents.
- `POST /bills` - Create a bill upload record.
- `GET /bills/:billId` - Fetch bill details and status.
- `PATCH /bills/:billId` - Update bill metadata.
- `DELETE /bills/:billId` - Delete/archive bill record.
- `POST /bills/:billId/confirm-upload` - Mark upload as completed/confirmed.
- `POST /bills/:billId/mark-failed` - Mark upload as failed.

## Procurements

- `GET /procurements` - List procurement requests/items.
- `POST /procurements` - Create a procurement request.
- `GET /procurements/:procurementId` - Fetch procurement details.
- `PATCH /procurements/:procurementId` - Update procurement fields.
- `DELETE /procurements/:procurementId` - Cancel/remove procurement.
- `GET /procurements/:procurementId/approvals` - List approvals for procurement.
- `POST /procurements/:procurementId/approvals` - Create procurement approval decision.
- `POST /procurements/:procurementId/approvals/:approvalId/approve` - Approve procurement request.
- `POST /procurements/:procurementId/approvals/:approvalId/reject` - Reject procurement request.
- `GET /procurements/:procurementId/finance-ledgers` - List linked finance ledger entries.
- `POST /procurements/:procurementId/finance-ledgers/:ledgerId/link` - Link finance ledger to procurement.
- `DELETE /procurements/:procurementId/finance-ledgers/:ledgerId/link` - Unlink finance ledger from procurement.

## Status Updates

- `GET /status-updates` - List operational status updates.
- `POST /status-updates` - Post a new status update.
- `GET /status-updates/:statusUpdateId` - Fetch one status update.
- `PATCH /status-updates/:statusUpdateId` - Edit status update content/severity.
- `DELETE /status-updates/:statusUpdateId` - Remove a status update.
- `GET /status-updates/:statusUpdateId/audiences` - List audience targeting rules.
- `POST /status-updates/:statusUpdateId/audiences` - Add audience target (admin level/venue/event).
- `DELETE /status-updates/:statusUpdateId/audiences/:audienceId` - Remove audience target.

## Notifications

- `GET /notifications` - List notification messages.
- `POST /notifications` - Create a notification.
- `GET /notifications/:notificationId` - Fetch notification details.
- `PATCH /notifications/:notificationId` - Update notification title/body/type.
- `DELETE /notifications/:notificationId` - Delete notification.
- `GET /notifications/:notificationId/outbox` - List outbox delivery jobs for notification.
- `POST /notifications/:notificationId/outbox/publish` - Queue/publish notification for delivery.
- `POST /notifications/:notificationId/outbox/retry` - Retry failed notification delivery.
- `POST /notifications/:notificationId/outbox/dead-letter` - Move delivery to dead-letter state.


## Posters

- `GET /posters` - List poster submissions.
- `POST /posters` - Create/upload a poster submission.
- `GET /posters/:posterId` - Fetch poster details.
- `PATCH /posters/:posterId` - Update poster metadata/visibility.
- `DELETE /posters/:posterId` - Delete poster submission.
- `POST /posters/:posterId/new-version` - Upload/create a new poster version.
- `POST /posters/:posterId/hide` - Hide poster from normal listing/view.
- `POST /posters/:posterId/unhide` - Unhide poster for listing/view.
- `GET /posters/:posterId/approvals` - List approval decisions for poster.
- `POST /posters/:posterId/approvals` - Create poster approval decision.
- `POST /posters/:posterId/approvals/:approvalId/approve` - Mark poster approval as approved.
- `POST /posters/:posterId/approvals/:approvalId/reject` - Mark poster approval as rejected.
- `GET /posters/:posterId/comments` - List comments on poster.
- `POST /posters/:posterId/comments` - Add poster comment.
- `PATCH /posters/:posterId/comments/:commentId` - Edit poster comment.
- `DELETE /posters/:posterId/comments/:commentId` - Soft-delete poster comment.
