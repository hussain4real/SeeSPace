# M3 disposable recovery and bounded accessibility checkpoint

12 November 2026. Starting head: `e75a1ef73085e1b75a4ccc387c838a658a7fe192`, branch `feat/m3-approved-pricing-local`. Aminu authorized continued independent M3 acceptance work; cloud tasks are idle and local is the sole writer. This slice adds one reproducible feature-test file and tracking only. No application behavior, live database, schema, dependency, local configuration, credentials, backup provider/schedule/retention or product policy changed.

## Recovery rehearsal and actual evidence

`tests/Feature/Marketplace/SQLiteRecoveryTest.php` runs two cases on newly allocated source, backup and restored files: SQLite rollback journal (`delete`) and WAL (`wal`). The WAL case disables automatic checkpointing only on its disposable connection and confirms a nonempty WAL before backup. Runtime: Herd PHP **8.6.0RC5**, PDO SQLite **3.45.2**, Laravel **13.42.0**, Inertia Laravel **3.7.0**. SQLite remains development/test default; no production database choice was made.

The source is migrated and seeded exclusively with synthetic users, owner/member relationships, an invitation, approved publishers, an asset, a revoked mandate, approved and pending revisions, and an already-withdrawn listing. `VACUUM INTO` produces a separate consistent snapshot, rather than copying the open source file and omitting its WAL. The source remains logically unchanged by backup. SQLite documents both this snapshot behavior and the possibility of an incomplete output if interrupted; this test does not simulate power loss. [SQLite VACUUM INTO documentation](https://www.sqlite.org/lang_vacuum.html)

The test then withdraws the previously public listing **only in the synthetic source**, copies the completed backup into the separately allocated restored file, verifies its SHA256 against the backup, and opens that restored file through a separate Laravel connection. It checks:

- Exact complete rows across migration history and nine identity/team/marketplace tables, including private data that must be retained in the database but excluded from public responses.
- Enabled foreign keys, zero `foreign_key_check` violations and `integrity_check = ok`.
- Original approved-revision pointer and NGN price, pending revision staying private, the already-withdrawn listing staying unavailable, correct public home/results/detail/sitemap responses and private-value exclusion.
- Sole owner and invitation issuer preserved, revoked mandate still inactive, and the restored agent still refused by the actual asset policy.
- Restored rows equal the snapshot, the later synthetic source remains unchanged by recovery/reads, and the backup hash remains unchanged. The original Laravel default connection is restored and all allocated files/sidecars are cleaned in `finally`.

**Current results:** the new file passed **2 tests / 79 assertions**; the full suite passed **266 tests / 2,200 assertions**. Required dirty-file Pint passed, followed by rerunning the new tests and full suite. `git diff --check` passed. Evidence logs are `/tmp/seespace-m3-recovery/evidence/{recovery,full,pint}.log`. Existing owner/invitation/privacy regressions remain in the full suite. No new frontend/build/types/PHPStan or six-case populated browser run was needed for this test/docs-only change; their prior results remain historical, not reruns here.

### Repeatable, disposable-only commands

From the project root with existing locked dependencies and the current generated Vite manifest available, use the project-compatible PHP binary. The explicit environment keeps the normal database out of the test bootstrap; the test itself additionally allocates its own three database files. No dependency installation or normal migration is part of this command.

```sh
rehearsal_dir="$(mktemp -d /tmp/seespace-recovery-run.XXXXXX)"
env APP_ENV=testing APP_DEBUG=false \
  APP_KEY=base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA= \
  APP_CONFIG_CACHE="$rehearsal_dir/unused-config.php" \
  DB_CONNECTION=sqlite DB_DATABASE=:memory: DB_URL= \
  SESSION_DRIVER=array CACHE_STORE=array MAIL_MAILER=array \
  QUEUE_CONNECTION=sync BROADCAST_CONNECTION=null \
  PULSE_ENABLED=false TELESCOPE_ENABLED=false NIGHTWATCH_ENABLED=false \
  '/Users/amisha/Library/Application Support/Herd/bin/php86' \
  vendor/bin/pest tests/Feature/Marketplace/SQLiteRecoveryTest.php --compact
```

For the aggregate rerun, use the same environment and PHP command with `vendor/bin/pest --compact`. Never substitute the normal database path, run `migrate:fresh` on application data or treat these commands as an operational restore procedure. The dummy key is for this test environment only.

### What recovery does not prove

This establishes a repeatable, local, synthetic snapshot recovery slice under BRS **DR004/NFR005/AT006**, not full operational recovery acceptance. The post-backup withdrawal is deliberately absent from the restored snapshot: restoring old data can resurrect later-withdrawn inventory or later-revoked authority. An operational process must reconcile subsequent withdrawals, suspensions, ownership changes, revocations and erasure obligations before reopening access. This report neither defines that process nor approves its policy. The restored database was never served to real users.

Not tested: concurrent writers during backup, interrupted backup/corruption, disk exhaustion, host loss, off-device storage, encryption/key recovery, retention/erasure, media/object storage recovery, migration rollback of real data, legacy import, recovery time/point objectives or production-engine locks. No operational backup settings were selected. Only the files allocated by the test were deleted; the actual app database was not read, copied, migrated, seeded or restored in this slice.

## Non-mutating accessibility spot check

The actual `https://seespace.test/` and empty results page were inspected in Chrome at normal desktop size and **320 CSS pixels wide**. This uses real keyboard and DOM/accessibility observations, not a conformance scanner. The temporary viewport was reset and the audit tab closed.

Observed passes: document language `en`; one h1 and main landmark on home/results; native labelled inputs and descriptive hero alt; visible 3px focus outline; Tab starts at the visible skip link; activating it then Tab reaches the Rent radio after navigation; Right Arrow selects Buy and Tab reaches City; keyboard search reaches sale results; native advanced-filter summary opens/closes with Enter; homepage/results have no horizontal overflow at 320px. Inspected nav targets are 44×44px; homepage city/area/category/submit controls are at least 48px high. Headings follow h1/h2/h3 hierarchy in the inspected home state. These dimensions alone do not establish complete target-spacing compliance.

**Follow-up observation:** search navigation leaves focus on `BODY`; no `aria-live`, status or alert region appears on the results page. A real screen-reader journey should establish whether route/result changes are sufficiently announced, and inform an intentional focus/status change if needed. This is an unverified assistive-technology usability concern, not a claimed WCAG failure or authorization to redesign navigation. The native summary was exposed as an AX button but did not match the automation's button-role locator; its observed DOM summary was used successfully for the keyboard check, not changed in source.

Not assessed this pass: VoiceOver/other screen readers, full contrast matrix, 200–400% zoom/text spacing, physical touch, populated cards/detail accessibility, all error/auth/settings flows, reduced-motion runtime, other browsers or a full WCAG 2.2 AA audit. Prior reduced-motion browser tests remain historical. The existing APP_URL canonical origin, HMR warning and 2.6 MB hero performance follow-up are unchanged. No screenshot or actual-site data is included in Library delivery.

## Next decisions versus independent work

No new product decision blocked this slice. **Ready independent work:** investigate route/result announcements with assistive-technology evidence; test browser-history behavior after withdrawal using disposable fixtures; extend recovery failure-path evidence without selecting a provider or touching real data. These remain within acceptance work, subject to a bounded task and one writer.

| Specific future slice                              | Decision still needed and unapproved recommendation                                                                                                                                                                                                                                   |
| -------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Public publisher identity, D07/SP001               | Choose omission or a separately approved public display name. Recommend keeping identity omitted until an explicit display field/consent rule is approved; never derive it from private accounts or contacts.                                                                         |
| Unavailable historical detail, FR005/AT004         | Choose generic unavailable messaging or a retained approved summary/price. Recommend generic unavailable messaging without historical price/contact for a deliberate future decision; the current safe 404 remains interim. No new page policy is implemented.                        |
| Same-asset dual marketing, D02/DR001/BR002         | Decide whether separate rent/sale listings may coexist and how shared availability behaves. Recommend leaving the current per-listing rule unchanged while deciding; do not add asset uniqueness or infer simultaneous-marketing approval.                                            |
| Operational restore and retention, D10/DR004/SP005 | Approve recovery ownership, objectives, reconciliation and retention/erasure rules before live-data activation. Recommend a verified recovery/reconciliation gate before reopening access, with no guessed retention periods/provider/schedule. Disposable drills remain independent. |
| M4 publishing/media, D04/D05/D11/FR007–FR012/SP003 | Approve actual operator authority, review/material-field policy and upload limits before activation; 20 photos/10 MB remain proposals. This slice grants no M4 or external-service activation.                                                                                        |

Full M3 acceptance and later media/lifecycle/operations/launch gates remain open. No push, PR, merge, deployment or new cloud writer.
