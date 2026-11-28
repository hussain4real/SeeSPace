# SeeSpace implementation plan

## Reviewed public contracts integrated locally · 13 November 2026

Aminu's existing local integration/commit authorization and the three explicit product approvals cover this bounded integration. Independently reviewed corrected candidate **`43320b97e05993d812d379ac940f4f3bc1ab0d76`**, tree `890b1f2d70758e4b0f4639ca00ae22ae11320199`, is now integrated on **`feat/m3-public-contracts-local`** by fast-forward cherry-pick of the two reviewed commits, without a merge commit. Original `feat/m3-approved-pricing-local` stays at frozen `530f3b9f95279fff2d72a2f4574334114438a0ad`; all prior review/prototype branches and untracked generated images are preserved. The subsequent local tracking commit changes documentation only. Cloud is idle; no public push/PR/merge/deployment.

Independent review verified candidate Library version 6, all 24 packaged hashes, bundle/base/correction ancestry and both patch reconstructions. R4 SSR runtime crash, R5 cloud-only fixture executable path and F6 reused-app URL resolver are resolved within the tested scope. Same-identity independent report is Library `libfile_fde3_f-bd8314de4c788191a36cd92db918267d_df41132c386c8191b1a0cecc1c16ef11`, version 6. Its **10 unchanged native Herd browser tests**, 67 observations/zero JavaScript exceptions, runner argument/isolation regression and independent transition probe are pre-integration evidence at this exact application source, not reruns attributed to the tracking commit.

### Bounded normal SQLite migration completed

Read-only configuration/status confirmed the normal local database is SQLite, with no DB URL override and eight existing migrations; the publisher identity migration was absent. Herd resolves this project to PHP 8.6.0RC5. Inspected exact forward SQL: only `ALTER TABLE publishers ADD COLUMN approved_display_name varchar` and `ADD COLUMN display_name_approved_at datetime`, both nullable, with no backfill/default/seed or new constraint. The down SQL drops those two columns and would lose newly stored identity values; it was inspected with pretend mode on a private copy, never executed against normal data.

A private SQLite backup-API snapshot was created before any migration, checked against the live database's complete existing table values/counts, and verified by checksum, integrity and foreign-key checks. Rehearsed the exact migration on a private copy. All existing values across **18 tables** remained unchanged; only the two null columns and one migration-ledger record were added. Rechecked the live fingerprint immediately before applying that single absolute migration path. The actual upgrade succeeded as batch 3; afterward all old values/counts matched, migration count advanced from 8 to 9, integrity was `ok`, foreign-key violations were zero, and the backup checksum remained unchanged. No other migration, rollback, reset, seed, real account/team operation or configuration change ran. Marketplace and account domain tables were empty before/after; no approved name or inventory was fabricated. Subsequent actual browser reads may update normal sessions/cache; a separate post-browser check confirmed domain/ownership rows and backup remained unchanged.

Backups and rehearsal database copies remain private outside the repository and are excluded from Git and handoff artifacts. This bounded local upgrade is not an operational backup schedule, retention/provider selection or production recovery approval. SQLite remains development/test default; production database remains deferred.

### Checks after integration and actual site observations

From the integrated original project directory, using explicitly isolated testing configuration: **173 marketplace tests / 4,432 assertions and 324 full tests / 5,084 assertions passed**. These include approved identity, neutral unavailable, same-property rent/sale with explicit authority and immutable snapshots, migration/recovery, auth/teams/owner/invitation guards. Client plus SSR builds and TypeScript passed. The generated integrated SSR server started on an ephemeral loopback socket and rendered **eight actual SSR-enabled Laravel responses** through a freshly seeded disposable fixture database: home/results/detail/unavailable/login/profile/teams/appearance. No fake records entered the normal database. Full PHPStan/scoped frontend checks passed in the immediately preceding exact-source independent re-review; they were not rerun here. Documentation formatting and diff checks accompany the tracking commit; full historical-report formatting/Pint were not rerun.

Actual `https://seespace.test/` was inspected in the connected browser at desktop and 360px mobile. Root shows the accepted Open Courtyard homepage and explicitly illustrative hero; normal inventory stays honestly empty. Native Enter search for a city reaches real filtered results and focuses `results-heading` with the concise empty live status; Back retains the homepage draft. Buy, clear filters, direct unavailable, unavailable refresh, browse recovery and logo/home navigation worked. Mobile results/unavailable had no measured horizontal overflow. Results had one canonical/OG set; unavailable had no canonical/OG and one noindex; recovery removed noindex. No names/prices/contact/history were invented. Temporary viewport was reset and review tab closed.

**Actual-site limits remain explicit:** initial normal-site markup did not show server-rendered output; no listener was observed on the configured SSR port during the read-only check. The isolated integrated SSR renderer passed, but the normal Herd site is not claimed as SSR-enabled end to end. The existing canonical origin remains `http://localhost:8000`, and the existing Vite HMR websocket warning was observed; neither setting/process was changed. This is not a clean-console claim. Playwright CLI was unavailable from the local cache, so the connected browser was used without installing packages. No actual credential login, screen-reader certification, broad performance/hydration/BFCache audit or production-engine concurrency proof.

Evidence is retained locally under `/tmp/seespace-m3-public-integration-20261113/evidence/`; private database material is separate and must not be shared. Full M3 acceptance remains pending. Approved-name approver/change/revocation/history workflows, shared-asset lifecycle propagation, retention/erasure/audit/media, account/personal-team recovery/deliberate closure and operational restoration remain separate gates. No new product decision was inferred. This checkpoint supersedes historical statements below that the corrected candidate is not integrated or that this local publisher migration has not run.

## Corrected public-contract candidate for re-review · 13 November 2026

Independent review held `a2e24966` for SSR initialization and a cloud-only browser-runner path check. [Bounded corrections and executed evidence](SeeSpace-M3-Review-Corrections-2026-11-13.md) now cover browser-only history initialization, validated portable fixture execution and the separately identified pre-existing request URL resolver lifetime. **324 full tests / 5,084 assertions; 173 marketplace / 4,432; 10 browser regressions on both cloud and path-with-spaces runners; actual generated SSR startup and eight initial page renders passed.** Native Herd/macOS remains for the local reviewer; Linux path compatibility is not a native Mac claim.

The replacement private manifest identifies the exact head and patches from frozen `530f3b9` and held `a2e24966`. No policy gate, live workflow, normal-data migration, integration or publication is implied. **Independent re-review before integration.** Earlier candidate evidence below remains historical.

## Public-contract candidate returned for review · 13 November 2026

The bounded approved-name, neutral unavailable and same-property rent/sale slice is implemented from frozen `530f3b9f95279fff2d72a2f4574334114438a0ad`. [Implementation, executed checks and limits](SeeSpace-M3-Public-Contracts-2026-11-13.md) records **314 full tests / 4,788 assertions**, **163 marketplace tests / 4,136 assertions**, **10 browser regressions**, disposable SQLite fresh/upgrade/rollback preservation and passed types/build/Pint/PHPStan. Full frontend formatting still flags two pre-existing reports; application/browser scoped checks and all lint pass. The private manifest identifies the exact candidate head.

Name approval/change authority and historical semantics remain gated; there is no live approval endpoint or account-name fallback. Unavailable responses expose no former data, detail history revalidates, and sibling listing availability remains independent. Retention/audit/media/operational and complete M3 acceptance gates remain separate. **Independent review before local integration; no publication or deployment.** Historical preparation statements below are superseded only for this bounded slice.

Version 1.18 • 13 November 2026 • Planning baseline, orchestration map and selected-direction prototype tracking for Aminu

## Approved identity, unavailable response and separate listings · 13 November 2026

