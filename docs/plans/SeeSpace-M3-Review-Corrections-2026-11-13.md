# M3 public-contract review corrections

13 November 2026. Corrected cloud candidate for independent re-review. No local integration or publication.

## Identity and review inputs

Correction parent: `a2e24966b232f912e442b7d44f8c42a56fe9f011`. Original frozen integration base remains `530f3b9f95279fff2d72a2f4574334114438a0ad`. The replacement manifest records the exact new head/tree, a full bundle/net patch from the frozen base and a correction-only patch from the held candidate. Work remains isolated in `/workspace/m3-contracts`; the original/local checkout was not touched.

Read the complete independent report from Library `libfile_fde3_f-bd8314de4c788191a36cd92db918267d_df41132c386c8191b1a0cecc1c16ef11`, confirmed version 5, using supported materialization and current Library helpers. The supplied project/Laravel/Inertia/testing guidance remains applicable; absent checkout-local instruction directories were not invented or added. No dependencies, manifests, credentials or application settings changed.

This report supersedes the previous candidate's readiness claim for R4/R5/F6. All approved-name, unavailable-response, same-property rent/sale, pricing, privacy, authority, immutable revision, owner/invitation, homepage and search accessibility contracts remain unchanged except for the corrections below.

## R4 · P1 · SSR initialization

Reproduced on the held source: `npm run build:ssr` compiled successfully, then `node bootstrap/ssr/app.js` exited with `ReferenceError: window is not defined` at generated `initializeListingHistory` line 7041. A build-only result did not cover runtime initialization.

`initializeListingHistory()` now returns immediately when `window` is undefined, matching the existing browser-only initialization pattern. Browser history handlers are still installed in the browser, before Inertia starts. SSR stays enabled; no server rendering configuration was disabled or replaced.

New `tests/Browser/ssr-runtime.test.mjs` starts the actual generated `bootstrap/ssr/app.js` in a child Node process, verifies its health endpoint, and exercises Laravel's real HTTP kernel and Inertia SSR gateway. It asserts server-rendered HTML for eight initial pages: home, results, detail, unavailable, login, profile, teams and appearance; also checks the approved escaped name and neutral unavailable metadata/content. PHP enables SSR only in this disposable harness and allows outbound HTTP solely to the child's exact loopback `/render` endpoint, leaving other provider protections active. The test has startup/execution timeouts and terminates its child in `finally`.

`ssr-loopback.mjs` changes only the test child listener's transport to an ephemeral loopback port; it does not mock rendering, replace application components, alter generated code or change tracked configuration. This avoids binding the configured default listener to all interfaces or conflicting with an existing service. Actual startup and rendering passed; this is stronger evidence than compilation, but is not a deployed SSR/load test.

## R5 · P2 · Portable fixture runner

Removed the cloud-only `/workspace/` assertion. `fixture-runner.mjs` accepts an explicitly configured, trusted local PHP executable or isolation wrapper after checking an absolute path, canonical real path, regular file and executable permission. The operator supplies `SEESPACE_BROWSER_PHP`; no page, URL, fixture value or web request chooses executable code. This validation does not claim to attest that an arbitrary operator-supplied executable is trustworthy.

Execution uses `execFileSync` with `shell: false`, a fixed repository working directory, a short helper allowlist, separate literal arguments, bounded output and a timeout. Withdrawal/suspension requires a reference already in the disposable fixture manifest and an allowed state. Both Node and PHP retain the fixture-directory boundary; Node requires a canonically resolved, specially named direct child of the system temp directory, and PHP compares the canonical temp root (including macOS `/tmp` aliases). The existing exclusive seed creation and fixture existence checks remain. No unrestricted command-string or shell path was introduced.

The portability test executes cloud-style and `Users/test/Library/Application Support/Herd/bin/php86` paths, checks literal metacharacter arguments remain data, and rejects relative paths, directories/non-executable files, arbitrary helper paths, outside/nested fixture locations, unknown references and unsupported transitions. The complete unchanged browser suite also passed using the cloud PHP wrapper and a copy of that wrapper at a path containing `Library/Application Support/Herd/bin/php86`.

**Native macOS/Herd is unavailable in this cloud executor.** The second run proves executable-path/space compatibility on Linux using the existing PHP container; it is not a native Mac result. The independent reviewer should rerun the committed suite with the verified actual Herd executable and a fixture directory under the canonical temp root. No Mac filesystem or runtime was accessed or changed.

## F6 · P2 · Pre-existing URL resolver lifetime

The independent report reproduced this on both frozen base and held candidate; it is not caused by the shared-prop clearing fix. The installed Inertia response factory retains its URL resolver until reset. Public controllers install request-specific resolvers, and subsequent settings/auth requests in one application instance previously inherited them.

