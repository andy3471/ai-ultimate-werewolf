# Laravel for Go Application

This is a full-stack Laravel for Go application with an Inertia + Vue 3 + TypeScript + Tailwind frontend.

## Project Layout

- `bootstrap/app.go` — Application options (`bootstrap.Options()`), routes, middleware, database drivers, migrations, seeders, commands, schedule, listeners, jobs, and services.
- `routes/` — Route definitions only (`web.go`, `api.go`, `channels.go`).
- `handlers/` — Request handler packages organized by resource (`games`, `gamestarts`, `gamestates`, `profiles`, `userpasswords`, `appearances`, `sessions`, `twofactor`, ...).
- `models/` — Database models, enums, policies, and `CurrentUser`.
- `game/` — Domain package: roles, phase engine, night/day resolution, AI context, voice/narration.
- `agents/` — Laravel AI SDK agent definitions and structured output types.
- `services/` — Application services built in `services.New` and accessed via `services.From(ctx)`.
- `commands/` — Console commands and scheduled tasks.
- `jobs/` — Queued jobs (`RunGame`, `RunCurrentPhase`).
- `events/` & `listeners/` — Application and broadcast events.
- `database/` — Migrations, seeders, and factories.
- `resources/js/pages/` — Inertia Vue page components.
- `resources/js/routes.ts` — Typed client-side route paths used by the frontend.
- `tests/feature/` — Feature and direct component tests using `tests.New(t)`.

## Commands

- Run tests: `go test ./...` (filter by name, e.g. `go test ./tests/feature -run Games`)
- Run app commands: `laravel <command>` (e.g. `laravel route:list`, `laravel list`, `laravel migrate`), or `go run . <command>` if the `laravel` CLI is not installed
- Vet Go: `go vet ./...`
- Format Go: `gofmt -w .`
- Typecheck frontend: `npm run types:check`
- Lint/format frontend: `npm run lint` / `npm run format`
- Build frontend assets: `npm run build`

## Conventions

- Check the installed framework docs first. Never guess Laravel for Go APIs from Laravel PHP or other Go frameworks — use the `writing-laravel-go-apps` skill to locate and read the exact Markdown docs for the installed `go.laravel.com` version.
- Check sibling files before adding new code and match the application's existing patterns. Keep new folders minimal and domain-focused.
- Keep handlers lean and resource-oriented, using standard CRUD actions (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`). Use focused sub-resource handler packages like `handlers/gamestarts` for non-CRUD actions.
- Write expressive, direct, idiomatic Go. Favor clear domain names, short cohesive functions, and shallow structure over layers of indirection. Use comments sparingly — only for a non-obvious *why*.
- Keep tests straightforward and focused on app behavior. Write HTTP feature tests (`client.Get`, `client.Post`, etc.) with subsystem fakes (`aitest`, `queuetest`, `mailtest`, `broadcasttest`), and test jobs and game domain logic directly.

## Skills

Load the relevant skill under `.agents/skills/` when working on these areas:

- `writing-laravel-go-apps` — Locating version-matched framework docs, application structure, resource handlers, and Go style.
- `database-and-models` — Models, queries, relationships, migrations, and factories.
- `validation-and-input` — Typed request bodies, query structs, rules, and custom rules.
- `auth-and-authorization` — Session auth, two-factor authentication, password confirmation, policies.
- `queues-and-workflows` — Queued jobs, events, listeners, and scheduled tasks.
- `ai-sdk` — AI agents, structured output, media generation, conversations, classification, and AI fakes.
- `testing-laravel-go-apps` — Feature tests, factories, fakes, time travel, and direct domain tests.