Source: Aminu explicitly answered **“Yes”** to the three defaults below, relayed by coordinator thread `01a1a77a-6f67-7714-98c1-610ab2606021` on **13 November 2026**. These are approvals to implement, not implementation or M3 acceptance evidence. This dated block supersedes older statements that these three choices remain undecided; historical checkpoints below retain their original evidence.

| Decision                | Exact approved default                                            | Preserved boundary                                                                                                                                                                             |
| ----------------------- | ----------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| D07 public identity     | **Show publisher's approved display name.**                       | Never substitute an unapproved account name, contact or precise location. Name approval/moderation permissions have not been assigned.                                                         |
| D05 / FR005 unavailable | **Generic “listing unavailable” page without old price/contact.** | Unknown, protected and unavailable references must not reveal existence, former content or private state. No retention/erasure policy is implied.                                              |
| D02 asset/listing       | **Allow separate rent and sale listings for the same property.**  | Each individual listing retains one active purpose; approved individual-publisher and explicit revocable mandate permissions remain required. No asset-level rent/sale exclusivity constraint. |

SQLite development/test default, production database deferral, NGN sale totals/monthly or yearly rent, city/area-only public location, immutable approved revisions, immediate withdrawal/suspension, sole-owner safeguards and accepted Open Courtyard/accessibility behavior remain unchanged. Do not infer cross-listing withdrawal/availability propagation, destructive closure, retention or new operator powers from these approvals.

The [current bounded cloud handoff](SeeSpace-M3-Readiness-2026-11-12.md) defines ready implementation, regression expectations, ownership and still-unassigned approval operations. Source preparation only; local writes pause after packaging.

## Direction and how to use this plan

Build SeeSpace entirely in Codex, including visual design, frontend and application logic. Work in the existing `/Users/amisha/www/seeSpace` scaffold, not a replacement starter kit. First approve a visual direction; then complete and approve a working UI prototype; only then implement marketplace business logic. Use the companion `SeeSpace-Codex-Prompts-2026-11-12.md` one milestone at a time. This document does not start implementation or authorize deployment.

The first product is a Nigeria-first public property marketplace. Anyone can browse houses and land for rent or sale without signing in. Publishers maintain inventory, moderators control publication, and seekers send nonbinding enquiries. Property management follows separately. Keep the property asset distinct from its public advertisement so later private records do not contaminate public responses.

## Search accessibility correction · 12 November 2026

Addressed the prior BODY-focus/no-status observation with a bounded frontend change. Explicit search/filter/pagination visits now focus the results heading and update one persistent polite count/empty status; initial/history/background visits remain quiet. Editing during a pending results request preserves the newer draft/focus. No query/private details enter announcements. [Behavior, tests and limits](SeeSpace-M3-Search-Accessibility-2026-11-12.md) records **7 browser regressions**, **58 public tests / 1,110 assertions**, scoped formatting, all lint, types/build and actual-site keyboard/mobile checks. A native keyboard event-timing failure was corrected and rerun. Full formatting still flags two pre-existing documentation files; no full screen-reader/WCAG claim. Backend/data/policies unchanged; M3 remains gated and cloud idle.

## Disposable recovery and accessibility checkpoint · 12 November 2026

Continued independently from `e75a1ef73085e1b75a4ccc387c838a658a7fe192` with cloud idle. [Recovery/a11y evidence and repeatable commands](SeeSpace-M3-Recovery-Accessibility-2026-11-12.md) record a new two-case SQLite recovery regression (rollback journal and WAL), exact restored records, approved-snapshot/public privacy, ownership/invitation/revoked-mandate invariants, integrity/FKs, unchanged later source and snapshot-age limits. **2 tests / 79 assertions; full 266 / 2,200; Pint and diff checks passed.** All database files are newly allocated synthetic test files; normal data and settings are untouched.

Actual homepage/results keyboard and 320px reflow spot checks passed their selected observations. Search navigation leaves focus on BODY without a live status region; screen-reader verification is a follow-up, not a claimed conformance failure. No full accessibility audit. DR004 recovery evidence is now partial rather than wholly unrun: operational restore/reconciliation, media, interruption/host-loss, retention/provider/schedule and recovery objectives remain open. Snapshot recovery can restore stale withdrawals/authority, so it is not permission to reopen real data. SQLite remains development/test default; no policy decision, M3 acceptance or publication occurred.

## Independently reviewed M3 evidence integrated · 12 November 2026

Cloud candidate `01ee79f052bf39672b96563feff7dd3c2082995d` from homepage base `3f4da1762e78acfdb148ed70d357fd9d9c33cf40` was verified and reviewed in an isolated local worktree. Only two browser fixture/test files, two new feature tests and the evidence report changed. No blocking finding; the exact two commits were fast-forwarded locally without a merge commit. [Independent review and limits](SeeSpace-M3-Acceptance-Independent-Review-2026-11-12.md) distinguish current local evidence from author claims.

Independent local results: **24 new tests / 892 assertions; 264 full tests / 2,121 assertions; six browser regressions including 12 house/land × rent/sale journeys at 360/768/1440px**; frontend format/lint, types/build, changed-file Pint and configured PHPStan passed. Public-route HTML/Inertia/sitemap/error privacy, default-NGN eligibility and disposable SQLite fresh/scaffold upgrade/rollback/reapply were substantively inspected. No normal DB/configuration changes or publication. Original design, branches and generated assets remain. Full M3, real media, backup recovery, lifecycle/concurrency and policy gates remain open; this completes the bounded evidence slice, not milestone acceptance. Cloud is stopped; no overlapping writer.

## Restored Open Courtyard homepage · 12 November 2026

Aminu reported that `/` displayed listings instead of the accepted homepage. Both routes invoked `PublicListingController::index`, which rendered `marketplace/Index` and resolved the Inertia URL to `/listings`; existing tests assumed that shared component and browser regressions began at results. The root now has a distinct `home` action and `marketplace/Home` component, matching the accepted split courtyard hero, emerald/sage identity, clear mobile fields and editorial discovery. The logo returns home; search, Rent/Buy and discovery links reach real `/listings` filters. Search drafts survive Back. Reduced-motion preferences disable the short search-to-results transition.

The hero is explicitly labelled an illustration, not inventory. The homepage uses the existing public resource and visibility scope for at most three newest approved summaries, with deterministic ties and city/area-only discovery counts limited to those featured spaces. Empty inventory stays empty. Listing cards retain keyboard/touch quick actions; no invented photos, neighbourhood facts, precise map or publisher identity are supplied. Photo peek/map synchronization remain unavailable on real records without approved media/coordinates. The sample prototype remains separate and unchanged.

Local validation: **240 PHP tests / 1,229 assertions; five populated browser regressions; frontend formatting/lint, TypeScript, build, required Pint and configured PHPStan passed.** The new root regression covers distinct component/URL, safe props, visibility and ordering; guest and signed-in empty-state coverage remains. Browser coverage adds desktop 1440px/mobile 360px homepage, search, Back, logo, reduced motion and canonical/OG/robots recovery, alongside the existing results/detail/filter/pricing regressions. The disposable browser bootstrap now ignores the normal Vite hot file and disables SSR only for its test app. An initial new fixture-order assertion and browser selector-escaping error were corrected before these final passes.

The actual `https://seespace.test/` was visually verified at desktop and 360px: root remains root, the labelled courtyard hero renders, inventory is honestly empty, Buy/search filters reach results, Back preserves inputs, and keyboard submission/logo navigation work. Existing local APP_URL still yields `http://localhost:8000` canonicals, and the Vite websocket warning remains; settings were not changed. No normal database mutation, dependencies, publication or policy change. Current evidence: `/tmp/seespace-home-restoration/evidence/`. No new concurrency probes, full accessibility/performance audit or full M3 acceptance is claimed; the existing 2.6 MB hero asset remains a performance follow-up.

