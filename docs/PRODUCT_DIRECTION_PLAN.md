# Product Direction Plan: Werewolves & Other Monsters

Product name: **Werewolves & Other Monsters**.

> No code changes until this plan is approved.
> Reference PDFs were used only for private mechanical orientation. No wording,
> character names, script names, layout, icons, or examples from the reference game
> are imported.

## Product Shape

A social-deduction game platform built around **Settings** — think of each Setting as a
different town/world with its own thematically consistent cast:

- Each Setting is a self-contained town/world with its own cast of characters and monsters.
  Roles stay thematically consistent with that Setting: a Werewolves town has village and
  werewolf characters; a Witches town has witches/coven characters; save monster-specific
  roles like `Witch` for **The Burning Season** rather than mixing them into Howl Night.
- Different Settings can have different monsters, teams, win conditions, night orders,
  and special rules, while sharing one engine and one play surface.
- The first Setting is **Howl Night** — Werewolves, deliberately compact and
  beginner-friendly. Every Setting gets a camp movie-poster title and tagline, e.g.
  **The Salem Scream** — Witches, **Fangs Over Paris** — Vampires,
  **The Vanishing at Roanoke** — Ghosts, **The Point Pleasant Panic** — Cryptids.
- Human players are the default experience. AI players and AI moderation are optional
  enhancements that fill seats or run the game when a human Keeper is not available.

### Naming direction

- Product name: **Werewolves & Other Monsters**.
- Setting display names are camp movie-poster titles with a tagline and monster-theme
  subtitle, not a fixed formula. Current working title: **Howl Night** — Werewolves.
  Future examples: **The Salem Scream** — Witches, **Fangs Over Paris** — Vampires,
  **The Vanishing at Roanoke** — Ghosts, **The Point Pleasant Panic** — Cryptids.
- Internal Setting IDs stay stable and generic (`starter-werewolves` for Howl Night) so
  display title/tagline/poster text can be renamed later without migrating data or code.
- All Setting names remain provisional until a trademark/domain/class search is done before
  public launch. Avoid names already used by tabletop/party games and avoid anything
  visually or verbally close to the reference game.

## Legal / Originality Guardrails

1. Write every rule, ability, example, and help page from scratch.
2. Use our own vocabulary:
   - `Keeper` (human or AI moderator; never "Storyteller")
   - `Setting` for a themed monster roster (never "Trouble Brewing", etc.)
   - `Villagers`, `Misled`, `Pack` (not Townsfolk/Minion/Demon/Outsider)
   - `charge`, `defense`, `vote`, `banish`, `resolve`
   - `Amnesiac` for the misled/ambiguous role
3. No character names, ability wording, script compositions, examples, art, or UI motifs
   copied from the reference game. Mechanics can share genre DNA; expression must be ours.
4. Keep an internal provenance/design log for ships: rules and characters authored in this
   repo, not lifted from a source PDF.
5. Before launch: legal review + trademark search for product name and Setting names.

### Naming policy (open/generic vs protected)

We may use only:

- **Generic/open werewolf vocabulary** that predates and is shared across open/public
  variants: `Werewolf`, `Wolf`, `Pack`, `Villager`, `Seer`, `Hunter`, `Guard`/`Bodyguard`,
  `Witch` (only as a plain generic role if needed), plus ordinary words such as `night`,
  `day`, `vote`, `village`.
- **Original names** written for this product: `Keeper`, `Setting`.
- **Generic-open names:** `Seer`, `Bodyguard`, `Tracker`, `Medium`, `Hunter`, `Villager`, `Werewolf`, `Witch`,
  `Amnesiac`, `Pack` (written with our own ability text).

We must **not** use:

- Brand/product names or closely similar marks from Bezier Games or other publishers
  (for example `Ultimate Werewolf`, `One Night Ultimate Werewolf`, `Werewords`, or names
  closely styled after them).
- Distinctive role names from Bezier Games titles (for example `Troublemaker`, `Robber`,
  `Insomniac`, `Doppelgänger` as their branded role names), or from the reference game
  (`Storyteller`, `Townsfolk`, `Outsider`, `Minion`, `Demon`, `Trouble Brewing`,
  `Washerwoman`, `Librarian`, `Investigator`, `Chef`, `Empath`, `Fortune Teller`,
  `Undertaker`, `Monk`, `Ravenkeeper`, `Virgin`, `Slayer`, `Soldier`, `Mayor`, `Butler`,
  `Drunk`, `Recluse`, `Saint`, `Poisoner`, `Spy`, `Scarlet Woman`, `Baron`, `Imp`, etc.).
