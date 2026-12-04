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