Cloud verification is paused at `563c0e18e09e2d8407c15b4c728063182a50e105`, with no tracked edits/commits or tests run; its two empty untracked generated test placeholders must not overwrite this handoff. The refreshed private source manifest supersedes that head. Local writes pause after packaging; the next cloud slice remains bounded M3 acceptance evidence under the readiness handoff, with independent review before integration.

## Local site schema repair · 12 November 2026

Aminu reported `{"message":"Unable to load listings."}` on the actual Herd site, `https://seespace.test/`. The 18:32–18:33 local log entries identified SQLite `no such table: listing_revisions`; `bootstrap/app.php` deliberately hides internal errors behind that public response. The integrated source was ahead of the normal local database: seven scaffold migrations had run and only `2026_11_12_124017_create_marketplace_foundation_tables` was pending. HTTPS uses Herd PHP 8.6; no stale frontend build or empty-inventory defect caused this 500.

A consistent private SQLite backup and separate rehearsal copy were created under `/tmp/seespace-local-schema-repair-20261112/` (not included in source/Library packages). The existing migration was inspected and rehearsed before applying that single additive migration to `database/database.sqlite`, after explaining the schema-write lock risk. It created five empty marketplace tables/relationships; no seed, reset, destructive rollback, automatic team closure or account operation occurred. All pre-existing application-table counts and row digests were unchanged immediately after migration, integrity checks passed and foreign-key violations were zero. The normal database now records migration batch 2; all five marketplace tables have zero rows.

The actual Chrome tab was reloaded and visually inspected: Open Courtyard and the honest empty state render; Buy navigation changes the purpose, and Clear filters resets it. No fake inventory was inserted. Nonblocking local setup observations remain unresolved under the no-settings-change boundary: `APP_URL` is still `http://localhost:8000` (also returned by Boost), so the observed canonical URL uses that origin; Vite reports a websocket/HMR port mismatch. Neither caused the missing-table error. Do not claim a clean browser console or correct local canonical origin. An unrelated editor-generated PHPUnit loader error also appears in the local log.

The first focused test run exposed a separate isolation defect: a running Vite hot file made Inertia attempt its local SSR endpoint and the privacy test correctly rejected that stray HTTP request (46/47 passed). `tests/TestCase.php` now disables Vite assets and Inertia SSR only within feature tests. Production configuration and dev services are untouched. `ApprovedPricingTest.php` adds guest/signed-in empty migrated inventory checks for home/results HTML and Inertia responses, null pagination, absent private auth props and no external requests.

Current validation: **49 focused tests / 393 assertions; 239 full tests / 1,221 assertions passed** on isolated SQLite with Vite still running. Required Pint passed. Configured PHPStan paths and `tests/TestCase.php` passed in serial mode; direct analysis of the Pest closure file is unsupported by the present configuration (27 undefined TestCall-method errors, including existing tests), so no full test-file static-analysis pass is claimed. The parallel PHPStan attempt hit sandbox socket restrictions; serial checks succeeded with the existing optional PHP8.6 turbo-extension warning. Boost documentation search failed DNS, so installed Laravel 13.42.0 and Inertia 3.7.0 implementations were inspected. No frontend source changed; build/types, mobile/browser regression suite and concurrency probes were not rerun. Actual-site empty-state navigation was checked separately as described above.

The refreshed private handoff includes only source/test/docs changes and sanitized evidence; local databases/backups/session records stay on the Mac. Cloud remains idle and local shared-file writes pause after packaging. The bounded M3 acceptance slice and all pending product policies remain unchanged. No public push, PR, merge, deployment, credential or settings change.

## Database decision · 12 November 2026

Aminu’s latest instruction, **“Let stick to SQLite for now.”**, was relayed by coordinator thread `01a1a77a-6f67-7714-98c1-610ab2606021` on 12 November 2026. **SQLite remains the development/test default for now; the production database decision is deferred.** Previous disposable MySQL tests provide bounded concurrency evidence only and do not select MySQL as the application or production runtime. SQLite test results do not establish MySQL-style row-lock behavior.

This decision is recorded in documentation only: no configuration, application behavior or database was changed. Existing integration evidence below remains historical validation of the named source; application tests were not rerun for this documentation update.

## Next bounded work: M3 acceptance evidence · 12 November 2026

Aminu requested continued work and safe local synchronization after PR merges. The procedure is recorded in `AGENTS.md`; this grants no merge/publication authority. GitHub PR #1 was rechecked: open draft, unmerged, `docs/phase-1-visual-directions` at `0109882c7895ad9e46f6e10bad6e9a0aa7168f71` targeting `dev` at `e45770f3371ff4ae72222a690e3ce527922ee29b`. Its tests workflow succeeded at that M1 head; it does not validate local M3. Fetch succeeded; local `dev`, `main` and `stage` match their remote refs. No local branch advance was needed.

