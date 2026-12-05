# GitHub migration integration v1

Status: 4.15 feature branch candidate, not a qualified Windows release.

## Goal and boundary

One installed Local File Renamer application exposes a GitHub migration tab and its existing authenticated STDIO MCP connection. Existing file naming, sorting, duplicate handling, AI and scan settings retain their responsibilities. The independent GitHub Migrator v3 archive remains the sole owner of historical discovery, scoped Git reconstruction, independent verification, saved migration journals and publication/cutover. No conversion to Go and no second implementation of those rules. No live migration performed by integration.

## Architecture and runtime

- app/github_migration.go: pinned archive verification/import, Python worker supervision, isolated migration data, durable job discovery, cooperative pause, paged result presentation, narrow command validation.
- app/github_worker.py: typed adapter to the existing migrator application API; no direct Git writes, no local-path migration mode or arbitrary command execution. Engine jobs survive client disconnect and retain native journal/recovery state.
- app/github_routes.go: shared dispatcher behind existing loopback browser authentication and authenticated MCP bridge; archive import only via browser.
- app/ui/github.js and GitHub section in index.html: thin UI, explicit preparation, publication and separate history-confirmed source disposition.
- app/github_migration_test.go: admission, archive identity, pagination and real engine-probe tests.
- Existing application close waits for migration worker; preparation requests cooperative pause; publication is never forcibly cancelled by close. Browser or MCP disconnect does not cancel work. A process crash requires inspecting the saved native job.
- Existing local file scan job state is not reused for Git transaction state. Data live in Local File Renamer's application home under github-migrations/jobs. Private recovery clones remain local.

## Engine packaging

Exact v3 ZIP size 54,635 bytes and SHA-256 121198f92f20fb2a801f8882e6922977f05c9f552c8a9a5a704cf15018c3ba4f. The exact prior conversation-delivered ZIP is tracked at packaging/github-migrator-v3.zip (Git blob dc79feb2e9366026bb25ef5594a3e982b299d638) and included in the ordinary installer payload by default. MIGRATOR_ZIP may point to a byte-identical copy; the build verifies the SHA-256. Manual verified import is a recovery option. It is not a second installed application. The archive is verified again and copied to a private worker directory before execution; Python imports the package directly from the verified ZIP. Python 3.10+, Git and GitHub CLI are local prerequisites; official GitHub CLI browser login and Git credential setup remain separate. No token or arbitrary executable accepted from UI or MCP. No AI service or GitHub Actions used by migration itself. Python runtime and Git are not bundled in this candidate.

## MCP

The existing stable LocalFileRenamer-MCP.exe launcher remains the connection. After upgrade, restart Work and refresh tool discovery. New renamer_github_migration accepts github:{action:...}. Actions: probe, browse, prepare, status, jobs, details, inspect, pause, resume, resolve, publish, finalize. Start returns promptly; poll status and page detail lists using returned run/field/offset. For publish, show exact preview and obtain explicit user approval of selected contents, destination access and the exact digest; pass authorized:true and approval. Finalize separately requires explicit confirmation of ordinary GitHub History and supplementary access, plus source-disposition approval. Never treat an authorized preparation as approval to write. A disconnected client does not terminate the app's worker.

## Qualification gates

Run original v3 engine suite against exact archive, new Go tests including pinned archive probe, existing Local File Renamer regression suite and browser/MCP integration tests. Build using repository's required Go toolchain and official release workflow using the bundled archive; qualify real installed Windows app, authenticated private GitHub disposable migration, Work connection and pause/resume. Validate packaging includes pinned ZIP and verify exact installer identity. Actual Is-Ought preparation is a separate read-only pilot; original project-specific dependencies and History access still require confirmation. Do not merge or release before full regression and release qualification. Connector environment cannot clone the private repository or build Go 1.27.4; no claim of a qualified installer.

## Architect reassessment

