package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

func runMCP(home string, input io.Reader, output io.Writer) {
	in := bufio.NewScanner(input)
	in.Buffer(make([]byte, 8192), 1<<20)
	out := json.NewEncoder(output)
	for in.Scan() {
		var req struct {
			JSONRPC, Method string
			ID              json.RawMessage
			Params          json.RawMessage
		}
		if json.Unmarshal(in.Bytes(), &req) != nil || len(req.ID) == 0 {
			continue
		}
		result := map[string]any{"jsonrpc": "2.0", "id": req.ID}
		switch req.Method {
		case "initialize":
			var p struct{ ProtocolVersion string }
			_ = json.Unmarshal(req.Params, &p)
			switch p.ProtocolVersion {
			case "2024-11-05", "2025-03-26", "2025-06-18", "2025-11-25":
			default:
				p.ProtocolVersion = "2025-11-25"
			}
			result["result"] = map[string]any{"protocolVersion": p.ProtocolVersion, "capabilities": map[string]any{"tools": map[string]bool{}},
				"serverInfo": map[string]string{"name": "local-file-renamer", "version": appVersion}}
		case "ping":
			result["result"] = map[string]any{}
		case "tools/list":
			result["result"] = map[string]any{"tools": bridgeTools}
		case "tools/call":
			var p struct {
				Name      string
				Arguments bridgeCommand
			}
			err := json.Unmarshal(req.Params, &p)
			var data string
			if err == nil {
				p.Arguments.Action = strings.TrimPrefix(p.Name, "renamer_")
				known := false
				for _, tool := range bridgeTools {
					if tool["name"] == p.Name {
						known = true
						break
					}
				}
				if known {
					p.Arguments.ClientVersion = appVersion
					data, err = callBridge(home, p.Arguments)
					if err == nil && p.Arguments.Action == "capabilities" {
						data, err = bridgeVersionDetails(data)
					}
				} else {
					err = errors.New("Unknown renamer tool")
				}
			}
			if err != nil {
				data = err.Error()
			}
			result["result"] = map[string]any{"isError": err != nil, "content": []map[string]string{{"type": "text", "text": data}}}
		default:
			result["error"] = map[string]any{"code": -32601, "message": "Method not found"}
		}
		if out.Encode(result) != nil {
			return
		}
	}
}

func bridgeVersionDetails(data string) (string, error) {
	var versions map[string]any
	if err := json.Unmarshal([]byte(data), &versions); err != nil || versions == nil {
		return "", errors.New("Renamer returned invalid capability details")
	}
	versions["stdio_bridge_version"] = appVersion
	if _, ok := versions["running_app_version"]; !ok {
		versions["running_app_version"] = versions["version"]
	}
	result, err := json.Marshal(versions)
	return string(result), err
}

func callBridge(home string, cmd bridgeCommand) (string, error) {
	key, err := os.ReadFile(bridgeKeyPath(home))
	if err != nil || len(key) != 48 {
		return "", errors.New("Open Local File Renamer and allow the local ChatGPT connection.")
	}
	body, err := json.Marshal(cmd)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequest("POST", bridgeURL, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+string(key))
	timeout := 12 * time.Second
	if cmd.Action == "apply" {
		timeout = 5 * time.Minute
	}
	client := http.Client{Transport: loopbackTransport, Timeout: timeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return "", errors.New("Local File Renamer did not respond. Check the job status before retrying. For exact duplicates, retry with the same plan and revision.")
	}
	defer resp.Body.Close()
	return readBridgeResponse(resp.StatusCode, resp.Body)
}

func readBridgeResponse(status int, body io.Reader) (string, error) {
	b, err := io.ReadAll(io.LimitReader(body, bridgeResponseLimit+1))
	if err != nil {
		return "", err
	}
	if len(b) > bridgeResponseLimit {
		return "", errors.New("Renamer response exceeds the bridge limit. Request a filtered or smaller page.")
	}
	if status != http.StatusOK {
		return "", errors.New(strings.TrimSpace(string(b)))
	}
	if !json.Valid(b) {
		return "", errors.New("Renamer returned incomplete or invalid JSON")
	}
	return string(b), nil
}