Continue M3 through the [current bounded acceptance handoff](SeeSpace-M3-Readiness-2026-11-12.md#current-bounded-m3-acceptance-handoff--12-november-2026): complete the persisted house/land × rent/sale discovery matrix and public-response privacy evidence using disposable SQLite. Current browser fixtures lack house-sale and land-rent journeys. Audit existing coverage before adding tests; report actual defects without expanding into M4 or resolving open policies. The existing cloud task owns backend/test work after verifying the frozen source; local owns this documentation/package and subsequent independent review. No cloud task was started in this preparation pass. Shared-file writes pause after handoff.

M3 remains in progress, not blocked wholesale: public publisher identity, unavailable history, asset-level dual marketing and retention decisions block only their affected final contracts. The handoff separates these from ready verification work and gives unapproved recommendations grounded in the BRS. Earlier integration checks below are historical evidence, not reruns for this documentation-only preparation.

## Current local integration checkpoint · 12 November 2026

**Integrated locally:** exact corrected candidate `80926dbbfcd68db0b761a51da5d7b22fb84cc225`, based on `56362c9936d37e8deb958c11409f63252118af8b`, on new branch `feat/m3-approved-pricing-local`. The original `feat/m3-open-courtyard-integration` remains at the frozen base; all earlier prototype/review branches and untracked generated images are preserved. The integration tracking commit is `03d13138b1c6fe67429c0c29e5a8c57ff4f4ad04`; subsequent documentation-only preparation is recorded above. No branch merge, push, PR or deployment.

Authority: Aminu approved NGN-only, total sale prices, monthly/yearly rent and the sole shared-team owner account-deletion rule, with the existing authorization for local integration and commit. Coordinator thread `01a1a77a-6f67-7714-98c1-610ab2606021` confirmed this bounded integration on 12 November. Cloud writer/reviewer stopped before local work; one local integration writer. This neither accepts all M3 nor approves a new retention/transfer/closure policy.

The independent cloud re-review (Library independent-report version 3) found R3 resolved and recommended this bounded integration. Local inspection confirms invitation creation/acceptance require surviving ownership and current issuer authority under the team lock. NGN month/year and sale totals are active in default configuration; sole shared owners cannot delete their account, rejection preserves session/state, personal-only behavior remains, and no automatic team closure/transfer was added. Open Courtyard, public allowlists, filter state and metadata contracts are preserved. Existing backend invitation roles can assign ownership; a dedicated transfer workflow remains absent, so do not mistake absence of that UI for absence of every backend ownership-assignment path.

**Current-head local evidence:** package version 3 is 173,558 bytes, SHA-256 `79ce9b4f07279666ff97a1324fb3daaf6b31a0833c3676dbd87b60510c916d97`. All 40 manifest entries, bundle prerequisite/head, ancestry and both full/R3 patch reconstructions passed. Corrected tree: `1043f5fb85606a3ef40f20eba671a654bdba3880`.

- Full local Pest suite on corrected source: **237 tests / 1,145 assertions passed** (disposable SQLite).
- Disposable **MySQL 9.6, REPEATABLE-READ**: all **26 invitation tests / 127 assertions passed**, including the checked-in R3 rejection/state regression. The original independent R3 reproducer separately passed **1 test / 6 assertions**: no invitee membership, invitation did not repopulate the retained personal team. Its ordinary web request redirects with validation; the checked-in JSON case asserts 422.
- **Seven current-head MySQL schedules passed:** competing owner deletions across two shared teams; demotion/deletion in both orders; new-team creation/account deletion in both orders; personal-owner deletion/invitation acceptance in both orders. Acceptance-first blocked sole-owner deletion and retained 2 members/1 owner; deletion-first prevented acceptance. These use separate processes and actual candidate actions/controllers with bounded barriers, not a load test. The temporary socket-only instance was stopped afterward; existing databases were never used.
- Frontend formatting/lint, types and build passed locally. Root-checkout build refreshed ignored assets. Required `pint --dirty --format agent` passed with no dirty PHP files; this is not a fresh full formatting audit. PHPStan and authenticated mobile deletion checks on this exact head are **independent cloud evidence**, not new local reruns.
- **Four populated browser regressions passed** against the integrated local checkout: filters/navigation/pagination/refresh/reset; canonical/OG/noindex lifecycle; Open Courtyard keyboard/focus/reduced-motion interactions; NGN monthly/yearly/sale presentation and comparison separation. Results are recorded in the delivery evidence; no historical test result substitutes for these reruns.

Evidence: `/tmp/seespace-m3-pricing-corrected/evidence/`. No application schema migration ran against the normal project database; only disposable test schemas were used. No dependencies, credentials or security settings were changed. The underlying BRS and approved decisions are unchanged.

**Remaining gates:** M3 acceptance and full AT001/AT003; publisher identity, unavailable historical details and asset-level simultaneous marketing; shared-personal-team recovery/dedicated transfer; account/publisher retention, audit/moderation/media/operations; full accessibility, performance and launch readiness. Retained personal teams and publisher/assets/revisions after account deletion are not assigned a new retention policy. Seven MySQL probes are bounded evidence, not proof of every invitation/closure/issuer-removal/FK/deadlock schedule, PostgreSQL behavior or deployed isolation. Prior cloud statements that MySQL was unavailable remain true for that executor; current local probes above supersede the earlier lack of current-head engine evidence only within their tested scope.

Earlier checkpoints below are historical and are superseded by this current integration status.

## Historical cloud R3 invitation ownership correction · 12 November 2026

Independent review rejected `1fde324d1a792846c7dee46250779b6d250563cc` for a surviving former-admin invitation that could repopulate an ownerless personal team. Application correction `76a45c6bce19b175379b10bffe152c4507a001d4` now requires surviving ownership and current issuer permission under the team lock for acceptance; creation also locks and reauthorizes. No automatic cleanup/closure or retention/transfer policy was added. Personal-only deletion and all prior pricing/UI behavior are preserved.

Current reruns: **192 focused / 942 assertions; 237 full / 1,145 assertions; four populated browser regressions**, Pint/PHPStan/frontend/types/build passed. Exact R3 safety test failed before the fix and passes afterward. No cloud MySQL race rerun; prior independent MySQL results belong to the rejected candidate. [Current correction report and residual gaps](SeeSpace-M3-Pricing-Account-Review-2026-11-12.md). Final private manifest identifies the documentation-inclusive head. **Await independent re-review before integration; M3 and broader lifecycle gates remain open.** Earlier checkpoints below are historical.

## Pricing and account-deletion implementation candidate · 12 November 2026

The sole cloud writer implemented the approved NGN-only sale-total/month/year rules and an atomic shared-team sole-owner account-deletion guard from frozen integrated base `56362c9936d37e8deb958c11409f63252118af8b`. Application commits: `fb13b250fb536e4d13be3698e1d0483a0404f25e` and `7a8e94be861fda5e3255c43cc459f74dd8f9efa3`; final private manifest records the documentation-inclusive head. [Current report, lock protocol, evidence and limits](SeeSpace-M3-Pricing-Account-Review-2026-11-12.md).

Actual reruns: **107 focused tests / 448 assertions; 226 full tests / 1,059 assertions; 4 populated browser regressions**; Pint, PHPStan, frontend formatting/lint, TypeScript and build passed. No new migrations/dependencies. Personal-only deletion remains supported; shared personal-team sole owners are blocked. Account deletion never closes teams automatically. Existing explicit shared-team closure is preserved; no owner-transfer endpoint exists. Production-engine races and broader account/publisher retention remain unproven/open.

**Current gate: independent review before local integration.** D03 pricing is implemented in this candidate; M3 acceptance, publisher identity, unavailable history, asset uniqueness, full lifecycle/audit/media and launch gates remain separate. No public push/PR, merge, deployment, production data or credentials/settings change. The preparation and earlier checkpoints below are historical.

### Historical preparation checkpoint: approved pricing/ownership rules; private cloud handoff

Aminu selected **A / Open Courtyard on 12 November 2026** and authorized the next frontend-only prototype stage. Its spacious, photography-led identity is the selected visual direction. This selection does not settle D01–D12. M2 is implemented and locally validated on `feat/open-courtyard-prototype`, based on `0109882c7895ad9e46f6e10bad6e9a0aa7168f71`. Public draft PR #1 remains the separately authorized M1 documentation/design delivery. No broader M2 publication, merge or deployment is authorized. **Aminu accepted the six-refinement M2 prototype on 12 November 2026: “i love it, please proceed”. Accepted implementation: `24395a5af8f299ad23866f6ac29d1cd6b06aa64b`. The next milestone is M3; its schema, authority and privacy gates remain in force.**

On 12 November Aminu requested all six discovery refinements: emerald/sage and house/land gradients, responsive cards/quick actions, photo peek, coordinated illustrative map/list, a condensing sticky search, and editorial fictional neighbourhood discovery. They are implemented and locally checked at 360/768/1440 in the accepted M2 prototype. M3 readiness may proceed; consequential product/policy decisions are not thereby settled. Publishing remains out of scope.

## Approved pricing and account-deletion gate · 12 November 2026

**Source:** Aminu explicitly confirmed the presented defaults with a thumbs-up and **“yes”**, relayed by coordinator thread `01a1a77a-6f67-7714-98c1-610ab2606021` on **12 November 2026**.

- **D03 approved:** NGN only; sale prices are totals; rent per month or year.
- **Account-deletion rule approved:** a sole team owner must transfer ownership or close the team before account deletion.

These are approvals to implement the stated rules, not evidence they are implemented. The frozen source still has empty currency/rental-period allowlists and the existing account-deletion gap. No pricing conversion, payment, fee/deposit defaults, destructive team-closure semantics, automatic team deletion, publisher identity, asset-level exclusivity or unavailable-history policy was approved. Preserve personal-team behavior; the handoff explicitly records the personal-team and concurrency cases for review rather than silently choosing a new lifecycle.

The existing cloud task **SeeSpace M3 baseline and contracts** (`6af5a6ed-0d70-8191-b0d0-b7ebc45e5010`) is the sole next backend/test writer. Local preparation changes documentation only, starting from integrated head `6d59d52f28984fe0b7a3d02201c55595140ca7bf`; the package manifest identifies the resulting frozen documentation-inclusive head. Local shared-file writes pause after this handoff. Cloud must import this exact source, preserve Open Courtyard and the corrected public-filter/head behavior, and return a private candidate for independent local review before any integration. No public push, PR, merge or deployment.

[Bounded implementation handoff, paths and regression expectations](SeeSpace-M3-Readiness-2026-11-12.md#pricing-and-account-deletion-cloud-handoff--12-november-2026).

### Historical local M3 integration checkpoint · 12 November 2026

Aminu replied **“yes please”** to **“May I integrate the reviewed foundation with Open Courtyard in the local project and commit the result? This won’t push, merge or deploy it.”** Source: coordinator thread `01a1a77a-6f67-7714-98c1-610ab2606021`, 12 November 2026. This authorizes local integration and a local commit only; it neither accepts M3 nor approves pending policies.

The independently re-reviewed corrected foundation is `3dc0f5e6467b4137812df9f9df89798c1f082daa`. The cloud author is idle; one local writer owns `feat/m3-open-courtyard-integration`. Original prototype/fix and both review branches are preserved. The historical cloud handoff freeze below is superseded for this authorized sequential integration.

Public discovery/detail/error pages now use Open Courtyard spacing, emerald/sage surfaces, category gradients, persistent keyboard/touch actions, a compact sticky results toolbar preserving the same search form, and area discovery derived only from public results on the current page. Media remains unavailable; no photo peek/zoom, map pins, publisher identity or neighbourhood claims are fabricated. Development-only sample prototype files remain unchanged. Public fields, policies, backend, configuration, schema and corrected metadata/filter contracts are unchanged.

Local evidence: **74 marketplace tests / 408 assertions; 194 full tests / 863 assertions; three checked-in populated browser regressions; frontend formatting/lint, Vue types and production build passed**. Independent browser checks also cover 360/768/1440 layouts, keyboard/touch copy fallback and focus return, reduced motion, 200% CSS zoom, sticky draft preservation, current canonical/OG/noindex recovery, pagination/history/reset, private sentinel exclusion and default fail-closed empty inventory. Disposable SQLite upgrade/rollback/reapply preserved a scaffold user. See the [progress ledger](SeeSpace-Progress-2026-11-12.md) for exact scope and limitations.

**M3 acceptance remains pending.** Currency/period allowlists remain empty: normal configuration exposes no inventory and cannot accept priced revisions until D03 is approved. Synthetic populated previews use isolated test overrides only. Account-deletion ownership/retention, production row-lock races, lifecycle audit/operational workflows, media eligibility and remaining AT001/AT003 evidence are not waived. No publication, merge or deployment is authorized.

### Four scoped M3 approvals · 12 November 2026

Source: Aminu’s explicit reply **“proceed”** to the four decisions presented to him, relayed by coordinator thread `01a1a77a-6f67-7714-98c1-610ab2606021` on **12 November 2026**. Approval is limited to the wording below; earlier recommendations are not blanket approvals.

| Decision     | Approved wording / scope                                                                          | Still open                                                                                                                                                                                                   |
| ------------ | ------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| D02          | Houses/land with **one active rent or sale purpose per listing**                                  | Asset-level uniqueness and simultaneous rent/sale listings on the same asset are **not decided**. Do not add a one-active-listing-per-asset constraint or assert dual-purpose permission from this approval. |
| D04          | **Approved individual publishers and explicit revocable agent mandates; no implicit team powers** | Real operator appointment, approval/evidence procedures and agency/organization expansion remain outside this decision.                                                                                      |
| D07          | **Public city/area only, with no precise address, coordinates or direct contact**                 | Public publisher display identity, enquiry reply/consent/recipient/retention rules remain open. Do not substitute private account identity or contacts.                                                      |
| D05 revision | **Last approved version stays public during edit review, with immediate withdrawal/suspension**   | Exact material-field classification, moderation SLA and unavailable historical-detail/price display remain open. This supersedes the prototype’s hide-during-review assumption for implementation.           |

Proceed with reversible foundation slices covered by those approvals: distinct asset/listing structure with explicit single listing purpose, approved-individual publisher/mandate boundaries, city/area-only public exclusions, and approved-revision publication eligibility. Keep unresolved asset-level uniqueness isolated from schema constraints/tests. At that earlier handoff, permitted currency/period values were unapproved; the later NGN/month/year approval above now supersedes that policy blocker. Implementation evidence is still required. Omit unapproved public publisher identity and do not finalize unavailable historical-detail behavior. Account-deletion lifecycle remains an open, unwaived scaffold finding. These gaps block their affected acceptance cases, not all M3 work.

Historical handoff ownership (superseded by the local checkpoint above): existing cloud task **SeeSpace M3 baseline and contracts** (`6af5a6ed-0d70-8191-b0d0-b7ebc45e5010`) is the sole M3 application/schema/backend-test writer. Local ownership is this documentation/source handoff only, followed by a pause on shared-file writes until cloud returns. No new worker is started. Shared routes, middleware, types and UI are not edited concurrently. Cloud must verify/import the frozen handoff commit; it must not infer that the saved `main` ref or its earlier candidate already includes this approval ledger. No push, PR, merge or deployment is authorized.

- [M3 readiness, proposed contracts, blockers and cloud ownership](SeeSpace-M3-Readiness-2026-11-12.md)
- [M2 prototype, walkthrough and validation evidence](../design/open-courtyard-prototype/README.md)
- [Visual review and design notes](../design/phase-1/README.md) · [Local review page](../design/phase-1/review.html)
- [Original BRS v1.1 DOCX](../SeeSpace_Business_Requirements_Specification_v1_1.docx), preserved unchanged with provenance and public-repository review recorded in the design notes.
- [Progress, evidence and decision ledger](SeeSpace-Progress-2026-11-12.md), including completed artifacts, unrun checks and remaining gates.
- Baseline for this work: clean `dev` at `e45770f3371ff4ae72222a690e3ce527922ee29b`; remote confirmed at the same commit before the scoped branch was created. Active-project inspection found this Phase 1 session and no overlapping SeeSpace writer.
- Current runtime check: `herd php --version` reports PHP **8.6.0RC5**. Use Herd's project-aware commands, not the older global CLI observation below. Installed direct packages include Laravel **13.42.0**, Inertia Laravel **3.7.0**, Fortify **1.42.0** and Wayfinder **0.1.23**. No runtime or dependencies changed.
- The current Codex catalog contains the SeeSpace project and this active design session. Cloud setup was reported validated in the assignment; this task did not rerun cloud setup or historical tests. Older catalog/setup paragraphs below describe their earlier inspection checkpoint.

| Milestone | Current status                      | Evidence / gate                                                                                                                                                               |
| --------- | ----------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| M0        | In progress                         | Source/runtime/scaffold inspection done; full authority matrix and public-prop contracts remain future baseline work                                                          |
| M1        | Selected on 12 November 2026        | Aminu chose A / Open Courtyard                                                                                                                                                |
| M2        | Accepted · 12 November 2026         | Six refinements and prototype accepted by Aminu; implementation `24395a5`                                                                                                     |
| M3        | Accepted locally · 28 November 2026 | Aminu approved the independently reviewed candidate. [Acceptance evidence](SeeSpace-Progress-2026-11-12.md#m3-independent-review-and-technical-acceptance--28-november-2026). |
| M4–M6     | Not started                         | Retain existing milestone dependencies and gates                                                                                                                              |
| M7        | Not started                         | Separate later authorization                                                                                                                                                  |

The unchanged source BRS and design brief retain historical Claude workflow wording. Codex-only work in this existing scaffold takes precedence; proposed business rules and open decisions remain proposed/open. Phase 1 visual exploration must not be counted as BRS P1 marketplace completion.

### Source of truth and conflicts

1. Aminu's latest direction: Codex-only workflow supersedes the Claude Design → Claude Code → Codex workflow in earlier documents.
2. SeeSpace Business Requirements Specification v1.1, 11 November 2026: business requirements and identifiers used below. It is a draft: most policies remain proposed, not approved.
3. SeeSpace UI/UX prototype design brief v1.1: screen IDs, F01–F07 journeys, fixture definitions and responsive criteria. Its Claude-specific instructions are superseded; its prototype assumptions are not production policy.
4. Current scaffold and AGENTS.md: implementation conventions and existing identity/team functionality must be preserved.

The previous Claude prototype is reference material, not approved production code or evidence of passing tests. Its published visual result was not inspected for this plan. Do not blindly port its HTML or assume its reported 53 screens satisfy requirements. No legacy code or personal data migration is authorized by this plan.

## Verified starting point

Read on the Mac on 12 November: AGENTS.md, composer.json, package.json, resources/js/app.ts, routes/web.php and skill directories.

- Existing Laravel/Inertia/Vue/TypeScript/Tailwind scaffold; Fortify, passkeys, Reka UI and Wayfinder dependencies. Preserve auth, settings and team flows rather than generating parallel versions.
- `app.ts` uses AppLayout by default, AuthLayout for auth, and AppLayout/SettingsLayout for settings and teams. Only Welcome currently has no layout. Public marketplace pages need an explicit public-layout rule; they must not inherit team navigation or an auth requirement.
- The dashboard is under `{current_team}` with authentication, verification and membership middleware. Team Owner/Admin/Member must not silently become landlord/agent/moderator authority.
- composer.json requires PHP `^8.6`; local CLI reports PHP `8.5.12`; AGENTS.md describes PHP 8.5. The current CI workflow now selects PHP 8.6, but local CLI still reports 8.5.12. Verify an explicitly selected compatible executable for local backend commands and PHP 8.6 in cloud setup; do not silently lower requirements or bypass platform checks.
- Refresh for orchestration: this is now a Git repository with origin `https://github.com/hussain4real/SeeSPace.git`; inspected HEAD is `a1e8b8f` (Use PHP 8.6 for CI and refresh platform lock metadata). Working tree was clean before this documentation update. This supersedes the initial no-Git observation. No remote push or CI result was verified during this refresh.
- `.ai/rules` was absent. Recheck it before future edits as required by AGENTS.md.
- These observations are static inspection, not proof the scaffold builds or that authentication works. No application tests, build, migration or UI flow was run for this plan.

### Available skills to use deliberately

- Global `impeccable` v3.9.1: primary shape/craft/critique/audit/polish workflow. Follow its context setup and PRODUCT.md/DESIGN.md discovery; do not assume the skill folder is inside the project. Use its design approval checkpoint.
- Global `frontend-design`: visual direction, typography, composition and critique; complement Impeccable rather than running conflicting design systems.
- Global `modern-web-guidance`, `typescript-best-practices`: implementation quality.
- Project `.agents/skills/inertia-vue-development`, `tailwindcss-development`, `wayfinder-development`, `fortify-development`, `laravel-best-practices`, `testing-best-practices`, `infer-conventions`: activate by area under AGENTS.md.
- Use available Playwright/browser tooling for screenshots and journeys; verify tooling actually runs before promising browser coverage. Skill presence is not proof browser dependencies work. Do not install dependencies without approval.

## Delivery map

| Milestone | Outcome                                            | Depends on                   | Gate                                    |
| --------- | -------------------------------------------------- | ---------------------------- | --------------------------------------- |
| M0        | Reliable baseline, decisions and contracts         | Source inspection            | Environment and scope recorded          |
| M1        | Approved visual direction and design system        | M0 discovery                 | Aminu selects direction                 |
| M2        | Complete responsive UI prototype                   | M1 approval                  | Aminu approves F01–F07; no logic yet    |
| M3        | Secure marketplace foundation and public discovery | M2; schema/privacy decisions | P0 controls and guest journeys pass     |
| M4        | Publisher, media and moderation vertical slices    | M3                           | Lifecycle and isolation tests pass      |
| M5        | Enquiries, operations and measurement              | M4                           | Durable delivery and privacy tests pass |
| M6        | Hardening and launch-readiness evidence            | M3–M5                        | AT001–AT006, product/ops acceptance     |
| M7        | Private property management                        | Separate approval after P1   | P2 decisions and private-data tests     |

These are dependency milestones, not dates or claims of completion. Avoid a calendar estimate until the baseline runs and design/policy decisions are settled. M3–M6 together deliver BRS P1; BRS P0 is a security prerequisite, not the same as this plan's visual-design stage.

## M0: Establish the baseline and resolve only blocking choices

**Tasks**

- Read AGENTS.md and applicable .ai/rules if present; inventory routes, middleware, shared Inertia props, models, migrations, auth/team tests, components and CSS tokens. Record what exists versus what must be added.
- Record actual installed package versions from lockfiles/package inspection, commands and runtime constraints. Resolve the PHP mismatch through an explicit approved environment decision. Do not run setup against an unknown database: its script includes migrations.
- Preserve a recoverable source baseline. Check unrelated user changes before any edits; establish version control with explicit authorization if needed.
- Create an approved screen-to-requirement map, authorization matrix and draft public page-prop contract. Separate public display identity/location from account records and private authority evidence.
- Record D01–D12 below and assign owners. Nonblocking aesthetic choices can proceed; schema, disclosure and lifecycle choices cannot be silently finalized.
  **Acceptance:** baseline report names actual versions, tests available, what ran/failed/was blocked, existing auth/team behavior to protect, and affected files. No assertion that P0 is complete from inspection alone.

## M1: Design direction before page production

**Tasks**

- Use Impeccable shape/craft and the existing brief. Produce two genuinely distinct but credible directions for home, results and listing detail, including mobile. Recommend one with reasons relevant to property discovery.
- Use fictional Nigeria-first fixtures and representative imagery with rights/provenance. No invented testimonials, verification, scarcity, counts or real contact data.
- Define semantic tokens, type scale, spacing, image ratios, focus and status treatment. Warm surfaces/deep green in the earlier brief are a proposed direction, not immutable branding.
- Agree public, publisher and operations shells; preserve existing security/settings/team pages and identify any purely visual integration required.
  **Acceptance:** Aminu approves a named direction with desktop/mobile references and token decisions. Stop here for approval; do not bulk-build all pages first.

## M2: Complete UI-only prototype in the real stack

**Tasks**

- Implement reusable Vue components: purpose selector, price display, listing cards, filter controls/sheet, gallery, uploader presentation, stepper, status, enquiry form, alerts and confirmations. Reuse existing primitives.
- Public P01–P06: home, results, house/land rent/sale details, enquiry and report, unavailable/not-found. Preserve filters through pagination, Back and shareable URLs. Sale has no rent suffix; land has no bedrooms.
- A01–A02 and L01–L05: integrate existing auth, onboarding states, listing tabs, five-step editor, draft preview, review feedback, revision/availability and private enquiry inbox.
- O01–O04: review queue/detail, reports/suspension, publisher administration and delivery failures; include decision history. Explicitly model stale decisions.
- Add local fixture adapters and a clearly marked development-only scenario index/reset. Do not introduce production privileges, real email, database writes or live services to simulate flows. Do not replace working auth with pretend auth.
- Cover loading, empty, busy, success, validation, offline/retry, 403/404, revoked delegation, expired session, stale edit, failed photo, duplicate click and notification failure. Safe unsaved input must not enter URLs or inappropriate persistent browser storage.
  **Acceptance:** F01–F07 demonstrable at 360/768/1440 widths; keyboard, focus return, Escape, gallery controls, upload reorder alternatives, reduced motion and 200% zoom reviewed. No unintended overflow. Capture screenshots and record browser/console errors. Run frontend checks/build if runtime permits; report unrun checks. Aminu approves the flows before M3. P2 concepts are optional separate references, never launch navigation.

## M3: Secure domain foundation and public portal

**Requirements:** AC001–AC004, DR001–DR004, SP001–SP004, FR001–FR006.
**Tasks**

- Finalize identity/team/publisher/mandate boundary without reinterpreting existing team roles. Use server policies on each object action and scoped queries; revoked authority must stop subsequent requests.
- Model asset separately from listing, explicit rent/sale purpose, currency/fixed-precision amount, rent period, controlled category and size units. Choose simultaneous rent/sale behavior before schema freeze.
- Design listing revisions and public representation, including publication eligibility and safe media URLs. Public DTO/resource allowlist must not serialize nested accounts, tenants, contacts or authority evidence. Test shared Inertia props and errors too.
- Wire approved public UI to persisted listing summaries/details; implement URL filters, deterministic pagination/sort, compatible price comparisons, safe direct links, canonical/meta and sitemap eligibility.
- Add factories for contrasting records and distinctive private values to detect disclosure. Use isolated test data only. No legacy production import.
  **Acceptance:** AT001 and public parts of AT003 pass. Guests browse without login; guessed private IDs are safe; response-level leakage tests cover HTML/JSON/Inertia/metadata/media. Clean schema setup and applicable upgrade path are tested on disposable data. Existing identity/team tests remain passing. Cache invalidation design supports the 60-second availability requirement.

## M4: Publish safely, moderate exact revisions

**Requirements:** FR007–FR012, BR001–BR003, BR005–BR007, SP002–SP003.
**Tasks**

- Implement publisher onboarding/approval and delegation under approved D04; persist own drafts with field errors and explicit revision/version control.
- Enforce Draft → Pending → Published; rejection → Draft with feedback; Published → Withdrawn/Rented/Sold or moderator Suspended. Restore requires review. Rent/sale completion actions must match purpose.
- Only approve the exact reviewed revision. Concurrent edit/save/moderation must return a conflict, never publish unseen content or overwrite a newer state.
- Implement approved material-edit policy, audit actor/revision/time/reason, public-cache/search/sitemap invalidation, and safe unavailable direct links.
- Media: decoded type/size validation, stable object keys, authorization, EXIF stripping, staging/quarantine until eligible, ordering/captions/cover; deletion by stored key, not current month. Recheck serving and stale cache behavior after withdrawal/suspension.
- Abuse reports private to authorized operators, safe deduplication, reasons for suspension and restoration review.
  **Acceptance:** AT002–AT004; cross-publisher/forged owner/revoked-agent/guest mutation matrix and file spoof/path/oversize cases pass. Previous-month image deletion works. Pending/rejected evidence never becomes publicly retrievable. Stale moderator approval fails without side effects. Removal from all public entry points measured within 60 seconds.

## M5: Enquiries and operational completeness

**Requirements:** FR013–FR017, SP005–SP007.
**Tasks**

- Save an enquiry once using a server-enforced retry/idempotency strategy; snapshot the authorized recipient scope safely. Collect only approved reply information and disclose recipient/purpose.
- Queue minimal notifications with retries and terminal-failure visibility. Notification retries must not recreate enquiries. Receipt means saved, not delivered, reserved or agreed.
- Private inbox authorization, report handling, publisher status, taxonomy and operational audit. Disable/revocation must affect access immediately under policy.
- Validation/throttling and accessible retry; synthetic provider-outage and duplicate-delivery tests. Only use fake mail/provider adapters until live integration is separately authorized.
- Privacy-reviewed analytics for search/result/detail/enquiry/delivery, excluding raw messages/contacts and separating test traffic. Record retention and incident procedures.
  **Acceptance:** AT005 passes including outage, duplicate click and unauthorized recipient cases. Operator sees delivery failure distinct from missing enquiry. Analytics contain no private sentinel values. Product decides whether publisher replies happen outside platform; no fabricated send-reply capability.

## M6: Hardening and release readiness, not automatic deployment

**Tasks**

- Re-run AT001–AT006 against a pinned candidate and clean environment; test identity/team regressions, policies, migrations, media, queues and lifecycle end-to-end.
- Run project checks: `npm run check`, `npm run types:check`, `npm run build`; PHP checks/test scripts after runtime resolution, including applicable `composer ci:check`. Read script side effects first; PHP edits require AGENTS.md Pint workflow. Report targeted and aggregate results separately.
- Automated accessibility plus manual keyboard, screen-reader, contrast and zoom on core journeys. Audit public data in all delivery surfaces, not just pixels.
- Validate approved NFR targets on declared hardware/workload: proposed 10,000 listings/50 concurrent browsers, p95 <1s/errors <1%, LCP ≤2.5s/CLS ≤0.1. Treat targets as proposed until D11 approval.
- Prepare backup/restore, rollback, health/queue/storage alerts, moderation/support runbooks, inventory/image-rights review and privacy/legal copy. Rehearse destructive operations only in an authorized disposable environment.
  **Acceptance:** acceptance matrix links each requirement to evidence, commit, test/environment and residual defect. Product and operations sign off. No unresolved launch-blocking security/privacy/data-integrity issues. Deployment, DNS, real credentials, external providers and live-data operations need their own authorization; launch readiness is not a deployed service.

## M7 and later: Explicitly out of marketplace delivery

P2 requires separate scope: FR018 tenant records; FR019 leases/documents; FR020 manual rent obligations/payments/reversals; FR021 reconciled scoped reports/exports; FR022 units/occupancy. Decide D12 before implementation. Preserve private portfolio boundaries and public-data leakage tests. Manual tracking does not move money. Maintenance appears in the design brief but has no standalone BRS FR018–FR022 requirement: scope it explicitly rather than treating the mockup as approval.
P3 FR023: maps, favorites, saved searches, viewing scheduling, verification, collection/payout, e-signature, subscriptions and commercial integrations. No placeholder teasers, dormant paid buttons or provider selection in P1. Each needs business case, policies, data-sharing and separate authorization.

## Decision ledger: recommendations are not approvals

| Decision     | Proposed approach / unresolved detail                                                                                                                                                                          | Must resolve before                                                                                                                      |
| ------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------- |
| D01          | Nigeria confirmed; cities, operator, language and legal disclosures open                                                                                                                                       | Real content/launch                                                                                                                      |
| D02          | **Approved 12 Nov:** houses/land, one active rent or sale purpose **per listing**. **Approved 13 Nov:** separate rent and sale listings on the same property; shared availability transitions remain open      | Asset-level constraints and affected tests                                                                                               |
| D03          | **Approved 12 Nov:** NGN only; sale total; rent per month or year. Fees/deposits remain unapproved.                                                                                                            | Implemented and locally validated in bounded candidate; fees/deposits and broader acceptance remain open                                 |
| D04          | **Approved 12 Nov:** individual publishers, explicit revocable agent mandates, no implicit team powers. Approval operations/real operator appointment and agency expansion remain open                         | Implement approved authority boundary; defer remaining operational choices                                                               |
| D05          | Review first publication/material edits; define material fields, operators and SLAs                                                                                                                            | Lifecycle implementation                                                                                                                 |
| D05 revision | **Approved 12 Nov:** last approved version stays public during edit review; immediate withdrawal/suspension. Supersedes the earlier prototype assumption                                                       | Implement approved revision eligibility; **Approved 13 Nov:** generic unavailable page without old price/contact; retention remains open |
| D06          | No property-verification badge in P1                                                                                                                                                                           | Public copy                                                                                                                              |
| D07          | **Approved 12 Nov:** city/area only; no precise address, coordinates or direct contact. **Approved 13 Nov:** approved publisher display name; approval authority and enquiry/reply/retention rules remain open | Public identity disclosure and M5 enquiry policy                                                                                         |
| D08–D09      | No checkout/collection/contracts; commercial policy remains open                                                                                                                                               | Any financial feature                                                                                                                    |
| D10          | Retention, erasure, support ownership and reporter/enquiry access                                                                                                                                              | Production data                                                                                                                          |
| D11          | Photo limits 20/10MB and NFR targets proposed; staffing/budget/provider choices open                                                                                                                           | Upload rules/launch                                                                                                                      |
| D12          | Private management, units, ledger and occupancy rules                                                                                                                                                          | P2                                                                                                                                       |

Also resolve pending-submission withdrawal, internal retention/erasure (public unavailable pages show no old price/contact), staff MFA policy and notification/rate limits. Record owner, decision, date and affected requirement/test. Continue independent design work while blocking only affected implementation.

## Progress tracking and completion template

For every milestone keep: task ID; BRS IDs; files changed; dependency; acceptance evidence; status (not started/in progress/blocked/accepted); blocker/owner. Use small reviewable vertical slices rather than one giant generation request.
At handoff report: what changed; exact candidate/baseline; checks actually run and results; checks not run and why; screenshots where relevant; unresolved decisions; next permitted milestone. Never label a mock, screenshot, CI report or source-only inspection as production validation.

## Orchestrated sessions: local design, cloud engineering, one integration owner

Aminu owns product/design decisions. The dot coordinates assignments, dependencies, evidence and handoffs. Session names below are candidates, not sessions already created. Start with one implementation worker and one independent read-only reviewer; add parallel writers only when file ownership and data contracts are stable.

### Recommended session placement

| Milestone       | Lead session candidate                                                      | Supporting session and boundary                                                                                             | Required handoff/gate                                                          |
| --------------- | --------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------ |
| M0 baseline     | **Local: SeeSpace foundation coordinator**                                  | Cloud environment preparation only after setup authorization; read-only contract review may run independently               | Verified baseline, runtime, source commit, skill availability, decisions       |
| M1 direction    | **Local: SeeSpace design studio**                                           | Cloud read-only UX/requirements critique using supplied screenshots/specs, not assumed access to the Mac browser            | Aminu chooses direction before page production                                 |
| M2 UI prototype | **Local: SeeSpace frontend studio**, continuing M1                          | Independent reviewer can audit contracts/copy; browser validation stays local unless cloud browser tooling is verified      | Approved F01–F07, tokens/components, screenshots, safe DTO contracts           |
| M3 foundation   | **Cloud: SeeSpace domain and public portal**                                | Local coordinator integrates UI against agreed contracts; no simultaneous edits to shared routes/types/layouts              | M2 approval and D02/D04/D07; P0 negative tests and public discovery evidence   |
| M4 lifecycle    | **Cloud: SeeSpace publishing and moderation**                               | Separate cloud read-only security/concurrency reviewer; local visual validation of editor/operations                        | M3 integrated baseline, D05 revision policy, immutable reviewed-revision tests |
| M5 enquiries    | **Cloud: SeeSpace enquiries and operations**                                | Local coordinator handles final UI integration after contracts; cloud independent delivery/privacy review                   | M4 baseline, recipient/retention decisions, durable retry evidence             |
| M6 acceptance   | **Cloud: SeeSpace verification** plus **Local: SeeSpace acceptance studio** | Cloud clean setup/backend/aggregate checks; local real-browser/accessibility/visual acceptance; independent security review | Same candidate commit, AT001–AT006, no unresolved launch blockers              |
| M7 later        | **Cloud: SeeSpace management planning**, only after separate scope approval | Local design exploration after product decisions                                                                            | D12 and separate implementation authorization                                  |

Cloud is recommended for reproducible backend/tests and work while the Mac is asleep, not because it automatically has better tools. Local is preferred for the installed design skills, current scaffold and visual feedback. If cloud setup is not ready, continue permitted local planning/design; do not block everything or claim cloud execution occurred. If the Mac is offline, cloud review can continue on its verified snapshot; local visual acceptance waits.

### Coordination contract

1. The coordinator records the current accepted commit, milestone, active session, owned files, dependencies, tests and blockers. Reuse the phase session rather than starting overlapping work.
2. Each worker receives the BRS/design brief, approved decisions, exact base commit/branch, scope and acceptance criteria. Cloud paths are discovered in that environment; never assume the Mac path exists there. Local-only uncommitted files, global skills and browser sessions do not transfer automatically.
3. Give each writer an isolated branch/worktree/workspace. One writer owns shared schema/migrations, policies, route definitions, global types and design tokens at a time. Freeze/review public DTO contracts before parallel work. Independent reviewers do not edit the author's workspace.
4. Default sequence is M0 → M1 approval → M2 approval → M3 → M4 → M5 → M6. Read-only reviews, test-plan drafting and copy audits may overlap; competing implementation of the same feature may not. M5 can be split only after stable lifecycle and recipient contracts exist.
5. Worker handoff includes diff/commit, changed files, requirement coverage, executed checks, unrun limits and screenshots where relevant. Coordinator reviews the delta, integrates only under authorization, then reruns affected and aggregate checks against the combined candidate. Passing isolated branches does not prove the integrated app passes.
6. Never switch/rebase a working checkout another session is using. Preserve user edits; stop conflicting writes and reconcile them. Use authorized Git commits/patch artifacts to move work, not credential copying. Push/PR creation, merging and deployment remain separately scoped actions; this document update authorizes none.
7. Product gates remain human decisions: visual direction, full UI flow acceptance, consequential policy and production release. Ordinary coding choices inside an authorized milestone are delegated; do not ask Aminu to manage every worker.

### What setup is needed, and what is optional?

- **GitHub repository:** versioned source, already configured as `hussain4real/SeeSPace`. This is not a Codex project or a runnable cloud environment. Recheck cloud GitHub access and selected branch/commit before starting a worker; a local remote URL alone proves neither.
- **Codex desktop project:** an app entry organizing chats around the local folder. The current project catalog has no SeeSpace entry. Adding the existing folder is recommended for organization, not required to create the repository or for the dot to inspect that folder. Do not create a duplicate repository.
- **Cloud environment:** reusable runtime/repository/tool setup. The catalog has a runnable default environment and other named environments, but no SeeSpace-specific environment. A cloud task can start with the default and access a permitted repository; a dedicated SeeSpace environment is recommended for repeatable PHP/frontend checks, not a prerequisite to local design.
- **Session/task:** one work conversation using a selected environment. Aminu does not need to start one manually for every phase; the dot can coordinate authorized tasks once access/setup is ready. Creating an app project alone does not install dependencies or transfer source.

Recommended one-time user setup: optionally add `/Users/amisha/www/seeSpace` as a local Codex project; before cloud implementation, use **Settings → Codex Cloud → Environments → Create environment**, select the existing SeeSpace repository, request compatible PHP 8.6 and the lockfile-compatible Node/toolchain, isolated test database, fake mail/queue/storage and frontend/browser test tools where supported. Review the setup report and publish only when checks work. The dot can prepare and guide this setup when authorized; there is no need for the user to hand-start a cloud coding session now. Supply GitHub access only if the picker actually requests it. Do not add production credentials or data.

Carry repository skills into cloud through the checked-out source if tracked; verify them there. Global Mac Impeccable/frontend-design/modern-web-guidance/TypeScript skills were found locally, not in a verified cloud installation. Keep M1/M2 local or explicitly authorize a supported skill installation/transfer; never promise automatic inheritance. The updated plan/prompts remain local edits until an authorized commit/push or file handoff makes them available to cloud workers.

Verification at this update: Mac and dot cloud computer listed connected; project and saved-cloud catalogs read; SeeSpace Git origin/HEAD/status, PHP CLI/requirement/CI workflow and relevant skill paths inspected. No cloud workspace was launched, no dependency/runtime changed, no project created, no implementation/tests/build run and no push performed. Product setup guidance checked against [official Cloud environments documentation](https://learn.chatgpt.com/docs/environments/cloud-environments) on 12 November 2026.