- Any ability text, script layout, iconography, sample examples, or signature combination
  of roles from those games.

Prefer familiar character archetypes and generic-open werewolf role names wherever a
clean mapping exists (`Seer`, `Bodyguard`, `Tracker`, `Medium`, `Hunter`, `Villager`,
`Werewolf`, `Witch`, `Amnesiac`), while every ability description is our own wording.
Names should read as character archetypes players already understand, not invented
mood words. Each shipped role gets a provenance tag: `original` or `generic-open`.

## Core Rules (Original Baseline)

These are the shared baseline rules; individual Settings may override details.

### Teams and victory

- **Villagers** (including Misled roles) win when no Pack-aligned threats remain alive.
- **Pack** wins when only two players remain alive, or all Villagers are gone.
- Future Settings may define other monster factions or neutral win conditions.

### Setup

- One Keeper runs the game and is not a player seat. The Keeper may be human or AI.
- Every player gets one secret role from the chosen Setting.
- Dead roles are hidden until the game ends; public announcements say who died, not what
  they were.
- A misled player is given a false role identity and plausible false results, as defined
  by their role.

### Night

1. The Keeper runs the Setting's ordered wake list.
2. Monsters choose victims or targets; information roles receive private results.
3. Protective/disruptive effects resolve in Setting order. Conflicts are resolved from
   enumerated legal outcomes (see Keeper rulings).
4. Dawn announces only public facts: who died or that nobody died. Roles stay hidden.
5. First-night rules are Setting-defined (Werewolves allows a night-one Pack kill).

### Day

- **Discussion is always open and free-form.** Living and dead players can keep talking,
  interrupt, accuse, defend, and strategize. There is no required speaker order.
- **Charge:** each living player may make one formal charge per day against another living
  player. A charge opens a short defense and then a vote.
- **Vote:** all living players vote on each charge. Dead players keep their voice and each
  has one **Final Vote** token for the whole game, usable on any single vote. A majority of
  living players (more than half) is required to banish the charged player.
- **One banishment per day:** after a successful charge, the day ends and night begins.
  Failed charges leave the day open for other charges.
- The table may end the day with no banishment by agreement, timeout, or Keeper call.
- Dead players cannot charge or use role abilities, but can speak and spend their one
  Final Vote token.

### Keeper rulings and ambiguity

- Printed ability text wins first; then Setting resolution order; then a bounded legal
  choice.
- The engine enumerates legal options for ambiguous cases.
- A human Keeper picks an option in the console.
- An AI Keeper returns a structured choice from the same legal list, considering game
  state and balance, and logs the decision for audit/replay.
- The Keeper can never invent an outcome outside the rule engine.

## Settings

A Setting defines:

- place, era, tone, and cast list
- teams and win conditions
- setup tables by player count
- night wake order and resolution order
- role abilities and legal ambiguity points
- public/private announcement templates and original narration text
- optional variant hooks (e.g. alternate win condition, special day phase)

### Setting 1: Howl Night — Werewolves (starter)

Internal setting ID: `starter-werewolves` (stable; display name/tagline can be renamed).

Theme: an isolated moorland village under a long moon — inspired by Dartmoor folklore,
classic werewolf paranoia with unreliable information. Tuned initially for 5–10 players.

**Villagers**

| Role | Original ability |
| --- | --- |
| Seer | Each night choose a living player; learn whether they are Pack-aligned or Village-aligned. |
| Bodyguard | Each night choose a living player other than yourself; they cannot die to the Pack tonight. Cannot repeat the same target on consecutive nights. |
| Tracker | Each night choose a living player; learn whether that player woke during the night. |
| Medium | Once per game at night choose a dead player; learn their true role. |
| Hunter | When you die, choose a living player; they die too. |
| Villager | No special ability. |

**Misled**

| Role | Original ability |
| --- | --- |
| Amnesiac | Village-aligned. The Keeper tells you that you are a different Villager role that is not actually assigned to you. You receive plausible but arbitrary results for that role. Your real ability does nothing. |

**Pack**

