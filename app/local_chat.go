package main

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

type chatSession struct {
	turn    sync.Mutex
	history []string
	pending *chatApproval

	slot     chan struct{}
	lifetime context.Context
	cancel   context.CancelFunc
	model    *localModel
}

func (c *chatSession) init() {
	c.slot = make(chan struct{}, 1)
	c.lifetime, c.cancel = context.WithCancel(context.Background())
}

func (c *chatSession) closeModel() {
	c.model.Close()
	c.model = nil
}

type chatRequest struct {
	Message, Folder, Model string
	Operation              scanOperation
}
type chatPlan struct {
	Message           string              `json:"message"`
	Query             string              `json:"query"`
	Action            string              `json:"action"`
	Folder            string              `json:"folder"`
	Indices           []int               `json:"indices"`
	Include           []string            `json:"include_extensions"`
	Exclude           []string            `json:"exclude_extensions"`
	WithoutAI         bool                `json:"without_ai"`
	Offset            int                 `json:"offset"`
	UseImageScanner   bool                `json:"use_image_scanner"`
	ScanInstructions  string              `json:"scan_instructions"`
	Operation         scanOperation       `json:"operation"`
	ScopeMode         string              `json:"scope_mode"`
	Subfolders        string              `json:"subfolders"`
	ScanAI            string              `json:"scan_ai"`
	Fresh             bool                `json:"fresh"`
	Diagnose          bool                `json:"diagnose_first"`
	SaveDefaults      bool                `json:"save_defaults"`
	ShowResults       bool                `json:"show_results"`
	ExactOnly         bool                `json:"exact_only"`
	Run               string              `json:"run"`
	OtherRun          string              `json:"other_run"`
	Name              string              `json:"filename"`
	Destination       string              `json:"destination"`
	Flagged           bool                `json:"flagged"`
	RetryModelFailure bool                `json:"retry_if_model_failed"`
	Settings          []textSettingChange `json:"settings"`
	model             string
	userText          string
}
type chatApproval struct {
	Token, Label string
	job          string
	revision     uint64
	indices      []int
	undo         bool
	proposals    []proposalRow
}
type chatResultGroup struct {
	Label string
	Files []string
}

type chatReply struct {
	Folder          string            `json:",omitempty"`
	OpenReview      bool              `json:",omitempty"`
	SettingsChanged bool              `json:",omitempty"`
	ScanID          string            `json:",omitempty"`
	ExactOnly       bool              `json:",omitempty"`
	ShowResults     bool              `json:",omitempty"`
	Groups          []chatResultGroup `json:",omitempty"`

	TestDraft *testPlan `json:",omitempty"`
	Consolidation *consolidationDraft `json:",omitempty"`

	Message   string
	Sources   []onlineSource `json:",omitempty"`
	Proposals []proposalRow  `json:",omitempty"`
	Approval  *chatApproval  `json:",omitempty"`
}

func (a *application) talk(ctx context.Context, req chatRequest) (chatReply, error) {
	message := strings.TrimSpace(req.Message)
	if message == "" || len(message) > 6000 || len(req.Folder) > 1200 {
		return chatReply{}, errors.New("Enter a message of up to 6,000 bytes")
	}
	if req.Model == "" {
		req.Model = "configured"
	}
	if !slices.Contains([]string{"configured", "qwen3.5-4b", "qwen2.5-vl-3b", "qwen3.5-9b"}, req.Model) {
		return chatReply{}, errors.New("Choose an installed local chat model")
	}
	c := &a.chat
	if !c.turn.TryLock() {
		return chatReply{}, errors.New("The previous chat message is still running")
	}
	defer c.turn.Unlock()
	if c.lifetime.Err() != nil {
		return chatReply{}, errors.New("The app is closing")
	}
	if strings.HasPrefix(strings.ToLower(message), "plan a test:") || strings.HasPrefix(strings.ToLower(message), "run a test:") {
		return a.draftTestInChat(ctx, req)
	}
	plan, immediate := immediateChatPlan(message)
	if !immediate {
		var err error
		plan, err = a.buildChatPlan(ctx, req)
		if err != nil {
			return chatReply{}, err
		}
	}
	if plan.Action == "test_plan" {
		return a.draftTestInChat(ctx, req)
	}
	plan.model, plan.userText = req.Model, message
	if plan.Action == "start" && plan.Operation == "" {
		plan.Operation = req.Operation
	}
	if plan.Action == "start" && (plan.UseImageScanner || plan.ScanInstructions != "") {
		plan.ScanInstructions = message
	}
	reply, err := a.executeChat(ctx, plan, req.Folder)
	if err != nil {
		return chatReply{}, err
	}
	c.pending = reply.Approval
	history := "User: " + message + "\nRenamer: " + reply.Message
	for _, row := range reply.Proposals[:min(16, len(reply.Proposals))] {
		history += fmt.Sprintf("\n%d: %s -> %s", row.Index, filepath.Base(row.From), filepath.Base(row.To))
	}
	for _, source := range reply.Sources[:min(4, len(reply.Sources))] {
		history += "\nSource: " + chars(source.Title, 140) + " — " + chars(source.Detail, 280) + " (" + chars(source.URL, 250) + ")"
	}
	c.history = append(c.history, chars(history, 2400))
	if len(c.history) > 8 {
		c.history = c.history[len(c.history)-8:]
	}
	return reply, nil
}

func (a *application) resetChat() error {
	if !a.chat.turn.TryLock() {
		return errors.New("Wait for the current chat message")
	}
	defer a.chat.turn.Unlock()
	a.chat.history, a.chat.pending = nil, nil
	return nil
}
