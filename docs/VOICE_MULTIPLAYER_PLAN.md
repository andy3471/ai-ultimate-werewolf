# Voice & Multiplayer Plan

## Goal

Let authenticated users join a game as human-controlled players, alongside AI seats, and play by voice with natural conversation:

- multiple humans per game plus AI players
- push-to-talk first, optional open mic
- humans can interrupt AI speech
- AI players can respond, and later interject, through a moderator/director
- spectators remain listen-only
- existing AI-only games and replays keep working

## Guiding Decisions

1. **Laravel Go remains authoritative** for games, roles, phases, votes, quota, event log, and permissions.
2. **LiveKit handles real-time audio** (start with LiveKit Cloud). Reverb is not used for audio transport.
3. **First voice pipeline is streaming STT → short LLM reply → streaming TTS**, not speech-to-speech realtime models for every AI.
4. **Structured actions stay structured** (nominations, seconds, votes, night actions). Free-form voice is for discussion; actions use UI/API with optional voice command + confirmation.
5. **Design for N humans + M AI seats from the start**, but ship a smaller first playable milestone.
6. **No hidden-role leaks**: active human games need viewer-filtered state. Do not expose all player roles in public JSON.
7. **Keep AI-only games on the existing engine initially** and share rule/domain functions rather than rewriting everything at once.

## Target Architecture

```
Browser (Vue/Inertia)
  ├── normal HTTP/Inertia API ── Laravel Go app (game state, roles, actions, tokens)
  └── LiveKit WebRTC room ─────┐
                               ├── human mic/audio
                               └── realtime worker (AI players, STT, director, TTS)
                                      │
                                      └── updates game via internal app API / event path
```

### Components

- **Laravel Go app**
  - owns `games`, `players`, `game_events`, auth, quota, ranking/stats
  - creates lobbies, claims human seats, validates actions
  - issues LiveKit tokens with per-player identity and permissions
  - filters state per viewer so nobody receives another player's hidden role or private night data
  - broadcasts non-audio UI events (phase changed, votes, eliminations) as today
- **LiveKit**
  - one room per game
  - human tracks publish mic; AI worker publishes AI voices
  - spectators subscribe only
  - night/wolf channels use server-enforced room/track permissions
- **Realtime worker**
  - one process/command in this repo initially (Go), deployed as a long-running worker/container
  - joins game rooms from LiveKit dispatch/webhook/start event
  - runs VAD, STT, director selection, streaming LLM responses, streaming TTS
  - handles barge-in/cancellation and writes final spoken utterances to the game event log
- **Streaming providers**
  - STT: Deepgram / AssemblyAI / OpenAI / Gemini streaming
  - TTS: ElevenLabs / OpenAI streaming
  - LLM: existing per-player providers/models

## 1. Data Model & Lobby

### Schema changes

Extend `players` to support human-controlled seats:

- `controller` string: `ai` | `human`
- `user_id` nullable FK to `users` (unique per game for human seats)
- `connection_state` derived or stored: `connected` / `away` / `disconnected`
- `ready_at` nullable timestamp

Human rows can keep existing display fields (`name`, `role`, etc.). Provider/model/personality can be empty for humans, or the schema can be loosened in a migration so those columns are nullable. Do not duplicate the whole player table into a separate seat table.

Game/lobby fields:

- existing `games.user_id` is the host/owner
- add `join_code` (or private invite token) if private lobbies are needed
- optionally `max_humans` / `is_public_lobby`; keep initial scope simple
- status flow:
  - `pending` = lobby
  - `running` = live
  - terminal statuses unchanged

### Lobby rules

- Host creates a game with total seats and chooses AI vs open human seats.
- Logged-in users join via invite link or public lobby.
- A user can hold at most one seat per game.
- Host starts once all required human seats are claimed and ready.
- Humans can leave/return before start; after start they may reconnect to their existing seat.
- Late joiners become spectators; no mid-game replacement in the first version.
- One browser session per human player. No pass-and-play initially.

### Handler/module layout

Follow existing resource-oriented style:

- `handlers/gamejoins` — claim/leave a human seat
- `handlers/gamevoices` — issue LiveKit room tokens and voice config
- `handlers/gameactions` (or focused sub-resources) — human nomination, second, trial vote, night action
- extend `handlers/gamestarts` — validate lobby readiness before starting
- extend `handlers/gamestates` — viewer-filtered state

## 2. Private State & Permissions