| Role | Original ability |
| --- | --- |
| Werewolf | Each night choose a living player; they die unless protected. Wins with Pack when only two players remain alive. |
| Alpha Wolf | Knows the Werewolf. Once per game at night choose a living player; their ability fails tonight and the Keeper may supply a plausible false result if it would reveal information. Wins with Pack. |

Setup bands will be deterministic and test-covered; example first pass:
- 5: Werewolf, Seer, Bodyguard, Villager, Amnesiac
- 6–7: add Alpha Wolf and Tracker plus Villager to fill
- 8–10: add Medium and Hunter plus Villager to fill

### Future Settings (shape, not locked names)

Settings are camp movie-poster titles with the monster theme as subtitle. After Howl
Night, future Settings should have a distinct monster identity and at least one mechanic
that does not exist in this first Setting, for example:
- **The Salem Scream** — Witches: curses, charms, and shifting loyalties
- **Fangs Over Paris** — Vampires: bloodlines, invitations, and night visitors
- **The Vanishing at Roanoke** — Ghosts: disappearances, possession, or lingering dead influence
- **The Point Pleasant Panic** — Cryptids: local legends and strange sightings

We should prove the engine supports one non-werewolf Setting before building a large roster
of them.

## Privacy and Visibility

Human games are private by default. Two independent controls:

### 1) Lobby access

- **Public game:** listed on homepage/lobby list; anyone can see it exists and join open
  human seats (if configured).
- **Private game:** never listed. Creator receives a share link that allows invited people
  to view the lobby and claim seats.
- Share links are revocable, optionally expiring, and scoped (`join`, `watch`).

### 2) Observation / spectating

- Default for any game containing human players: **participants only**. No one can watch
  or read the live game unless explicitly shared by the host/Keeper.
- Explicit spectator options:
  - **Participants only** (default for human games)
  - **Watch link** — a shareable, revocable link for listen-only/read-only spectators
  - **Public watch** — visible to anyone (opt-in; reasonable for show games/AI-only)
- AI-only games can default to public/replay-friendly, matching current behavior.
- Even on a public joinable game, players and their private roles are not automatically
  observable until the host explicitly enables sharing/watching.
- Sharing rules apply separately to live view and replays:
  - private/human games keep replays private by default
  - a watch link can be regenerated/revoked
  - no hidden roles, private night actions, Keeper log, or Pack-only audio ever reach a
    spectator token; states are server-filtered per viewer
- If a watch link is active, participants should see a small indicator ("Watch link on").
- Public discovery shows only public joinable games; private games never appear in lists,
  stats, or public replays.

## Iconography and Placeholder Art

We want strong visual identity without shipping unlicensed or unfinished art:

### Who chooses the roles?

- The **Setting** is public knowledge: it defines the full role pool, role copy limits,
  team balance constraints, and legal composition rules by player count.
- Players know the Setting and its possible roles, but **not which roles are actually in
  play** in this game — that is the core uncertainty.
- There is **no auto-picked/recommended cast**. The **Keeper** always chooses the exact
  cast from the Setting's legal options before roles are assigned.
- A **human Keeper** picks the cast in the Keeper console; the host cannot choose it
  unless they are also the Keeper.
- An **AI Keeper** picks from the same legal options using player count/state/balance,
  records the decision in the Keeper log, and never invents roles or composition rules
  outside the Setting.
- The engine validates the chosen cast against the Setting rules and rejects illegal
  compositions. Role assignments to individual players are shuffled secretly. The exact
  cast is revealed only at game end (or to the Keeper).

### Setting key art (camp movie posters)

- Every Setting has a 2:3 movie-poster key art image: bold title, tagline, monster subtitle,
  and an original camp B-movie composition.
- The poster is inspired by camp film **tropes** (drive-in creature feature, 80s teen
  horror-comedy, folk horror, exploitation poster), never by copying an existing film
  poster, title, actor likeness, logo, or character.
- Setting title/tagline/subtitle live in Setting metadata and are rendered as UI text over
  the artwork where possible; generated art should not bake in final typography unless
  replaced by an original layout.

### Role icons (SVG)

- Every role gets a compact SVG icon for seat tokens, role cards, and logs.
- Icons are original geometric/silhouette marks with a consistent visual system (limited
  palette, heavy outline/poster print feel, readable at 24–64 px).
- Avoid copying or closely echoing role iconography from any existing social-deduction
  game.

### Non-negotiable placeholder rule

