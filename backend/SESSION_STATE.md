# LedgerFlow Session State

## Current Milestone

v0.1.0 through the [10-day plan](../docs/development-plan/10-day-plan.md). Momentum Mode
is active. The owner writes the day's one or two core pieces by hand, and the agent
writes the rest (split changed 2026-12-24, rules in `AGENTS.md`).

## Verified Completed

- Day 1 foundation and readiness exercise are complete. The API has typed config,
  a PostgreSQL pool, shared error responses, request logging, panic recovery, and
  graceful shutdown.
- `make check` passed with Go 1.26.12 and `golang.org/x/net` v0.64.0.
- A real PostgreSQL smoke test returned `200` from `/readyz` with the database up,
  then `503` from `/readyz` and `200` from `/healthz` with the database stopped.
  See the [Day 1 notes](../docs/learning/days/day-01.md) for details.
- Migration `0001_init` creates `users` and `sessions`. The SQL queries support
  user creation, valid session lookup, and deleting a session by token hash and
  user ID. These queries were verified with PostgreSQL.

## Next Outcome

Day 2 builds and tests the authentication service. Start with registration and
duplicate-email behavior through a fake store. The owner's core pieces are
`Login`, and `normalizeEmail` with its table-driven tests. The agent does not write or
stub them. HTTP routes are scheduled for Day 3.

## Blockers

None for Day 2 unit tests. Docker Desktop could not launch during the Day 1 check.
The check ran against a temporary local PostgreSQL 17 instance.

## Locked Decisions

- Backend module root: `backend/`
- Executable entry point: `backend/server/`
- Database access: `sqlc`
- Migrations: `golang-migrate`
- Phase 1 excludes AI features.
- v0.1.0 decisions D1 to D11 are in `docs/development-plan/10-day-plan.md`.

## Parking Lot

- Owner's AI workflow notes (from the `main.go` comment): check the Cursor cloud product,
  review progress and architecture, continue an advanced Go tutorial.
- AWS track after v0.1.0: $1000 Activate credits expire 2027-04-30, main region
  `ap-southeast-1`. Read-only CLI profile `agent-readonly` exists for Claude.
- Neovim (after v0.1.0): keep nvim-dap-ui and fix the Go debugger cases that still break
  (no switch to nvim-dap-view). Go debugging happens in VS Code until then.
- tmux (after v0.1.0): fold a pane to a thin strip and expand it again without closing it,
  so several panes fit in one window. A folded pane should show a clean label such as its
  number, not the squeezed prompt. Screenshots: `~/Pictures/screen-shorts/Screenshot
  2026-12-22 at 18.50.11.png` and `18.53.24.png`.
