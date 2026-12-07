# File Sorter update and ChatGPT integration

This is the implementation contract for the staged update work. The root README owns release qualification and the existing application owns filesystem authority. No new remote filesystem endpoint, generic command shell or independent file transaction engine is introduced.

## Authority and status

- Source: Local-File-Renamer main, verified release tags and the existing Windows qualification workflow.
- A release candidate is not an installed version. The new internal/update package authenticates a signed release manifest, compares numeric versions, fetches only from the authoritative GitHub release path (with restricted asset redirects), bounds bytes and stages the exact signed installer. It cannot execute a program.
- Local Windows installation, activation, shutdown, rollback and user data remain owned by the existing installer, stable launcher and application lifecycle. They have not yet been changed by the staging implementation.
- Signing material is not in source, a ChatGPT conversation, a Site or a release asset. Automatic execution stays disabled until an independently provisioned public trust root and restricted release signer are in place. The signer signs only the exact qualified release.
- No credentials, local documents, user profile data or filesystem paths are sent to the release service.

## Release format and trust

Retain LocalFileRenamer-Setup.exe, INSTALLER-SHA256.txt and SOURCE-COMMIT.txt. Add UPDATE-MANIFEST.json and UPDATE-MANIFEST.sig only to a qualified release. The manifest contains version (numeric, e.g. 4.15), source_commit (40 lowercase hex), installer (exact stable Setup basename), sha256 (64 lowercase hex) and size (exact byte count). The signature is the raw 64-byte Ed25519 signature of the exact manifest bytes. Pin the public key independently of the downloadable manifest. Key rotation and revocation must be documented before activation. The source commit and tag must match the qualification receipt. A checksum supplied beside an unsigned binary is integrity evidence, not independent signer authentication.

Next activation gate: persist signed candidate identity and reverify before execution; reject replay below highest trusted version (except an explicitly authorized recovery); stage and install into a new directory while retaining the previous target; serialize update transactions with application startup, local scans and MCP operations; never interrupt a scan or pending journal transaction; drain existing sessions; test the candidate executable and installed launcher; atomically publish the new target and update the shortcut; preserve user data and recover the previous target on failure. A pre-activation candidate may be discarded only by its exact owned staging identity. Data schema migrations require an independent backup and backward-compatibility decision. Before adding a silent installer mode, prove failure, crash, stale target, locked file, rollback and ordinary manual installation behavior on Windows. No installer execution from a remote command.

## ChatGPT connection

The existing local STDIO MCP launcher and application command admission are authoritative. A plugin is an adapter, not another application controller. The existing capability, status, revision and authorization checks remain in force. For any local plugin, prove installability on the account and in the actual regular-chat surface before labeling the connection supported; a Work or Codex marketplace installation is not evidence of regular-chat support.

Official references:
- https://developers.openai.com/plugins/deploy/desktop-only (public local MCP submissions require approved partner eligibility)
- https://developers.openai.com/plugins/build/plugins (local marketplaces are documented for Work/Codex; surface availability can vary)
- https://help.openai.com/en/articles/12584461-connecting-custom-mcp-servers-in-chatgpt (custom MCP connections/full support are account-dependent)
- https://help.openai.com/en/articles/20001547-hosting-a-plugin-with-chatgpt-sites
- https://help.openai.com/en/articles/20001606-connecting-chatgpt-sites-to-private-services-with-tunnels (eligible Enterprise workspaces)

For a personal Site, first demonstrate a private published plugin returning a synthetic device status in an independent regular chat. Then prove a local outbound authenticated connection using synthetic data. Do not publish or forward the existing loopback HTTP port directly. Any eventual relay has a narrow typed command allowlist, device binding, scoped roots, short-lived credentials, expiration, replay rejection, idempotency and revocation. Start read-only (version, readiness and aggregate counts); no arbitrary paths, shell, file content, mutations or shared credentials. Add local approval and current revision gates before any mutating capability. Verify rejected unauthorized requests, offline state, stale proposals and disconnects. The local app remains independently usable and retains the last working connection configuration.


### Stable adapter and independent upgrade contract

