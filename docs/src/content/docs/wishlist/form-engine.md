---
title: Form Engine Ideation
description: Maximum wishes granted.
---

# Event-platform forms plan

## Aim

Build a small forms capability for an event-management platform. It must collect
event-specific information without turning the platform into a clone of Google
Forms.

The platform has fixed business workflows. Forms extend those workflows by
collecting information at known points.

```text
Individual event
  logged-in user -> registration questions -> payment -> ticket

Team event
  logged-in user -> create or join team -> invitations accepted
  -> team and member questions -> payment -> tickets
```

Examples include a hackathon team choosing a track, a volunteer application,
post-event feedback, accommodation requests, and judge scoring.

## Product boundary

The form system owns:

- form definitions, field schemas, validation, and published revisions;
- who may answer a particular form and when;
- drafts, submissions, exports, and response access;
- simple field visibility rules.

The surrounding workflow owns:

- ticket inventory, payment, refunds, and registration eligibility;
- team capacity, invitation acceptance, ownership transfer, and membership;
- volunteer review, acceptance, roles, and shifts;
- accommodation inventory, allocations, approvals, and waitlists;
- judge assignment, blind review, scoring rules, tie-breaking, and rankings.

A form answer is evidence supplied by a respondent. It does not itself make a
business commitment. An accommodation request does not allocate a room. A
volunteer application does not make somebody a volunteer. A judge scorecard
does not decide a winner until the judging workflow processes it.

## Common language

Use these terms consistently in code and UI copy.

| Term | Meaning |
| --- | --- |
| Form definition | A named reusable form, such as `Volunteer application`. |
| Form revision | An immutable published version of a definition's schema. |
| Form binding | A decision to use one published revision in a particular business context. |
| Form instance | A form made available to a specific respondent for a specific subject. |
| Form response | The submitted answers for one instance. |
| Subject | The record answers describe, such as a registration, team, membership, volunteer application, or judge assignment. |
| Respondent | The user who may complete an instance. |
| Template | A definition that organizers copy to begin a new form. |

Do not call every use a "registration form." A team profile, feedback survey,
and judge rubric have different subjects and different consequences.

## Core data model

Keep definitions separate from their use in an event. The resulting chain is:

```text
form_definitions
  -> form_revisions
     -> form_bindings
        -> form_instances
           -> form_responses
```

### Form definitions and revisions

```text
form_definitions
  id
  organization_id
  name
  description
  created_by_user_id
  created_at

form_revisions
  id
  form_definition_id
  version
  status                 draft | published | retired
  schema_json
  published_at
  created_by_user_id
```

`schema_json` contains the ordered fields, choices, validation, and allowed
conditional visibility rules. A published revision is immutable. Editing it
creates the next revision. Existing responses always retain the exact revision
against which they were validated.

### Form bindings

A binding puts a revision into a workflow. It describes the business context,
the subject receiving the questions, and the completion rule.

```text
form_bindings
  id
  form_revision_id
  owner_type             event | competition | volunteer_program
  owner_id
  purpose                registration | application | feedback | evaluation | internal
  target_type            registration | team | membership | application | judge_assignment
  completion_rule        optional | required_before_payment | required_before_event
  opens_at
  closes_at
  access_policy
  submission_policy      one_per_subject | one_per_user | many
  anonymity_policy       identified | anonymous | pseudonymous
```

`purpose` helps organizers navigate and report on forms. It must not be a
hidden substitute for workflow logic. The workflow that creates a binding owns
its actual rules.

### Form instances and responses

An instance answers two authorization questions that a generic response row
cannot answer by itself: what record do these answers describe, and which user
may submit them?

```text
form_instances
  id
  form_binding_id
  subject_type
  subject_id
  respondent_user_id
  status                 not_started | in_progress | submitted | closed
  due_at
  created_at

  unique (form_binding_id, subject_type, subject_id, respondent_user_id)

form_responses
  id
  form_instance_id
  form_revision_id
  answers_jsonb
  submitted_at
  submitted_by_user_id
  revision_number
```

If users can amend a submitted form, retain response revisions and make the
latest one current. If amendments are not needed in the first release, enforce
one response per instance and keep draft answers on the instance or response.

The backend must derive the subject and respondent from the instance. Clients
must never submit a free-form `team_id`, `project_id`, or `judge_id` and expect
the server to trust it.