Anything generated (AI image, AI SVG, code-generated prototype icon, placeholder poster)
is marked as temporary and must be visibly watermarked until replaced:

- **Poster art:** embedded visible watermark `AI PLACEHOLDER — REPLACE BEFORE LAUNCH`
  (diagonal or footer, cannot be cropped off trivially) plus `NOT FINAL ART` label.
- **SVG role icons:** visible `PLACEHOLDER` watermark/band inside the SVG, plus
  `<title>AI placeholder — replace before launch</title>` and
  `data-asset-status="ai-placeholder"` on the root `<svg>`.
- **Manifest:** every asset is recorded in an art manifest (e.g.
  `resources/art/manifest.json`) with:
  - `path`, `setting_id`, `kind` (`poster`, `role_icon`, `logo`, `background`)
  - `status` (`ai-placeholder` | `final-original`)
  - `ai_generated` (bool), `replacement_required` (bool)
  - generation prompt/source note, created date, replacement notes
- **Development visibility:** placeholder assets always show the watermark in dev/local
  builds. No code path may hide the watermark while the asset is still marked
  `ai-placeholder`.
- **Launch gate:** a build/test check fails if any shipped asset in the manifest still has
  `replacement_required: true` or `status: ai-placeholder`. Replace the asset, regenerate
  as original/commissioned art with clean rights, update the manifest, then remove the
  placeholder watermark only in the final original asset.
- **No mixed provenance:** final assets must be original commissioned/self-authored work
  with recorded rights; AI-generated placeholders are never treated as final shipped art.

## Homepage and Navigation (Human-First)

The current homepage is built around watching AI models play. That no longer matches the
product and should be redesigned around getting a human table together:

1. **Primary hero action**
   - Main CTA: **Start a lobby** (authed) / **Sign in to play** (guest).
   - Secondary: **Join with a link or code** for private games and invite links.
   - One short line explains AI is available optionally: "Add AI players or an AI Keeper
     if you need them." AI is not the headline.
2. **Open tables** (primary list)
   - Public games with open human seats, showing Setting, player count/open seats, host
     name, ready state, and Join.
   - Only genuinely joinable public lobbies appear here. Full or running games do not.
3. **Watch / replays** (secondary, visually lower priority)
   - Separate "Watch" area for public live games and public replays.
   - Human games only appear if the host explicitly enabled public watch/share.
   - AI-only public showcase games can still appear here, clearly labeled, but are not
     the default homepage content.
4. **Private games**
   - Never listed. Join via share link or code on the homepage; private lobby page shows
     only invited participants and Keeper.
5. **When logged in**
   - Show "Continue your lobby" / your open tables first, then Open tables, then Watch.
6. **Copy and metadata**
   - Rewrite `Welcome.vue`, `Rules.vue`, page titles/meta descriptions, and marketing
     strings to lead with playing with friends and hidden monsters.
   - Remove "watch AI models play", "language models in every seat", and similar
     AI-first messaging from primary surfaces. Mention optional AI seats/AI Keeper in
     lobby creation and an "AI showcase" secondary area.
7. **Header/nav**
   - Primary nav: Home, Play / Open tables, Rules.
   - Watch and AI showcase are secondary; creation is never an AI-only default flow.

## Human-First Flow

### Concrete code changes required (default flips)

Human-first is a code default change, not only labeling:

1. **Create game defaults**
   - Replace `buildDefaultPlayers` in `resources/js/pages/games/Create.vue`, which currently
     generates 5–7 AI seats, with an all-human default setup (e.g. 7 open human seats) and
     the host auto-seated.
   - AI seats become an explicit per-seat toggle/add action; model/personality pickers only
     appear for AI seats. Keep an explicit "AI-only game" secondary mode for the classic
     spectator format.
2. **Server validation and normalization**
   - In `handlers/games`, `PlayerInput` controller normalization currently falls back to
     `ai`; change new-flow default to `human`. Provider/model/personality remain required
     only for AI seats and ignored/empty for humans.
   - `game/setup.go` must also default an omitted controller to `human`; never infer AI
     from missing provider/model data.
   - Add `keeper_mode` defaulting to `human`; AI Keeper is explicit opt-in. Require a
     Keeper assignment before start (host may be Keeper or a player; another joined user
     can be Keeper).