Contract-relative design compared three alternatives: full Go port, standalone duplicate app and narrow worker integration. The narrow worker keeps the tested history engine and its evidence boundaries, while removing duplicate launcher/installer/Work connection. File Sorter owns UI/transport/lifecycle, Migrator owns historical identity, projection, verification and Git transaction rules. The adapter alone translates requests and results; it cannot publish on its own. Scope and interaction tests target cross-layer failure (stale result pagination, changed browse selection, unapproved remote write, invalid archive, disconnect and shutdown). No canonical research-system goal mutation or claim of native Architect execution. Existing main and release are not changed until qualification. Added six authored files with distinct responsibilities; nine existing UI/bridge/build/documentation files receive surgical integration changes. No arbitrary migration history limit introduced by display pagination.

## Local qualification evidence

- Exact v3 archive: all 45 Python tests passed.
- Isolated production Go worker, route and adapter tests: four tests passed, including real local Git transport fixtures exercising preparation, pause/resume, approval, historical-only file preservation, publication, retain-source finalization and reopening saved jobs. Transport fixtures are disposable; no user repository was migrated.
- Full application Go build and native Windows qualification remain release gates. The local environment provides Go 1.23.2, while this project requires Go 1.27.4. The integration-specific harness is not a replacement for full-project qualification.
- The production installer embeds the verified engine archive. Python 3.10+, Git and GitHub CLI remain prerequisites; no separate Migrator application installation is required.

## Combined application Architect reassessment (December 4, 2026)

Audit basis: exact PR #19 test-merge source archive `c51ba5d7ba763d79142c74c39884ff9c52bbe533`, head `ea0591ef8e321e45499a430c5deae786555ebfb1`, workflow 47446001570. The prior candidate passed the full Go build/race suite, native Windows startup and installed capability smoke checks, with 150 passing Go test identities (145 baseline, none lost). That evidence belongs to the prior candidate, not this repaired source. All 173 repository files and all 20 embedded engine entries inventoried. Parse checks: 134 Go files, 10 JavaScript files, 16 Python files (including worker), shell and YAML, 293 unique main HTML IDs, local assets and migration control references. Binary assets and archive entries inventoried; embedded archive integrity verified. This is exhaustive file inventory/static coverage, not exhaustive behavioural or line-by-line certification. The current Architect FullMath contract was applied semantically; an archived native Architect admission core is used for the bounded evidence/contract receipt, not a claim of current complete configured-runtime execution.

### Findings and repairs

- **Lifecycle replay (critical):** the v3 engine could replace COMPLETE_MOVE or SOURCE_RECONCILIATION_REQUIRED with a destination-publication state after a repeated publish. Completed copy replay could erase the history-confirmation receipt. Controller now refuses publication during source cutover/reconciliation or after completed move. Exact completed-copy retry verifies destination and returns without changing its receipt. Existing source cutover and recovery constraints remain unchanged.
- **Root notation:** a dot base was admitted but was not canonicalized before selection. Normalize both bases before persistence and path mapping. Existing schema remains 3.
- **Approval context:** preview and UI confirmation explicitly name source/destination branches and bases from the saved job, not the currently edited form. Terminal UI actions are disabled. Errors from failed actions persist during passive polling.
- **MCP output:** a fixed 100 rows could exceed the 512 KiB bridge read boundary. Use byte-aware pages, lossless JSON fragments for exceptional large values, cache compact views/detail rows per completed run, and expose oversized scalar errors as paged detail rather than erase them. This is transport paging, not a history admission cap. Fragment rows carry row_index/part/parts/json_fragment; concatenate in order and parse the original JSON value. Large path fragments are not treated as selectable path strings. Reject trailing JSON on authenticated bridge commands.
- **Qualification gap:** previous packaged smoke check invoked only renamer_capabilities. New gate extracts and runs the exact bundled engine suite; installed Windows launcher must advertise and call renamer_github_migration, verify engine/prerequisite status, run probe, and report exact engine version. Existing preservation checks retained. New UI and Go integration regressions added to existing test files. No independent duplicate subsystem or new runtime module.

### Qualification evidence

