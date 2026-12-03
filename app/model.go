package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image/jpeg"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const modelRequestTimeout = 3 * time.Minute

type localModel struct {
	url, token string
	command    *exec.Cmd
	done       chan error
	log        *os.File
	settings   *scanSettings
}

func token() string {
	data := make([]byte, 24)
	_, _ = rand.Read(data)
	return hex.EncodeToString(data)
}
func startModel(ctx context.Context, backend, dir, logPath string) (*localModel, error) {
	return startModelWith(ctx, backend, dir, logPath, defaultSettings(), true)
}

func startModelWith(ctx context.Context, backend, dir, logPath string, opts scanSettings, vision bool) (*localModel, error) {
	_, _, resources := modelProfileFor(opts.AI.Model)
	if len(resources) == 0 {
		return nil, modelFailure{modelUnavailable, "local AI is disabled"}
	}
	if len(resources) < 2 && vision {
		return nil, modelFailure{modelProcess, "local model vision resources are unavailable"}
	}
	for _, resource := range resources {
		if !modelFileAvailable(filepath.Join(dir, resource.name), resource) {
			return nil, modelFailure{modelProcess, "local model files are unavailable"}
		}
	}
	args := []string{"--ctx-size", strconv.Itoa(modelContextTokens), "--parallel", "1", "--threads", strconv.Itoa(opts.Resources.Threads), "--threads-batch", strconv.Itoa(opts.Resources.BatchThreads), "--n-gpu-layers", "0",
		"--jinja", "--no-webui", "--reasoning", "off", "--no-warmup", "--cache-ram", "0"}
	if vision {
		args = append(args, "--mmproj", filepath.Join(dir, resources[1].name), "--no-mmproj-offload", "--image-max-tokens", strconv.Itoa(modelVisionLimit))
	}
	return startLocalModelServer(ctx, backend, logPath, opts, filepath.Join(dir, resources[0].name), args)
}

// Shared loopback process lifecycle for generative and embedding model adapters.
func startLocalModelServer(ctx context.Context, backend, logPath string, opts scanSettings, modelPath string, modelArgs []string) (*localModel, error) {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	exe := filepath.Join(backend, "llama-server")
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	auth := token()
	args := append([]string{"--host", "127.0.0.1", "--port", fmt.Sprint(port), "--api-key", auth, "--model", modelPath}, modelArgs...)
	cmd := exec.CommandContext(ctx, exe, args...)
	configureModelPriority(cmd, opts.Resources.Priority)
	cmd.Dir = backend
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		return nil, err
	}
	cmd.Stdout = f
	cmd.Stderr = f
	m := &localModel{url: fmt.Sprintf("http://127.0.0.1:%d", port), token: auth, command: cmd, done: make(chan error, 1), log: f, settings: &opts}
	if err := cmd.Start(); err != nil {
		f.Close()
		return nil, modelFailure{modelProcess, "could not start local model: " + err.Error()}
	}
	applyModelPriority(cmd, opts.Resources.Priority)
	go func() { m.done <- cmd.Wait(); close(m.done); f.Close() }()
	deadline := time.NewTimer(90 * time.Second)
	defer deadline.Stop()
	tick := time.NewTicker(350 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case err := <-m.done:
			m.Close()
			return nil, modelFailure{modelProcess, fmt.Sprintf("local model exited (%v). See model.log in this run", err)}
		case <-ctx.Done():
			m.Close()
			return nil, ctx.Err()
		case <-deadline.C:
			m.Close()
			return nil, modelFailure{modelTimeout, "local model did not become ready within 90 seconds"}
		case <-tick.C:
			res, err := m.request(ctx, "GET", "/health", nil, 2*time.Second)
			if err == nil && strings.Contains(string(res), `"ok"`) {
				return m, nil
			}
		}
	}
}
func (m *localModel) Close() {
	if m != nil && m.command != nil && m.command.Process != nil {
		_ = m.command.Process.Kill()
		<-m.done
	}
}
func (m *localModel) request(ctx context.Context, method, path string, body []byte, timeout time.Duration) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, m.url+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+m.token)
	req.Header.Set("Content-Type", "application/json")
	client := http.Client{Timeout: timeout, Transport: loopbackTransport}
	r, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		var timeoutError net.Error
		if errors.As(err, &timeoutError) && timeoutError.Timeout() {
			return nil, modelFailure{modelTimeout, "local model request reached its time limit"}
		}
		if m.done != nil {
			timer := time.NewTimer(90 * time.Millisecond)
			defer timer.Stop()
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-m.done:
				return nil, modelFailure{modelProcess, "local model exited during the request. See model.log in this run"}
			case <-timer.C:
			}
		}
		return nil, modelFailure{modelUnavailable, "could not communicate with the local model"}
	}
	defer r.Body.Close()
	result, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err == nil && r.StatusCode != 200 {
		message := strings.ToLower(string(result))
		kind := modelUnavailable
		switch {
		case strings.Contains(message, "context") && (strings.Contains(message, "exceed") || strings.Contains(message, "too") || strings.Contains(message, "limit") || strings.Contains(message, "size")):
			kind = modelOversized
		case r.StatusCode == http.StatusBadRequest || r.StatusCode == http.StatusUnprocessableEntity:
			kind = modelInvalid
		}
		err = modelFailure{kind, fmt.Sprintf("local model returned HTTP %d", r.StatusCode)}
	}
	return result, err
}

