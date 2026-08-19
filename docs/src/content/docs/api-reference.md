---
title: API routes
description: Compact, canonical route inventory for Conference App API v1.
---

All application routes use the `/api/v1` prefix. For example, `GET /venues` below
means `GET /api/v1/venues`. The health probe is intentionally outside that prefix:
`GET /health`.

## Conventions

- Collection routes accept filtering, pagination, sorting, and relationship filters as
  query parameters. For example: `GET /staff-allotments?venueId=…`.
- Use `include` to request related summary data where supported. For example:
  `GET /venues/:venueId?include=events,staff,finance,statusUpdates`.
- Use `PATCH` to update fields and transition state. This replaces dedicated action
  routes for approval, cancellation, hiding, check-in, and similar workflow changes.
- `DELETE` removes or archives a resource according to that resource's retention
  policy.

## Health

```text
GET    /health
```

## Authentication

```text
POST   /auth/login
POST   /auth/logout
POST   /auth/refresh
POST   /auth/forgot-password
POST   /auth/reset-password
GET    /auth/me
PATCH  /auth/me
```

## Users

```text
GET    /users
POST   /users
GET    /users/:userId
PATCH  /users/:userId
DELETE /users/:userId
GET    /users/:userId/sessions
DELETE /users/:userId/sessions/:sessionId
```

## Venues

```text
GET    /venues
POST   /venues
GET    /venues/:venueId
PATCH  /venues/:venueId
DELETE /venues/:venueId
```

## Events

```text
GET    /events
POST   /events
GET    /events/:eventId
PATCH  /events/:eventId
DELETE /events/:eventId
```

## Staff allotments

```text
GET    /staff-allotments
POST   /staff-allotments
GET    /staff-allotments/:allotmentId
PATCH  /staff-allotments/:allotmentId
DELETE /staff-allotments/:allotmentId
```

## Transport requests

```text
GET    /transport-requests
POST   /transport-requests
GET    /transport-requests/:transportRequestId
PATCH  /transport-requests/:transportRequestId
DELETE /transport-requests/:transportRequestId
```

## Accommodation

### Locations

```text
GET    /accommodation/locations
POST   /accommodation/locations
GET    /accommodation/locations/:locationId
PATCH  /accommodation/locations/:locationId
DELETE /accommodation/locations/:locationId
```

### Rooms

```text
GET    /accommodation/rooms
POST   /accommodation/rooms
GET    /accommodation/rooms/:roomId
PATCH  /accommodation/rooms/:roomId
DELETE /accommodation/rooms/:roomId
```

### Stays

```text
GET    /accommodation/stays
POST   /accommodation/stays
GET    /accommodation/stays/me
GET    /accommodation/stays/:stayId
PATCH  /accommodation/stays/:stayId
DELETE /accommodation/stays/:stayId
```

## Procurements

```text
GET    /procurements
POST   /procurements
GET    /procurements/:procurementId
PATCH  /procurements/:procurementId
DELETE /procurements/:procurementId
```

## Bills

```text
GET    /bills
POST   /bills
GET    /bills/:billId
PATCH  /bills/:billId
DELETE /bills/:billId
```

## Finance ledgers

```text
GET    /finance-ledgers
POST   /finance-ledgers
GET    /finance-ledgers/:ledgerId
PATCH  /finance-ledgers/:ledgerId
DELETE /finance-ledgers/:ledgerId
```

## Status updates

```text
GET    /status-updates
POST   /status-updates
GET    /status-updates/:statusUpdateId
PATCH  /status-updates/:statusUpdateId
DELETE /status-updates/:statusUpdateId
```

## Notifications

```text
GET    /notifications
POST   /notifications
GET    /notifications/:notificationId
PATCH  /notifications/:notificationId
DELETE /notifications/:notificationId
```

## Posters

```text
GET    /posters
POST   /posters
GET    /posters/:posterId
PATCH  /posters/:posterId
DELETE /posters/:posterId
```

## Comments

```text
GET    /comments
POST   /comments
PATCH  /comments/:commentId
DELETE /comments/:commentId
```
