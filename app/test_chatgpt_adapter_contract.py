"""Regression tests for the stable ChatGPT Desktop adapter contract.

These tests inspect the adapter package and its application-owned integration
points. They do not launch ChatGPT Desktop, scan files, or modify user data.
"""
import json
import re
import unittest
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
PLUGIN = ROOT / "plugins" / "local-file-renamer"


class ChatGPTAdapterContractTests(unittest.TestCase):
    def setUp(self):
        self.manifest = json.loads((PLUGIN / "plugin.json").read_text(encoding="utf-8"))
        self.codex_manifest = json.loads(
            (PLUGIN / ".codex-plugin" / "plugin.json").read_text(encoding="utf-8")
        )
        self.mcp = json.loads((PLUGIN / "mcp.json").read_text(encoding="utf-8"))
        self.legacy_mcp = json.loads((PLUGIN / ".mcp.json").read_text(encoding="utf-8"))
        self.skill = (PLUGIN / "skills" / "file-sorter-workflow" / "SKILL.md").read_text(encoding="utf-8")
        self.wrapper = (PLUGIN / "scripts" / "launch-local-renamer.ps1").read_text(encoding="utf-8")

    def test_plugin_identity_and_adapter_versions_match(self):
        self.assertEqual(self.manifest["name"], "local-file-renamer")
        self.assertEqual(self.manifest["version"], "1.1.0")
        self.assertEqual(self.codex_manifest["name"], self.manifest["name"])
        self.assertEqual(self.codex_manifest["version"], self.manifest["version"])
        app_version = re.search(
            r'const Current = "([^"]+)"',
            (ROOT / "internal" / "version" / "version.go").read_text(encoding="utf-8"),
        ).group(1)
        self.assertNotEqual(self.manifest["version"], app_version)

    def test_mcp_configuration_launches_the_packaged_wrapper(self):
        server = self.mcp["mcpServers"]["local-file-renamer"]
        self.assertEqual(server["type"], "stdio")
        self.assertEqual(server["command"], "powershell.exe")
        self.assertIn("${PLUGIN_ROOT}/scripts/launch-local-renamer.ps1", server["args"])
        self.assertEqual(
            server["args"],
            self.legacy_mcp["mcpServers"]["local-file-renamer"]["args"],
        )
        self.assertEqual(server["cwd"], "${PLUGIN_ROOT}")

    def test_wrapper_uses_only_the_stable_current_user_launcher(self):
        self.assertIn(
            r"Programs\Local File Renamer MCP\LocalFileRenamer-MCP.exe",
            self.wrapper,
        )
        self.assertIn("[Environment]::GetFolderPath('LocalApplicationData')", self.wrapper)
        self.assertNotRegex(self.wrapper, r"Local File Renamer [0-9]+\.[0-9]+")
        self.assertNotIn("desktop-connection.key", self.wrapper)

    def test_skill_uses_live_tool_discovery_not_a_frozen_inventory(self):
        self.assertIn("renamer_capabilities", self.skill)
        self.assertIn("live tool definitions", self.skill)
        self.assertIn("tools/list", self.skill)
        self.assertIn("do not rely on a hard-coded complete tool inventory", self.skill.lower())
        self.assertNotIn("renamer_scan_results", self.skill)
        self.assertNotIn("renamer_proposals", self.skill)

    def test_compatible_app_updates_do_not_require_plugin_download(self):
        self.assertIn("does not require a plugin ZIP download", self.skill)
        self.assertIn("stable per-user launcher", self.skill)
        self.assertIn("reconnect the plugin or restart ChatGPT Desktop", self.skill)

    def test_installer_refreshes_stable_launcher_and_active_pointer(self):
        installer = (ROOT / "installer" / "main.go").read_text(encoding="utf-8")
        launcher = (ROOT / "internal" / "mcplaunch" / "install.go").read_text(encoding="utf-8")
        self.assertIn("mcplaunch.Install(", installer)
        self.assertIn('Directory   = "Local File Renamer MCP"', launcher)
        self.assertIn('Executable  = "LocalFileRenamer-MCP.exe"', launcher)
        self.assertIn("refreshLauncher(launcher, bundledLauncher)", launcher)
        self.assertIn("current-installation.txt", launcher)
        self.assertIn("InstallationID(active)", launcher)

    def test_stable_launcher_resolves_the_active_versioned_application(self):
        source = (ROOT / "launcher" / "main.go").read_text(encoding="utf-8")
        self.assertIn("mcplaunch.Current", source)
        self.assertIn('exec.Command(app, "--mcp")', source)
        self.assertIn("cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr", source)

    def test_application_supplies_current_mcp_tools_and_api(self):
        mcp_source = (ROOT / "app" / "bridge_mcp.go").read_text(encoding="utf-8")
        command_source = (ROOT / "app" / "bridge_commands.go").read_text(encoding="utf-8")
        bridge_source = (ROOT / "app" / "bridge.go").read_text(encoding="utf-8")
        self.assertIn('case "tools/list":', mcp_source)
        self.assertIn('"tools": bridgeTools', mcp_source)
        self.assertIn('"connection_api": bridgeVersion', command_source)
        self.assertIn('"running_app_version": appVersion', command_source)
        self.assertIn('const bridgeVersion = 9', bridge_source)


if __name__ == "__main__":
    unittest.main()
