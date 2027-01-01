# Local File Renamer 4.20

Local File Renamer is a Windows x64 application for reviewing and applying file renames, folder moves and duplicate cleanup. It offers local analysis, optional AI-assisted review, recoverable operations and a GitHub migration workspace. **Changes to files require review and approval**; scanning and migration preparation do not themselves publish or delete files.

**Start here:** [Download the latest qualified installer](https://github.com/thytabakman-jpg/Local-File-Renamer/releases/latest/download/LocalFileRenamer-Setup.exe), then see [Scan and review](#scan-and-review) for the normal workflow. Developers and AI agents can jump to [Architecture and development guide](#architecture-and-development-guide) and [AI navigation and cross-project ownership](#ai-navigation-and-cross-project-ownership). The [latest release](https://github.com/thytabakman-jpg/Local-File-Renamer/releases/latest) is authoritative for the shipped version, not the default-branch heading.

**Repository ownership:** This dedicated repository is the authoritative source, build procedure, navigation guide and release location. A source tree in `Reaserch`, an installer in a ChatGPT conversation or Library, and a local download are not independent authorities. Match the source commit, version and SHA-256 checksum before distributing a binary.

Setup installs for the current Windows user and adds a Start menu shortcut. The launcher opens the app at `http://127.0.0.1:39173/`.

## Quick navigation

**Get started and operate**
- [Scan and review](#scan-and-review) · [Review a scan](#review-a-scan) · [Apply all](#apply-all)
- [Naming and automatic changes](#naming-and-automatic-changes) · [Settings, profiles, and comparison](#settings-profiles-and-comparison)
- [Audio and video](#audio-and-video) · [Online lookups](#online-lookups) · [Local chat](#local-chat)

**Connect other tools**
- [GitHub migration](#github-migration) · [ChatGPT Work connection](#chatgpt-work-connection)
- [Optional assistant connection](#optional-assistant-connection) · [ChatGPT Desktop adapter](#chatgpt-desktop-adapter) · [ChatGPT Library Duplicate Review](#chatgpt-library-duplicate-review)

**Develop and verify**
- [Architecture and development guide](#architecture-and-development-guide) · [AI navigation and cross-project ownership](#ai-navigation-and-cross-project-ownership)
- [Local tests](#local-tests) · [Build](#build) · [Release history and qualification](#release-history-and-qualification) · [Historical implementation notes](#historical-implementation-and-release-evidence)

## Scan and review

Choose a **Scan type** and a folder using the Windows picker or by pasting its path. The default scope is all file types, including extensionless files, with subfolders included. The setup page shows when a saved profile narrows the scope. Choose **All file types** to clear profile file, path and size restrictions for this run, or **Selected file types** to choose extensions. The scanner works within the selected folder and skips links and junctions.

**Start new scan** builds a new file list. **Start fresh** also rereads files without using the assessment cache. **Resume saved scan** continues with the saved file list and scope. The inventory reports how many files it found, included and filtered out, plus folder counts. Open **Review** to inspect scan results. If the model is unavailable, new scans and resumes can use built-in analysis.

- **File Renamer** proposes filename changes. Use **Run without local AI** for deterministic inspection or download a local model for image and assisted document analysis. You can also opt into folder renames and supported metadata repairs.
- **Sorter** compares a file's evidence with folders in the scan and groups proposals by destination. It can suggest new subfolders when several files share a topic. Open **Review proposed moves** when a scan completes, then review the folder tree and select which files to move. A scan without proposals explains the effective scope or why it found no eligible destination. Apply creates approved destination folders as needed and retains the original filenames. Undo returns moved files to their source folders.
- **Duplicate Scanner** groups byte-identical files by SHA-256 and recommends cleanup for supported files with verified equivalent contents. It runs without a model and reports results without changing files.

A run can be paused, resumed, or opened from **Run history**. **Close app** saves completed work and stops the model. Windows Setup reuses an existing installation only when every packaged file is byte-identical, no extra files or directories are present, and the installation validates. Otherwise it installs into a new program directory and updates the Start menu shortcut. Older or modified installation directories are retained rather than assuming their contents are safe to delete. If a Renamer is still running, close it before opening the newly installed copy, even when both copies have the same version number. Models, profiles, assessment cache, and run history are stored separately from the program files.

In **Exact duplicates**, the app proposes a keeper per group, preferring filenames without a copy suffix and breaking ties by alphabetical path. You can change the keeper and uncheck extras. **Accept recommendations** reviews the selected groups together and sends approved extras to the Windows Recycle Bin.

**Recommended cleanup** lists copies whose complete contents match apart from a verified difference. It covers Windows line endings in UTF-8 TXT and Markdown files up to 1 MiB and fixed-width creation or modification timestamps in supported PDFs up to 16 MiB. A PDF match requires every other byte to match, including page contents, annotations and attachments. Similar filenames and matching excerpts can contribute to the count of candidates left alone. Each recommendation shows what matched, which file to keep and what to recycle. **Approve** or **Approve all** presents the exact paths before recycling. The app rechecks approved files and shows a receipt. Preview-only scans keep recycling disabled. For scans created before equivalent-duplicate analysis was available, start a new scan. When exact and equivalent copies overlap, clear the exact duplicates first to reveal the remaining cleanup recommendation.

## Review a scan

Use the top navigation for New scan, Review, History, Settings, and Local chat. In File Renamer review, select a file to see a local image or document preview and the filename and metadata comparison. PDF previews render a page at a time. DOCX and DOCM previews show a simplified, read-only layout of extracted paragraphs and headings. Macros and external document links are never executed. A file preview can be unavailable when a decoder is missing or the file cannot be read.

Selecting a row opens its details. In Proposed and Flagged, check the box beside a ready change to include it in Apply selected, or apply it from the file details. Ready files can be applied during a scan. Unchecked proposals remain available. A failed write stays available for retry. Edits, apply, and undo use the run journal, with source and destination checks to prevent overwrites. Copy bug report in Review or History gives you a preview of the report and lets you include paths when needed.

In **Flagged**, select an assessed, unapplied file and click **Recommended names** to get up to four choices from its file evidence. **Apply chosen name** applies your selected recommendation. **Move to Recycle Bin** asks you to confirm moving the selected file. **Automatically changed** shows the original name, new name and naming rule, including changes later undone. Restore recycled files through Windows.

## Apply all

In Rename Review, **Apply all proposals** covers the current filter across every page. Queue one chosen recommendation per file to apply the names together. In File Mover, apply every proposal for the selected destination or apply every pending move across destinations. Duplicate Check can apply the current exact and verified cleanup recommendations together after showing the keepers and copies. You can still approve selected copies or a single recommendation.

## Naming and automatic changes

| Type | Default filename pattern |
| --- | --- |
| Journal article | Author(s) - Year - Article Title - Journal |
| Verified arXiv preprint | Author(s) - Version Year - Article Title - arXiv ID |
| Academic book | Author(s) - Year - Book Title - Publisher |
| Other book | Author(s) - Year - Book Title |
| Course paper | Paper Title - Course Code - Version |

The classification checklist tests journal article, academic book, other book, and course paper in order. It records the evidence for a match or for continuing to the next check. With no confirmed match, the Renamer can propose a general descriptive name. Publication detection uses citation signals in the file. Course rules require positive course evidence, such as a course-code field on a cover sheet or a recognized code in a structured coursework filename. Authorship alone does not establish coursework.

A meaningful publication filename is retained when the proposed change would remove citation or descriptive details, including when fields cannot be verified. Missing citation fields appear in the report. Placeholder names may be previewed for generic source names. Automatic application requires supported fields, a lossless change, and an enabled category. Verified preprints use the article category. Automatic scans wait for PDF evidence before proposing names, including for files with code-like basenames. The correction controls can record a reviewed classification or replacement filename. Reassessment can reuse cached evidence.

Readers cover text-based PDFs, modern Office/OpenDocument files, EPUB, ZIP/TAR listings, UTF-8 text, JPEG including JFIF and JPE, PNG, GIF, BMP, TIFF, WebP, and MP3/MP4-family title tags. Windows OCR can sample rendered PDF pages with the local model. The supported metadata edits are verified title and author fields in eligible PDFs and DOCX/DOCM files. The original bytes are retained for undo.

## Settings, profiles, and comparison

**Scan settings and profiles** controls scope, naming, evidence depth, AI, resources, recovery, cache, and execution permissions. Save a named profile and activate it when needed. A paused scan resumes with its saved scope and settings. Reassessment uses current assessment settings while respecting the saved run's scope and permissions. Evidence workers prepare files concurrently when configured. Inference remains serial, and the image decoding budget is per worker. The program does not impose a hard RAM limit on llama.cpp.

The app stores bounded excerpts and resized images in its local assessment cache when caching is enabled. Rules, evidence settings, file changes, and model versions invalidate the affected reuse. The inspection and timing reports omit source excerpts and image bytes. The completion receipt lists completed, pending, skipped and failed work and counts unassessed files separately.

For a controlled comparison, enable **Record file hashes for a controlled comparison** in both scan profiles, copy the same starting files into two separate folders, and run a scan on each. **Compare scans** verifies starting relative paths and SHA-256 hashes before showing naming, classification, warning, timing and AI contribution differences.

## Audio and video

Enable **Sample audio and video locally** for a scan with local AI. Put FFmpeg on your PATH to extract up to three video frames and a short audio clip. For speech, also put **whisper-cli** from whisper.cpp on your PATH, download a compatible Whisper GGML model, and set the Windows user environment variable **LOCAL_RENAMER_WHISPER_MODEL** to that model's full path. Reopen the Renamer after configuring these tools. The installer includes the existing vision engine. FFmpeg and Whisper are separately installed.

The app samples frames near 0, 12, and 30 seconds and up to the first 25 seconds of audio. It analyzes those samples locally. A recording with an unrepresentative opening may need a human title. Missing tools or ambiguous samples appear in the assessment. Video preview shows a still frame. For an image with a species label, the local model can compare the name against visible text before proposing it. Image versions require evidence of a relationship. An unambiguous same-folder original and background-removal export get reviewable Version 1 and Version 2 suggestions.

## Online lookups

Online lookup is enabled by default and can be changed under **Scan settings → Evidence depth**. Try **Search online for history of Toronto**, **Search online for DOI 10.1073/pnas.0908374106**, or **Verify publication date for proposal 0**. Show proposals to find the number for your file, or use **Verify date** on the file’s inspection row. These commands use the app's lookup tools directly, even while the local model is busy.

The app uses Crossref for DOI and title-author matches and Open Library for ISBN editions. A confirmed year can appear in an unresolved filename proposal and the scan report with its source. When the title cannot be matched or publication years conflict, the app reports the uncertainty. Online date suggestions require review before renaming.

General queries show Wikipedia results and a browser link for wider search. Set the Windows user variable `RENAMER_BRAVE_SEARCH_KEY` and restart the Renamer to get general web results within chat through the Brave Search API. Lookups send only keywords or identifiers such as a DOI, ISBN, or publication title and author. File processing stays local.


## Local chat

Open **Local chat** to control the current scan and inspect saved runs. Commands such as **scan scope**, **scan diagnostics**, **scan status**, **show scan history**, and **show exact duplicates** run without loading a language model. Use **start fresh** to reread the selected folder or say **“Find out why it only found nine, then start a fresh preview of every file in this folder and its subfolders.”**

With a local model installed, describe the folder, scan type, filters, and results you want in plain language. Chat can choose a recent folder, compare saved runs, explain and revise proposals, and reassess flagged files. **“Make that my default”** saves the selected run's scope to the active profile. Apply and undo use a review button for the exact operation. The default chat model is Qwen3.5-4B, and Qwen2.5-VL-3B is also selectable. The app uses one model process at a time.

For an image-only run, say **“Scan every image in this folder and name each by the subject you can see.”** The app uses the selected vision model and your naming guidance.



## GitHub migration

The GitHub tab uses the pinned GitHub Migrator v3.2 candidate engine through the same Local File Renamer application and MCP bridge. Preparation is read-only, publication requires the exact reviewed plan, and source disposition is separately approved after history access is confirmed. The installer bundles the exact pinned v3.2 engine by default. Manual verified import is available for recovery. Python 3.10+, Git and GitHub CLI are prerequisites. See [GitHub migration integration](GitHub%20Migration%20Integration%20v1.md) for the workflow, architecture, MCP action contract and remaining qualification gates. The [latest qualified Windows release](https://github.com/thytabakman-jpg/Local-File-Renamer/releases/latest) is v4.20, published December 29, 2026; its release records successful source regression, packaged installation, startup, MCP and pinned BGE inference gates. Version 4.18 introduced the presentation-only GitHub migration layout refresh. Live private-repository migration and user-specific installation remain separate evidence gates. Actual private-repository migration, user-specific installation and ordinary ChatGPT integration remain separate evidence gates.

## ChatGPT Work connection

The installer keeps app versions in separate directories and installs a stable STDIO launcher at `%LOCALAPPDATA%\Programs\Local File Renamer MCP\LocalFileRenamer-MCP.exe`. In your existing Work MCP configuration, replace the old versioned command with the expanded full launcher path and remove the `--mcp` argument. The launcher supplies that argument. Start a fresh Work MCP session after switching. After later upgrades, close the old Windows app when convenient, open the new version from Start, and reconnect Work. The launcher selects the latest installed target. Setup refreshes the stable launcher if its contents change. If Windows prevents replacement while an MCP session is running, Setup reports a warning and publishes the new target; close MCP sessions and rerun Setup to refresh the launcher. MCP initialization identifies the bridge executable. `renamer_capabilities` shows `stdio_bridge_version` and `running_app_version` separately.

- Use `renamer_start` with the operation, folder, and any profile or per-run overrides. Keep the returned job ID. The Windows app continues a scan if the MCP client disconnects. Use `renamer_status` with the job ID after completion for operation-specific counts without paths.
- Use `renamer_scan_results` for details. Filters include `proposed_moves`, `failed_moves`, `kept_locations`, `exact_duplicates`, `verified_duplicates`, and `possible_duplicates`. Set `include_names` only when the user requests paths. For subsequent pages, send the same filter and the returned `NextOffset` and `Revision`. Duplicate rows are individual members identified by group, so even large groups can be paged. Possible groups are unresolved candidates.
- To apply reviewed Move File proposals, call `renamer_apply` with the job ID, current revision, approved indices and `authorized: true`. Add `destinations` entries only for the files being redirected. For example, `[{"index":12,"destination":"Counseling Intake"}]` overrides file 12. A destination may be an existing folder inside the scan root or a folder proposed in that run. Relative paths start at the scan root. The app checks the full selection before starting, creates proposed folders during apply, and returns counts and reasons for failed file IDs.
- A completed Duplicate Check in Review mode on Windows returns `ExactBatch` with an exact-copy plan ID, revision, and counts. The default plan uses the same keepers as the Windows review. After the user explicitly approves that plan, call `renamer_apply` with the job ID, `plan_id`, original `revision`, and `authorized: true`. Retry with the same arguments after an interruption. The receipt distinguishes previously recycled, newly recycled, and remaining copies.

For a focused diagnostic scan, enable **Save local model evidence for diagnostic export** in the model settings. The app keeps the text request, JSON response when available, and engine timing for each captured attempt. Review offers an export per file, and the JSON files are also under the run's `model-evidence` directory. The export records whether an image was attached. To remove retained prompts and responses, use **Clear selected run’s model diagnostics** in Cache management. This leaves the journal, source files and timing summaries unchanged.

### Cache management

Under Settings → AI → Cache and reassessment, inspect the cache size and entry count, set a global retention period in hours (default 2160, or 90 days; 24 means one day; 0 keeps entries indefinitely), clear model assessments while retaining extracted evidence and OCR, or use **Clear Cache** to remove all cached assessments and evidence. Retention applies to disposable assessment entries and derived semantic vectors when saving retention, at startup and before a new scan. Searchable evidence, journal records and backups are retained. Cache clearing is available only while the app is idle and never removes source files, saved runs, or model downloads. Existing path-keyed cache entries migrate on a compatible read; unchanged files moved between folders retain their cache identity when the basename and filesystem identity are unchanged. Renames remain separate because the model sees the filename. All original stamp and settings checks remain in force.

### Searchable evidence in saved runs (opt-in)

In Settings → AI → Cache and reassessment, enable **Keep searchable sampled evidence in saved runs (local, opt-in)** and save the profile before starting a Rename or Sorter scan. Start fresh bypasses the disposable cache without disabling this separate opt-in. Each successfully inspected file can retain a local, versioned evidence record in that run. Records include a filesystem-derived identity, source stamp, sampled text and metadata, and the proposed assessment. No image bytes are retained in this index. The separate disposable assessment cache can be cleared without deleting these records. Use **Clear selected run's saved evidence** to remove them.

Select the saved run and enter in Local chat: `search indexed files for cognitive restructuring; anxiety; grief`. Each semicolon-separated phrase is searched independently against the current filenames and recorded sampled evidence in one pass. Results include counts and up to 30 matching files per phrase. The search uses no generative model and does not contact the internet. Missing, stale, and unreadable evidence is counted separately. Source stamps are rechecked against the current file location, including moves and renames tracked by the run journal. External moves may require a new scan. A missing phrase in sampled evidence does not establish that the full file lacks it. Duplicate scans do not produce these records. Filesystem identity is not a content hash and does not persist across copies or filesystem replacement. This is a run-scoped evidence index, not yet a global SQLite database or semantic vector search.

### Semantic folder comparison and Sorter refinement

In a completed Sorter review, select **Refine unresolved moves semantically** (or enter that exact command in Local chat). Before the scan, enable **Keep searchable sampled evidence in saved runs** and download the pinned embedding model using Local chat. Refinement shares the run-scoped evidence, vector cache and model with folder comparison. It adds reviewable proposals only for unresolved original rows and never replaces existing proposals or moves a file. It requires at least three distinct matching destination members, cosine similarity of at least 0.65 and a lead of at least 0.08 over the next ranked folder. These are conservative review heuristics, not calibrated probabilities. The run is bounded to 2,000 file entries and 500 unresolved text-bearing queries. Cancel at any time; existing proposals and undo history are retained.

### Consolidation working copy and model comparison

After a duplicate scan, enter `preview consolidation for files 0 1` in Local Chat, replacing the numbers with two available file indices from that run. The preview admits only complete, distinct UTF-8 TXT or Markdown sources up to 64 KiB each. It checks the scan hashes and current source identities, copies both sources literally (including original line endings), and verifies each source's exact UTF-8 byte span. Download the working copy and source manifest separately. The working copy is plain text and is **not** a synthesized replacement document. No source is rewritten, moved, or retired. Relative links, duplicate headings, meaning, formatting, provenance and surviving ownership require separate review before any eventual consolidation. No automatic deduplication or deletion is licensed by wording overlap. MCP `renamer_consolidation_review` returns only the manifest and relationship evidence, not document text.

Enter `compare AI models` in Local Chat to create an editable controlled experiment with deterministic analysis, Qwen3.5-4B, Qwen3.5-9B and a selective 9B second pass for unresolved 4B results. Supply representative reference answers and install the models before running. The existing controlled experiment runner uses frozen copies; no default model is changed. Compare selective-pass results on their own subset, not directly against full-run counts. MCP `renamer_model_comparison_plan` returns the same plan without executing it. MCP `renamer_reference_review` exposes the existing bounded read-only reference discovery; it now also looks for reference definitions and quoted HTML href/src. Refresh the MCP client to discover API version 8.

### Evidence arbitration and reference review

The Sorter preserves existing proposals. For unresolved rows, semantic scores are checked separately against saved lexical/model-assisted folder scores. Strong conflicting evidence defers the proposal; agreement is recorded as corroboration. The completion message explains deferrals. The provisional thresholds remain unchanged until representative validation. The packaged model test evaluates independent synthetic query documents, unrelated queries, and alternate score thresholds; it is not proof of accuracy on your files.

In Local chat, enter `check references to file N` for an assessed file index in the selected idle run. This bounded, read-only check finds possible simple relative Markdown and quoted HTML references. It considers the selected Markdown file first, then other inventoried Markdown files, with at most 500 candidates, 256 KiB per file and 16 MiB of total reads. Unreadable, oversized or otherwise inadmissible files can be skipped, including the selected file. It reports coverage and does not rewrite references or guarantee that none exist outside its supported scope.

### Read-only individual comparison

The read-only comparison uses BGE-small-en-v1.5 F16 through the existing bundled llama.cpp server. It does not itself edit proposals; the Sorter refinement uses the same evidence and scoring service. In Local chat, enter `download embedding model` to download the pinned 67.3 MB model, then select a saved run with searchable evidence and enter `compare semantic folders for file 12` (substitute the saved run's zero-based file index). No file contents are sent to the model host or any online service. The download is explicit; model bytes are verified against the pinned SHA-256.

The comparison uses up to four bounded text segments per admitted file, reuses content-keyed vectors within the selected run and batches missing vectors. It freezes a deterministic sample of up to 40 distinct members per existing direct parent folder, excludes the evaluated file's identity from every profile, deduplicates identical sampled inputs within a folder (not whole-file equivalence), and compares its text segments with representative member vectors. Folder scores average the three strongest distinct member matches (or fewer if unavailable). Scores are relative similarity signals, not calibrated probabilities or evidence of the correct destination. Missing, stale, unreadable and unsampled records are reported. Output is a ranked read-only report; it cannot create a move proposal, approve a move, alter a filename or establish duplicate equivalence. It uses the shared model slot and does not run Qwen simultaneously. Clear derived vectors separately in Settings, or clear the selected run's saved evidence and its vectors together. Repeated queries can reuse vectors without starting the model when every required input is already cached; verified model bytes are still required. The current index is run-scoped, not a global database. The vector protocol includes the bundled llama.cpp version (b12588); bump it when changing the engine or preprocessing. Custom or externally modified engine binaries are outside the certified packaging configuration. Packaged real-model inference is checked by the release workflow; controlled accuracy/performance and target-hardware testing remain separate.

## Optional assistant connection

**Allow ChatGPT to inspect and control this scan** is on when the app opens. Uncheck it to disable the connection for that session. Configure a local STDIO MCP client to launch `%LOCALAPPDATA%\Programs\Local File Renamer MCP\LocalFileRenamer-MCP.exe` using the expanded full path and no arguments. The stable launcher passes `--mcp` to the currently installed version; the Start menu shortcut is for opening the desktop app, not configuring MCP. The connection is authenticated and uses loopback. Check **renamer_capabilities** for the live app version and API. Status and aggregate reports omit filenames. Proposals and optional detailed reports contain paths.

The connection can start and pause scans, read proposed changes and reports, manage profiles and rules, correct classifications or filenames, reassess selections, apply authorised selections, and undo an identified run. Persistent MCP settings mutations (`renamer_patch_settings`, `renamer_save_profile`, `renamer_restore_profile`, and `renamer_update_rules`) require explicit user authorization and the current settings revision. MCP resume also requires the selected paused job, its current proposal revision, and explicit authorization. Read status immediately before resume. Reconnect older clients to refresh the version 7 tool schema. For `renamer_undo`, read the current job and revision from `renamer_status` and obtain explicit authorization for that revision. Older MCP clients without the revision parameter must reconnect using the updated launcher. For example, a single `renamer_start` call with a folder, `scope_mode: "selected"`, `include_extensions: [".pdf"]`, and `changes: {"execution.mode": "review"}` starts a PDF-only run without altering the active profile. Use the returned job ID with `renamer_status`. Use `renamer_get_settings` with specific field names for compact reads and `renamer_patch_settings` to save or reset an existing profile. The app and connection share validation, conflict checks, and the undo journal. The app can scan and apply changes independently.

## ChatGPT Desktop adapter

The version-independent local STDIO plugin source and compatibility instructions are in [plugins/local-file-renamer/](plugins/local-file-renamer/). The existing Windows application and stable MCP launcher retain filesystem authority. Application upgrades do not require replacing a compatible plugin package; reconnect to refresh live tool schemas when needed. Ordinary ChatGPT Desktop local execution remains an explicit account/host qualification gate, not a verified deployment claim.

## ChatGPT Library Duplicate Review

For remote ChatGPT Library maintenance, use the [offline Library Duplicate Review workflow](Documentation/Library%20Duplicate%20Review%20v1.md). It groups authorized native Library metadata by exact byte size before transferring candidates, then verifies materialized files using SHA-256 and streaming byte comparison. Budgets keep transfers bounded; only compact counts are printed. The tool is a source-checkout Python companion and is separate from the Windows Duplicate Scanner and its Recycle Bin operations. It does not authenticate to Library, select keepers, or delete records. Verify current identity, project dependencies, recovery and explicit approval using the official Library connector before disposal. Keep all inventory, receipts and staged material outside the public repository.

## Architecture and development guide

The staged updater, private ChatGPT connection and cross-repository Name pilot are governed by [Update and ChatGPT Integration](Documentation/Update%20and%20ChatGPT%20Integration.md). These development components do not enable unattended installation or a new remote connection. The official Windows release remains governed by the qualification procedure below.



### Navigation by execution path

All paths below are repository-relative.

| Workflow | Follow these files in order |
| --- | --- |
| Start or resume a scan | Browser action adapter in `app/http_actions.go` or MCP commands in `app/bridge_commands.go` → `app/scan_setup.go` (`launchScan`, `startLocked`, `resumeLocked`, `scanInventory`) → `app/scan_runner.go` (`run`); lifecycle in `app/operation_lifecycle.go` |
| Assess a file | `app/scan_runner.go` → `app/evidence_prepare.go` (`prepareEvidence`, `prefetchEvidence`) and `app/worker.go` (`inspectPrepared`, `finalizeInspectionDecision`) → extraction, classification, naming and model helpers → `app/proposal_build.go` (`recordSuggestion`) → journal persistence and transaction owners |
| Review or change a proposal | `app/ui/review.js` → HTTP/MCP adapter → `app/review_preview.go` for queries/previews; `app/flagged_review.go` for recommendations and recycling; `app/control.go` for corrections/reassessment |
| Apply or undo renames | HTTP/MCP adapter → `app/apply_all.go` for selection and revision checks or `app/control.go` for undo entry points → `app/rename_transaction.go` (`renamePlan`, `finishPending`, `undoNext`) for filesystem transactions and recovery → `app/journal.go` for durable record storage |
| Plan and apply moves | `app/move_assessment.go` for per-file assessment and proposal creation → `app/sorting.go` for destination scoring → `app/move_batch.go` for batch preflight, overrides and folder preparation → `app/rename_transaction.go` for filesystem transactions → `app/journal.go` for record storage |
| Detect and recycle duplicates | `app/scan_operations.go` (`runDuplicates`) and `app/duplicate_equivalence.go` for detection and equivalence → `app/duplicate_review.go` for comparison, approval and shared recycling (`recycleCopies`); `app/duplicate_batch.go` owns resumable exact-batch plans and delegates recycling to that same method → journal and platform recycling |
| Preview consolidation and inspect references | Local chat or MCP adapter → `app/consolidation.go` for literal source transfer and preservation checks; `app/file_references.go` for bounded reference discovery; `app/document_relationship.go` for advisory relationship evidence |
| Plan and run a model comparison | `app/test_chat.go` for controlled model variants → `app/test_plan.go` for plan validation → `app/test_runner.go` for frozen experiments → `app/test_report.go` for results |
| Read results and compare runs | `app/review_preview.go` / `app/scan_operations.go` → `app/diagnostics.go` for reports, timing and CSV → `app/completion.go` for receipts, comparisons and zero-change explanations |
| Install and connect | `internal/version/version.go` → `build-windows.sh` → `installer/main.go`, `installer/layout.go`, `installer/engine.go` → `internal/mcplaunch/`, `launcher/` → `app/main.go` and `app/bridge.go` |

The startup entry point, HTTP transport, read routes and action adapter have separate owners. Journal storage, record definitions, validation, state projection, filesystem guards and rename transactions are independently located. Move-batch preflight and destination overrides remain in `app/move_batch.go`.

### File ownership map

Use this map before changing functionality. Locate the operational owner first; keep interface adapters small and do not duplicate domain rules merely to expose another command. The Go files in `app/` share a package, so most ownership boundaries remain conventions; pure semantic folder scoring and review arbitration have a compiler-enforced dependency boundary in `internal/semantic`; pure text relationship measures live in `internal/relationship`, string-level naming transformations in `internal/naming`, and generic declared-field validation in `internal/settings`. Keep the transaction, journal and revision gates together until their dependencies can be separated without changing recovery semantics.

| Responsibility | Authoritative implementation locations |
| --- | --- |
| Application construction, lifecycle, scan orchestration and shared view | `app.go` (application state and construction), `operation_lifecycle.go` (operation state, cancellation and lifecycle), `scan_runner.go` (scan execution), `session_view.go` (view projection) |
| Scan configuration, scope, inventory and start/resume | `scan_setup.go`; `scan_operations.go` owns operation result queries and duplicate scanning |
| Evidence preparation, OCR, model assessment and final decision | `evidence_prepare.go` (preparation and prefetch), `worker.go` (inspection and final decision), `proposal_build.go` (proposal records and persistence handoff), `extract.go`, `ocr*.go`, `media*.go`, `scan_model.go`, `model.go`, `cache.go`, `online.go` |
| Classification, filename rules and document-specific naming | `classification.go`, `naming.go`, `rules.go`, `title_style.go`, `article_front_matter.go`, `image_names.go`, `versions.go`; `../internal/naming/title.go` owns pure title conversion and course-code extraction; application files retain product policy and evidence decisions |
| Apply rename selections, revision checks and locking | `apply_all.go`; correction/reassessment and undo entry points in `control.go` |
| Move assessment, destination validation and execution planning | `move_assessment.go`, `move_batch.go`, `sorting.go` |
| Duplicate assessment, equivalence and recycling approvals | `scan_operations.go`, `duplicate_equivalence.go`, `duplicate_review.go`, `duplicate_batch.go` |
| Journal validation, durable state transitions, conflict checks and recovery | `journal.go` (storage), `journal_types.go` (schema), `journal_validation.go`, `journal_projection.go`, `filesystem_guards.go`, `rename_transaction.go`, `metadata_journal.go`, `integrity.go`; metadata evidence/repair in `metadata.go` |
| Review queries and previews; diagnostics, export and completion | `review_preview.go`, `flagged_review.go`, `diagnostics.go`, `completion.go` |
| Profiles, resource settings and permissions | `settings.go`, `rules.go` own product schema, validation of cross-field and naming constraints, persistence and permission policy; `../internal/settings/fields.go` owns generic declared-field validation |
| Browser HTTP interface and presentation | `http_server.go`, `http_read_routes.go`, `http_actions.go`, `desktop.go`; `main.go` owns startup; `ui/index.html`, `ui/app.js`, `ui/settings.js` (profile and cache presentation), `ui/operations.js`, `ui/review.js`, `ui/preview.js`, `ui/chat.js`, `ui/console.js`, `ui/style.css` |
| ChatGPT Work/MCP interface | `bridge.go` (HTTP admission), `bridge_commands.go` (commands), `bridge_tools.go` (tool definitions), `bridge_mcp.go` (STDIO transport), `bridge_results.go` (queries); stable launcher in `../launcher/`, `../internal/mcplaunch/` |
| Local chat | `local_chat.go` (turn coordination), `local_chat_planning.go`, `local_chat_model.go`, `local_chat_actions.go`, `local_chat_approval.go`, `local_chat_controls.go` (settings and scan setup), `local_chat_results.go`, `local_chat_online.go` |
| Searchable saved evidence and source admission | `run_evidence.go` |
| Disposable cache and cache management | `cache.go`, `cache_management.go`; HTTP adapter in `cache_http.go`; bounded file admission in `filesystem_guards.go`; diagnostic trace ownership in `model_trace.go` |
| Embedding protocol and model verification | `embedding.go`; shared process lifecycle in `model.go` |
| Content-addressed derived vectors | `embedding_store.go`; shared local-data validation in `cache_management.go` |
| Pure folder-profile scoring | `../internal/semantic/profile.go`; `folder_profile.go` adapts the package to existing application types |
| Semantic evidence, model task admission and review refinement | `semantic_evidence.go`, `semantic_task.go`, `semantic_experiment.go`, `semantic_sort.go`; HTTP, chat and MCP adapters share the same domain operation |
| Literal consolidation preview (read-only) | `consolidation.go`; byte preservation and stale-source regression coverage in `consolidation_test.go` |
| Advisory document relationship and reference analysis | `../internal/relationship/relationship.go` owns pure wording and structure measures; `document_relationship.go` owns filename/version interpretation and review text; `file_references.go` owns bounded reference discovery; duplicate comparison in `duplicate_review.go` |
| Folder evidence arbitration | `../internal/semantic/review.go` owns the pure decision; `folder_arbitration.go` supplies application path equivalence and lexical evidence, and formats deferral summaries |
| Controlled experiments and reports | `test_plan.go`, `test_runner.go`, `test_report.go`, `test_chat.go`; model comparison regression coverage in `test_chat_test.go` |
| GitHub migration | `github_migration.go` owns worker supervision, `github_routes.go` owns typed interface admission, `github_worker.py` adapts the pinned engine, `github_link_audit.py` owns bounded link checks, `ui/github.js` owns presentation; `../packaging/github-migrator-v3.2.zip` owns migration semantics |
| Signed update staging | `../internal/update/verify.go`, `../internal/update/download.go`; staging only, no installer execution or activation. See [update and ChatGPT integration](Documentation/Update%20and%20ChatGPT%20Integration.md) (repository-root path). |
| Platform-specific implementation and Windows distribution | `platform_*.go`, `ocr_*.go`, `../installer/`, `../build-windows.sh` |

Paths in the table are relative to `app/` unless stated otherwise. Keep authorization specific to each interface, but route accepted requests through the same domain methods. MCP and local chat share the scan-specific `pauseScan` lifecycle contract without calling one another's transport handlers; the browser retains its wider general pause contract. The inspected adapters already share `correct`, `changeLocation`, `reassess`, `startSemanticSort` and `undoJobRevision` for accepted operations. Never bypass revision checks, lock ownership, root and fingerprint validation, the journal, explicit duplicate approval, or preview-only permissions. Preserve journal formats, command names, response shapes and saved-run compatibility when refactoring. Avoid changing naming policy, error recovery or filesystem effects in a purely structural commit. Prefer existing files and small coherent functions; add an abstraction only when it eliminates a demonstrated ownership or dependency problem.

Semantic evidence admission, representative sampling, vector validation and shared embedding orchestration belong to `semantic_evidence.go`. The embedding provider/cache and pure folder scorer serve both individual comparison and Sorter refinement. Only kept-location rows anchor Sorter profiles; unresolved and proposed moves do not. All new suggestions use the existing journal and review gate. Scoring is not deletion authority. Test empty and mixed-topic folders, exact-copy bias, stale evidence, cancelled batches, missing models and constrained hardware before release.

### Verification before distribution

A release is not complete when the source version changes or a commit is merged. The release owner must:

1. Verify that the source version and README agree, and reconcile the navigation and ownership maps against the current files.
2. Run the source tests and build the installer from that exact commit. The workflow performs Linux vet, tests and race checks, Windows native regressions, cross-build and ZIP checks, and isolated verification of the exact packaged Setup, installed app, MCP and pinned BGE inference; record its result, commit SHA and SHA-256 hashes. If the workflow cannot execute, run the same commands in a compatible local environment and record the evidence.
3. Install the resulting Setup on Windows x64, close any prior running app, launch the new Start menu target, and confirm `/status` and MCP `renamer_capabilities` identify the intended running and bridge versions. Perform the disposable-folder checks below, including real local inference where claimed.
4. Publish the exact verified Setup executable as `LocalFileRenamer-Setup.exe`, together with `INSTALLER-SHA256.txt` and `SOURCE-COMMIT.txt`, to the corresponding GitHub release tag. The workflow verifies the downloaded bytes and never overwrites an existing version with different source. A workflow artifact or an empty release is not the official installer. For future published changes, increment the version. The ZIP remains an internal build artifact.
5. Only after that confirmation, remove obsolete standalone copies and legacy source duplicates after checking for unique content and live references. Remove superseded downloadable releases and obsolete development branches once the replacement is verified and no unique current implementation remains. Preserve Git commit history, release verification evidence, user models, profiles, saved scans and cache data. Keep distribution links pointed at the official latest release.

Run from the repository root with the Go version pinned in `go.mod` and required modules available. On Linux (or a compatible Linux development environment), execute:

```sh
go version
go build -o /tmp/local-file-renamer ./app
go vet ./...
go test -count=1 ./...
go test -race -count=1 ./app
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o /tmp/LocalFileRenamer.exe ./app
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o /tmp/LocalFileRenamer-MCP.exe ./launcher
```

Run the race detector with a supported Go/CGO toolchain. The full Windows installer requires the separate packaging command in Build. A cross-build is not a native Windows runtime test. Record failures and skipped tests; in particular, a skipped real-model test does not establish inference compatibility.

Safety regression coverage includes `TestRecoveryAfterRenameBeforeResult`, `TestApplyPausedPreviewReopenAndResume`, `TestReadySelectionDuringScanAndRecovery`, `TestSingleRenameCanRetryAfterDestinationConflict`, `TestUndoEarlyMetadataAfterLaterFolderRename`, `TestSortBoundedPreviewAndUndo`, `TestFileMoverReviewsAndAppliesInsideSelectedFolder`, `TestDuplicateCheckStaysReadOnlyAndSavesResults`, `TestDuplicateBatchPreflightsEveryGroupAndRecordsPartialResults`, `Test36ApplyAllAcrossReviewPagesAndRejectStaleCount`, and `Test36ApplyChosenNamesValidatesEveryFileBeforeEditing`. These are existing tests, not a statement that the current commit has passed them.

Before using a new Windows executable on real files, exercise a disposable folder: preview without changes, reject stale approvals and collisions, apply selected renames/moves, pause and resume a run, close and reopen, undo, and verify file contents against starting hashes. Test duplicate recycling only on disposable duplicates, including keeper preservation and native Windows Recycle Bin behaviour. Check the MCP connection, its authorization and the installed launcher against the live app. Treat failed or unexecuted gates as outstanding. The preservation job also exercises profile switching and saving in a headless Chrome browser. Repository administrators must require the build, native Windows, packaged Windows and preservation checks on main before relying on automatic merging; publishing remains a post-merge gate.

### Runtime performance measurement

Use the existing Local tests and Compare scans features rather than infer execution speed from source size. Compare a verified baseline revision with the candidate using identical relative paths and content hashes, model/engine versions, scan settings, hardware, worker counts and online/OCR policies. For cross-version results, retain separate reports from each executable; a historical Rename baseline with comparison hashes can verify input identity but does not contain full historical memory measurements.

Run a no-AI Rename preview, AI-assisted Rename preview, Move preview and Duplicate Check on representative disposable inputs. Measure cold and warm cache runs separately, repeat each condition at least three times, and compare median elapsed time, files per second, peak app/model memory, correctness, deferrals and errors. Measure application/MCP connection startup and first model request separately. Use diagnostic timing to distinguish evidence reads, OCR, model startup/inference, online lookups, and apply operations. For cross-version comparisons, avoid using real user files for apply or recycling tests.

Current implementation permits concurrent evidence preparation but serializes model inference. Model startup/restarts, OCR, extraction, hashing and online requests are plausible costs, not measured bottlenecks. Optimize the largest measured cost only after output equivalence and safety gates pass. Keep a record of the commit, environment, corpus hash, settings, raw reports and any exclusions.

## AI navigation and cross-project ownership

For application code, use this repository's current source and its documented release and regression procedures. The [ChatGPT Desktop adapter](plugins/local-file-renamer/) is a local integration surface, not a second owner of application logic or permission to perform filesystem operations without user authorization. For other projects use the [shared portfolio routing map](https://github.com/thytabakman-jpg/Research-System/blob/main/portfolio-operations/README.md#repository-routing), rather than copying a potentially private account-wide repository inventory into this public README. Confirm the installed release identity separately from the default-branch documentation.

## Local tests

In **Local Chat**, use **Plan a local test** or paste a plain-language experiment from another chat. Review the editable plan, then choose **Save plan** or **Approve and run**. Variants can use Rename, File Mover, or Duplicate Check and inherit settings from an earlier variant. A conditional variant can select unresolved, wrong, or changed files. Reference filenames, destinations, and keeper decisions let reports distinguish correct results, wrong results, and deferrals.

The runner snapshots the selected inputs once and uses the same bytes for each variant. Preview is the default. A variant with **apply on copies** uses a separate disposable copy. The Duplicate Check apply test exercises the exact-copy checks and removes disposable copies without using the Windows Recycle Bin. Tests run in the desktop app after ChatGPT disconnects. Saved plans can be reopened or rerun from **History → Local tests**.

Work Mode can call `renamer_test_start` with an approved saved test job or a user-approved structured test plan, and `renamer_test_status` with its job ID. Each call returns a compact receipt. Use History to download the Markdown report. The shareable version includes relative filenames and structured evidence. The full local report includes the root and free-text diagnostic details.

For a controlled cross-version comparison, save a complete preview Rename scan with **Record file hashes for a controlled comparison** enabled and use its scan ID as the variant’s `baseline_job`. The runner verifies relative paths and hashes against frozen input. Vary extraction, online verification, OCR or model settings independently. PDF OCR can use the local vision model or installed Tesseract.

## Build

The application release version is defined in `internal/version/version.go`; the app, installer, browser interface and build script derive it from that file. Update the README heading for each release. The build script checks that it matches, serialises builds within a checkout, stages output and validates ZIP contents before publishing. A failed rebuild preserves previous distribution files and reports failure; those files are from an earlier successful build, not the failed attempt. Publication stages and backs up the old files before replacing them. Forced termination during publication may require recovery from the staged directory. Remove a remaining lock only after confirming no build is running.

The MIT-licensed source includes `build-windows.sh`. It requires Go 1.27.4, Python 3, a POSIX shell, and the pinned [llama.cpp b12588](https://github.com/ggml-org/llama.cpp/releases/tag/b12588) CPU archive. Set `LLAMA_CPU_ZIP` to reuse a verified copy of the archive. Setup checks the complete required executable and engine payload, bounds the local engine startup check, and offers Microsoft's signed Visual C++ runtime only when a missing-DLL exit and absent imported runtime files support that diagnosis. Other engine failures are reported without preventing no-AI operation.

The application source and embedded browser interface are in `app/`. The Windows setup program is in `installer/`, and third-party licence terms and component acknowledgements are in [licenses/README.md](licenses/README.md). Run `go test ./...` for the Linux tests or `go run ./app` to start the app on a supported platform. Run `./build-windows.sh` to create `build/LocalFileRenamer-Installer-<version>.zip`. The ZIP contains a single Setup executable. To try real inference, set `LOCAL_RENAMER_ENGINE` to the llama.cpp directory and `LOCAL_RENAMER_MODELS` to the model files directory. Go modules, the engine archive, and GGUF weights are obtained separately from their pinned sources.


## Historical implementation and release evidence

These notes document implementation decisions and release qualification history. They are not prerequisites for using the scanner, nor proof of user-specific installed behaviour.

### Historical release qualification

**Historical qualified release:** [4.5](https://github.com/thytabakman-jpg/Local-File-Renamer/releases/tag/v4.5) was published after [successful qualification](https://github.com/thytabakman-jpg/Local-File-Renamer/actions/runs/47207843132) of source commit [`2e809cb`](https://github.com/thytabakman-jpg/Local-File-Renamer/commit/2e809cb66f6c0a33b3b4c709071c707984660267). The release includes its source identity and installer SHA-256 manifest. Documentation-only updates on `main` do not change the published executable; use the release tag for exact build reproduction. The [Windows release workflow](https://github.com/thytabakman-jpg/Local-File-Renamer/actions/workflows/windows-release-candidate.yml) verifies the exact source, runs Linux and Windows regressions, installs and launches the packaged candidate in an isolated Windows environment, verifies MCP and tests real pinned BGE inference before publication. An uploaded workflow artifact is not a qualified release. Semantic refinement is integrated as an opt-in review operation; real-world accuracy and performance, interactive Setup and user-specific hardware compatibility are separate from automated smoke checks.

### Scan evidence and semantic refinement implementation

**Strategic competence (4.19 candidate):** select evidence recovery relative to the actual job. For folder placement, the native opening sample and configured follow-up resolve location uncertainty before optional OCR and topic inference. A clear placement does not need deeper reading merely because its filename is generic. Explicit sampling, privacy and review settings remain controlling. An unresolved text-bearing model failure may qualify for the separately requested embedding refinement only when the actual topic assessment returned an error (typed LocationModelFailed receipt). Display wording does not control admission. Older failures without this marker need fresh assessment; stale, untyped or unreadable failures cannot be promoted to positive references. New suggestions remain review-only. These changes require the existing Windows release qualification before publication. See the [Personal Tools Plan selection contract](https://github.com/thytabakman-jpg/Personal-Tools/blob/main/Documentation/Tool%20Specifications/Plan%20Specification.md#strategic-competence-state-relative-route-selection) for the general principle; the Go application owns its decisions and has no Python runtime dependency.

Version 4.17 separates positively supported current-folder placements from fallback keeps and blocked moves. New blocked move validations record `Move blocked` rather than `Location kept`; historical failed-move receipts remain readable. Semantic Sorter uses only positively marked, current, unblocked reference examples; older saved runs without the marker need a new scan for semantic refinement. Folder reference sampling preserves the existing distinct-file/text safeguards and 40-per-folder cap. Above the cap, a deterministic coverage selector compares admitted topic-word coverage against the alphabetical baseline and retains the baseline on ties. This is a bounded feature-coverage proxy, not calibrated semantic accuracy. Proposed moves additionally challenge their strongest target and runner-up reference examples against the remaining frozen embedding pool, excluding the reference itself and exact text copies. A strong alternative placement or an exhausted audit budget defers the proposal; absence of a detected conflict does not prove placement correctness. The additional reference checks are cached and capped at 500 per run; no extra embedding inference or filesystem authority is introduced. Full Windows application and real-model qualification of these source changes remain OPEN until the normal release procedure passes. The [Observe specification](https://github.com/thytabakman-jpg/Personal-Tools/blob/main/Documentation/Tool%20Specifications/Observe%20Specification.md) owns the bounded feature-coverage contract; the Go and Python implementations share fixtures, not a runtime dependency.

## Release history and qualification

The following is a preserved historical feature summary, not a statement that every source change is installed or that every user-specific integration has passed qualification. For the currently distributed executable and exact source/checksum identity, use the [latest release](https://github.com/thytabakman-jpg/Local-File-Renamer/releases/latest) and its assets. The [Windows release workflow](https://github.com/thytabakman-jpg/Local-File-Renamer/actions/workflows/windows-release-candidate.yml) owns release qualification.

The application provides local file naming, folder organisation, duplicate review and recoverable filesystem operations. Version 4.20 qualifies the current source for a new immutable release. Version 4.19 changes move assessment to use location evidence rather than filename ambiguity and tries configured native PDF follow-up before optional OCR. It also admits text-bearing, explicitly failed model assessments to the user-requested semantic refinement route, without making them positive reference examples or bypassing approval. The same release corrects folder-profile self-exclusion, enforces normalized cosine inputs and bounded scores, rejects invalid review policy and equivalent duplicate folder rankings, and includes the repository audit and regression checks. Version 4.18 reorganizes the GitHub migration workspace into clearer setup, connection, activity and results areas without changing migration capabilities. Version 4.17 improved how the sorter checks workflow references and selects representative evidence for review. Version 4.16 integrated the GitHub migration engine. Version 4.15 introduces shared operation lifecycle controls and separates pure naming, document relationship, semantic review and settings validation logic into dedicated packages. Version 4.14 prioritizes the selected Markdown file in bounded reference review and clarifies consolidation and experiment ownership. Version 4.13 adds a literal-transfer consolidation preview, broader reference review, and controlled AI model comparison and escalation experiments. Version 4.12 keeps the move review’s unchanged-files list on the page last requested. Version 4.11 keeps move and duplicate review results tied to the current request when switching runs. Version 4.10 validates semantic scoring inputs, serializes profile requests, makes MCP resume run- and revision-specific, and adds browser interaction and lifecycle regression checks. Version 4.9 isolates pure semantic scoring, groups operation lifecycle state, separates frontend settings, and aligns persistent MCP settings authorization. Version 4.8 consolidated evidence-cache admission and shared semantic processing, and preserved sampled media evidence for saved-run search. The latest qualified Windows x64 installer is identified by the latest release and its source-commit and checksum assets.

<!-- REPOSITORY-DIRECTORY:START -->
## Repository directory

This directory is synchronized from a private registry. Follow each repository's own instructions for authoritative sources and release procedures.

| Repository | Purpose |
|---|---|
| [`AI-Conversation-Exporter`](https://github.com/thytabakman-jpg/AI-Conversation-Exporter) | Conversation export utilities |
| [`Local-File-Renamer`](https://github.com/thytabakman-jpg/Local-File-Renamer) | Local file renaming |
| [`PaperForge`](https://github.com/thytabakman-jpg/PaperForge) | Document tooling |
| [`Personal-Tools`](https://github.com/thytabakman-jpg/Personal-Tools) | Drawing Library and personal tools |
| [`Take-2`](https://github.com/thytabakman-jpg/Take-2) | Earlier Take generation |
| [`Take-3`](https://github.com/thytabakman-jpg/Take-3) | Earlier Take generation |
| [`Take-4`](https://github.com/thytabakman-jpg/Take-4) | Earlier Take generation |
| [`Take-5`](https://github.com/thytabakman-jpg/Take-5) | Working ICC controller |

<!-- REPOSITORY-DIRECTORY:END -->
