# Open Courtyard · M2 prototype review

12 November 2026 · **Accepted by Aminu on 12 November 2026: “i love it, please proceed”. M3 readiness may proceed; policy and publication gates remain.**

Aminu chose A / Open Courtyard on 12 November. This working frontend translates that direction into spacious warm-white pages, deep-jade actions, large natural-light photography and restrained typography. Instrument Sans is the scaffold's real typeface; raster lettering was not treated as a font specification. The mobile heading and labelled search fields are now separate, and mobile navigation has a visible Menu label.

## Open the prototype

The local preview for this review is **http://127.0.0.1:8047/design-prototype**. It uses the built app with a temporary local-only Laravel server, memory-only sessions/cache and Herd's project-aware PHP 8.6.0RC5. The URL was resolved with Boost. If that process has stopped, start it from the repository:

```sh
SESSION_DRIVER=array CACHE_STORE=array APP_URL=http://127.0.0.1:8047 herd php artisan serve --host=127.0.0.1 --port=8047 --no-reload
```

Open **Review controls** above the public header to choose a simulated role, jump to F01–F07, trigger a failure state or reset all fixtures. The application route returns 404 outside `local`/`testing`. Real sign-in and registration still use the existing auth screens; real team roles have not been mapped to marketplace roles.

Sample content lives only in component memory. Refresh resets it. Navigation URLs contain only screen, listing reference and search settings. This prototype adds no marketplace database models, migrations, persistence, external calls or delivery integration. The small PHP controller is development preview plumbing. Fixture visibility and simulated role restrictions demonstrate intended UX, **not production authorization**.

## Review coverage

| Area             | Implemented review surfaces                                                                                                                                                                                          |
| ---------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| P01–P06          | Home; URL filters/sort/pagination; house/land rent/sale details; native photo gallery; enquiry validation/receipt; reports; unavailable and safe not-found states                                                    |
| A01–A02, L01–L05 | Real auth links; sample onboarding/approval; publisher listing tabs; five-step editor; draft cache/preview; sample photo add/remove/reorder; rejection/resubmission; availability confirmation; private sample inbox |
| O01–O04          | Review queue and exact-revision decisions; feedback/history; reports; suspension/restoration through re-review; publisher access; separate notification delivery/retry                                               |
| Reusable UI      | Listing card, purpose selector, price display, editor stepper and native modal; existing shadcn-vue Button; shared fixture/state adapter; scoped public/workspace styling                                            |
| State scenarios  | Loading, empty, busy, validation, success, offline/retry, expired session, stale edit/review, photo failure, duplicate clicks, notification failure, revoked mandate, 403/404 and reset                              |

The six canonical SS101–SS106 records follow the source brief's Demo City inventory. SS107–SS110 are additional fictional records for public land/rent and pagination. Generated photography illustrates fictional properties and is reused in the sample uploader. No title, ownership, popularity or verification claims are implied.

## Walkthrough for acceptance

| Journey | Review sequence                                                                                                                         | Automated browser evidence                                                                                  |
| ------- | --------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------- |
| F01     | Rent search → detail/gallery → invalid/correct enquiry → receipt → owner inbox → failed notification retry                              | Passed at 360/768/1440; duplicate clicks created one enquiry                                                |
| F02     | Buy land → land details/gallery → enquiry                                                                                               | Land-sale formatting checked at all three widths; offline-to-success land enquiry checked separately        |
| F03     | Onboard → operator approval → new draft → photos → submit → reject → fix → resubmit → stale decision recovery → approve → public result | Passed at all three widths                                                                                  |
| F04     | Manage a live listing → cancel/confirm availability → public result removed                                                             | Rented path passed at all three widths; sold, withdrawal and pending-submission withdrawal passed at 360 px |
| F05     | Failed photo/retry, expired session with retained input, stale draft/reload, offline save/retry                                         | Passed at all three widths; no real files uploaded                                                          |
| F06     | Guest draft → safe 404; unrelated publisher → 403; revoked agent → blocked workspace; unavailable listing                               | Passed at all three widths; these are fixture demonstrations, not backend security tests                    |
| F07     | Report → operator review → suspend → public removal → restore to queue → review new revision → approve                                  | Passed at all three widths                                                                                  |

## Six-point local design iteration · 12 November 2026

Aminu requested “try them all the 6 points let's see”. Aminu subsequently accepted this six-point M2 revision on 12 November 2026. Acceptance does not authorize publication or settle product policies. No PHP, auth/team/settings code, database, dependencies, external services or generated source images changed.

