package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestMCPInitializeAndToolListUseCurrentApplicationBuild(t *testing.T) {
	requests := []string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25"}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`,
	}
	var output bytes.Buffer
	runMCP(t.TempDir(), strings.NewReader(strings.Join(requests, "\n") + "\n"), &output)

	lines := strings.Split(strings.TrimSpace(output.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected two MCP responses, got %d: %q", len(lines), output.String())
	}
	var initialized struct {
		JSONRPC string `json:"jsonrpc"`
		ID      int    `json:"id"`
		Result  struct {
			ProtocolVersion string `json:"protocolVersion"`
			ServerInfo      struct {
				Name    string `json:"name"`
				Version string `json:"version"`
			} `json:"serverInfo"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(lines[0]), &initialized); err != nil {
		t.Fatal(err)
	}
	if initialized.JSONRPC != "2.0" || initialized.ID != 1 ||
		initialized.Result.ProtocolVersion != "2025-11-25" ||
		initialized.Result.ServerInfo.Name != "local-file-renamer" ||
		initialized.Result.ServerInfo.Version != appVersion {
		t.Fatalf("unexpected initialize response: %+v", initialized)
	}

	var listed struct {
		JSONRPC string `json:"jsonrpc"`
		ID      int    `json:"id"`
		Result  struct {
			Tools []struct {
				Name        string         `json:"name"`
				InputSchema map[string]any `json:"inputSchema"`
			} `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(lines[1]), &listed); err != nil {
		t.Fatal(err)
	}
	if listed.JSONRPC != "2.0" || listed.ID != 2 || len(listed.Result.Tools) != len(bridgeTools) {
		t.Fatalf("tools/list does not match the current application tool set: got=%d want=%d",
			len(listed.Result.Tools), len(bridgeTools))
	}
	found := map[string]bool{}
	for i, tool := range bridgeTools {
		want, ok := tool["name"].(string)
		if !ok || listed.Result.Tools[i].Name != want {
			t.Fatalf("tool %d mismatch: got=%q want=%q", i, listed.Result.Tools[i].Name, want)
		}
		found[want] = true
		if listed.Result.Tools[i].InputSchema["type"] != "object" {
			t.Fatalf("%s has no object input schema", want)
		}
	}
	for _, required := range []string{"renamer_capabilities", "renamer_status"} {
		if !found[required] {
			t.Fatalf("current tool list omitted stable discovery tool %s", required)
		}
	}
}

func TestMCPInitializeNegotiatesSupportedProtocolVersions(t *testing.T) {
	cases := []struct {
		request string
		want    string
	}{
		{"2024-11-05", "2024-11-05"},
		{"2025-03-26", "2025-03-26"},
		{"2025-06-18", "2025-06-18"},
		{"2025-11-25", "2025-11-25"},
		{"unsupported", "2025-11-25"},
	}
	for i, tc := range cases {
		t.Run(fmt.Sprintf("case_%d", i), func(t *testing.T) {
			request := fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":%q}}` + "\n", tc.request)
			var output bytes.Buffer
			runMCP(t.TempDir(), strings.NewReader(request), &output)
			var response struct {
				Result struct {
					ProtocolVersion string `json:"protocolVersion"`
				} `json:"result"`
			}
			if err := json.Unmarshal(bytes.TrimSpace(output.Bytes()), &response); err != nil {
				t.Fatal(err)
			}
			if response.Result.ProtocolVersion != tc.want {
				t.Fatalf("protocol=%q want=%q", response.Result.ProtocolVersion, tc.want)
			}
		})
	}
}

func TestBridgeVersionDetailsPreservesAppAndConnectionAPIMetadata(t *testing.T) {
	input := `{"version":"4.17","running_app_version":"4.17","connection_api":9,"tools":["renamer_capabilities","renamer_status"]}`
	encoded, err := bridgeVersionDetails(input)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(encoded), &got); err != nil {
		t.Fatal(err)
	}
	if got["running_app_version"] != "4.17" || got["stdio_bridge_version"] != appVersion {
		t.Fatalf("application/STDIO version fields were not preserved: %#v", got)
	}
	if got["connection_api"] != float64(9) {
		t.Fatalf("connection_api=%v want 9", got["connection_api"])
	}
	tools, ok := got["tools"].([]any)
	if !ok || len(tools) != 2 || tools[0] != "renamer_capabilities" || tools[1] != "renamer_status" {
		t.Fatalf("current tool inventory was not preserved: %#v", got["tools"])
	}
}
