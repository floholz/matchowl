# Changelog

All notable changes to Matchowl. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/); versions follow
[SemVer](https://semver.org/). Pre-releases (`-alpha.N`, `-beta.N`, `-rc.N`) are
private or limited test runs and are marked as pre-releases on GitHub.

A release is a git tag `vX.Y.Z[-pre]` on `main`: CI builds and pushes
`ghcr.io/floholz/matchowl:<version>` and publishes the GitHub release with the
matching section of this file.

## [Unreleased]

### Changed

- **Head-to-head pool page:** the selected matchday's matches use the
  same match card as everywhere else, for every matchday (played ones
  too). The tip capsule carries this pool's Save Call and ban badges, the
  tip drawer holds the Save Call and ban buttons, and the points column
  shows your duel points. The separate "Your matchday" panel is gone.
- **Duel list:** the Save Call and ban marks sit on the side of the player
  who played them ("has used their ban"), not on the player who was
  banned. Your own picks show there as soon as you place them.

## [1.0.0-alpha.12] - 2026-11-24

The backfill release. A match the server missed entirely, during an
outage, now gets its ticker after the next full schedule refresh.

**Deploy:** no migrations, no env changes. Tip: `SYNC_CRON="15 */3 * * *"`
refreshes the schedule every 3 hours (one request per active season per
run).

### Added

- **Ticker backfill:** after each full schedule refresh (and admin "Sync
  now"), finished matches of the live-synced seasons that kicked off since
  the previous refresh and have no events get them by id, 20 per request.
  It covers outages that missed a match's live window; normally it costs
  nothing. The first refresh after a start looks back 24 hours.

## [1.0.0-alpha.11] - 2026-11-24

The pools-at-the-center release. Your pools now decide what's "yours":
there's no more "playing" a competition. Follow teams, challenge a friend
on a single match, and follow live matches minute by minute with a ticker
of goals, cards and substitutions.

**Deploy:** migrations 0054–0058 run at boot (0054 drops
`tournament_players`; 0055 `users.pinnedCompetitions`; 0056 team
identities, `team_follows`, `users.country`; 0057 `challenges`; 0058
`match_events`, `matches.afId`). After the first start, click **Fetch
countries** once on the admin Teams page (one API request per season) so
teams get their countries. Env: `SYNC_CRON` now sets the full schedule
refresh only (default twice a day; live scores no longer depend on it);
`SYNC_LIVE=off` turns the new live pass off; `PB_ADMIN_EMAIL` /
`PB_ADMIN_PASSWORD` now create that superuser at boot when it's missing.

### Added

- **My matches:** one definition across the app: the seasons your pools
  play (from each pool's start date), the teams you follow, your
  challenges, and anything you've tipped. Any covered match can be
  tipped; a tip counts wherever it applies.
- **Teams:** every club and nation has one identity across seasons, with
  its country. Team pages (`/teams/{key}`) show the crest, a follow star,
  next matches, latest results and the competitions with the team's table
  line, plus all its matches. Followed teams' matches join My matches,
  and Home gets a **Your teams** strip.
- **Search:** competitions and teams, with recent searches, from the
  search icon in the top bar (Home and Matches on phones, every page on
  desktop).
- **Country:** set yours in Settings to get a country chip on Matches with
  every match of a team from there.
- **Challenges:** challenge a friend on one match from the match page,
  with an optional stake note (shown, never collected). Your friend
  accepts before kick-off, picks stay hidden until then, and the default
  scoring decides. Home and Friends list invites, open and played
  challenges, with your record against each friend. Challenged matches
  carry a boxing-glove badge. Notifications for invites, acceptance and
  results.
- **Live ticker:** goals with the running score, cards, substitutions and
  VAR checks on the match page, newest first, with half-time and full-time
  lines. It updates by itself during the match.
- **Kick-off-aware sync:** a pass every minute that only makes requests
  around kick-offs: one request covers every live league, and matches that
  just ended are checked by id in batches. The full schedule refresh drops
  to twice a day. About 10 % of the daily API quota on a busy Saturday.
- **Admin:** a team registry grouped by identity with countries, and a
  Fetch countries button.
- **Dev database:** `make dev-reset` builds a ready-to-use dev database in
  seconds from a committed sports snapshot (no people), plus made-up demo
  users, pools, tips, challenges and follows; with an API key it keeps
  real dates and syncs live. `make dev-snapshot` refreshes the snapshot
  from a copy of a real database.

### Changed

- **Tabs:** Home · Matches · Pools · Friends. Competitions are reached from
  matches, search and team pages.
- **Matches filter:** one row (My matches · All · your country · pinned
  competitions · More) with Live pinned at the right and a clear button.
  Pins follow your account; your pools' competitions are always pinned.
- **Home:** your pools, challenges, Tip now (only what your pools and
  challenges ask for), Live, results and your teams.
- **Help** moved from the top bar into the user menu (and stays in Home's
  footer).
- **Tables:** rows on the competition table and the match page's league
  table open the team's page.
- **Store screenshots** show the current app.
- **Notification badge:** the owl's eyes are rings with a dot, like the
  colour icon.

### Removed

- **Playing a competition:** the Play button, auto-subscribe and the
  Playing toggle are gone; the "playing" mailing audience became "in a
  pool of this season".

### Fixed

- **iOS app:** the status bar no longer covers the top bar, and the tab bar
  clears the home indicator.
- **Bottom sheets** (More competitions, Challenge a friend, Start / Join a
  pool) scroll themselves instead of the page behind, and sit above the
  tab bar.
- **Sync timeouts:** each season gets its own deadline instead of all
  sharing one; a season set to manual is never synced, even when
  `RESULTS_SOURCE` forces a provider; storing the provider's fixture id no
  longer rescores the whole database.
- Buttons use the app font.

## [1.0.0-alpha.10] - 2026-10-10

The live release. Live matches show their minute, the home feed follows
them without a reload, and a pool owner can restart the standings from a
date — so players who joined late start level.

**Deploy:** migrations 0052 (`pools.startDate`) and 0053 (the match clock
fields) run at boot. No env changes.

### Added

- **Pool start date:** the owner picks a date under Manage → Count from,
  and the pool counts only from then on. The points board counts only
  matches kicking off from that date, and drops the Forecast once the
  season had already started. A head-to-head table counts only the
  matchdays that kicked off from then on; earlier duels stay in the
  history, greyed out and marked "not counted". "Whole season" undoes it,
  and changing the pool's season clears it. Nothing is deleted: the
  standings are worked out from the date each time.
- **Live minute:** a live match shows "Live" with its pulsing dot on the
  first line and the minute below (`67'`, `45+2'`, `HT`, `Pens`), on the
  match rows and the match page. The sync keeps the minute the provider
  already sends (no extra API requests) and the app counts on from it
  between syncs, held at the end of each half. The dev simulator plays a
  clock too.

### Changed

- **Home feed:** scores, kick-offs, the live minute and full time now
  update without a reload. Full time refetches the feed for the points,
  and so does coming back to the app after a while.
- **Fewer recomputes:** a match save that only moves the live clock no
  longer rebuilds every score.

## [1.0.0-alpha.9] - 2026-10-09

The tipped release. A match shows which friends have already tipped it
before kick-off, with the picks themselves still hidden until it starts.

### Changed

- **Friends' picks before kick-off:** instead of an empty "shown at
  kick-off" card, the match page lists the league mates who have tipped,
  each with a locked "tipped" pill. The scores stay on the server until
  kick-off (`/api/tips/others/{matchId}` sends only names and avatars
  before then), and the page reveals the picks when the match locks. The
  tipping guide and README say so.
- **User menu:** Admin carries the external-link icon, like PB
  Dashboard, now that it opens its own app.

## [1.0.0-alpha.8] - 2026-10-08

The icon release. The installed app's icon gets its lines all the way to
the edges, and dev builds get an icon of their own.

### Changed

- **App icon:** the maskable icon's lines now run to the edges instead of
  stopping at a padded border; the owl keeps its size inside the safe
  zone. Source in `docs/matchowl-maskable.svg`, all six sizes redrawn
  from it. Dev builds get their own icon, the raven in yellow and blue on
  orange (`docs/matchowl-maskable-dev.svg`), so a dev install is easy to
  tell from the real one.

## [1.0.0-alpha.7] - 2026-10-08

The guide release. Testers get walked through tipping and head-to-head
the first time they use them, Help explains head-to-head, and the bots
tip for the current scoring rules.

**Deploy:** migration 0051 runs at boot. The tipping guide quotes the
live scoring config: check that the Default one pays result 3, goal
difference +1, exact +3 (the `/help` points table shows it).

### Added

- **Guides for tipping and head-to-head.** The first time a member opens a
  tip editor, a short guide walks through entering a tip, how points are
  earned (from the scoring settings), the Save Call and ban in the drawer
  when the match counts in a head-to-head pool, and friends' tips after
  kick-off. The first time they open a head-to-head pool, a guide points
  at the matchday strip, the duels, the Save Call and ban buttons, when
  picks are revealed, and the table. Built in-house (`lib/guide.svelte.ts`,
  `components/GuideHost.svelte`; the wording lives in `lib/guides.ts`): a
  dimmed page with the element cut out, Back / Next / Skip, arrow keys
  and Escape; a step whose element is not on screen is skipped. Played
  once per account (migration 0051, `users.guides`), never on top of the
  notifications or verify-email sheet, and replayable from Help, which
  gains a Head-to-head section and an up-to-date Pools one.

### Fixed

- The bots pick their tips for the current rules (result 3, goal
  difference +1, exact +3) instead of the WC26 ones with the total-goals
  point; the README's scoring table says the same.

## [1.0.0-alpha.6] - 2026-10-08

The tester release. Head-to-head holds steady around the roster and the
calendar, registration links bring testers straight into their pools,
and profile pictures get the raven.

**Deploy:** migrations 0048–0050 run at boot.

### Added

- **Registration links join pools.** Admin → People: pick any of your
  pools (Global and finished pools aside) when minting a link, and the
  account it creates joins them as a member once its email is verified —
  the same moment it joins Global; a Google sign-up joins right away. The
  pick carries over to the next link, and each link lists its pools.
  Migration 0048 (`signup_links.pools`).

### Changed

- **Raven profile pictures replace the letter circles.** Without a photo,
  a user shows the Matchowl raven in one of ten palettes (among them the
  classic colours inverted and the two WM-Tips ones), picked from their
  id until they choose one in Settings. A picked raven shows instead of
  an uploaded or Google photo without deleting it: the photo stays a tile
  in the picker to switch back to. Drawn in the browser from
  `lib/avatars.ts` (art + palettes, so a retouch reaches everyone) and
  stored as a choice only (migration 0050, `users.avatarPreset`, e.g.
  `raven:ember`). Friends' tips on a match now show avatars too.
- **The next duel takes over between matchdays.** Home's duel card and
  the pool page put the next matchday first once it is close: at the
  later of a day after the last one closed and three days before the next
  kick-off (so a weekly round hands over around Wednesday, an
  international break only in its last three days). The card then
  headlines the upcoming duel with its to-dos and a link to its matches,
  with last week's result as a "Last" line; the card's links open the
  pool on the matchday they show.

### Fixed

- **Head-to-head pairings hold when the roster changes.** A join or leave
  no longer reshuffles the next matchday's duels: a newcomer takes the
  Ghost's place (or plays the Ghost), a leaver's rival gets the Ghost's
  opponent (or the Ghost). The preview is kept on the pool (migration
  0049, `pools.h2hNext`, hidden) and is what the round opens with; the
  rotation picks up again from the round after.
- Registration links point at the player app (`APP_URL`), not the admin
  host they were minted on.
- Emails carry the Matchowl mark instead of the old WM-Tips logo.

## [1.0.0-alpha.5] - 2026-09-28

The admin release. The admin tooling moves into its own app on its own
host, and gains the group editor, the teams registry, mailings and richer
announcements — the pieces the pre-launch outreach needs.

**Deploy:** route `admin.<your host>` to the same container (see
`ADMIN_URL` in DEPLOY.md); migrations 0046 and 0047 run at boot.

### Added

- **Admin app.** The admin tooling moved out of the phone app into its own
  desktop-first SPA (`admin/`), served by the same binary on the admin host
  (`ADMIN_URL`, default `admin.` in place of `play.`; a local binary answers
  on `admin.localhost:8090`). Own origin, own sign-in (an admin or owner
  account), no PWA. Sidebar: Dashboard (owner stats) · Competitions (the
  tournament browser and import wizard) · Sync & services · People
  (registration links) · Announcements · Notifications (the delivery policy) · Dev (the
  harness, when `MATCHOWL_DEV=1`). The app's user menu links to it; the
  in-app `/admin`, `/owner`, `/announcements` and `/dev` pages are gone.
  `GET /api/appconfig` now carries `appUrl` and `adminUrl`.
- **Group editor.** Under Competitions → Groups (and in the import wizard's
  preview): drag teams between groups, or tap a team and tap a group; add
  and remove groups; saving makes every group-stage match follow its
  teams and sets the structure's group size to the largest group. The
  merged-groups warning shows on the offending column. The import wizard
  sends the edited groups along, so a Nations League can be fixed before
  it is seeded.
- **Teams registry.** Admin → Teams: one row per club or nation across
  every season it plays in (grouped by provider id, club key or name), the
  seasons with group and status, fields that differ between seasons
  flagged, and an editor for name, code and flag that applies to all
  seasons at once.
- **Provider ids on teams** (migration 0046: `provider`, `providerId`),
  written at import; "Fetch logos" on a season now also links older rows
  by name.
- **Mailings.** Admin → Mailings: one email to an audience. Markdown body
  with `{{name}}` for the recipient's first name, a button, and an
  audience filter (role, plays a season, member of a pool, joined
  before/after, only or never these addresses) whose recipient count and
  names update as you narrow it. The real mail is previewed as you type,
  "Send me a test" mails it to you, and a mailing is sent once: delivery
  goes through the notification ledger, so a repeat is a no-op and the
  mailing keeps its result. Recipients can opt out under a new "News from
  Matchowl" setting; unverified addresses never get mail. Migration 0047.
- **Announcements** take Markdown (bold, italic, links, lists) and an
  optional button (text + link, an in-app path works). The banner in the
  app and the broadcast mail render both; the admin page previews the mail.

## [1.0.0-alpha.4] - 2026-09-28

The head-to-head pool is the focus of the app, and after two weeks of
alpha it was too easy to lose sight of: a thin line on Home, a pool page
stuck in either "what happened" or "what's next", nothing about the duel
where the tips are placed. This pass makes the duel present everywhere.

### Added

- **Duel cards on Home.** Your pools now come first, and every
  head-to-head pool is a full card: the matchday's duel with the score,
  the verdict, who is next and what is still to do (matches to tip, Save
  Call left, ban open), plus "All duels" to unfold the rest of the
  matchday. Classic pools keep their compact row.
- **Matchday strip on the pool page.** The duel card and the round browser
  became one horizontal strip of matchday cards — past ones with your
  result, the open one with the live score, the next one with your rival
  and your to-do — centred on the current matchday with the neighbours
  peeking in, so last week and next week are one flick apart. The selected
  matchday's duels and your checklist follow, then the table.
- **Pool tab.** Head-to-head pools open on a new *Pool* tab (the strip,
  the duels, your checklist and a short table: the top three plus you)
  and the full table moves to its own *Leaderboard* tab with the
  Head-to-head / Points switch. Tab and selected matchday live in the URL,
  so coming back from a match lands where you were.
- **Rival strip on the competition hub.** With a matchday selected on the
  Matches tab, each of your head-to-head pools on that season says who you
  play and what is left to do, and links to the pool.
- **Pick marks on match rows.** The tip capsule carries a shield for a Save
  Call (yours in orange, the rival's revealed one in grey) and a ban badge
  (outlined for yours on the rival, filled red once the rival's ban on you
  is revealed at kick-off). With several pools the badge shows if any pool
  has a pick; the drawer keeps the per-pool detail.
- `GET /api/h2h/me` — all your head-to-head pools at a glance, one request
  shared by Home, the match lists and the hub.

### Changed

- **Joining a pool plays its season.** A pool binds one season, so a new
  member is a player of it right away and its matches reach their feed and
  Home; the same happens for all members when the owner changes the pool's
  season before its first matchday.
- Home's results list is capped at five rows with a "See all results" line.

### Fixed

- **Announcement broadcasts reached one person.** The notification
  ledger's dedup key for a broadcast did not include the recipient, and the
  ledger is unique per key and channel, so "Send as notification" delivered
  to the first eligible user and skipped the rest. The key now carries the
  user; mailings use the same shape.
- **Importer: tiered competitions.** The UEFA Nations League publishes one
  "Group 1".."Group 4" standings table per league tier without naming the
  tier, plus a ranking of third-placed teams; the import wizard merged them
  into five groups of up to 14 teams. Repeated table names now take the
  tier from the round label (`League A - 1` + `Group 1` = `A1`), ranking
  tables are skipped when real group tables exist, and the preview warns
  when a group has more teams than its matches per team allow. The live
  Nations League 2026/27 was repaired by hand on 2026-09-24.

## [1.0.0-alpha.3] - 2026-09-14

The head-to-head release. A pool can now be played as matchday duels
instead of one long points table — the thing meant to keep a season-long
game alive past matchday 12.

### Added

- **Head-to-head pools.** A pool has a mode: *classic* (the points table, as
  before) or *head-to-head*, chosen when the pool is created and defaulted
  from the season's shape (leagues get head-to-head, cups and the Champions
  League stay classic). In head-to-head, every matchday pairs you with a
  pool mate by a fixed rotation; the duel is decided by your tip points over
  that matchday's matches; win 3, draw 1, loss 0. The table is W-D-L with
  the season's tip points as tiebreak; the classic points table stays one
  tap away. An odd roster plays **the Ghost**, who scores the mean of
  everyone else. A matchday closes 24 h after its last scheduled kick-off;
  a match postponed past that is ignored for the duel and still counts for
  points.
- **Save Calls.** Per matchday you mark one or two tips (the pool's setting)
  as the ones you'd bet the house on: they count double for you.
- **Bans.** One per matchday, aimed at your rival: that match does not count
  for them. They only see it once it kicks off. A ban on a Save Call cancels
  the double and the match counts normal.
- **Where you do it.** Save Call and ban sit in the tip drawer of every match
  row and on the match page, next to your tip. The pool page has the duel
  card, the W-D-L table, a round browser (every duel of every matchday,
  with revealed Save Calls and bans) and "Your matchday", a checklist of
  what you still have to tip and pick, each row opening the match. Every
  matchday heading links to the competition's matchday.
- **Round results in the chat.** When a matchday closes, the app posts the
  duels into the pool chat ("Matchday 5 is in · Anna beat Flo 14–9 · …").
- **Notifications**: how your duel went when a matchday closes, and, at
  kick-off, that your rival banned that match for you. Both can be switched
  off in the notification settings.
- Home shows your current duel per head-to-head pool (score, rival, matches
  in), or the next rival while you wait for your first matchday.

### Changed

- **One season per pool.** A pool plays exactly one season; a second
  competition with the same friends is a second pool. Existing pools with
  several seasons keep the running one. Season and mode can be changed until
  the pool's first matchday kicks off, then they are locked. "Set up next
  season" carries the mode over.
- **Home's "Tip now"** looks a week ahead (the current matchday, midweek
  games included) instead of jumping to the next open pairing months out,
  and shows the day on each row, not just the time.
- The competition hub's matchday dropdown is in play order again; a single
  match pulled forward no longer drags its whole matchday ahead of the
  previous one.
- Home's status column shows the competition's short name when one is set,
  else the full name cut with an ellipsis — no more invented codes.

### Fixed

- Live chat updates were dead since the pools rename (the pages still
  listened to the old collection); the chat and the unread badge follow new
  messages again.

## [1.0.0-alpha.2] - 2026-09-13

### Added

- **One-time registration links.** While sign-up is closed
  (`REGISTRATION_OPEN=0`), an admin mints links under Admin → Registration
  links (a note on who it's for, optional expiry) and shares them; each link
  creates exactly one account, email/password or Google, and the list shows
  who came in through which one. Unused links can be revoked.

## [1.0.0-alpha.1] - 2026-09-13

The first build of Matchowl as its own app, for private testing with a
handful of friends. It grew out of the World Cup 2026 game (wm-pickems, see
[the report](https://floholz.com/wm2026/)) and now runs any competition.

### Added

- **Competitions, not one tournament.** Leagues, cups and tournaments are
  imported from API-Football through an admin wizard; each season carries its
  structure (groups, a single table with zones, a UEFA-style league phase,
  knockout rounds, two-legged ties) as data. Play the ones you follow.
- **One feed of matches** across everything you play: day by day, one card
  per competition, live scores, results with points, infinite scroll both
  ways, a sticky day strip.
- **The match row**: a stadium-board score in seven-segment digits next to
  your tip in an orange capsule; inline steppers that save on close; a
  knockout advancer dot; a lug and strip for two-legged ties.
- **Match page** at `/m/{id}`, also the desktop detail panel: hero, your tip
  with a points breakdown, friends' picks, bots, mini table.
- **Competition hub** with Overview · Matches · Table/Groups · Knockout ·
  Forecast tabs that swipe like a pager on touch.
- **Forecasts per season**: the full builder (groups + bracket) for
  tournaments, "calls" (champion, zones, stages) for leagues and cups.
- **Friends** (mutual, request + accept) with a board per competition, and
  **Pools**: private tables bound to one or more seasons, invite code or
  link, chat with GIFs, owner tools, a read-only archive once every season
  is over, and one-tap "set up next season".
- **Home**: tip now, forecast deadline, live, your pools, yesterday's points.
- **Identity**: the owl, three themes (warm dark, peach paper light, AMOLED),
  a PWA with push notifications and an "update ready" toast.
- **Onboarding and legal**: terms acceptance at sign-up (and on first Google
  sign-in), an in-app help page, terms / privacy / about pages.
- **Verification tiers**: anyone may register; friends, pools, chat and every
  email wait until the address is verified. Unverified accounts are purged
  after 180 days.
- **Sign-up switch** (`REGISTRATION_OPEN=0`) for closed test runs, and the
  build version in the Home footer.

### Changed

- **Scoring**: correct result 3, goal difference +1, exact score +3; the
  total-goals point of the World Cup rules is gone (it was a coin flip, per
  the post-tournament analysis).
- Deployment: the container, network and volume are named `matchowl`; the
  image is `ghcr.io/floholz/matchowl:<version>`; `APP_URL` sets the origin
  used in mail links.

### Fixed

- League badges were never fetched after the leagues → pools rename had
  rewritten the provider's badge URL.
- Notifications could reach bot accounts and unverified addresses through
  the per-record paths (pool invites, chat).
- A finished match kept a stale kick-off date when the provider had moved it.
- Mail subjects said "Acme" and links pointed at localhost on a fresh
  database (PocketBase defaults); the app name and URL are applied at boot.

[Unreleased]: https://github.com/floholz/matchowl/compare/v1.0.0-alpha.2...HEAD
[1.0.0-alpha.2]: https://github.com/floholz/matchowl/releases/tag/v1.0.0-alpha.2
[1.0.0-alpha.1]: https://github.com/floholz/matchowl/releases/tag/v1.0.0-alpha.1