| Requested change                    | Implemented behavior and review evidence                                                                                                                                                                                                                                                                                                                                                             |
| ----------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1. Living emerald / sage            | Deep emerald actions, sage surfaces and separate soft mint house / lime land gradients; illustrated by the home and results captures. Measured text contrasts: action/white 7.14:1, muted/paper 5.61:1, muted/darkest home surface 4.86:1, ink/land 9.85:1.                                                                                                                                          |
| 2. Responsive cards / quick actions | Fine-pointer hover lifts cards 4 px and gently enlarges photos. Enquire and Show on map remain visible on keyboard and touch; links retain current filters. Touch does not require hover.                                                                                                                                                                                                            |
| 3. Photo peek                       | Mouse zones, horizontal touch swipe and labelled previous/next buttons. A single-photo listing includes an explicitly labelled **detail crop of that same photo**, not a new angle. Multi-photo fixtures use their actual photo list. Native touch testing confirmed vertical page scrolling still works.                                                                                            |
| 4. Coordinated map / list           | Hover and keyboard focus highlight the matching marker/card. Explicit selection synchronizes both views, selects the correct result page, and offers focusable “Show on map” / “Show selected space in list” controls. Filtering removes invalid selections. The SVG is a labelled fictional Demo City illustration, with no geographic coordinates, location claim, device location or map service. |
| 5. Condensing search                | The hero form transitions into a compact sticky results filter on search, using the native View Transition API when available. Purpose, area, kind, budget, bedrooms, sort and page remain URL state. Cancelled filter edits are discarded. Reduced motion and unsupported browsers navigate immediately. No scroll animation loop or pinned hero obscures results.                                  |
| 6. Editorial discovery              | Three photo/gradient neighbourhood cards with sample listing counts and starting prices calculated from the fixtures. Their buttons open matching searches. All areas and descriptions are fictional; no amenities, travel times, safety or investment claims are invented.                                                                                                                          |

New reusable components are `SearchPanel`, `PhotoPeek`, `DiscoveryMap` and `NeighbourhoodDiscovery`. Existing `ListingCard` and the public sample adapter coordinate them. Motion lasts 180–240 ms, uses transforms and native transitions, and is disabled under reduced motion. Existing images are reused and non-hero imagery remains lazy-loaded; no animation/map/image dependency was added.

### Checks rerun for this iteration

- Formatting/lint and Vue types passed; production frontend build passed on Node 24.15.0 with Herd-aware PATH. The existing optional `fontaine` fallback warning remains.
- Isolated Chrome: **all six points at 360 / 768 / 1440 px**. Checked mouse photo zones, keyboard previous/next, native emulated-touch horizontal swipes and vertical scrolling, persistent quick actions, map/list selection across pagination, focus transfer/highlight retention, repeated map toggles, filtered/empty recovery and editorial search results.
- Filters: apply, three repeated edit/Escape cancellations per width, focus return, quick enquiry/Back, reload and URL state. Sticky toolbar position and keyboard controls below it were checked. No unintended horizontal overflow or duplicate IDs on checked views.
- Five rapid-search cycles (15 submit events) and ten Rent/Buy changes passed with no transition errors. Reduced motion suppresses hero morph/card lift/photo transitions. The no-View-Transition-API fallback passed at all three widths. 200% **CSS zoom** on results did not overflow.
- **F01–F07 rerun at all three widths**, including publisher/operator fixtures, interruption/retry/rejection paths and repeated submissions. Zero browser page/console errors. The six-point checks observed zero external requests and zero non-GET/HEAD requests.
- Actual desktop/tablet/mobile home, results, map selection, sticky toolbar, photo peek and neighbourhood captures were reviewed. The portable artifact contains current captures and evidence; offline validation is recorded with the delivery.
- Current evidence/scripts: `/tmp/seespace-m2-iteration/` (`six-point-results.json`, `flow-results.json`, `repeated-results.json`, browser scripts and captures). Initial M2 evidence remains separately under `/tmp/seespace-m2-review/`.

The PHP test suite, Pint and PHPStan were **not rerun for this frontend-only iteration**; their earlier results are below. Still unrun: screen-reader/axe audit, Safari/Firefox, physical touch devices, native browser-toolbar zoom, performance/load testing and CI for this local revision. Large original PNG assets remain a prototype limitation; production responsive image optimisation is still pending. The visual direction and interactions are accepted as M2. Later scoped M3 approvals are recorded in the plan; other D01–D12 details remain open.

