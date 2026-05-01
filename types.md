# Types Directory Snapshot

## `constants.ts`

```ts
export const org_names = {
    AMRITA_CBE: "AMRITA_CBE",
    AMRITA_KL: "AMRITA_KL",
    ACM: "ACM",
    SPONSOR: "SPONSOR",
    OTHER: "OTHER",
} as const;

export type OrgName = (typeof org_names)[keyof typeof org_names];

export const USER_TYPES = {
    SUPER_ADMIN: "super_admin",
    FACULTY_ADMIN: "faculty_admin",
    FACULTY_VOLUNTEER: "faculty_volunteer",
    STUDENT_VOLUNTEER: "student_volunteer",
    STUDENT_ADMIN: "student_admin",
    SPONSOR: "sponsor",
    CONF_COMMITEE: "conf_commitee",
    KEYNOTE_SPEAKER: "keynote_speaker",
    WORKSHOP_ORGANIZER: "workshop_organizer",
    ORGANIZING_COMMITTEE: "organizing_committee",
    STEERING_COMMITTEE: "steering_committee",
    DELEGATE: "delegate",
    OTHER: "other",
} as const;

export type UserType = (typeof USER_TYPES)[keyof typeof USER_TYPES];

export const CRUD_ACTIONS = ["create", "read", "update", "delete",] as const;
export type CrudAction = (typeof CRUD_ACTIONS)[number];

export const VERTICALS = ["hall", "accomodation", "transport", "pr", "finance", "food"] as const;
export type Vertical = (typeof VERTICALS)[number];

export const ENTITIES = [
    "venue",
    "accomodation",
    "staff_allotment",
    "status_update",
    "finance",
    "procurement",
    "notification",
] as const;
export type Entity = (typeof ENTITIES)[number];

export const ACCOMMODATION_LOCATION_TYPES = {
    GUEST_HOUSE: "GUEST_HOUSE",
    AC_HOSTEL: "AC_HOSTEL",
} as const;

export type AccommodationLocationType =
    (typeof ACCOMMODATION_LOCATION_TYPES)[keyof typeof ACCOMMODATION_LOCATION_TYPES];

export const ACCOMMODATION_STAY_STATUSES = {
    ALLOCATED: "ALLOCATED",
    CHECKED_IN: "CHECKED_IN",
    CHECKED_OUT: "CHECKED_OUT",
    CANCELLED: "CANCELLED",
} as const;

export type AccommodationStayStatus =
    (typeof ACCOMMODATION_STAY_STATUSES)[keyof typeof ACCOMMODATION_STAY_STATUSES];

export const PRESET_ADDRESSES = [
    "Guest House A, Main Campus",
    "Guest House B, Main Campus",
    "AC Hostel Block 1, Main Campus",
    "AC Hostel Block 2, Main Campus",
] as const;

export type PresetAddress = (typeof PRESET_ADDRESSES)[number];

export const STAFF_ALLOTMENT_STATUSES = {
    UPCOMING: "UPCOMING",
    ONGOING: "ONGOING",
    COMPLETED: "COMPLETED",
    AT_RISK: "AT_RISK",
    DANGER: "DANGER",
} as const;

export type StaffAllotmentStatus =
    (typeof STAFF_ALLOTMENT_STATUSES)[keyof typeof STAFF_ALLOTMENT_STATUSES];

export const TRANSPORT_CAR_TYPES = {
    AMRITA: "AMRITA",
    RED_TAXI: "RED_TAXI",
    OTHER: "OTHER",
} as const;

export type TransportCarType =
    (typeof TRANSPORT_CAR_TYPES)[keyof typeof TRANSPORT_CAR_TYPES];

export const TRANSPORT_PICKUP_LOCATIONS = {
    AIRPORT: "AIRPORT",
    RAILWAY_STATION: "RAILWAY_STATION",
    GOOGLE_MAPS_URL: "GOOGLE_MAPS_URL",
} as const;

export type TransportPickupLocation =
    (typeof TRANSPORT_PICKUP_LOCATIONS)[keyof typeof TRANSPORT_PICKUP_LOCATIONS];

export const STATUS_UPDATE_EXTRA_CATEGORIES = {
    INFO: "INFO",
    WARNING: "WARNING",
    BLOCKER: "BLOCKER",
    GENERAL: "GENERAL",
} as const;

export type StatusUpdateExtraCategory =
    (typeof STATUS_UPDATE_EXTRA_CATEGORIES)[keyof typeof STATUS_UPDATE_EXTRA_CATEGORIES];

export type StatusUpdateCategory = Vertical | StatusUpdateExtraCategory;

export const NOTIFICATION_TYPES = {
    EMAIL: "email",
    SMS: "sms",
} as const;

export type NotificationType =
    (typeof NOTIFICATION_TYPES)[keyof typeof NOTIFICATION_TYPES];

export const NOTIFICATION_OUTBOX_STATUSES = {
    PENDING: "PENDING",
    PROCESSING: "PROCESSING",
    PUBLISHED: "PUBLISHED",
    FAILED: "FAILED",
    DEAD: "DEAD",
} as const;

export type NotificationOutboxStatus =
    (typeof NOTIFICATION_OUTBOX_STATUSES)[keyof typeof NOTIFICATION_OUTBOX_STATUSES];

export const ADMIN_LEVELS = {
    SUPER_ADMIN: "SUPER_ADMIN",
    ORG_ADMIN: "ORG_ADMIN",
    VENUE_ADMIN: "VENUE_ADMIN",
    FINANCE_ADMIN: "FINANCE_ADMIN",
    EVENT_ADMIN: "EVENT_ADMIN",
} as const;

export type AdminLevel = (typeof ADMIN_LEVELS)[keyof typeof ADMIN_LEVELS];

export const PAPER_UPLOAD_STATUSES = {
    UPLOADING: "UPLOADING",
    COMPLETED: "COMPLETED",
    FAILED: "FAILED",
} as const;

export type PaperUploadStatus =
    (typeof PAPER_UPLOAD_STATUSES)[keyof typeof PAPER_UPLOAD_STATUSES];

export const AUTHOR_ROLES = {
    FIRST_AUTHOR: "FIRST_AUTHOR",
    SECOND_AUTHOR: "SECOND_AUTHOR",
    THIRD_AUTHOR: "THIRD_AUTHOR",
    CORRESPONDING_AUTHOR: "CORRESPONDING_AUTHOR",
    CO_AUTHOR: "CO_AUTHOR",
} as const;

export type AuthorRole = (typeof AUTHOR_ROLES)[keyof typeof AUTHOR_ROLES];

export const PAPER_REVIEWER_STATUSES = {
    UNREVIEWED: "UNREVIEWED",
    REVIEWED: "REVIEWED",
    ACCEPT: "ACCEPT",
    REJECT: "REJECT",
} as const;

export type PaperReviewerStatus =
    (typeof PAPER_REVIEWER_STATUSES)[keyof typeof PAPER_REVIEWER_STATUSES];

export const REVIEWER_TRACK_LEVELS = {
    MAJOR: "MAJOR",
    MINOR: "MINOR",
} as const;

export type ReviewerTrackLevel =
    (typeof REVIEWER_TRACK_LEVELS)[keyof typeof REVIEWER_TRACK_LEVELS];
```

## `staff-allotment-meta.ts`

```ts
import type {
  TransportCarType,
  TransportPickupLocation,
} from "./constants";

export type TransportStaffAllotmentMeta = {
  requestedBy: string;
  regNo: string;
  driverName: string;
  driverContact: string;
  carModel: string;
  carType: TransportCarType;
  expectedTimeOfArrival: string;
  pickupLocation: TransportPickupLocation;
  mapsUrl?: string;
};

export type StaffAllotmentMeta = TransportStaffAllotmentMeta | Record<string, unknown>;
```

## `venue-metadata.ts`

```ts
export const MEAL_SLOTS = ["breakfast", "lunch", "snacks", "dinner"] as const;
export type MealSlot = (typeof MEAL_SLOTS)[number];

export type VenueMetadata = {
  special_note?: string;
  // Used by food venues; ignored for other venue types.
  menu_by_day?: Record<string, Partial<Record<MealSlot, string[]>>>;
};
```
