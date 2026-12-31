# Werewolves & Other Monsters — Product Direction

## Current product
- Name: **Werewolves & Other Monsters**.
- First Setting: **Howl Night — Werewolves** (`starter-werewolves`).
- Tone: camp movie-poster social deduction; human-first tables with optional AI seats, AI Keeper, privacy links and spectator/watch modes.
- Avoid BOTC/Bezier-specific names and wording. Rules, roles and Setting names stay original/generic.

## Role and cast pillars
- **No vanilla roles**: every role in a Setting has a real rule or special interaction. Howl Night has no Villager.
- **No duplicate roles**: each role has at most one copy in a legal cast.
- **Public script, hidden cast**: the full Setting roster is visible to everyone; only the Keeper knows and chooses which legal cast is in play.
- **Keeper-chosen cast**: human Keepers pick from legal role options grouped as Pack, Village and Misled with recommended type counts; AI Keepers may choose a legal cast themselves.
- **Howl Night roster (5–8 players)**:
  - Pack: Werewolf, Alpha Wolf.
  - Village: Seer, Bodyguard, Tracker, Medium, Hunter.
  - Misled: Amnesiac (Village-aligned, receives plausible false results).
- **Role families**: Pack red, Village sky blue, Misled indigo-blue.

## Current Howl Night rules
- Night roles wake in Setting order. Dawn announces deaths (or no deaths); dead roles stay hidden.
- Day is free discussion; living and dead players keep talking. Each living player may charge once per day.
- Strict majority of living players is needed to banish; one banishment per day.
- Each dead player keeps one Final Vote token for the whole game.
- Pack wins when only two players remain alive; Village wins when no Pack remain.
- Keeper rulings handle blocked abilities and Amnesiac false information via legal options.

## Lobby and seats
- Create screen: Setting, player count, access and watch options only.
- Lobby: users claim any specific open seat or the Keeper; host adds/removes open seats; Start fills unclaimed seats with AI and an unclaimed Keeper with an AI Keeper.
- Open seats show `Open seat`; claimed seats use the account name. AI names come from the expanded name pool with reroll support.
- Left edge **Script** slideover: full Setting roster and rules; Keeper sees cast setup in the lobby and actual roles in play during the game.
- Right edge separate tabs: Chat log, Voice, Share. Voice/mute controls are not inside the chat log.

## Playable game UI
- One unified table UI for players, Keeper and spectators. The Keeper does not have a separate full-screen console or right-edge Keeper tab.
- Keeper actions are integrated into the center action panel using the same seat-click targeting, buttons, prompts and phase styling as player actions.
- Keeper sees everyone's roles by default via seat markers, selected player details and the left Script panel.
- Night: Keeper sees the wake queue/prompt; players receive their own prompt and click seats to target. AI seats act automatically.
- Day: players speak by text or push-to-talk transcript, open charges, vote, and spend dead Final Votes. Keeper opens/resolves charges, can cast/lock votes, ends day and can talk/announce at the table.
- AI Keeper auto-runs the full loop: AI night actions, resolve night, start day, AI discussion, charges, AI votes, charge resolution, dusk/hunter shots, next night and win detection.
- Voice room uses LiveKit; push-to-talk transcribes through the same Howl Night discussion event path.

## Privacy and access
- Private games are unlisted and reachable by participants or revocable hashed share links (join/watch).
- Viewer-filtered Howl state: Keeper gets full roles, wake queue and decisions; players see only their own role/results and a prompt when it is their turn; spectators get public state only; roles reveal at game over.
- Howl events are persisted as game events and broadcast like classic events so log/replay/voice transcript stay consistent.

## Art and branding
- Homepage uses the Werewolves & Other Monsters brand, Howl Night featured Setting, placeholder poster and watermarked role icons.
- Every generated SVG/poster is visibly watermarked `AI PLACEHOLDER` / `PLACEHOLDER`, carries `data-asset-status="ai-placeholder"` where applicable, and is tracked in `resources/art/manifest.json` with `status: ai-placeholder`, `ai_generated: true`, `replacement_required: true`.
- Placeholder assets must be replaced before launch; tests verify watermark and manifest tracking.

## Verification checklist
- Go unit/feature tests for table engine, Howl Keeper API, player action endpoints, viewer filtering, AI Keeper full loop, voice transcription into Howl, homepage branding and watermark manifest.
- Frontend checks: `npm run types:check`, `npm run lint`, `npm run build`.
- Browser checks: homepage branding/art, lobby seat claiming, Keeper cast setup/start, Keeper and player night/day controls, log/script/voice/share panels, desktop and mobile layout.