Current `Game.ToData()` returns all players via `ToData(true)` and is served publicly. Before human play:

- Add viewer-aware `GameData` serialization:
  - AI-only games/replays keep current public behavior.
  - Active human games send each player only what they may know:
    - own role
    - publicly revealed/eliminated roles
    - public players/events/transcript
    - no night action secrets, no hidden AI knowledge
- Spectators get public-only state.
- Actions are authorized server-side against the human's player seat and current phase.
- Night room/token rules:
  - villagers are muted and cannot subscribe to wolf audio
  - werewolves (human + AI) get private wolf audio/room permissions
  - seer/bodyguard choose targets via private UI
- Never trust client-side mute for secrecy.

## 3. Human Game Flow

Keep structured rules; make discussion live.

### Day discussion

Replace one-speaker-per-job loop for human games with a live room session:

1. Day phase opens a LiveKit room and starts a discussion timer.
2. Human speech is captured by push-to-talk (or open mic later) and transcribed.
3. Final transcript lines become public `discussion` events with `actor_player_id` = human player.
4. AI players hear/read recent transcript through the worker.
5. Director decides which AI, if any, responds.
6. Discussion ends on timer, pass/quiet consensus, or host/moderator action.
7. Phase moves to structured nominations/voting.

Keep `discussion_plan`/turn logic only for AI-only games initially. Human games need an event-driven discussion session, not strict round-robin turns.

### Nominations, seconds, trial votes, night actions

- Human actions go through validated API endpoints, not raw STT.
- AI actions keep using structured agents.
- Phase resolves when all required actors submitted and required state is satisfied, or on timeout.
- Use per-game locks/unique jobs so concurrent actions cannot double-advance the phase.
- Voting remains majority-of-living, same rules as current engine.

### Disconnects and timeouts

- Short disconnect grace period (e.g. 30–60s) before marking away.
- Human action timeout per phase with host-configurable or defaults.
- Pause game if host disconnects or explicitly pauses; otherwise auto-pass/skip after grace.

## 4. Realtime Worker & Conversation

### Initial worker scope

- New long-running command/process in the repository, e.g. `voice:worker`.
- Uses LiveKit Go SDK to join a room as AI participants.
- Uses internal app endpoints or shared game services to load viewer-safe game state and post final events.
- One worker process can handle multiple rooms with goroutines; start with a concurrency cap.
- Deploy as a separate process/service or as another supervised process in `start-container.sh` once stable. A separate container is cleaner for scaling/restarts.

### AI speech pipeline

1. STT partial streams distinguish active speakers.
2. On finalized human utterance, append public `discussion` event.
3. Director selects zero or more responding AI players under budgets/cooldowns.
4. Selected AI streams short LLM output (1–2 sentences, no structured JSON for speech).
5. TTS streams audio into room immediately.
6. On barge-in, cancel TTS/LLM and write only the actually spoken text to the event log.

### Director / floor control

Rules for first conversational version:

- Humans have priority; AI yields immediately on human speech.
- Directly addressed AI responds.
- Otherwise allow at most one AI response at a time with a cooldown.
- Prioritize: role claims, accusations, defenses, direct questions.
- Limit AI responses per human utterance and per minute.
- Moderator nudges quiet players when discussion stalls.
- AI-to-AI interruptions come later, behind priority rules.

### Interruption behavior

- Human barge-in cancels current AI TTS and inline LLM generation.
- Truncate AI transcript to what was actually played; do not record unspoken text.
- Log `interruption`/final transcript metadata if useful for replay.
- Reverb/API broadcasts transcript deltas only if UI needs live captions; otherwise publish final utterances.

## 5. Frontend

### Lobby & join

- Create game form supports open human seats and AI seats.
- Invite/lobby page shows claimed seats, ready state, host start button.
- Reconnect banner for returning players.

### In-game player UI

- Own role/private info panel.
- Voice controls: join room, microphone permission, push-to-talk key/button, mute, speaking indicator, connection state.
- Live transcript in the existing game log.
- Action panels for nominate/second/vote/night action; disabled outside valid phases.
- Spectator mode: listen-only, no action controls, no hidden info.

### Voice SDK

- Add LiveKit client (`livekit-client` / Vue components) only when voice is enabled.
- Existing `useAudioQueue` remains for AI-only/replay audio; live rooms use WebRTC instead.
- Keep AI-only viewing/replay UI unchanged.

## 6. Infrastructure & Config

