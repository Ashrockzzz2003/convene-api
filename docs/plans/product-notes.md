# Product and Domain Notes

## Roles

1. Super Admin
2. Purchases and Finance Admin
3. Transport Admin
4. Hall-Coordination Admin
5. PR Admin
6. Food Admin

### Transport Admin Scope

- Keynote speaker workflows
- Organizing committee workflows
- Workshop organizers workflows
- Steering committee workflows
- Presenter workflows

### Hall-Coordination Admin Scope

- Hall allotment
- Hall changes
- Student and faculty task tracking
- Task assigned by admin
- Boolean completion state
- Remarks

### PR Admin Scope

- Posters
- Emails
- Visits for internal and external participants

### Food Admin Scope

- Menu
- Supply chain by day and meal
- Location-wise distribution
- Food volunteer management

## Relationships

### `FinanceLedger`

- Transport
- Who
- Amount
- Reason
- PurchaseType
- Approval
- Hall coordination

## Visibility

- Super admin has access to everything.
- Segment-level admins have CRUD access within their segment.
- Volunteers can participate in multiple segments with reduced access.

## Paper Service

Folks submit research papers across tracks.

- Choose a track
- Submit a paper as a PDF
- Review process with unified reviewer pools and track segmentation
- X reviewers per paper
- Review comments in a discussion-style flow
- Review final score with dynamic criteria
- Researchers can see all comments on their papers
- Paper approval based on reviewer outcomes
- Reviewer score weighting is still open
- Researcher to paper is many-to-many
- Each paper submission has a registration fee after approval
- Hard limits on how many papers a researcher can be part of
- Available for presentation

## Portals to Build

1. Web app
2. Common backend
3. Mobile app for on-ground staff

## Tech Choices

1. TanStack Query
2. TanStack Router
3. Redis + BullMQ
4. Effect.ts
5. ElysiaJS + Zod
6. RustFS as an alternative to Minio
7. CDC with Sequin Postgres to TypeSense

> Overrides everywhere
