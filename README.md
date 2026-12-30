# SeeSpace

SeeSpace is a full-stack real estate marketplace and publisher management application migrated from Laravel PHP 13 + Vue 3 + SQLite to official **Laravel for Go (`go.laravel.com` `v0.7.0`)**, Go 1.27+, PostgreSQL 16, and **Inertia 3 + React 19 + TypeScript + Tailwind CSS v4 + Vite+**.

## Prerequisites

- **Go** `1.27+`
- **Node.js** `22+` (with `npm`)
- **PostgreSQL** `16`
- **Laravel CLI** (optional, for `laravel dev` / `laravel <command>`):

```bash
curl -fsSL https://laravel.com/install.sh | sh
```

## Setup

1. Create `.env` from the example and ensure `DATABASE_URL` points to your local PostgreSQL database:

```bash
cp .env.example .env
# Default: DATABASE_URL=postgres://postgres:postgres@127.0.0.1:5432/seespace
```

2. Ensure PostgreSQL is running with the `seespace` database created (and `seespace_test` if desired; feature tests automatically clone per-package test databases from `DATABASE_URL`).

3. Download Go dependencies, generate an application key, run migrations, and install/build frontend assets:

```bash
go mod download
go run . key:generate
go run . migrate
npm ci --no-audit --no-fund
npm run build
```

## Development

Start the Go server, queue worker, and Vite+ dev server together:

```bash
laravel dev
```

Or without the Laravel CLI:

```bash
npm run dev
```

Useful inspection commands (substitute `go run .` if `laravel` is not installed):

```bash
laravel list
laravel route:list
laravel migrate:status
```

## Verification

Run the same checks enforced in CI (`.github/workflows/tests.yml`):

```bash
gofmt -l .
go vet ./...
npm run check          # format, lint, and typecheck via Vite+ (npm run check:fix to auto-fix)
npm run types:check    # TypeScript compiler check (tsc --noEmit)
npm run build          # client bundle (public/build)
npm run build:ssr      # client + SSR bundle (bootstrap/ssr/app.js)
go test -count=1 ./... # feature, model, migration, and schedule tests against PostgreSQL
```

## Key Architectural Notes

- **Authentication & 2FA (no Passkeys):** Passkeys/WebAuthn were intentionally removed during the migration. Email/password authentication, email verification, password reset, password confirmation, and TOTP two-factor authentication (with recovery codes) are retained.
- **Team-scoped dashboard URL:** The authenticated dashboard is served at `/teams/{current_team}/dashboard` (named `dashboard`) to avoid Go `http.ServeMux` wildcard overlap with sibling team and public routes.
- **Strict public marketplace privacy:** Public marketplace routes (`home`, `marketplace.index`, `marketplace.show`) opt out of `inertia.Middleware` and render through `handlers/marketplace/public_inertia.go` with no session access, no shared `auth`/`teams`/`errors`/`status` props, and `Cache-Control: no-store, private`. Cover image responses sniff raw magic bytes (WebP/PNG only) and emit `X-Content-Type-Options: nosniff`.
- **Soft-deleted teams & audit preservation:** Active team queries filter deleted teams via `models.ActiveTeamsQuery()`. `publisher_audit_events.actor_id` intentionally has no foreign key so publisher closure audit history survives user deletion.
- **Reference docs:** Product notes and prompts remain under `docs/` and `SeeSpace-Codex-Prompts-2026-11-12.md`.