The canonical private-plugin source is [`plugins/local-file-renamer/`](../plugins/local-file-renamer/). The account plugin keeps one stable identity; its package version describes only the adapter manifests and workflow instructions. The plugin does not contain, download, or point to a version-specific application executable.

The execution chain is:

`ChatGPT Desktop` → local plugin `mcp.json` → `scripts/launch-local-renamer.ps1` → stable per-user launcher at `%LOCALAPPDATA%\Programs\Local File Renamer MCP\LocalFileRenamer-MCP.exe` → launcher's `current-installation.txt` target → active versioned `LocalFileRenamer.exe --mcp` → current `tools/list` and authenticated loopback bridge → application-owned filesystem operations.

Ownership is deliberately separated:

- **Plugin package:** display metadata, local process configuration, stable-path wrapper and safe workflow instructions.
- **Stable launcher and installer:** current installation selection and refresh of the stable launcher/pointer.
- **Application MCP bridge:** MCP initialization, live tool schemas, capability/version reporting and command admission.
- **Application:** scan scope, evidence, proposals, revision checks, authorization, journals, filesystem changes and undo.
- **Personal-Tools:** independent general-purpose reasoning tools and their canonical mathematics/tests. GOAL, Architect and ICC are not runtime dependencies of File Sorter and do not receive filesystem authority.
- **ChatGPT Desktop:** local process host, current-session tool discovery and conversational interpretation. A local plugin does not expose the user's files to ChatGPT web or mobile.

Keep these version dimensions independent:

| Version dimension | Owner | Change trigger |
|---|---|---|
| Plugin package version | `plugins/local-file-renamer/plugin.json` | Adapter manifests, wrapper, skill or compatibility instructions change |
| Windows app version | `internal/version/version.go` | Application implementation/release changes |
| MCP connection API | `app/bridge.go:bridgeVersion` and `renamer_capabilities.connection_api` | Externally visible MCP command/schema contract changes |
| MCP protocol version | `app/bridge_mcp.go` | Protocol negotiation/support changes |
| Engine/model version | Windows packaging and model qualification | Bundled inference runtime or model changes |
| Personal-Tools module versions | Each owning tool and portable release | Only that tool's admitted implementation or contract changes |

**Upgrade behavior:**

1. **Compatible application release:** Setup installs the new versioned app and calls `mcplaunch.Install`. That function refreshes the stable launcher at the same path and publishes the active-installation pointer. The existing plugin continues to launch that stable path. No plugin ZIP download, plugin recreation or plugin package update is required.
2. **Additive MCP tool change:** The application supplies the current tool definitions through `tools/list`; the active ChatGPT connection receives the tool set exposed by that app. If an existing session retains stale definitions, reconnect the plugin or restart ChatGPT Desktop to establish a fresh MCP session. This is a connection refresh, not a plugin download.
3. **Plugin-only change:** Update the existing private account plugin in place, retaining its plugin ID and audience. The user does not manually download or reinstall a replacement ZIP.
4. **Breaking MCP contract:** Increment `bridgeVersion`, record the changed inputs/outputs and failure cases, and test the affected adapter. Update the plugin package only when its instructions or launch contract no longer fit. Do not infer compatibility merely from a larger integer; fail closed on an unrecognized or incompatible contract.
5. **Model/engine or Personal-Tools change:** Refresh only the owning product/module and its affected qualification cone. These changes do not automatically invalidate the ChatGPT adapter.

**Required regression witnesses:**

- The plugin manifests and wrapper contain the stable launcher path, never a versioned app path.
- Installer qualification proves `mcplaunch.Install` refreshes the stable launcher and active pointer without changing the plugin path.
- MCP tests prove `initialize` negotiation and that `tools/list` returns the current build's `bridgeTools`.
- Capability tests preserve the app version, STDIO bridge version, `connection_api` and current tool inventory as separate reported fields.
- A desktop smoke test verifies the same installed plugin connects to the newly active app after an upgrade, and that a fresh session sees the updated tool schema without downloading the plugin again.

The application release is not promoted as a verified ChatGPT integration until the final desktop smoke test passes. Source-level architecture and package tests do not substitute for that host witness.

### Adapter contract qualification record — 2026-12-07

The source and package contract were qualified on the private self-hosted Windows X64 Desktop runner against Local-File-Renamer commit `cae8f8290d9e796a874db85a0bf20860a3b67240`.