## Form schema

Start with field types that have clear server-side validation:

- short text and long text;
- number;
- email, URL, and phone;
- date;
- single select and multi-select;
- acknowledgement checkbox.

Add file upload only when an event requires it. It brings storage cost, file
access controls, malware scanning, download audit trails, and retention work.

Each field needs a stable internal key that never depends on its displayed
label. Store option values as stable keys too.

```json
{
  "id": "track",
  "type": "single_select",
  "label": "Choose a hackathon track",
  "required": true,
  "options": [
    { "value": "climate", "label": "Climate tech" },
    { "value": "health", "label": "Health tech" },
    { "value": "civic", "label": "Civic tech" }
  ]
}
```

Start conditional logic with visibility only, for example, show `other_college`
when `college` equals `other`. Defer formula fields, arbitrary scripts,
repeating sections, and complex nested rules.

Some apparent select fields are inventory controls. A limited hackathon track
or problem statement needs a dedicated availability record and a transactional
reservation. A normal select option cannot safely prevent two teams from taking
the final slot at the same time.

## Linking forms to platform entities

| Use case | Binding owner | Instance subject | Respondent |
| --- | --- | --- | --- |
| Individual event questions | Event | Registration | Registrant |
| Hackathon team details | Event | Team | Team owner or authorized member |
| Participant profile | Event | Membership | That member |
| Volunteer intake | Event or volunteer program | Volunteer application | Applicant |
| Accommodation request | Event | Accommodation application | Attendee or team representative |
| Post-event feedback | Event | Registration | Attendee |
| Judge scoring | Competition | Judge assignment | Assigned judge |

For judging, create the assignment first. It is the record that says a named
judge may score one named project.

```text
judge_assignments
  id
  competition_id
  judge_user_id
  project_id
  state

form_instance
  subject_type = judge_assignment
  subject_id = judge_assignments.id
  respondent_user_id = judge_assignments.judge_user_id
```

This enforces one scorecard per judge per project and supports blind review.

## Event registration rules

Keep form completion separate from eligibility rules. A required question says
whether an instance is complete. Event policy says whether that completeness
blocks checkout or participation.

```text
team_min_size = 2
team_max_size = 4
payment_requires_all_invites_accepted = true
payment_requires_team_form_complete = true
payment_requires_all_member_forms_complete = false
```

The initial team-event path should be:

```text
draft team
  -> invitations sent
  -> minimum accepted members reached
  -> required team form complete
  -> checkout enabled
  -> payment
  -> registered
```

Do not make a team lose a ticket slot merely because a member has not completed
an optional profile. Use a deadline before the event instead, unless the event
has a genuine eligibility reason to block payment.

## Organizer UI

Forms should appear where organizers configure the workflow. Do not make the
organizer create a detached form and manually discover how to connect it.

```text
Event editor
  Overview
  Registration
  Forms
  Teams
  Tickets
  Volunteers
  Accommodation
  Feedback
```

The Forms tab lists bindings in plain language:

```text
Forms for BuildFest 2026

Team registration
  Hackathon team details, revision 3
  Required before checkout
  Open

Team member profile
  Participant profile, revision 1
  Required before event day
  Open

Post-event feedback
  BuildFest feedback, revision 2
  Opens after the event
  Draft
```

Adding a form follows this sequence:

1. Choose its context: individual registration, team registration, team member
   profile, volunteer application, accommodation request, feedback, judge
   scoring, or internal use.
2. Choose a template or create a new draft.
3. Set the binding policy: audience, one-response rule, dates, anonymity, and
   whether completion gates a workflow action.
4. Preview as the intended respondent.
5. Publish and activate it.

Templates create drafts. Changing an event's form must never alter the original
template or another event's form.

## Respondent UI

Users see tasks in their existing context, rather than generic form records.

```text
My BuildFest registration

Completed: Ticket purchased
Completed: Team created
Completed: Four accepted members
Action needed: Choose your hackathon track
Action needed: Complete your participant profile
```

The team owner sees team-level instances. Each member sees their own profile
instance. A judge sees only assigned project scorecards. A volunteer applicant
sees the status of their own application.

## Submission and data flow

Opening a form instance loads its published schema, the instance's access
rules, and allowed prefilled values from the linked subject. For example, name
and email may come from the logged-in user's profile. Mark profile facts
read-only if the form must not change them.