3. **Lobby behavior**
   - Host auto-claims the first human seat when playing; otherwise host can choose the
     Keeper console role. Open human seats stay unclaimed until another person joins.
   - Start blocks on unclaimed human seats and unready players; empty seats are not
     silently converted to AI.
   - AI filling is an explicit host action at lobby time ("Fill empty seats with AI"),
     never automatic.
4. **Tests**
   - Feature tests assert the default create flow creates human seats, zero AI seats,
     host claimed, human Keeper, and no provider/model requirements.
   - Existing classic AI-game path (explicit AI-only mode) still passes.
   - Private/public + watch-link tests cover default non-observability for human games.

### Revised Create → Lobby Flow

The create screen is a short setup form, not a seat editor:

1. **Create screen (first screen)**
   - Choose **Setting** (e.g. Howl Night), **player count** (5–12), and table-level options
     (visibility, who can watch).
   - Nothing per-seat is configured here; no AI models/personalities here.
   - Submitting creates a lobby with `N` open player seats and an open Keeper seat.
2. **Lobby screen (second screen)**
   - Any authenticated user can claim **any open player seat** or the **Keeper seat**.
   - Claiming is by seat, not "first open seat": clicking an open seat claims that seat;
     clicking an open Keeper seat claims Keeper.
   - The host/admin can add or remove empty seats in the lobby (within Setting limits).
   - A claim shows who holds the seat; leaving frees it back to open.
   - Keeper seat shows Human (claimed user) or Open (will become AI if not claimed).
3. **Start**
   - The host/admin presses **Start**; every unclaimed player seat is automatically filled
     with an AI player (generated name + default provider/model/personality from available
     providers).
   - If the Keeper seat is still unclaimed, Start fills it with an **AI Keeper**; if claimed
     by a human, that human is the Keeper.
   - Claimed human players keep their seats and ready state; unclaimed seats are not left
     open or blocking start.
   - Keeper always chooses the cast from legal Setting roles before/at start; no
     auto-recommended cast.
4. **Seat naming**
   - Human player seats are always `Open seat` until claimed; then the user's account name.
   - AI seats are the only seats with generated names (broad pool, rerollable before start).

### Create / Lobby

- Host chooses Setting and total seats; the Keeper chooses the exact cast from the Setting pool.
- Human seats have no name field: they display as `Open seat` until claimed, then use the
  player's account name. The server ignores client-supplied names for human seats. AI seats
  are the only seats with generated names (from a broad name pool, editable/rerollable).
- Seats default to human; host can convert individual empty seats to AI seats.
- Keeper selection: **human Keeper** (default when available) or **AI Keeper** (opt-in).
- On the setup page, the Keeper selector lives **inside the circle** as the centered
  action hub (replacing the phase seal while configuring the table), with a visible
  Human/AI indicator and description.
- The setup sidebar is split into clearly separate cards: **Table settings** (privacy,
  observation, table-wide info) and **Selected seat** (seat type/name/provider/model/
  personality only), never mixing seat-level and table-level controls.
- Host can host as Keeper, claim a player seat, or fill a seat and assign another Keeper.
- Start requires all human seats claimed and ready + a Keeper assigned.
- AI seats can be filled at start (model/provider/personality) or auto-filled when the host
  explicitly chooses "fill empty seats with AI".

### In-game

- Living and dead human players stay in the same voice room and can keep talking.
- Day has no strict turns; human speech and AI responses share the floor with human
  priority and push-to-talk/barge-in.
- Circle actions: charge a selected player, vote; dead players see one Final Vote token.
- Keeper console (human) shows private wake queue, results entry, vote counts, legal
  ruling prompts, timer, and day controls.
- AI Keeper uses the same legal options and prompts, with audited choices and original
  narration.
- Spectators (only when shared) get a read-only/live-listen view of public state.

## Engine / Architecture Plan (No Code Yet)

### Document model changes

- `games`: `setting_id`, `setting_version`, `ruleset_version`, `visibility`
  (`public` | `private`), `observation_mode` (`participants` | `watch_link` | `public`),
  `keeper_mode` (`human` | `ai`), `keeper_user_id`, `day_number`, `day_state` JSON
  (persisted headless-engine snapshot), `setup_roles` JSON (Keeper-chosen cast),
  `banishment_used_today`, `share_link_version`.
- `players`: actual `role`, `perceived_role`, `is_alive`, `final_vote_used`,
  `charges_used_today`, `controller` (`human` | `ai`).
