# Local File Renamer ChatGPT Desktop adapter

This directory is the canonical source for the private Local File Renamer ChatGPT plugin.

## Version separation

- Plugin package: 1.1.0. Changes only when this adapter, its manifests, or its workflow instructions change.
- Windows application: versioned independently by `internal/version/version.go`.
- MCP connection API: versioned independently by `bridgeVersion` and reported as `connection_api`.
- Model/engine: versioned and qualified independently by the Windows packaging contract.

The plugin does not point to a versioned application executable. It launches the stable per-user MCP launcher. The installer refreshes that launcher and its current-installation pointer when a new app version is installed.

## Upgrade rule

A compatible application release does not require a new plugin download or plugin recreation. The next MCP session starts the active application through the same launcher path and the host discovers the current tool schemas from the app's `tools/list` response. If an existing session retains stale schemas, reconnect the plugin or restart ChatGPT Desktop; do not download the plugin again.

Update the plugin package only when its own manifests, launcher wrapper, workflow instructions, or required MCP compatibility contract change. Keep the existing plugin identity and publish an in-place account update.

## Local execution

The plugin runs through ChatGPT Desktop's local STDIO support. It is not a remote filesystem endpoint and does not make local files available to ChatGPT web or mobile. The application remains independently usable without ChatGPT.

The public repository copy intentionally omits personal contact email. The account-managed private plugin retains its existing creator identity metadata; this metadata difference does not affect the adapter runtime or its compatibility contract.

Local STDIO execution in ordinary ChatGPT Desktop is an explicit qualification gate. A private account plugin record is not proof that this account has local-executor eligibility. OpenAI currently limits public local MCP submissions to approved partners; do not treat a Work/Codex local marketplace or a remote tunnel as equivalent to ordinary ChatGPT Chat. Verify installation, MCP initialization, live tool discovery and a harmless capabilities call in the actual desktop host before claiming operational support.