Engine v3.1 ZIP: 166,997 bytes, SHA-256 `88304cd28f7e1407ec98a19135f7126b2f9350092ce272751ee93608fd75cd0a`, Git blob `ba3ba51920b95fca946e136593e246536cda739e`. Twenty entries; deterministic stored ZIP, original v3 qualification retained as historical evidence. 47 engine tests pass (45 previous + two new), five isolated production adapter/HTTP integration tests pass with race detection (including complete-copy replay, byte-bounded pages and Unicode reconstruction), three JS tests pass. These are local Linux results. Actual integrated full-Go build (required Go 1.27.4 unavailable locally), new Windows installer/MCP probe and actual Work client/private GitHub transport/history qualification remain OPEN until exact revised source passes them. Prior scale fixture not rerun during this audit. No live research migration, no publication of new release, no canonical goal change.

### Architecture disposition

Retain modular monolith and separate Git engine authority. Native Git history semantics remain in migration engine; Go adapter owns communication, presentation and worker lifecycle; UI and MCP use same guarded service. File Sorter scan setup already rejects application-data/ancestor roots, protecting migration recovery objects. Existing installer remains single distribution authority; no second Work connection. One source archive plus its documentation is currently a pinned engine dependency; the embedded Python source is not individually visible in repository code search, so future engine changes must be audited by extracting exact archive. No broad refactor of existing Go files justified by current evidence. Legacy subsystem semantic coverage remains bounded by prior regression evidence and static review; do not claim every possible behaviour verified. Retain draft until new checks pass; official 4.14 unchanged. Remaining blockers are qualification at real Windows/GitHub/Work endpoint and genuine historical ambiguity, not artificial history capacity.


## December 5 migration lessons and acceptance contract

This section governs the next qualification, not a claim that the requirements are already implemented. Preserve the existing engine authority and local-file functionality; do not ship another standalone migrator. Candidate version 4.16 reconciles the 4.15 main architecture and feature history. Windows Store Python execution aliases are excluded from discovery. Each completed worker now retains its full local JSON receipt under github-migrations/receipts; a persistence failure leaves the worker workspace intact. These changes require fresh qualification.

### Required workflow and regression evidence

- Single installed product, no separate launcher or GUI toolkit. Qualify actual Python interpreter execution (not PATH presence), official native Git, existing Git credential reuse and real private GitHub access. Bundle a verified headless runtime or qualify a reliable installation/recovery route before release.
- Freeze source/destination commit identities and explicit current-file manifest; validate exact selected count and destination mapping. Distinguish historical-only paths from current selected files. Regression fixture: 97 current files, 16 historical paths, at least one unmerged branch, renamed files, preexisting destination files, and an ambiguous historical README. Use synthetic content, not private research.
- Offer explicit history modes: integrated native history; independently restorable archive; current content only. No silent fallback. For a user-authorized historical README exclusion, preserve current README content and record excluded historical scope; do not impose that policy silently on other jobs.
- Reuse verified backup and authentication evidence when identities remain valid; checkpoint each successful stage, resume without repetition, reconcile remote state after interruption. One preparation run proceeds automatically to a reviewable plan; one exact plan approval permits publication and automatic remote verification. Separate source deletion authorization remains mandatory. No routine manual steps or forced history confirmations without an evidence purpose.
- Audit cross-file relative links and anchors before/after relocation, including inbound links from files left behind; record broken links, ambiguous anchors, and unsupported reference formats. Changes outside selected scope need explicit approval. Never conflate byte-identical transfer with functional link preservation.
- Full destination tree comparison must prove exact additions, preserved unrelated destination blobs, expected content hashes, and remote commit identity. Report history verification by selected mode. Source remains intact until separately authorized cutover, after remote proof.
- Report machine-readable and plain-language receipt: source/destination identities, selected/moved paths, historical-only paths, exclusions, checks, remote commit, source state, and exact recovery action. Avoid credential exposure and redundant downloads. Verify receipt retrieval after restart. No publication of an unqualified release.

Remaining implementation: history mode selection and README policy in engine; manifest/backup admission refinements; full link graph audit; receipt retrieval/export and human-readable summary; actual authenticated Windows/Work regression. The prior synthetic tests and installer checks do not cover these requirements. Do not claim completion until each is tested.
