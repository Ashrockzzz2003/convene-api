# Wayfinding operations

Use GitHub Issues in `IAmRiteshKoushik/convene-platform` for every Wayfinder
map and ticket. Do not use local Markdown files as the tracker.

## Labels

Create these labels if they do not already exist:

- `wayfinder:map`
- `wayfinder:research`
- `wayfinder:prototype`
- `wayfinder:grilling`
- `wayfinder:task`

## Maps and tickets

- A map is a GitHub issue labelled `wayfinder:map`.
- Every decision ticket is a child issue of its map.
- Each ticket has exactly one `wayfinder:<type>` label.
- The map and ticket bodies follow the templates in the Wayfinder skill.

## Dependencies and claims

- Use GitHub's native `blocked by` relationship for dependencies.
- The frontier is the open child tickets with no open blockers and no assignee.
- Claim a ticket by assigning it to `@me` before starting work.

## Resolution

- Post the decision, evidence, and links as a resolution comment.
- Close resolved tickets with the `completed` reason.
- Add a one-line linked gist to the map's `## Decisions so far` section.
- Close out-of-scope tickets with the `not planned` reason and add a linked
  one-line reason to the map's `## Out of scope` section.