- Python adapter contract tests: 8/8 passed.
- MCP initialization, protocol negotiation, live `tools/list`, and capability metadata tests: passed.
- Stable launcher installation and pointer tests: passed.
- Official Windows Go test suite: passed.
- `go vet`: passed.
- Application and stable launcher builds: passed.

The run used a temporary checksum-verified Go 1.27.4 toolchain, a temporary Python runtime, and two bounded Go build threads. It used no paid GitHub-hosted runner, did not install or replace the live app, did not scan or modify user files, and did not run local AI inference.

This qualifies the repository-level adapter contract and Windows application integration. It does not qualify the ChatGPT Desktop local executor, the user's installed application version, or post-upgrade tool rediscovery in an ordinary ChatGPT Desktop conversation. Those remain separate host-level acceptance tests.

### ChatGPT host eligibility gate

The plugin package and its private account record are prepared, but they do not prove that this account has local STDIO execution enabled in ordinary ChatGPT Desktop Chat.

Current OpenAI platform documentation establishes these boundaries:

- A desktop-only plugin with a local STDIO MCP server runs on the user's computer, can be installed from the ChatGPT desktop app, and can be mentioned only in locally running threads. Local MCP submissions to the public plugin directory are restricted to approved partners.
- Local marketplace installation is documented for Work mode or Codex in the ChatGPT desktop app. That route does not satisfy the ordinary-Chat requirement.
- Custom MCP server connections on ChatGPT web are currently listed for Business and Enterprise/Edu. The user's current Plus plan is not listed.
- New GPT creation is unavailable on personal ChatGPT accounts, so a newly created GPT Actions wrapper is not a valid Plus-plan fallback.

Therefore:

1. Keep the existing private, user-scoped plugin package and its stable launcher adapter. Do not publish it or expose a remote filesystem endpoint.
2. Treat local STDIO execution in ordinary ChatGPT Desktop as an OPEN eligibility/test gate until the user installs/enables the private plugin in Desktop and a fresh ordinary Chat thread completes MCP initialization, live tool discovery and a harmless capabilities call.
3. If Desktop rejects local execution, determine whether this private account plugin can be granted local-executor eligibility or whether OpenAI partner allowlisting is required. Do not claim the plugin works merely because its package exists in the account.
4. Do not substitute a Work/Codex local marketplace or a public HTTPS tunnel and call that the requested solution. Those are different host surfaces and security/plan requirements.
5. After the first successful connection, verify the same plugin after an application upgrade. The new session must discover the updated app tool list through the stable launcher without a plugin download.

This is a platform boundary, not an application-code defect. The application adapter remains ready for the supported local host path, but ordinary-Chat operational status stays OPEN until the desktop witness passes.

### Architecture decision record — 2026-12-07

**GOAL 2.12 — `CLOSED_RELATIVE`**

The governing goal is one stable ChatGPT integration that remains usable while the application and supporting modules are independently upgraded. Compatible application releases do not require a plugin ZIP download or plugin recreation. The integration uses ordinary ChatGPT Desktop Chat, the existing authenticated local MCP launcher, current tool discovery and the application's safety controls. The goal is relative to the explicit candidate frame and constraints recorded in the native GOAL invocation; it does not claim that the desktop host test has passed.

**Architect 2.16 — `OPEN`**

- Declared responsibility ownership resolved for the eight obligations in this integration slice. Ownership authority and inventory completeness remain OPEN declarations, not independent proof.
- The declared eight-unit hierarchy received eight reviews; two units carry improvement findings: plugin workflow discovery and the MCP application/tool-discovery boundary.
- The dependency graph contains no declared cycle.
- The preferred architecture candidate is the existing stable-launcher adapter, conditional on private local-executor eligibility and a passing ordinary-Chat desktop witness. Architect's route-complexity audit remains OPEN: the local STDIO candidate is not yet admitted as feasible, the documented local marketplace route does not satisfy ordinary Chat, and remote custom MCP/new GPT Actions are unavailable as Plus-plan fallbacks under current documentation.
- The remaining architecture blockers are actual ChatGPT Desktop local STDIO execution and post-upgrade tool rediscovery. Both require host-level witnesses.