On submission:

```text
client submits answers
  -> server authorizes the user against the form instance
  -> server validates against the published revision
  -> transaction writes form_responses and marks the instance submitted
  -> transaction writes an outbox event
  -> workflow handles the event
```

Examples of workflow reactions:

```text
volunteer application response submitted
  -> volunteer application becomes awaiting_review

team registration response submitted
  -> registration service reevaluates checkout eligibility

judge evaluation response submitted
  -> judging service recalculates the project's score
```

Avoid an arbitrary answer-to-database-column mapper in the first release. It
makes renamed keys, free-text values, and sensitive data unexpectedly change
canonical records. Each workflow should explicitly read the answer keys it
owns. For example, the team-registration workflow may read `track` and
`problem_statement` from its response.

When a field becomes important for reporting or operational querying, project
it deliberately into a workflow-owned column or small reporting table. The raw
response remains the historical record.

## Response-table scale

A single append-heavy `form_responses` table is a good first implementation.
It becomes a problem when every query searches arbitrary JSON or when the table
has many broad indexes.

Start with narrow indexes:

```text
primary key (id)
unique (form_instance_id, revision_number)
index (submitted_at)
index (form_revision_id, submitted_at)
```

Do not create a global JSON index for every answer. If organizers often filter
teams by hackathon track, expose that answer through a targeted projection:

```text
team_response_index
  event_id
  team_id
  chosen_track
  response_id
```

For most early event platforms, a properly indexed single table will be more
than sufficient. Measure actual volume and query patterns before partitioning.
If volume warrants it, partition responses by submission date, usually monthly
or quarterly. If a small number of enormous events dominate writes, partitioning
by organization or event may fit the workload better.

## Privacy and access

Internal forms often collect sensitive information. Enforce access rules in
the service, not merely in the UI.

- Respondents may view and edit only their own instances during permitted
  windows.
- Team owners may edit team answers only when their role allows it.
- Judges see only their assignments and, for blind review, not team identity.
- Organizers see forms only for events they administer.
- Accommodation staff see accommodation answers, not unrelated sensitive data.
- Exports and privileged response views have audit records.

"Anonymous feedback" needs a precise promise before launch. Decide whether it
is anonymous to organizers only, anonymous to all platform administrators, or
hidden in ordinary reports while preserving a protected anti-abuse link.

## Important edge cases

- A team owner wants to leave. Require ownership transfer or provide an
  organizer recovery path.
- An invited user already belongs to another team. Reject acceptance under the
  event's team policy.
- Two users accept the final team slot together. Enforce capacity in a database
  transaction.
- A user opens checkout twice. Make payment and ticket issuance idempotent.
- An organizer replaces an option after answers exist. Preserve old option
  values and their historical labels.
- A team has paid but one member misses a later profile deadline. Preserve the
  ticket and flag the incomplete task unless policy says otherwise.
- A judge tries to submit twice or score an unassigned project. Reject both
  through the assignment and instance constraint.
- An event changes its form after registrations begin. Publish a new revision;
  never reinterpret old answers with the new schema.

## Delivery order

1. Build definitions, draft and publish revisions, basic field validation,
   bindings, instances, responses, and authorization.
2. Use the system for individual and team event-registration questions.
3. Add templates, organizer exports, and contextual task lists.
4. Add volunteer applications with a review queue. Submission creates or
   advances an application, while approval creates the volunteer record.
5. Add feedback forms with response windows, anonymity policy, and aggregate
   reports.
6. Add judge scoring as a workflow built on judge assignments and fixed,
   weighted numeric rubric fields.
7. Add accommodation forms only alongside accommodation inventory and
   allocation work.
8. Add advanced conditional logic, files, capacity-controlled choices, and
   specialized reporting only after concrete event needs justify them.

## Decisions to settle before implementation

1. Does a team buy one unit for the whole team, or does each accepted member
   buy an individual ticket after the team is ready?
2. Which team role may edit team-level answers after payment?
3. Which member-level answers block payment, if any?
4. What does anonymous feedback mean to organizers, administrators, and
   exports?
5. Which answers become first-class business facts or reporting fields rather
   than remaining JSON responses?
6. Which event roles can view, export, and edit each category of response?
