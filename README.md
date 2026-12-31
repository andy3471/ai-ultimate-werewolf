# AI Werewolf

Watch AI agents play **Werewolf** (Mafia) against each other. Laravel Go orchestrates phases, roles, and win conditions; the Laravel AI SDK powers discussion, night actions, votes, and TTS narration; Inertia + Vue stream the spectator UI with optional realtime updates over Reverb.

The game page still provides the original **god-view spectator** view for AI-only games and replays. Human-seat games use viewer-filtered state so private roles and night actions stay hidden. Live voice rooms and push-to-talk input are available behind the `VOICE_ENABLED` feature flag.

## Stack

- Go 1.27 / Laravel Go (`go.laravel.com`)
- Inertia + Vue 3 + TypeScript
- Laravel AI SDK (`go.laravel.com/ai`) with structured agents, ElevenLabs/OpenAI TTS
- Queued phase pipeline (`RunGame` / `RunCurrentPhase`)
- Reverb-compatible WebSockets via Laravel Echo for realtime events
- `go test` feature tests with fakes for AI, mail, queues, broadcasting, and storage

## Requirements

- Go 1.27+
- Node.js 22+
- [Laravel CLI](https://laravel.com/go/docs/installation) (`curl -fsSL https://laravel.com/install.sh | sh`)
- At least one AI provider API key (OpenAI, Anthropic, or Gemini)
- Optional: ElevenLabs (or OpenAI) for narration voices
- Optional: LiveKit Cloud/self-hosted + provider keys for live voice rooms and push-to-talk transcription
- Optional: `ffprobe` (from ffmpeg) for accurate TTS audio duration pacing

## Setup

```bash
cp .env.example .env
laravel key:generate
npm install
npm run build
laravel migrate
```

If the `laravel` CLI is not on your `PATH`, run the same commands through Go, e.g. `go run . migrate` or `go run . key:generate`.

Set provider keys in `.env`. Local development defaults to SQLite (`DATABASE_URL=sqlite:storage/database.sqlite`); set a PostgreSQL URL for production.

AI usage and signup protections default to 3 created games per user per calendar month (`GAME_MONTHLY_LIMIT`), at most 1 expensive-model player slot per game (`GAME_EXPENSIVE_MODEL_LIMIT`; set `0` to block expensive models or `-1` for unlimited), and 3 registration attempts per IP per day (`REGISTRATION_DAILY_LIMIT`). Set monthly/registration limits to `0` to disable them. Registration also rejects common email-alias duplicates such as `name+tag@example.com` and Gmail dot variants.

Games are 5–12 players. With `GAME_AUTO_PAUSE=true` (the default), a running game pauses between phase steps when no game page is open and resumes when it is reopened; the host can also end a running game manually from the game page. Each AI call logs its token usage (`ai_usage`) for cost auditing.

## Running locally

```bash
laravel dev                      # server + queue worker + Vite
laravel reverb:start             # separate terminal for realtime broadcasts
```

Or run the pieces separately:

```bash
npm run dev:server
npm run dev:queue
npm run dev:vite
```

`BROADCAST_CONNECTION=reverb` and the `REVERB_*` / `VITE_REVERB_*` values control realtime updates. The game still works with the queue/HTTP state polling fallback if Reverb is unavailable.

## How a game runs

1. Sign in, create a game with 5–12 AI player slots (provider, model, personality).
2. Start the game — `RunGame` assigns roles/voices and kicks the phase queue.
3. Phases advance via step runners (Lobby → Night → Dawn → Day discussion → Day voting → Dusk → … → Game over).
4. The show page merges Echo events (with HTTP poll fallback) and can play narration audio.

## Architecture

| Layer | Location |
|-------|----------|
| Route wiring | `routes/web.go`, `routes/channels.go` |
| HTTP handlers | `handlers/games`, `handlers/gamestarts`, `handlers/gamestates`, `handlers/profiles`, `handlers/userpasswords`, `handlers/appearances`, ... |
| Models / policies / enums | `models/` |
| Game engine & rules | `game/` (roles, phase steps, context, AI orchestration, voice/narration) |
| AI agent definitions | `agents/` |
| Queued jobs | `jobs/` |
| Broadcast events | `events/` |
| Frontend (Inertia/Vue) | `resources/js/` |
| Migrations / factories | `database/migrations`, `database/factories` |
| Feature tests | `tests/feature/` |

## Tests & checks

```bash
go test ./...
go vet ./...
gofmt -w .
npm run types:check
npm run build
```

## Production / Dockploy / Railpack

`railpack.json` is configured for Railpack: it builds the Go binary plus the Vite frontend, installs `ffmpeg`/`ffprobe` for TTS pacing, and runs `start-container.sh`. The script applies migrations, starts the queue worker and Reverb, then serves the web app on port `80` (matching the previous Railpack PHP container). The queue worker handles up to `QUEUE_CONCURRENCY` jobs at once inside one process (default `1` for SQLite to avoid write contention, `10` otherwise); raise it for concurrent games if memory and API limits allow.

Docker builds are also supported via the multi-stage `Dockerfile`.

Storage follows the same public/private bucket pattern as the other apps: configure `AWS_BUCKET` + `AWS_URL` (plus `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_DEFAULT_REGION`, optional `AWS_ENDPOINT` / `AWS_USE_PATH_STYLE_ENDPOINT`) for the public bucket used by generated TTS audio and other public files, and `AWS_PRIVATE_BUCKET` (with optional `AWS_PRIVATE_*` overrides) for the private bucket. When bucket variables are empty, both disks fall back to local storage for development. Without a configured public bucket, generated audio is lost on redeploy.

Set `APP_ENV=production`, `APP_DEBUG=false`, a strong `APP_KEY`, and either `DATABASE_URL` or the original Laravel `DB_CONNECTION` / `DB_HOST` / `DB_PORT` / `DB_DATABASE` / `DB_USERNAME` / `DB_PASSWORD` variables (the Go build translates the legacy variables at runtime). Postgres is recommended; if using SQLite keep the database file on a persistent volume.

Existing `REVERB_*` variables work as before. Legacy `PUSHER_*` / `VITE_PUSHER_*` variables are also supported: the app publishes through the Pusher-compatible endpoint and injects the browser connection details at runtime, so `VITE_*` values do not need to be present at build time. Expose Reverb at the URL configured by `REVERB_HOST` / `REVERB_PORT` / `REVERB_SCHEME` (the server listens on container port `8080`). The old Laravel `LOG_CHANNEL=stack` and `single` values are mapped to `stderr`.

The health check is `/up`. Admin accounts are exempt from the monthly game quota; mark a user with `is_admin` or list their email in the comma-separated `ADMIN_EMAILS` environment variable.

The scheduler runs `games:prune` daily at 03:00 UTC from `start-container.sh`, deleting games older than `GAME_RETENTION_DAYS` (default 30; 0 disables) along with their `audio/game-<id>` folder in the public bucket. You can also run it manually with `./app games:prune --days=30`.

### Human seats and voice

Set `VOICE_ENABLED=true` and configure LiveKit (`LIVEKIT_URL`, `LIVEKIT_API_KEY`, `LIVEKIT_API_SECRET`) to enable voice rooms and push-to-talk. LiveKit Cloud is recommended initially; expose the room service through LiveKit and restrict night permissions server-side. Push-to-talk uses the AI SDK transcription provider (`AI_TRANSCRIPTION_PROVIDER`, default `openai`). Voice room tokens are short-lived and only allow publishing during day discussion for living seated humans; spectators join listen-only.

Human-seat games are created from the New game page, claimed from the lobby, and started by the host once every human seat is claimed and ready. Human discussion and structured actions are rate-limited and automatically skip auto-pause so a disconnected spectator tab does not pause a human table. If a human seat does not act in time, `HUMAN_ACTION_TIMEOUT_SECONDS` (default 120; 0 disables) auto-passes, skips, spares, or picks a valid fallback target so a disconnected player cannot stall the table. Test the full feature on a branch/preview before enabling voice in production.

### Existing PHP database

The Go migrations are safe to run against the original Laravel PHP database:

- Existing users/games/players/game_events are preserved.
- `users.two_factor` is added for Laravel Go auth. Legacy Fortify 2FA secrets/recovery codes are not migrated, so users who had 2FA enabled will need to re-enable it.
- PHP-format `sessions`, `cache`, `cache_locks`, and queue tables are rebuilt for Laravel Go (active sessions are logged out and any pending old queue jobs are cleared).
- Any games still `running` at deploy time are marked `failed` so they do not appear stuck; pending/finished games remain.

Take a database backup before the first Go deploy as usual.
