package main

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestBridgePersistentSettingsRequireAuthorization(t *testing.T) {
	base := t.TempDir()
	a, err := newApp(filepath.Join(base, "app"), filepath.Join(base, "engine"), filepath.Join(base, "models"))
	if err != nil {
		t.Fatal(err)
	}
	info, err := a.settingsInfo("")
	if err != nil {
		t.Fatal(err)
	}
	rules := a.getRules().Rules
	commands := []bridgeCommand{
		{Action: "patch_settings", Profile: info.Active, Revision: &info.Revision, Reset: true},
		{Action: "save_profile", Profile: info.Active, Revision: &info.Revision, Settings: &info.Effective},
		{Action: "restore_profile", Profile: info.Active, Revision: &info.Revision},
		{Action: "update_rules", Revision: &info.Revision, Rules: &rules},
	}
	for _, cmd := range commands {
		if _, err := a.bridgeAction(cmd); err == nil {
			t.Fatalf("%s accepted without authorization", cmd.Action)
		}
		current, err := a.settingsInfo("")
		if err != nil || current.Revision != info.Revision {
			t.Fatalf("rejected %s altered settings: %+v %v", cmd.Action, current, err)
		}
		for _, tool := range bridgeTools {
			if tool["name"] == "renamer_"+cmd.Action {
				required, _ := tool["inputSchema"].(map[string]any)["required"].([]string)
				if !slices.Contains(required, "authorized") {
					t.Fatalf("%s schema omits authorization", cmd.Action)
				}
			}
		}
	}
	for _, cmd := range commands {
		current, err := a.settingsInfo("")
		if err != nil {
			t.Fatal(err)
		}
		cmd.Revision, cmd.Authorized = &current.Revision, true
		if _, err := a.bridgeAction(cmd); err != nil {
			t.Fatalf("authorized %s: %v", cmd.Action, err)
		}
	}
	if _, err := a.bridgeAction(bridgeCommand{Action: "update_rules", Authorized: true, Rules: &rules}); err == nil {
		t.Fatal("rule write accepted without a revision")
	}
}
