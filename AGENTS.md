# «Клітинка» — Laravel for Go Application

This is a full-stack Laravel for Go application with an Inertia + React frontend in plain JavaScript (`.jsx`, no TypeScript) styled with CSS tokens (no Tailwind) — the design system is carried over from the PHP version of «Клітинка».

## Project Layout

- `bootstrap/app.go` — Application options (`bootstrap.Options()`), routes, middleware, database drivers, migrations, seeders, commands, schedule, listeners, jobs, and services.
- `routes/` — Route definitions (`web.go`, `api.go`, `channels.go`).
- `handlers/` — Request handler packages organized by resource.
- `models/` — Database models (and `CurrentUser`).
- `actions/<domain>/` — One function per business action (the PHP `…Service::run()`), taking `ctx`; added from G2.
- `policies/` — Authorization abilities (`auth.Ability[models.User]`), two axes: global permission and role in the course; added from G3.
- `channels/` — Custom notification channels (`in_app` writes the `notifications` table).
- `mails/` — Mailables and the custom `SMTP` transport (Mailpit locally, Brevo in production).
- `notifications/` — Notifications (`Messages(user)`), sent through mail and `channels.InApp`.
- `services/` — Application services built in `services.New` and accessed via `services.From(ctx)`.
- `commands/` — Console commands and scheduled tasks.
- `jobs/` — Queued jobs.
- `events/` & `listeners/` — Application events and listeners.
- `database/` — Migrations, seeders, and factories.
- `resources/js/pages/` — Inertia React page components (`.jsx`).
- `resources/js/components/` — Design-system components copied from the PHP version.
- `resources/js/layouts/` — Page layouts (`AuthCard`, `GuestLayout`, `AppLayout`, `AdminLayout`).
- `resources/css/app.css` — Design tokens (light and dark theme) and resets.
- `docs/` — Plans: `IMPLEMENTATION_PLAN.md` (checklist G0–G9), `TUTORING_PLAN.md` (product), `GO_MIGRATION_PLAN.md` (why and risks).
- `tests/feature/` — Feature and direct component tests using `tests.New(t)`.

## Commands

- Run tests: `go test ./...` (filter by name, e.g. `go test ./tests/feature -run Posts`)
- Run app commands: `laravel <command>` (e.g. `laravel route:list`, `laravel list`, `laravel migrate`), or `go run . <command>` if the `laravel` CLI is not installed
- Vet Go: `go vet ./...`
- Format Go: `gofmt -w .`
- Lint/format frontend: `npm run check` / `npm run check:fix`
- Build frontend assets: `npm run build` (or `npm run build:ssr` for SSR)

## Conventions

- Check the installed framework docs first. Never guess Laravel for Go APIs from Laravel PHP or other Go frameworks—use the `writing-laravel-go-apps` skill to locate and read the exact Markdown docs for the installed `go.laravel.com` version.
- Check sibling files before adding new code and match the application's existing patterns. Be disciplined about creating new folders—organize cleanly by domain, keep a model's authorization policy alongside the model (or in `policies/` if the project uses one), and group small sets of events or listeners together rather than splitting every type into its own file.
- Keep handlers lean and resource-oriented, using standard CRUD actions (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`). When an operation doesn't fit those verbs, create a focused sub-resource handler package rather than adding custom verb functions to an existing resource.
- Write expressive, direct, idiomatic Go. Favor clear domain names, short cohesive functions, and shallow structure over layers of indirection (no speculative repositories or abstract wrappers). Use comments sparingly—only for a non-obvious *why*, never to narrate what the code does.
- Keep tests straightforward and focused on app behavior. Write HTTP feature tests (`client.Get`, `client.Post`, etc.) with subsystem fakes (`queuetest.New`, `mailtest.New`, etc.), and test jobs, listeners, and scheduled logic directly in their own test files. Verify changes with real tests rather than throwaway scripts, and do not test framework behavior itself.

## Skills

Project skills under `.claude/skills/` — load them first; they take precedence over the framework skills:

- `klitynka-backend` — Our Go conventions: handler → input struct → action → model → page props, policies, transactions and locks, tests.
- `klitynka-frontend` — Our React conventions: JSX without TypeScript, CSS tokens without Tailwind, Inertia forms, Ukrainian copy, 375px.
- `klitynka-verify` — Manual browser verification of a plan section and how to report it.

Framework skills under `.agents/skills/` (also linked from `.claude/skills/`):

- `writing-laravel-go-apps` — Locating version-matched framework docs, application structure, resource handlers, action functions, and Go style.
- `database-and-models` — Models, queries, relationships, forward-only migrations, schema builder, and factories.
- `validation-and-input` — Typed request bodies (`r.Validate`), query structs (`r.Query`), `validation.For` rules, and custom rules.
- `auth-and-authorization` — Session/request authentication, `models.CurrentUser`, `auth.Ability` policies, and permission checks.
- `queues-and-workflows` — Queued jobs, durable workflows, events, listeners, and scheduled tasks.
- `testing-laravel-go-apps` — Writing feature tests, database/factory/seeder setup, faking subsystems, and testing jobs and scheduled code directly.
- `inertia-frontend` — Building Inertia v3 + React pages (write them in JSX here, not TypeScript), forms, shared props, and Vite Plus assets.
- `upgrading-laravel-go` — Upgrading `go.laravel.com` to the latest release and applying applicable changes from the bundled `docs/upgrade.md`.