- New:
  - `game_share_links` (token hash, scope, expires_at, revoked_at)
  - `game_votes` (charge/vote target, voter, vote_kind, token_spent, day)
  - `game_keeper_decisions` (prompt, legal options, chosen option, actor, rationale)
  - Settings/casts live in Go code first (`settings/werewolves`), versioned in repo.
- Unify old/new engine behind setting-aware interfaces; keep classic games replayable,
  migrate active/new games to new flow.

### Engine modules

- `settings/`: Setting interface, Howl Night definition, role hooks, night order, setup
  tables, win conditions, narration copy.
- `keeper/`: legal-option enumerator, human console service, AI structured adjudicator.
- `game/`:
  - NightRunner (ordered wake, private results, simultaneous resolution)
  - DawnService (public deaths only, no role reveal)
  - DayService (free talk, charge limits, defenses, day open/close)
  - VoteService (living votes, Final Vote tokens, majority of living, one banishment)
  - WinResolver (Setting-driven win checks)
  - ViewerState (participant/living/dead/Keeper/spectator/private-link filtered)
- `services/`: voice/transcript remains open for dead players; AI player prompts receive
  only their own role knowledge + public history; AI Keeper receives full state with
  legal options.

### Event/state rules

- No public broadcast of private night info, role identities, Keeper private prompts, or
  Pack-only audio.
- New event vocabulary: `night_result_public`, `death_public`, `charge_opened`,
  `defense`, `vote_cast`, `vote_result`, `banish`, `keeper_decision_public` (if needed),
  `game_over_full_reveal`.
- Post-game reveal includes all roles and Keeper decisions; replay visibility follows the
  game's share policy.

## Implementation Snapshot (progress log)

- **Settings / engine:** `settings` package with Howl Night (`starter-werewolves`), legal
  setup validation, and no auto-recommended cast; `table` package headless engine with
  snapshot/restore; `actions/howl_night.go` persists state in `games.day_state` and
  exposes Keeper actions (night, day, speech, charge, vote, hunter shot).
- **Lobby / privacy:** human-first seat defaults, Open seat naming + AI-only generated
  names, human/AI Keeper selector in the setup circle, private/public games with scoped
  revocable share links, participants-only observation by default.
- **Revised lobby flow (in progress):** open-lobby create, claim any seat/Keeper, admin add/remove seats, start auto-fills unclaimed seats with AI/AI Keeper.
- **Keeper API:** `/api/games/{game}/keeper` (state), `/keeper/setup` (Keeper-chosen cast),
  `/keeper/actions` (wake/day/charge/vote actions); Howl Night start branches to the new
  state engine while classic AI-only path stays intact.
- **UI:** Create/Show/Homepage/Index human-first updates, center Keeper HUD/indicator, share
  link panel, placeholder cartoon/icon plan documented for future assets. Game page uses a
  left **Setting** slideover (full Setting roster, never exact cast) and a right **Chat
  log** slideover containing log/voice/sharing controls instead of a fixed right column.
  Remaining UI work: replace legacy classic Rules/role-mix panels with the full Setting
  roster and hide actual in-play cast during active games.

## Delivery Milestones

### Milestone 0 — Plan approval (current)

- Agree brand/working title, core loop, Howl Night roster, privacy model, milestone order.
- No code changes yet.

### Milestone 1 — Headless engine

- Setting registry + Howl Night; new schema; night/day/vote/day-end/win flow; dead Final
  Vote; Keeper legal-option interface; no-role-reveal; tests for every role and edge case.

### Milestone 2 — Lobby, privacy, Keeper console

- Public/private games + scoped share links; spectator opt-in + filtered state;
  human-first seat setup; human/AI Keeper selection; console for wake/results/rulings.

### Milestone 3 — Playable UI + voice

- New brand/rules pages; circle charge/vote/dead-vote interactions; hidden-death reveals;
  open voice for living+dead; AI seat/adjudicator integration.

### Milestone 4 — AI Keeper and second monster Setting

- AI Keeper state-aware decisions and narration; AI seat tuning.
- Prove generic Setting support with one non-werewolf Setting.

### Milestone 5 — Hardening and launch approval

- Replay privacy, quota/admin, reconnect/timeouts, legal copy audit, local full playtest,
  then deployment only after explicit approval.