Implementation references: [MDN native view transitions](https://developer.mozilla.org/en-US/docs/Web/API/Document/startViewTransition) and [MDN touch-action](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/touch-action).

## Initial M2 checks (earlier checkpoint)

- `npm run check`: formatting and lint passed, 98 formatted files / 85 linted files at the final component checkpoint. `npm run types:check`: passed.
- Production frontend build: passed with installed Node 24.15.0 and Herd-aware PATH. Existing optional `fontaine` fallback warning remains; no dependency or build configuration was changed. The initial global Node 22.7 build also completed but emitted an unsupported-version warning; the final build used Node 24.
- Herd PHP Pint: passed. Focused PHPStan controller analysis: passed with `--debug` (zero errors). Its first parallel attempt could not bind a sandbox socket; the optional PHPStan turbo extension also warns about PHP 8.6 RC symbols. Serial analysis completed without changing runtime/dependencies.
- Pest: **41 tests / 126 assertions passed** across the new prototype route guard, existing authentication, profile and team test files. Tests use the repository's transient SQLite `:memory:` configuration; no application database was mutated. The first prototype test run lacked a fresh Vite page manifest; it passed after the build.
- Isolated Chrome / Playwright: F01–F07 completed at **360, 768 and 1440 px**, one visible h1, no duplicate IDs or unintended horizontal overflow on checked screens, zero page/console errors in those journeys. Actual desktop, tablet and mobile screenshots were inspected.
- Keyboard skip link, native dialog forward/reverse traversal, Escape and focus return, labelled mobile menu, field labels, gallery dismissal, photo reorder buttons and reduced-motion context checked. Native dialogs may move focus to browser chrome; background page controls remain unavailable while modal.
- Additional 360 px checks passed for sold/withdrawn listings, withdrawing a pending submission, retained unsaved input across repeated internal navigation, incomplete-draft validation, reset clearing the draft cache, photo removal/keyboard reordering and two-photo gallery next/previous/Escape/focus return.
- URL filters/sort/pagination/Back/reload tested. No private enquiry text in URLs. Recovery input stayed in the open page. The additional browser run observed **zero non-GET/HEAD requests and zero external requests** during sample interactions and real-login rendering.
- **200% CSS zoom** at a 1440 px viewport: screenshot reviewed and no horizontal overflow. This is a CSS-zoom check, not a claim that native browser-toolbar zoom or assistive technology has been certified.
- Boost browser logs had only older entries; current browser error evidence comes from the isolated Chrome runs, not historical logs.

Not run: full PHP suite, full WCAG/axe audit (axe was not installed), VoiceOver/Safari/Firefox/real-device review, native browser-toolbar zoom, production performance/load tests, cloud validation or M2 CI. No historical result is presented as rerun. Generated PNGs total about 8.9 MB; responsive image optimisation and launch performance remain future work.

## Evidence and design limits

- [Desktop home](home-desktop.png) · [Mobile home](home-mobile.png)
- [Desktop results / illustrative map](results-desktop.png) · [Mobile map selection](map-mobile.png) · [Editorial discovery](editorial-desktop.png)
- [Mobile editor](editor-mobile.png) · [Desktop operations](operations-desktop.png)
- Complete local capture/check directory: `/tmp/seespace-m2-review/` (including `flow-results.json`, `accessibility-results.json` and the temporary browser scripts).
- Portable review: `SeeSpace-Open-Courtyard-M2-Review-2026-11-12.html`, Library ID `libfile_fde3_f-9229935858e48191895d221292651467_df41132c386c8191b1a0cecc1c16ef11`. The six-point iteration is saved as **version 1**, 24,664,525 bytes, preserving the same Library identity/history; local metadata was applied. All **36 captures** decoded offline in Chrome, and the review document passed 360/1440 px layout checks with no page errors. This is a screenshot/evidence review; use the local app for interaction.
- Source components: `resources/js/pages/prototype/Studio.vue` and `resources/js/components/prototype/`.
- Scoped styles: `resources/css/prototype.css`; three generated photos: `resources/js/assets/prototype/`.

Modern Web Guidance applied: **dialog**, “name every dialog with `aria-labelledby`” and native `showModal()`/Escape/focus return; **accessibility**, “Provide a label for all form controls” and semantic headings, skip links and visible focus. Native dialogs were used for new prototype overlays; existing scaffold components were retained.

## Decisions still open

The visual selection itself did not approve product policies. Aminu subsequently approved four scoped M3 decisions on 12 November 2026; see the main decision ledger. **The retained prototype still demonstrates the earlier hide-during-review behavior; this is superseded for implementation by the approved last-public-version behavior, with immediate withdrawal/suspension.** This documentation handoff does not modify the UI. Single purpose is approved **per listing**, not per asset. Currency/rental periods, public publisher identity, unavailable history, account-deletion lifecycle and other unapproved policies remain open. Draft legal content remains unfinished.

M2 is accepted at implementation `24395a5af8f299ad23866f6ac29d1cd6b06aa64b`. See the M3 readiness handoff for the next scope and blocking decisions. Publishing this broader implementation is a separate decision. No merge, deployment or marketplace backend work has been performed.