`HandleInertiaRequests::handle()` now calls the installed `Inertia::resolveUrlUsing()` reset API before the parent middleware initializes the current request. Public controllers can still install their sanitized URLs later in that request. Public shared props remain empty; private account/team props restore normally.

`RequestNavigationTest.php` adds ten regression cases: nine combinations of home/results/unavailable with profile/teams/appearance, exercising private → public → private HTML and Inertia URLs and props; plus guest login/register/public transitions in both directions. These passed, including query-bearing results and the neutral unavailable URL. This is reused-application-instance evidence, not a new claim of leakage or failure under fresh-request Herd, or a deployed long-lived-worker test.

## Current checks actually run

Runtime remains PHP 8.6.0RC5, SQLite 3.46.1, Node 24.22.1, Chromium 156.0.8078.79 with the existing lockfile dependencies. All PHP tests used SQLite memory or the suite's guarded disposable files. Browser/SSR fixtures were synthetic; the only newly allowed service call was the ephemeral local SSR renderer. No real inventory, accounts or database were changed.

| Check                                            | Corrected result                                                                                                    |
| ------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------- |
| New request navigation suite                     | **10 passed / 296 assertions**                                                                                      |
| Marketplace suite                                | **173 passed / 4,432 assertions**                                                                                   |
| Full PHP suite                                   | **324 passed / 5,084 assertions**, including existing migration/recovery, ownership/invitation and privacy coverage |
| `npm run build:ssr`                              | Client and SSR bundles compiled successfully                                                                        |
| Generated SSR runtime regression                 | **1 passed**, actual startup plus eight SSR-enabled Laravel initial page renders                                    |
| Portable fixture-runner regression               | **1 passed**, positive cloud/Herd-style executable paths and negative isolation/argument cases                      |
| Committed browser suite, cloud runner            | **10 passed**, zero captured JavaScript exceptions                                                                  |
| Committed browser suite, path-with-spaces runner | **10 passed**, zero captured JavaScript exceptions; Linux compatibility run, not native Herd                        |
| `npm run types:check`                            | Passed                                                                                                              |
| `vp check resources/js tests/Browser`            | Passed: 104 formatted and 104 linted files, no warnings/errors                                                      |
| `vp check --no-fmt`                              | Passed, all configured lint                                                                                         |
| Dirty and full Pint                              | Passed                                                                                                              |
| `composer types:check -- --memory-limit=512M`    | Passed, zero PHPStan errors                                                                                         |
| `git diff --check`                               | Passed                                                                                                              |
| `npm run check`                                  | Same two pre-existing historical report formatting failures; not reported as a full pass                            |

The unchanged full-format failures are `SeeSpace-M3-Acceptance-Independent-Review-2026-11-12.md` and `SeeSpace-M3-Recovery-Accessibility-2026-11-12.md`. No unrelated reformatting was performed.

Preparation failures are recorded honestly: a previously used temporary directory was rejected by the exclusive seed guard, without overwriting its database; a new dedicated fixture directory was used. Initial navigation assertions treated an HTML `UserTeam` DTO as a JSON array and were corrected to `data_get`. Initial SSR harness assertions assumed an HTML attribute order and were corrected to check the actual server-rendered root independently of order. An early SSR attempt used the wrong retained fixture directory; the final run used the new fixtures. These harness issues were corrected before the passing results above. The initial application SSR crash remains the reproduced R4 defect, fixed by the browser guard.

## Reproduction and remaining limits

Use a fresh guarded `seespace-m3-browser-*` directory directly under the canonical system temp directory. Set `SEESPACE_BROWSER_DIRECTORY` and `SEESPACE_BROWSER_PHP` to the intended disposable directory and trusted absolute PHP executable/wrapper. Run the existing seed helper once. For actual SSR, run `npm run build:ssr`, then `node --test tests/Browser/ssr-runtime.test.mjs`; its child renderer is started and stopped automatically. Run `node --test tests/Browser/fixture-runner.test.mjs` for portable runner validation. For browser journeys, start the guarded PHP server and installed Chromium/CDP on loopback and run `node --test tests/Browser/marketplace-regressions.mjs`. The final browser cases deliberately mark fixtures unavailable; seed fresh fixtures or explicitly reset only those synthetic fixtures before another run. Do not point these commands at normal application data.

No native Herd/macOS run, other-browser/BFCache matrix, deployed long-lived worker, production-engine concurrency/load, live auth browser login, accessibility certification, real moderation/media/integrations or production SSR deployment was performed. Name approver/change/revocation/history semantics, shared-asset availability propagation, broader retention/audit/team-closure/recovery and full M3 acceptance remain gated. The previously added publisher columns still require a separately authorized normal-data migration plan after review/integration; no such migration ran here.

Return the exact candidate for independent re-review. Local integration, public push/PR/merge/deployment and production/settings/credential changes remain unauthorized and were not performed.