### New environment/config

- `LIVEKIT_URL`
- `LIVEKIT_API_KEY`
- `LIVEKIT_API_SECRET`
- STT provider key/options
- TTS provider key/options
- `VOICE_ENABLED` feature flag
- worker concurrency/limits
- optional per-user daily voice quota

### Deployment

- Start with LiveKit Cloud to avoid SFU/TURN/port operations.
- Add worker as separate process/container; share Postgres/Redis and app config.
- Keep existing web/queue/Reverb container unchanged initially.
- If self-hosting LiveKit later, plan coturn/TURN, UDP ports, TLS, and monitoring.

## 7. Security, Privacy, Cost

- Viewer-filtered state is a prerequisite; audit all JSON APIs for hidden info.
- Server-side LiveKit token permissions; no client-side-only guarantees.
- Rate-limit join, token, voice actions, and AI speech triggers.
- Cap AI replies per utterance/minute; summarize long transcripts to control context tokens.
- Do not store raw audio by default; store only public transcripts/events.
- Add kill switch to disable voice/AI worker without breaking text/watch mode.
- Log latency (STT/TTS/first audio), interruption rate, room failures, and AI response counts.

## 8. Testing Strategy

- **HTTP feature tests**
  - join/claim seat auth, duplicate seats, full lobby, ready/start validation
  - viewer state filtering: owner vs other human vs spectator, active vs replay
  - human action validation: wrong phase, wrong actor, duplicate vote/night action
  - token endpoint permissions per role/phase
- **Game domain tests**
  - concurrent actions resolve once
  - timeout/disconnect behavior
  - night secrecy and majority rules
- **Realtime worker tests**
  - fake STT/TTS/LLM adapters
  - director selection/cooldown rules
  - barge-in cancellation and transcript truncation
  - malformed AI output retry/fallback
- **Browser E2E**
  - text-first multi-human flow with two browser contexts
  - mocked audio tracks / fake voice provider for CI
- Keep existing AI-only game, replay, stats, quota tests passing.

## 9. Delivery Milestones

### Milestone 0 — Foundations (3–5 days)

- viewer-filtered game state + tests
- `players` human-seat schema/migration
- lobby create/join/ready APIs and basic UI
- feature flag for human games/voice

### Milestone 1 — Human Text Multiplayer (1–2 weeks)

- host creates mixed human/AI game
- humans join, ready, host starts
- human discussion text input, structured actions, timeout/disconnect
- AI-only flow unchanged
- E2E two-human game with text only

### Milestone 2 — Push-to-Talk Voice (1–2 weeks)

- LiveKit room/token endpoint and frontend join/mic controls
- press-to-talk clip/stream → STT → public `discussion` event
- AI responses still use existing/simple TTS path
- spectators listen-only; night muting/permissions
- single human + AI playable end-to-end

### Milestone 3 — Streaming Voice + Human Barge-In (1–2 weeks)

- streaming TTS/LLM responses for AI players
- VAD barge-in cancels AI speech
- live transcript and speaking indicators
- multiple human microphones in one room
- latency/cost guardrails

### Milestone 4 — Director & AI Interjections (1–2 weeks)

- director decides responders and interjections
- moderator timers/nudges/fairness
- handle overlapping human/AI speech cleanly
- tune prompts, cooldowns, and cost limits
- multi-human + multi-AI beta

### Milestone 5 — Hardening & Launch (≈1 week)

- observability, abuse controls, quota, docs
- reconnect/timeout edge-case testing
- load test room/worker concurrency
- rollout behind flag; gather feedback

## 10. Open Decisions

- LiveKit Cloud vs self-hosted (recommend Cloud for v1).
- STT/TTS vendor choice.
- Whether AI players may interrupt humans in v1 (recommend human barge-in first, AI interjections later).
- Public lobby vs invite-only by default.
- Recording/audio retention policy (recommend no raw audio recording initially).
- Whether AI-only games eventually migrate onto the same live worker or stay on the current engine.
- Per-user voice quota/cost caps and which plans get access.

## Success Criteria

- Host + 1–4 humans + AI players can complete a full game.
- Private roles and night actions are never exposed to the wrong client.
- Push-to-talk voice works with reconnect and reasonable latency.
- A human can interrupt an AI and the game/transcript stays consistent.
- Spectators can watch/listen without affecting the game.
- Existing AI-only games, replays, stats, and quota behavior remain intact.
