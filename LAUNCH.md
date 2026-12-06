# Matchowl — Road to the public release

The checklist of everything that has to land between the alpha
(v1.0.0-alpha.12, 2026-11-24) and the first public release (v1.0.0). The
tasks are listed **in the order they'll be built**. The details of each one
get worked out when work on it starts: what exists, the decisions, then the
work items. Once a task is built, its outcome goes into
[`PLAN.md`](PLAN.md) (decision log + releases) and its section here shrinks
to a ✅ line.

**Status legend:** ⬜ not started · 💬 being worked out · 🔨 decided, building ·
✅ done · ⏭ after v1

Started 2026-12-05. Order set 2026-12-05 from floholz's answers.

---

## Order at a glance

| # | Task | Phase | Status | Needs first |
|---|------|-------|--------|-------------|
| 1 | [Pool page: matchday visuals](#1-pool-page-matchday-visuals) | A · product | ✅ | — |
| 2 | [Money: strategy decision](#2-money-strategy-decision) | A · product | ✅ | — |
| 3 | [Badges & achievements](#3-badges--achievements) | A · product | ⬜ | 2 (paid badges?) |
| 4 | [Public user page](#4-public-user-page) | A · product | ⬜ | 3, public/private pools |
| 5 | [Bots + the Ghost](#5-bots--the-ghost) | A · product | ⬜ | — |
| 6 | [Logging & metrics](#6-logging--metrics) | A · product | ⬜ | — |
| 7 | [Money: limits and paid plan](#7-money-limits-and-paid-plan) | A · product | ⬜ | 2, 6 (limit hits) |
| 8 | [WM-Tips: claimable users](#8-wm-tips-claimable-users) | B · WM-Tips | ⬜ | — |
| 9 | [WM-Tips: data migration](#9-wm-tips-data-migration) | B · WM-Tips | ⬜ | 8 |
| 10 | [WM-Tips badges awarded](#10-wm-tips-badges-awarded) | B · WM-Tips | ⬜ | 3, 9 |
| 11 | [Notifications review](#11-notifications-review) | B · WM-Tips | ⬜ | 1–10 (all new events exist) |
| 12 | [Legal texts](#12-legal-texts) | B · WM-Tips | ⬜ | 2, 7, 8–9 (what they must cover) |
| 13 | [Onboarding flow](#13-onboarding-flow) | B · WM-Tips | ⬜ | 4, 8 (claim path) |
| 14 | [WM-Tips outreach mail](#14-wm-tips-outreach-mail) | B · WM-Tips | ⬜ | 11, 12, 13, mail DNS |
| 15 | [Multi-language (en + de)](#15-multi-language-en--de) | C · launch | ⬜ | wording settled (1–14) |
| 16 | [Release engineering](#16-release-engineering) | C · launch | ⬜ | 15 |
| 17 | [Public registration opens](#17-public-registration-opens) | C · launch | ⬜ | everything above |
| 18 | [WM-Tips: point to Matchowl + archive](#18-wm-tips-point-to-matchowl--archive) | C · launch | ⬜ | 17 |
| — | [Leftovers to triage](#leftovers-to-triage) | any | ⬜ | — |

**Why this order**
- **Phase A** is product work that ships as normal alpha releases. The pool
  page goes first because it's small and the alpha testers asked for it. The
  money strategy is decided early because it decides what is free on
  day one, and that shapes badges, the profile and pools. The limits
  themselves get built once the features they apply to exist.
- **Phase B** brings the WC 2026 players over. The accounts come first,
  then their tips, points and pools, then the WC badges computed from that
  data. Before anyone gets a mail, the notifications are tested end to
  end, the legal texts cover the data transfer, and a claimed account
  lands on a real onboarding flow.
- **Phase C** is the launch. Translation happens once the wording is final,
  so nothing is translated twice. Then the release work, open sign-up, and
  finally WM-Tips points people to Matchowl.

---

## Phase A · Product

### 1. Pool page: matchday visuals

✅ 2026-12-06: the selected matchday's matches use the standard match
card (pool picks on the capsule, picks in the tip drawer, duel points), and
the duel list shows each player's own Save Calls and ban. See PLAN.md's
decision log; drawn on FigCraft's Proposals page.

---

### 2. Money: strategy decision

✅ 2026-12-06: no money comes in for v1 (no Impressum yet). Native ad slots
filled with house ads, pool limits shown from day one, early-supporter
perks; payments, sponsors and ad networks come later on the same
groundwork. The decisions are in PLAN.md's decision log; what gets built
is under 7.

---

### 3. Badges & achievements

**Known:** the WM-Tips badges that honor the WC 2026 participants were
already mostly planned in an earlier discussion. That document isn't in
this repo or in `~/dev/wm-pickems`; floholz has it and will bring it when
the task starts.

**To work out:** the badge model (awarded once and stored, so a badge
survives rule changes), the badges beyond WM-Tips (achievements in normal
play), the art (owl style, FigCraft), where badges show (profile, boards),
and whether earning one sends a notification. The WM-Tips badges are
defined here and awarded in 10, once the data has been migrated.

---

### 4. Public user page

**Known:** a public page with some details about the user: stats, the
**public pools** they are in, badges and achievements. **Private pools stay
private.**

**Note:** pools have no public/private flag today (only `privateCode`, which
hides the invite code). So this task adds pool visibility first.

**To work out:** what "public" means (signed-in users, or anyone with the
link), the route (`/u/{id}` or a handle), which stats to show, privacy
toggles, actions (add friend, challenge).

---

### 5. Bots + the Ghost

**Known:** bring back the bots from the `bots/` module, and decide how they
relate to the Ghost, the computed stand-in for odd h2h rosters (the rounded
mean of the others' scores).

**Today:** `bots/` (OpenRouter/Anthropic, algo + EV strategies) is still
WC-shaped (plan 03 phase 5 was never done): stage lists, bracket logic and
prompts are hardcoded for the World Cup.

**To work out:** generalize the bots to every season shape, where bots play
(global board, in pools, as the Ghost's replacement), and the LLM cost.

---

### 6. Logging & metrics

**Known:** we want to know when the pool limits from 7 get hit, so they
can be tuned. That's one case of a bigger gap: there is little logging
and no metrics at all.

**Today:** about 110 plain `log.Printf` calls in the backend, PocketBase's
own request logs, and `NOTIFY_LOG_LEVEL` for the notifier. No product
metrics (sign-ups, active users, pools created, tips placed), no view of
the API-Football quota or sync health beyond the logs, no error tracking
for the frontend.

**To work out:** what to measure (product events such as limit hits,
sign-ups and pool creation; ops such as sync passes, quota, mail sends,
errors), where it's stored (own tables in PocketBase vs. a self-hosted
tool), where it's seen (an admin dashboard page), structured logging
(`slog`) vs. the current `log.Printf`, retention, and privacy: counts and
events without third-party trackers, so no consent banner (fits 2). The
ops monitoring in 16 builds on this.

---

### 7. Money: limits and paid plan

Build what 2 decided (2026-12-06). **No payments in v1:** any money coming
in (a paid plan, a sponsor, ads) needs an Impressum with a postal address,
and floholz doesn't want a personal address public for now. A c/o
Impressum service would unblock it; not decided. So v1 builds the
groundwork, and "paid" means limits granted by admin.

**Ad slots**
- A generic sponsor card that looks like part of the app, labelled
  "Ad"/"Sponsored": between matchday groups in the match list, on the
  match detail page, maybe on the pool page. Never fullscreen, never
  blocking, no waiting.
- Filled from admin (image, text, link, start/end, which slots). For v1:
  Ko-fi and floholz's other apps. No third-party scripts, so no consent
  banner.
- Later: direct sponsors in the same slots (ideally one that covers the
  fixed costs), then maybe an ad network once traffic justifies it.
- Betting ads are not ruled out (each user decides). If they ever run: a
  per-user "hide betting ads" setting, licensed operators only, none for
  minors (needs an age signal we don't have).
- Open: whether a paid plan hides the slots.

**Pool limits**
- **Joining pools is always free and unlimited.**
- Free users own **1 active pool** (bound to a running season; archived
  pools don't count). Beta users get **3**.
- Pools have a **member cap of 20**. The WM-Tips leagues were all smaller
  than 30. Generous on purpose: a full pool blocks an invited friend, which
  costs more than it gains.
- The numbers are admin config, not code, and get set before launch.
  Start on the low side and raise them later: raising is a gift, lowering
  is a restriction. Every limit hit is recorded (see 6), so the numbers
  can be tuned on data.
- Shown in the UI from day one ("1 / 1 pools", "12 / 20 members"), so the
  limits are part of the app, not something added later.
- Lowering a limit never takes anything away: it only blocks creating a
  new pool or adding a new member; existing pools keep everyone.

**Entitlements**
- Per-user limits that override the defaults: alpha/beta testers get
  3 pools from the start, admin can grant more by hand.
- Early-supporter perks (WM-Tips players, alpha/beta testers, Ko-fi
  supporters): higher limits plus a supporter badge (see 3).
- Later, paid: more pools, bigger pools, pool extras (scoring v2,
  branding). Model still open (per pool where the owner pays, or a
  subscription); decided when payments become possible.

---

## Phase B · WM-Tips moves over

### How the WM-Tips move is done (decided 2026-12-05)

The import of users, results, tips, points and pools (8 + 9, and the
awards in 10) is **one-off and manual on prod**. **No import code goes into
this repo.** The repo only gets the app features the imported data needs
(the claim flow and dormant state in 8, badges in 3).

1. **Survey the data:** look through a copy of the latest WM-Tips prod
   backup. Check the collections, fields and counts, who self-verified, the
   leagues and their members, tips and points per user, the edge cases
   (deleted users, Google-only accounts, duplicate emails with Matchowl
   alpha accounts, avatars).
2. **Write the strategy:** a mapping of every WM-Tips collection and field
   to its Matchowl target, what's dropped, the id mapping (users, matches,
   leagues → pools), how points are carried over, and the run order.
3. **Rehearse:** run it on a copy of Matchowl prod. Check the boards
   against WM-Tips' final standings, the badge counts, and that claiming
   works.
4. **Run once on prod**, right after a backup. Verify the result, then
   delete the working copies.

The strategy and any helper scripts hold testers' data, so they live
outside the public repo (`~/Projects/matchowl/wm-tips-migration/`). The same
privacy rules as the dev snapshot apply: unzip into a scratch folder,
delete it afterwards.

---

### 8. WM-Tips: claimable users

**Decided:** every WM-Tips user **who verified their email themselves** is
migrated as a **claimable user** (about 60–80 people). The same users get
the WM-Tips badges.

**Already planned (PLAN.md, 2026-09-13):** imported with email, name, avatar
and role; `claimed=false`, a random password; claimed through Google
sign-in on the same address or a password reset; dormant until claimed (no
mail or push, hidden from search and suggestions, shown on the imported
boards as "not back yet").

**In code:** the `claimed` marker, the auth hook that flips it, and the
dormant behaviour. **Not in code:** creating the accounts (manual, see
above).

---

### 9. WM-Tips: data migration

**Decided:** WC 2026 is already in the database for testing. Now migrate
everything into it: **all results, tips and points; every league becomes a
pool** bound to WC 2026.

**To work out (in the strategy, see above):** the match id mapping, whether
historic points stay exactly as WM-Tips scored them (the old rules had +1
for the total goals), and chat history. Also settle the older "clean start for v1" plan
(squash the migrations, start from an empty database). The alpha database
may simply carry on into v1.

---

### 10. WM-Tips badges awarded

Run the WM-Tips badge rules from 3 over the migrated data from 9 and award
the badges to the claimable users from 8. This is part of the same manual
run, unless the badge rules end up as general app code that can compute
these badges on their own.

---

### 11. Notifications review

**Known:** all notifications are off in the alpha. Go through every one
and test it before this task counts as done.

**Today:** `internal/notify`, email + push, a per-user policy, a dedup
ledger, Resend. Events: tips_reminder, kickoff_countdown,
forecast_reminder, stage_starting, results_recap, pool_lead, pool_chat,
pool_invite, h2h_round, h2h_ban, challenge_invite / _accepted / _result,
announcement, mailing, plus whatever 1–10 add.

**Known gaps:** followed teams aren't in the audiences yet, friend requests
don't notify, no goal alerts, no unsubscribe without signing in (needed
before 13), and the Resend free plan's 100-mail daily cap.

---

### 12. Legal texts

Terms, privacy and About are drafts (`/legal/[doc]`, `lib/legal.ts`). The
final texts must cover the WM-Tips data transfer (8–9) and whatever money
brings with it (2, 7): ads, payments, possibly the end of the "private,
non-commercial" status that the no-imprint decision rests on. Bumping
`TERMS_VERSION` makes everyone accept again.

---

### 13. Onboarding flow

Its own task. A new account and a claimed WM-Tips account ("welcome back,
here are your WC 2026 badges") each get a real first run. Today there are
the tipping and h2h guides (alpha.7) and the Help page. Welcome cards and a
"Get started" checklist on Home were already on the list.

---

### 14. WM-Tips outreach mail

The mail to the dormant accounts, sent with the mailing tool to the "not
claimed yet" audience. Its button is the claim path. It needs the mail DNS
for matchowl.app on Resend, a one-click "no more mail" link, a pass on the
landing page explaining that WM-Tips became Matchowl (the banner exists in
`~/Projects/matchowl/wm-tips-migration/`), and the "Played WC 2026?" hint on
the login page.

---

## Phase C · Launch

### 15. Multi-language (en + de)

Its own task. Paraglide for the UI strings, `users.lang` picks the mail
templates, and German versions of the legal texts (decided 2026-09-13).

---

### 16. Release engineering

- Import the 16-season catalog.
- Squash the migrations, or drop that plan (see 9).
- Marketing site at matchowl.app (Astro, bilingual); the signed-out `/`
  goes to login with a link to the site.
- PWA screenshots, page titles, OG meta.
- Ops: backups with a restore test, monitoring (on top of 6), the Resend
  plan, the last
  routes that still need the `/api/admin/*` middleware, Google sign-in on
  the admin origin.
- A docs sweep (README, DEPLOY, the bots README) and a security pass.
- The walkthrough sections that were never reviewed (§5–§13 in PLAN.md):
  review them, or knowingly skip them.

---

### 17. Public registration opens

`REGISTRATION_OPEN` back to open, abuse limits in place, the v1.0.0 tag.

---

### 18. WM-Tips: point to Matchowl + archive

Once registration is public: a final commit in `~/dev/wm-pickems` that
leads people to Matchowl (README, an in-app notice or a domain redirect).
Then archive the repo and shut the old container down, after the migrated
data has been verified and the final backup is stored offline.

---

## Leftovers to triage

Smaller open items from PLAN.md. Each gets marked as v1 or ⏭:

- Desktop polish for the team and search pages.
- FigCraft mirror: the Settings Country card, the Mobile · Light and
  Desktop frames.
- Competition hub: the "Matchday ▾ / By team" pills, the forecast picker
  sheet, desktop knockout rounds side by side.
- Friends activity feed.
- Scoring v2 (configurable tiebreakers, multipliers, presets). A possible
  paid feature (2).
- Polls (plan 02) and the WC survey: build them, fold them in, or drop
  them.
- Admin follow-ups: a scoring-config picker, merging team rows, crest edits.
- UCL zones on the 2026-27 season; KOPO/R16 scoring after the draw.
