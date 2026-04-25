# Roles

1. Super Admin
2. Purchases and Finance Admin
3. Transport Admin
    - Keynote speaker (external folks)
    - Organizing committee (external folks)
    - Workshop Organizers (external folks)
    - Steering Committee
    - Presenters
4. Hall-Coordination Admin
    - Hall Allotment
    - Hall Changes
    - :: (Student and faculty)
        - Task assigned by admin
        - True / False
        - Remarks
5. PR Admin
    - Posters
    - Emails
    - Visit (internal and external)
6. Food Admin
    - Menu
    - Supply Chain (day-wise + meal-wise)
    - Location-wise distribution
    - Food volunteer management

## relationships
1. `FinanceLedger` 
  - Transport
    - Who
    - Amount
    - Reason
    - PurchaseType
    - Approval
  - Hall coordination

## Visibility
- Super admin has access to everything
- Segment level admins have only (CRUD access)
- Volunteer can be in multiple segments (RU access)

--- 
Paper Service

Folks submit research papers across tracks
- Choose a track
- Submit a paper (upload a PDF)
- Review process
    - Unified pools of reviewers with track level segmentation
    - X reviewers per paper
    - Review comments (like yt-comments, not google doc style)
    - Review final score (dynamic criteria)
    - As a researcher, I can see all comments
- Paper approval 
    - Passing score based on reviewers
    - Reviewer score weightage ???
- Researcher to paper => many to many relationship
- Each paper submission has a registration fee attached to it 
  after approval. 
- Hard limits on how many papers a researcher can be a part of (change via admin)
- Available for presentation

## Portals to build
1. Web app
    - Dashboard
2. Common backend
3. Mobile app (for on-ground staff)

## Tech Choices
1. Tanstack Qeury
2. Tanstack Router
3. Redis + BullMQ (workers)
4. Effect.ts
5. ElysiaJS + Zod
6. RustFS (alternative to Minio)rus
7. CDC: Sequin Postgres to TypeSense

> Overrides everywhere

