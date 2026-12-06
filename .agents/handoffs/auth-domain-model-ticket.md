# Handoff: resolve the first auth-map decision
 
## Purpose
 
Resume [Define the authentication and access-control domain model](https://github.com/IAmRiteshKoushik/convene-platform/issues/6), the first unblocked decision ticket in the authentication Wayfinder map.
 
## Current tracker state
 
The canonical map is [Wayfinder: Design authentication and organization-scoped authorization](https://github.com/IAmRiteshKoushik/convene-platform/issues/5). The target ticket is open, labelled wayfinder:grilling, has no comments, and is assigned to IAmRiteshKoushik. That assignment is the active claim. Recheck it before working and do not take the ticket if another person has claimed it.
 
The map has eleven child decision tickets and native GitHub dependency links. This ticket is the sole current frontier. The map body holds the agreed destination, scope, standing decisions, fog, and exclusions. Read it rather than copying those rules into a new artifact.
 
## How to work the ticket
 
This is a Wayfinder planning session, not implementation work. The ticket is a HITL grilling decision. Use the tracker contract at [.agents/wayfinder-github.md](/home/rk/dev/convene/server/.agents/wayfinder-github.md) and the map notes.
 
Load the map at low resolution, then load the full target ticket. Confirm the existing assignment is still the intended claim. Run a live grilling conversation to settle the canonical vocabulary, relationships, lifecycle states, and invariants. Do not answer the user-side decisions on their behalf.
 
Compare every proposed term and invariant with the current SQL in db/pgschema/auth.sql, db/pgschema/org.sql, and db/pgschema/iam.sql. Surface mismatches. The current schema has organization memberships, roles, and permissions, but its role assignment and override tables do not visibly carry organization scope. Treat that as a design question to resolve, not an implementation request.
 
Resolve only this ticket in the session. Post the decision, evidence, and links as a resolution comment. Close it as completed, append one linked gist to the map's Decisions so far, and graduate only newly precise fog into child tickets. Wire new dependencies in a second pass.
 
## Repository state
 
The working tree was already dirty when the map was created. Preserve AGENTS.md, cmd/email-worker/main.go, recipes/api.just, PLAN.md, cmd/notification-skip/, cmd/notification/, and openapi.yaml. No local auth implementation, migration, generated file, or commit was made while charting the map.
 
## Suggested skills
 
Use wayfinder for the map workflow and GitHub resolution protocol. Use grilling because this ticket is a human-in-the-loop decision. Use domain-modeling to sharpen terms and test relationships against concrete scenarios. Use unslop for the resolution comment and other user-facing writing.
