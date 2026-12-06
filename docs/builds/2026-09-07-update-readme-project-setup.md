# Update README project setup Buildout

Created: 2026-09-07
Agent: Codex
Status: VERIFIED
Approved: Yes
Rounds: 1
Worktree: No
Type: Build

## Summary

**Goal:** Make the root README sufficient for a new contributor to install the required tools, start local dependencies, prepare the database, run the API, and confirm it is healthy.

**Oracle:** A contributor can follow one copyable path in `README.md` from a fresh clone to the API health check without discovering an undocumented mandatory step.

**Misfire:** The README could look complete while sending readers through stale or broken commands. Criteria 2 and 3 catch this by checking every setup claim against the current repository and validating the command path.

**Constraints:** Change the root README and this build record only. Do not alter application behavior, recipes, Compose services, migrations, or generated files.

**Reference:** The pre-edit root README. Re-obtain it with `git show HEAD:README.md`.

## Acceptance Criteria

- [x] Criterion 1 (oracle): `README.md` contains one ordered quick-start path from prerequisites through the API, PostgreSQL, and Redis health requests under `/api/v1/devutil/`, with no mandatory setup step left only in repository source.
- [x] Criterion 2: Every command, tool, port, environment value, and service named in the setup sections matches the current Just recipes, `mise.toml`, Compose config, Atlas config, and API config when checked side by side.
- [x] Criterion 3: Non-mutating validation of the documented Just and Compose commands completes successfully, and any path that cannot be exercised without changing local services or data is disclosed.
- [x] Criterion 4: The README separates required setup from optional tools and advanced service stacks, so the shortest working path is clear on a single read.
- [x] Criterion 5: An unslop audit finds no promotional filler, vague claims, decorative formatting, em dashes, or instructions that could apply unchanged to an unrelated project.

## Out of Scope

- Fixing broken or stale application, worker, hot-reload, or optional Compose recipes.
- Applying or reverting database migrations during documentation verification.

## Progress Tracking

- [x] Task 1: Map the actual local setup path
- [x] Task 2: Rewrite the quick start and prerequisites
- [x] Task 3: Add daily workflows and troubleshooting
- [x] Task 4: Audit and verify the finished README

## Implementation Tasks

### Task 1: Map the actual local setup path

**Objective:** Reconcile the existing README with the tool manifest, recipes, Compose services, database configuration, API startup code, and health endpoint. Record only steps the repository currently supports.

### Task 2: Rewrite the quick start and prerequisites

**Objective:** Give a new contributor one direct route from cloning the repository to a healthy API. Distinguish required host tools from optional database and Redis clients.

### Task 3: Add daily workflows and troubleshooting

**Objective:** Document the commands contributors will reuse after setup, including database changes, code generation, tests, shutdown, port conflicts, and local data behavior. Keep optional infrastructure out of the primary path.

### Task 4: Audit and verify the finished README

**Objective:** Check every documented command against the current repository, run safe syntax and build checks, inspect the rendered Markdown structure, and perform the unslop self-audit.

## Round Log

- Round 1: mapped the repository's actual setup path, rewrote the README, and added source-backed caveats for stale recipes. Judge: 5/5 pass. The ordered quick start reaches all three enabled health routes, command and configuration checks pass, required and optional tools are separate, and the unslop scan returns no matches.

## Changed Files

- `README.md`
- `docs/builds/2026-09-07-update-readme-project-setup.md`

## Not Verified

- The fresh-start walkthrough did not start containers, apply migrations, or launch the API because that would change local service and database state. Compose parsing, Just dry runs, API compilation, and route-source checks covered those instructions without mutation.
- Docker was not exercised. Podman selected the installed Compose provider and parsed the default stack successfully.
- A managed build-criteria reviewer was not available in this session. The criteria were self-reviewed before the contract was locked.

## Verification Record

- Profile: Minimal, documentation-only change
- Commands:
  - `zsh -c 'eval "$(mise activate zsh)"; ...'` — pass; Go, Just, Atlas, sqlc, `DATABASE_URL`, and the primary Just dry runs resolved in a clean shell
  - `podman compose config` — pass
  - `just --list --unsorted` — pass
  - `just --evaluate compose_runtime` — pass; selected `podman`
  - `just --dry-run podup`, `poddown`, `api dev`, `build-api`, `migstat`, `migup`, versioned `migup`, `newmig`, `routegen`, and `errorgen` — pass
  - `mise exec -- go test ./...` — pass
  - `mise exec -- go vet ./...` — pass
  - `mise exec -- just build-api` — pass
  - `git diff --check -- README.md docs/builds/2026-09-07-update-readme-project-setup.md` — pass
  - Markdown table-column check — pass
  - Unslop phrase and punctuation scan — pass, no matches
- Live target: not started; see `## Not Verified`
- Reviewers: managed build reviewer unavailable; code review not applicable to the Minimal profile
- Docs: `README.md`
- Regression: test, vet, build, Compose, Just, Markdown, and unslop checks passed after the final edit
