# Repository Guidelines

## Project Structure & Module Organization

AI-AM combines a Go/Gin API with a React/TypeScript UI. `cmd/aiam/` contains the CLI and server entry point. Backend domains live under `internal/` (`auth`, `catalog`, `eventstore`, `http`, `projection`, `transfer`, `workflow`, and `platform`); SQL migrations are in `internal/platform/migrations/sql/`. The frontend is in `web/src/`, with reusable components in `components/` and routed screens in `pages/`. Playwright tests live in `web/e2e/`; operational documentation is in `docs/`.

Business commands append to the event store; projectors maintain read models. Preserve `expectedVersion` concurrency checks and `Idempotency-Key` handling when changing write paths.

## Build, Test, and Development Commands

Use Go 1.27+ and Node.js 22+.

- `make build` builds the frontend and produces the standalone `bin/aiam` binary.
- `make test` runs Go tests and frontend Vitest tests.
- `make lint` runs `go vet` and TypeScript type checking.
- `make test-e2e` runs Playwright; install Chromium first with `cd web && npx playwright install chromium`.
- `make web-dev` starts Vite with API proxying.
- `make dev` starts the Go server; build the frontend first or set `AIAM_STATIC_DIR`.

## Coding Style & Naming Conventions

Format Go with `make fmt` (`gofmt`). Follow standard Go naming: `PascalCase` for exported identifiers and `camelCase` for internal names. TypeScript uses strict mode; match existing single-quote, no-semicolon formatting. React components and their files use `PascalCase`; functions and variables use `camelCase`. Store money as integer fen.

## Product Language & UX Copy

The product is for managers and business owners, not developers. Default all user-facing UI copy, labels, statuses, notifications, empty states, and operational hints to Simplified Chinese. Never expose raw enum values such as `active`, `archived`, `in_progress`, or `renewal_due` in the interface.

Keep code identifiers, API fields, event names, commands, and file formats in English. Preserve proper nouns and product or plan names such as ChatGPT, Claude, Codex, Figma, Plus, Pro, Team, and Business. Use English only when it is a recognized product name or genuinely clearer to the target user; avoid developer jargon and implementation details in product copy.

## UI Design System

The interface uses a Stripe-inspired light admin style. Keep it calm, data-first, and financially trustworthy.

- Canvas `#F6F8FA`, white surfaces, 1px `#E6EAF0` borders, 12px radius, and a very subtle shadow.
- Primary accent `#635BFF`; ink `#0A2540`; secondary text `#697586`; success `#0E9F6E`; danger `#DF1B41`.
- Use a white grouped sidebar (总览 / 运营 / 财务 / 系统), never a dark sidebar.
- Page headers use a 26px bold title, a 13px muted subtitle, and actions aligned top-right.
- Build KPI rows from `MetricCard` and section content from Ant Design `Card`; avoid card-inside-card framing.
- Use `StatusTag` for states: a dot plus Chinese label pill. Never expose raw enum values or multi-color tags.
- Tables: 11.5px muted headers, 12.5px cells, right-aligned tabular money, no wrapped dates. Put filters and a one-line summary above the table.
- Prefer text buttons for row-level actions, and one primary button per page for the main action.
- Respect `web/src/theme.ts` and `web/src/styles.css`; do not introduce ad-hoc inline colors or another UI library.
- Use the approved stacked-cards brand mark from `web/src/assets/logo.svg` (favicon at `web/public/favicon.svg`); do not replace it with a letter tile.

## Change Compatibility & Breaking Changes

For each new requirement, assess whether the change is backward-compatible or breaking, including effects on database schema, stored data, API contracts, CLI behavior, imports/exports, and UI semantics. If the requirement can reasonably be implemented either way, or the compatibility impact is unclear, pause and ask the user before coding. Explain the options and their impact; do not silently choose a compatibility shim, destructive migration, or schema reset. If the user explicitly chooses a breaking change, follow that decision and call out its consequences.

## Testing Guidelines

Go tests are colocated as `*_test.go` with `TestXxx` functions; isolate databases with `t.TempDir()`. Frontend unit tests use `*.test.ts`, while browser tests use `web/e2e/*.spec.ts`. No coverage threshold is configured. Run focused checks during development and the full `make test`, `make lint`, and relevant Playwright suite before submitting.

## Commit & Pull Request Guidelines

Use Conventional Commits: `type(scope): summary` with an English subject and body. Keep the summary short and imperative, and explain the why in the body when it is not obvious. Pull requests should explain the change and rationale, link relevant issues, list commands and results used for validation, and include screenshots for UI changes. Call out schema migrations, configuration changes, and security implications.

## Security & Configuration

Copy configuration values from `.env.example`; never commit `.env`, SQLite files, backups, or credentials. Keep `AIAM_SECURE_COOKIE=true` in production and use HTTPS. Disable secure cookies only for local HTTP debugging. Never store AI account passwords, API keys, or verification codes; preserve authorization checks and append-only audit events.