var loopbackTransport = &http.Transport{MaxIdleConns: 2, IdleConnTimeout: 45 * time.Second}
const (
	modelContextTokens = 4096
	modelVisionLimit   = 1024
	modelOversized     = "Request too large"
	modelTimeout       = "Timed out"
	modelInvalid       = "Invalid response"
	modelProcess       = "Model process failed"
	modelUnavailable   = "Model unavailable"
)

type modelFailure struct {
	kind, detail string
}

func (e modelFailure) Error() string { return e.detail }

func hasModelFailure(err error, kind string) bool {
	var failure modelFailure
	return errors.As(err, &failure) && failure.kind == kind
}

func (m *localModel) options() scanSettings {
	if m.settings != nil {
		return *m.settings
	}
	return defaultSettings()
}

// JPEG transport bytes do not enter the text tokenizer. Reserve vision patches
// conservatively before the separate image encoder and its template markers.
func imageTokenAllowance(data []byte) (int, error) {
	if len(data) == 0 {
		return 0, nil
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width < 1 || cfg.Height < 1 {
		return 0, modelFailure{modelInvalid, "could not measure the model image"}
	}
	// Cap arithmetic for inputs accepted by the OCR extractors.
	if max(cfg.Width, cfg.Height) > 4096 {
		return modelContextTokens, nil
	}
	return modelVisionLimit + 128, nil
}

func (m *localModel) tokenCount(ctx context.Context, messages []map[string]any, fallback int) (int, error) {
	encoded, _ := json.Marshal(map[string]any{"messages": messages, "chat_template_kwargs": map[string]bool{"enable_thinking": false}, "add_generation_prompt": true})
	body, err := m.request(ctx, "POST", "/apply-template", encoded, 4*time.Second)
	var rendered struct{ Prompt string }
	if err != nil || json.Unmarshal(body, &rendered) != nil || rendered.Prompt == "" {
		return fallback, ctx.Err()
	}
	encoded, _ = json.Marshal(map[string]any{"content": rendered.Prompt, "add_special": true, "parse_special": true})
	body, err = m.request(ctx, "POST", "/tokenize", encoded, 4*time.Second)
	var counted struct{ Tokens []json.RawMessage }
	if err != nil || json.Unmarshal(body, &counted) != nil || len(counted.Tokens) == 0 {
		return fallback, ctx.Err()
	}
	return len(counted.Tokens) + 96, nil
}

// fitCompletionInput owns context admission; budgetCompletion owns retries.
func (m *localModel) fitCompletionInput(ctx context.Context, system string, input func(int) string, budget, reserved, contextLimit int) ([]map[string]any, string, int, error) {
	for {
		text := input(budget)
		messages := []map[string]any{{"role": "system", "content": system}, {"role": "user", "content": text}}
		// UTF-8 bytes bound the byte-level tokenizer when counting routes are absent.
		count, err := m.tokenCount(ctx, messages, len(system)+len(text)+128)
		if err != nil {
			return nil, "", budget, err
		}
		if count+reserved <= contextLimit {
			return messages, text, budget, nil
		}
		if budget == 0 {
			return nil, "", budget, modelFailure{modelOversized, "instructions, metadata and image do not fit within the local model context"}
		}
		budget /= 2
	}
}

func (m *localModel) budgetCompletion(ctx context.Context, system string, input func(int) string, photo []byte, schema json.RawMessage, responseTokens int, timeout time.Duration, accept func(string) error) error {
	visionTokens, err := imageTokenAllowance(photo)
	if err != nil {
		return err
	}
	contextLimit := modelContextTokens
	budget := 5900
	if len(photo) != 0 {
		budget = 480
	}
	attempts := 1 + m.options().Recovery.RequestRetries
	for attempt := 0; attempt < attempts; attempt++ {
		messages, text, fittedBudget, fitErr := m.fitCompletionInput(ctx, system, input, budget, visionTokens+responseTokens, contextLimit)
		if fitErr != nil {
			return fitErr
		}
		budget = fittedBudget
		if len(photo) > 0 {
			messages[1]["content"] = []map[string]any{
				{"type": "image_url", "image_url": map[string]string{"url": "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(photo)}},
				{"type": "text", "text": text},
			}
		}
		request := map[string]any{
			"messages": messages, "chat_template_kwargs": map[string]bool{"enable_thinking": false},
			"temperature": 0, "max_tokens": responseTokens,
		}
		if schema != nil {
			request["response_format"] = map[string]any{"type": "json_schema", "json_schema": map[string]any{"name": "file_assessment", "schema": schema, "strict": true}}
		}
		body, _ := json.Marshal(request)
		var content string
		var timing completionTiming
		content, timing, err = m.complete(ctx, body, timeout)
		if err == nil {
			err = accept(content)
		}
		if capture, ok := ctx.Value(captureKey{}).(*completionCapture); ok {
			capture.add(timing, system, text, len(photo) != 0, content, err)
		}
		if err == nil || attempt+1 == attempts {
			return err
		}
		if hasModelFailure(err, modelOversized) {
			if budget == 0 && len(photo) == 0 {
				return err
			}
			if len(photo) > 0 {
				photo, err = resizeJPEG(photo, 256>>attempt)
				if err != nil {
					return err
				}
				visionTokens, err = imageTokenAllowance(photo)
				if err != nil {
					return err
				}
			}
			budget = min(budget/3, 700)
			contextLimit = max(1024, contextLimit/2)
		} else if hasModelFailure(err, modelInvalid) && schema != nil {
			budget /= 2
			system += " Return one complete JSON object with every requested field."
		} else {
			return err
		}
	}
	return err
}

func (m *localModel) complete(ctx context.Context, body []byte, timeout time.Duration) (string, completionTiming, error) {
	b, err := m.request(ctx, "POST", "/v1/chat/completions", body, timeout)
	if err != nil {
		return "", completionTiming{}, err
	}
	var result struct {
		Timings completionTiming `json:"timings"`
		Choices []struct {
			Message      struct{ Content string }
			FinishReason string `json:"finish_reason"`
		}
	}
	if json.Unmarshal(b, &result) != nil || len(result.Choices) == 0 || result.Choices[0].FinishReason == "length" {
		return "", result.Timings, modelFailure{modelInvalid, "local model did not return a complete response"}
	}
	return result.Choices[0].Message.Content, result.Timings, nil
}
