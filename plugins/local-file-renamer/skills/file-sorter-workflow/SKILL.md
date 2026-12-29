---
name: file-sorter-workflow
description: Use when the user asks to inspect, sort, rename, move, compare, review duplicates, or troubleshoot files in their Windows Local File Renamer application.
---

# Local File Renamer workflow

Use the connected Windows Local File Renamer application. The installed app and its authenticated local MCP bridge are the sole authority for filesystem access, validation, revisions, transactions, and undo. This plugin is an adapter, not another file manager.

## Connection, live tool discovery, and versioning

1. Begin with `renamer_capabilities`. Read the exact `running_app_version`, `stdio_bridge_version`, `connection_api`, and tool-name inventory returned by the running application.
2. Check `renamer_status` for current operation state. Use settings or naming-rule reads only when the user asks about settings or rules.
3. The active MCP connection's live tool definitions and input schemas, discovered from the running app's `tools/list` response, are authoritative. Use only tools actually exposed in the current conversation. Do not treat this skill's package version as the application version, and do not rely on a hard-coded complete tool inventory.
4. If a tool is absent, do not guess a replacement name. Re-read capabilities and inspect the tools currently exposed by the host. If the list is stale after an app upgrade, reconnect the plugin or restart ChatGPT Desktop to establish a fresh MCP session.
5. A compatible Windows application upgrade does not require a plugin ZIP download, plugin recreation, or adapter update. The stable per-user launcher resolves the active versioned application, and the new app supplies its own current tool schemas. Refresh the MCP session only when the existing session still holds stale tool definitions.
6. The plugin package version, Windows application version, MCP connection API, and local model/engine versions are separate version dimensions. Never infer one from another. Treat an unrecognized `connection_api`, missing required tool, or incompatible live schema as OPEN: stop the affected operation and report the exact compatibility issue. Never fall back to a shell, direct filesystem access, or a guessed older schema.
7. Update the plugin package only when its own manifests, launcher wrapper, workflow instructions, or required MCP compatibility contract materially change. Preserve the existing plugin identity and use an in-place update.

If the connection is unavailable, tell the user to open Local File Renamer and confirm **Allow ChatGPT to inspect and control this scan** is enabled. Do not read, reveal, copy, or modify the bridge key. Do not install, update, or replace the Windows app as part of connection troubleshooting.

## Read-only inspection

Use the currently exposed read-only tools for status, diagnostics, scan results, proposals, inspections, reports, run comparisons, settings, rules, duplicate reviews, reference reviews, and model-comparison plans.

Keep reports compact. Prefer counts, classifications, decisions, and timing summaries. Request filenames or paths only when the user asks for them or exact names are necessary for an explicitly requested review. Do not expose local paths or excerpts unnecessarily.

## Starting a scan

A scan reads the selected folder and can consume substantial CPU, memory, disk, and model resources. Start one only after the user explicitly asks for that scan and identifies the folder. Never guess a root folder or scan the entire drive by default.

Use the currently exposed scan-start tool with the exact user-selected root and one supported operation: `rename`, `move`, or `duplicates`. Choose scope from the request:

- Use `scope_mode: "all"` when the user requests all file types.
- Use `scope_mode: "selected"` with the exact requested `include_extensions` when the user names file types.
- Use `scope_mode: "profile"` only when the user explicitly requests the active profile's scope.
- Preserve the app's normal subfolder behavior unless the user narrows or expands it.
- Use `fresh: true` only when the user asks for a fresh reread.
- Use `without_ai: true` only when requested or when the user explicitly chooses a deterministic scan.

Set the tool's `authorized` field to true only when the user has explicitly authorized starting that particular scan on that particular folder. A general request to organise files is not permission to scan an unspecified location.

Use the returned job ID for status, results, proposals, reports, and diagnostics. Follow pagination and revision requirements from the live tool schemas. Do not start duplicate scans while an equivalent scan is already active.

## Review before filesystem changes

A proposal is not approval. Before any rename, move, recycle, metadata repair, or undo:

1. Retrieve the current proposal/report page and identify the exact files and proposed changes.
2. Present the precise source and destination or old and new names, plus any keeper/copy decision for duplicates.
3. Ask for explicit approval of that exact selection. Do not treat approval of a scan or a general goal as approval to apply its results.
4. Immediately reread status and use the current job revision required by the live tool schema.
5. Apply only the approved indices or exact approved duplicate `plan_id`, current revision, and `authorized: true`.
6. Report the application receipt. Do not claim success until the app confirms it.

For duplicate cleanup, show the keeper and every proposed copy before approval. The application uses the Windows Recycle Bin for approved cleanup. Never bulk-accept recommendations without showing the exact plan first.

For moves, keep every destination inside the selected scan root and use the app's validation. For renames, preserve the app's filename validation and journal. Never implement file transactions independently.

## Pause, resume, and undo

Pause only when the user requests it. Before resuming, read the current status and revision for the exact paused job; resume requires explicit authorization. Before undo, read the exact job and current revision, explain which applied changes will be reversed, obtain explicit approval, and call undo with that revision and `authorized: true`.

## Settings, rules, corrections, and experiments

Reading settings and rules is read-only. Changes to settings, profiles, or naming rules require explicit approval for the exact values and the current revision. Do not change defaults as a side effect of a scan.

Corrections, destination edits, reassessments, and semantic sorting change review proposals or assessment state even when they do not immediately change files. Explain the intended effect and obtain the user's explicit request before using the corresponding currently exposed tool.

Run local experiments only when the user explicitly requests an experiment and approves the saved job or exact test plan. Prefer disposable copies and preview mode. Do not run an experiment on original files unless the user explicitly approves that exact test.

## Security and limits

- Use only the documented `renamer_*` MCP tools exposed by the active connection. Never invoke PowerShell, cmd, a shell, arbitrary executables, or a generic filesystem API to work around the app.
- Never expose the loopback bridge key, credentials, or local profile data.
- Never send local document contents, paths, or file metadata to a remote service except through the user's explicitly requested app functionality and the app's documented online lookup behavior.
- Never disable app protections, bypass revision checks, fabricate authorization, or retry a failed mutation blindly.
- If the app, bridge, model, or selected folder is unavailable, report the precise blocker and preserve the last working configuration.
- This local STDIO plugin runs only where ChatGPT Desktop supports local execution. It does not make the local app available on ChatGPT web or mobile.