**ICC — `OPEN` after guarded read-only orchestration**

The first native ICC run completed five read-only actions and identified four obligations. After the implementation and current OpenAI policy review, a second guarded run completed seven read-only actions: GOAL recovery, Architect assessment, ownership audit, stable-upgrade-path inspection, platform eligibility review, canonical plugin/skill verification and private account release verification.

The second run introduced three remaining obligations:

| Obligation | Disposition |
|---|---|
| Canonical plugin source in GitHub | ADDRESSED on this branch |
| Live tool discovery in the plugin skill | ADDRESSED in plugin v1.1.0 |
| Private account plugin release | VERIFIED, same private plugin identity |
| Ordinary ChatGPT Desktop local STDIO execution | OPEN; requires an actual desktop-host witness |
| Post-upgrade tool-schema refresh in ordinary Chat | OPEN; requires an app-upgrade witness |
| Private local-executor eligibility | OPEN; account metadata does not expose this permission |

The platform review also established that public local MCP submissions require approved-partner allowlisting; the documented local marketplace path is Work/Codex, not ordinary Chat; remote custom MCP connections are listed for Business and Enterprise/Edu; and new GPT creation is unavailable on personal Plus accounts. These constraints are documented by [OpenAI's desktop-only plugin guidance](https://developers.openai.com/plugins/deploy/desktop-only), [plugin marketplace guidance](https://developers.openai.com/plugins/build/plugins), and the [custom MCP availability policy](https://help.openai.com/en/articles/12584461-connecting-custom-mcp-servers-in-chatgpt).

ICC's read-only capability boundary was preserved. Repository and account-plugin mutations were performed through their explicitly authorized host tools, not by granting ICC filesystem or publication authority.

**Decision:** retain the existing local plugin + stable launcher + application-owned MCP architecture. Do not add a second File Sorter service, a remote filesystem endpoint, or a runtime dependency on Personal-Tools/ICC. Application releases and Personal-Tools modules remain independently versioned. The plugin is updated in place only when its own adapter package or instructions change. A stale host session may need reconnection to refresh tool definitions; that is not a package download.

## Cross-repository change refresh

Follow Personal-Tools' Tool Documentation Standard, Change-triggered system refresh. A shared operation needs an exact canonical contract, owner, source revision, input/output types, failure cases, and matching tests. Local adapters and application policy remain here. Name is the first candidate: candidate ranking is distinct from filename rendering, Windows path validation and rename execution. A change to either implementation triggers only affected consumers; portable Python distribution and Windows installer qualification are independent. No runtime dependency on GitHub, Python or ChatGPT is added to the local filename operation. No new mandatory tool controller.

## Evidence and open gates

The new package is intentionally not wired to automatic installer execution. Required before release: full repository tests and Windows release qualification, actual signed release distribution, installed-version update and rollback tests, local trust provisioning, and an eligible regular-chat connection witness. Keep current main and official release usable while these gates remain open.

## Bounded verification receipt

Source changes were tested from byte-identical Git blobs. The isolated standard-library updater package passed six top-level Go tests (nine manifest rejection subtests included) on Go 1.23.2 linux/amd64; the same package cross-compiled to a Windows amd64 test executable, not executed on Windows. The Name pilot passed nine shared fixture cases and explicit Unicode rejection in an isolated Go package; the canonical Python fixture passed the same nine cases against Name and a 95-method suite (retrieved portable v1.7 plus the new test). This is not the full current Go repository suite (go.mod specifies 1.27.4), a Windows installation witness, a live network/signing test, an active app integration or general Unicode equivalence. The canonical fixture source is [Personal-Tools Tests/test_name_shared.py at 3a22cef](https://github.com/thytabakman-jpg/Personal-Tools/blob/3a22cef0c60df6b421f7fe29386de7ec71611e0f/Tests/test_name_shared.py), blob 0e87b37d4ddacb31a22b267c95389121f6f246ed. The derived Go test blob is 90e0b580e65f8e3233b72fed8821886ad40d3cdf. The Python Name implementation blob tested is 2c92569e691f319e5e207f4180c9b0eb4e33a0db. No release version, installed target or production data was changed.
