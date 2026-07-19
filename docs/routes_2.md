# API List

## Auth API
    1. Login
        1. /login
        2. /otp (first time)
    2. Forgot Password
        1. /recover
        2. /reset (OTP + new pass) 

## Venues
    1. /venue/sample (latest 5 updated)
    2. /venue (all + some stats)
        1. Latest Status update
        2. Some Count based stats
    3. /venue/:id
        1. Detailed Venue details
            1. Details of sponsor if its a sponsor venue
            2. if its a food venue
                1. Status of the venue (serving / non-serving).
                2. Menu.
            3. Count Staff Allotted by category.
                1. College Staff.
                2. Students.
                3. Others.
            4. Status Update
                1. Latest (AI-Generated / Manual)
                2. View Timeline (Separate API)
        2. Finance Stats
            1. Amount for which bills are submitted.
            2. Amount for which procurements are approved but no bills.
                1. Money Sent.
                2. Money yet to be sent.
            3. Amount pending approvals.
        3. Overview List of events.
            1. status of event based on time / manually updated via an API.
            2. Count of no of attendees recorded.
            3. Count of no of staff allocated.
    4. /venue/:id/staff
        1. Staff details of staff allocated in this venue
        2. What all events in this venue (if any) per staff
    5. /venue/:id/finance
        1. Essentially procurements API with venue filter
    6. /venue/:id/status-updates
        1. Timeline of Status Updates
        2. Highlighting if it was AI generated based on children / manually updated.
    7. /venue/:id/notify
        1. Send an ad-hoc email to everyone linked to this venue for a venue level announcement 
        2. Send API
        3. List of sent // API
        4. Option to add additional people in cc / to. 
    8. /venue/:id/event
        1. Essentially events API with venue filter
        2. More details than the overview (Like in UI we’ll add a more button 

## Events
    1. /event/sample (last updated 5)
    2. /event (all events + some stats)
        1. Latest Status Update can be included in the event
        2. Some count based stats…
        3. Group by type of event
        4. Maybe paper presentations some way to distinguish.
    3. /event/:id
        1. Event Details
            1. Status
            2. It’ll only be corresponding to a hall venue, hence some info about the venue.
            3. Staff Allotted
                1. Count of students
                2. Count of college staff
                3. Count of Others
            4. Speaker Status
                1. Cab
                2. Accommodation
            5. Poster(s) List
                1. Status
                2. Details
            6. Status Update
                1. Latest (AI-Generated / Manual)
                2. View Timeline (Separate API)
        2. Finance Stats
            1. Amount for which bills are submitted.
            2. Amount for which procurements are approved but no bills.
                1. Money Sent.
                2. Money yet to be sent.
            3. Amount pending approvals.
    4. /event/:id/staff
        1. Staff details of staff allocated in this event
    5. /event/:id/finance
        1. Essentially procurements API with event filter
    6. /event/:id/status-updates
        1. Timeline of Status Updates
        2. Highlighting if it was AI generated based on children / manually updated.
    7. /event/:id/notify
        1. Send an ad-hoc email to everyone linked to this event for a event level announcement 
        2. Send API
        3. List of sent // API
        4. Option to add additional people in cc / to.
    8. /event/:id/entry
        1. Add entry. (ad-hoc / select from registered attendee list)
        2. View entries.
               1. Remove Entry
               2. Update Entry 
     
## Staff Allotment API (CRUD) 

## Status Updates API (CRUD for each entity)
    1. Event
    2. Venue
    3. Transport (per-person)
    4. Procurement 
    5. Accommodation (per-person)
    6. Poster 

## Transport
    1. /transport (all done / new / cancelled list)
    2. /transport/allot
        1. Allot a cab to an existing request.
        2. Create a new request and allot directly
    3. /transport/new
        1. Create a new transport request
    4. /transport/:id/notify
        1. Notify the involved people
        2. Notify the end-transport user
    5. /transport/self
        1. View self transport request details 
        2. Allotted / not — driver details…etc 

## Accommodation
    1. /acc/pool
        1. List of Hostels 
        2. Count of rooms per hostel
        3. Include type details
        4. Already allotted / not (count)
        5. Status Update
    2. /acc/pool/:id/rooms
        1. List of rooms in hostel
        2. Include type details
        3. Already allotted / not
        4. Status Update
        5. Include details of person staying there too
    3. /acc/pool/:id/rooms/:id
        1. CRUD
    4. /acc/pool/:id/rooms/:id/allot
        1. CRUD
    5. /acc/me
        1. Self accommodation status
    6. /acc/request
        1. Create request
        2. Create request for someone 

## Finance APIs
    1. /procurement (all procurements approved / cancelled / in-review / new)
    2. /procurement/:id
        1. Detailed information 
    3. /procurement/:id/comment
        1. List by version
        2. Add
        3. Remove
        4. Update
    4. /procurement/:id/approve
    5. /procurement/:id/reject
    6. /procurement/:id/timeline
    7. /procurement/:id/bills
        1. List 
        2. Add
        3. Remove
        4. Update
    8. /bill (all)
    9. /bill/:id (read / update / cancel) 
    10. /bill (create) 

## Posters (similar to procurements)
