# Stay desk — accommodation admin & member guide

Convene **Stay** is the hostel board: pools (hostels), rooms, and who is staying which nights.

Screenshots are from the Convene Studio web app against a local demo. Guest names and emails in the pictures are sample bookings, not production inventory.

---

## Sign in

Open Convene Studio and sign in with the staff email the event team gave you.

![Sign-in](stay-01-sign-in.png)

Where you land depends on role:

| Role | After sign-in |
| --- | --- |
| **Accommodation admin** | **Stay** (the hostel board) |
| **Accommodation member** | **Work**, then tap **Stay** in the bottom bar |

There is no self-signup. Desk admins create staff accounts.

---

## What each role can do

| Action | Admin | Member |
| --- | --- | --- |
| Search / filter rooms | Yes | Yes |
| Open a room and see stays | Yes | Yes |
| Contact a guest (email / phone) | Yes | Yes |
| Add / edit / delete a pool | Yes | No |
| Add / edit / delete a room | Yes | No |
| Assign a guest / free up a stay | Yes | No |
| Move a room to another pool | Yes (in the UI) | Not shown in the UI |
| Occupancy help (`?`) | Yes | No |

Members can still read the whole board. They cannot change inventory or allotments from Studio.

---

## Admin — Stay desk

Admins land here. The header counts **open spots**, **rooms**, and **pools**. Open / full is night-aware (see occupancy below), not a raw headcount.

![Admin Stay desk](stay-02-admin-desk.png)

From this screen you can:

1. **Search** by room number, guest name, or pool.
2. **Add room** / **New pool** (admin only).
3. Collapse a hostel by tapping its name.
4. On a room card:
   - **Assign** when there is an open spot.
   - **Contact** when someone is already staying.
   - Pencil = edit room.
   - `…` = more room actions.
5. Hostel `…` (right of the pool name) = edit or delete that pool.

---

### How occupancy works

Tap the **?** next to refresh.

![How occupancy works](stay-03-occupancy-help.png)

Rules that matter on the desk:

- One stay uses **one spot**, only on the nights it covers.
- A twin / dorm has that many spots. Two people can occupy the same twin on overlapping nights; a third cannot.
- Checkout on the morning of day N frees the spot for someone checking in that same day.
- **Pending** holds still occupy nights until they expire (24 hours) or are confirmed.
- Conference stays must fall in **1–8 December 2026** (UTC).
- **One live booking per guest email.** A second assign for the same email is rejected until the first stay is freed.

---

### Assign a guest

On a room with an open spot, tap **Assign**.

![Assign guest](stay-04-assign-guest.png)

Fill **name**, **email**, **check-in**, **check-out**, optional notes. The desk reserves one spot for that window.

Typical failures:

- Dates outside 1–8 Dec 2026.
- That email already has an active stay (pending or confirmed).
- Those nights overlap existing stays enough to fill the room.

**Partner** stays (from the registration partner) show as **Confirmed · Partner**. You can still **Free up** them from the room page if you need to release the bed.

---

### Add a room

![Add room](stay-05-add-room.png)

Pick the **pool**, **number**, **floor**, **type**, **people**, **gender**, **cooling**, **bathroom**. Gender, cooling, and bathroom are required so later booking (including partner sync) can match the right room.

**People > 1** is treated as shared occupancy.

**New pool** is the same idea at hostel level: name a hostel, then add rooms into it.

---

### Room overflow menu

![Room overflow: Edit, Move to pool, Delete](stay-06-room-menu.png)

- **Edit room** — change number, type, capacity, amenities.
- **Move to pool** — send this room (and its stays) to another hostel.
- **Delete room** — only when the room has no live stays. Occupied rooms keep Delete disabled.

---

### Room page — empty

Tap a room card (not Assign / Contact) to open the room.

![Empty room detail](stay-07-room-detail-empty.png)

Admin bar at the bottom: **Assign guest**, **Move**, **Edit**, **Delete**.

---

### Room page — occupied

![Occupied room with a confirmed partner stay](stay-08-room-occupied.png)

- Status **Full** means no open spots on the current nights.
- Each stay shows name, **Confirmed** / **Pending**, source (**Partner** or staff), dates, email, phone.
- **Free up** releases that stay and opens the spot.
- **Delete** stays disabled while anyone is allotted.

---

## Member — Work, then Stay

Members land on **Work** (assignments). Stay is in the bottom bar.

![Member Work landing](stay-09-member-work.png)

Tap **Stay**. Same board, without **Add room**, **New pool**, **Assign**, occupancy **?**, or room overflow menus.

![Member Stay desk](stay-10-member-desk.png)

Use this view to find a guest, see who is in which room, and reach them.

---

### Search and filters

![Filters](stay-11-filters.png)

**Filters** (Pool, Gender, Sharing, AC, Bathroom, Availability) combine with the search box. The Rooms count updates to the matches.

---

### Contact a guest

On a room that has a stay, tap **Contact**.

![Guest contact](stay-12-contact.png)

Email and phone open the device’s mail / phone app. Members and admins both get this.

---

### Room page as a member

Same room details and stay list. No **Assign**, **Free up**, **Move**, **Edit**, or **Delete**.

![Member room detail](stay-13-member-room.png)

---

## Colour on room cards

| Badge | Meaning |
| --- | --- |
| **1 spot open** (teal / amber) | At least one bed free for the nights the desk is considering |
| **Full** (red) | No open spots |

Amber vs teal is how close the room is to full (shared rooms with one bed left look amber).

---

## What this desk does not do (yet)

- There is no **Sync** button in Studio. Partner registrations are reconciled by staff API, not from this screen.
- **Forgot password** on sign-in is not wired for email delivery right now. Ask a desk admin if you are locked out.
- Guests request their own stay from a different surface. Staff do not use **Request stay**.
