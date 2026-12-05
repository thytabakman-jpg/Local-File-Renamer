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

## Cross-repository change refresh

Follow Personal-Tools' Tool Documentation Standard, Change-triggered system refresh. A shared operation needs an exact canonical contract, owner, source revision, input/output types, failure cases, and matching tests. Local adapters and application policy remain here. Name is the first candidate: candidate ranking is distinct from filename rendering, Windows path validation and rename execution. A change to either implementation triggers only affected consumers; portable Python distribution and Windows installer qualification are independent. No runtime dependency on GitHub, Python or ChatGPT is added to the local filename operation. No new mandatory tool controller.

## Evidence and open gates

The new package is intentionally not wired to automatic installer execution. Required before release: full repository tests and Windows release qualification, actual signed release distribution, installed-version update and rollback tests, local trust provisioning, and an eligible regular-chat connection witness. Keep current main and official release usable while these gates remain open.

## Bounded verification receipt

Source changes were tested from byte-identical Git blobs. The isolated standard-library updater package passed six top-level Go tests (nine manifest rejection subtests included) on Go 1.23.2 linux/amd64; the same package cross-compiled to a Windows amd64 test executable, not executed on Windows. The Name pilot passed nine shared fixture cases and explicit Unicode rejection in an isolated Go package; the canonical Python fixture passed the same nine cases against Name and a 95-method suite (retrieved portable v1.7 plus the new test). This is not the full current Go repository suite (go.mod specifies 1.27.4), a Windows installation witness, a live network/signing test, an active app integration or general Unicode equivalence. The canonical fixture source is [Personal-Tools Tests/test_name_shared.py at 3a22cef](https://github.com/thytabakman-jpg/Personal-Tools/blob/3a22cef0c60df6b421f7fe29386de7ec71611e0f/Tests/test_name_shared.py), blob 0e87b37d4ddacb31a22b267c95389121f6f246ed. The derived Go test blob is 90e0b580e65f8e3233b72fed8821886ad40d3cdf. The Python Name implementation blob tested is 2c92569e691f319e5e207f4180c9b0eb4e33a0db. No release version, installed target or production data was changed.
