package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

func configureChatScan(opts *scanSettings, plan chatPlan) error {
	if opts.Execution.Mode == "automatic" {
		opts.Execution.Mode = "review"
	}
	if len(plan.Include) > 0 {
		opts.Scope.IncludeExtensions = slices.Clone(plan.Include)
	}
	if len(plan.Exclude) > 0 {
		opts.Scope.ExcludeExtensions = append(slices.Clone(opts.Scope.ExcludeExtensions), plan.Exclude...)
	}
	if plan.UseImageScanner {
		if plan.WithoutAI {
			return errors.New("The image scanner needs a local vision model")
		}
		opts.Scope.IncludeExtensions = slices.Clone(imageExtensions)
		opts.Scope.ExcludeExtensions = slices.DeleteFunc(slices.Clone(opts.Scope.ExcludeExtensions), func(ext string) bool {
			return slices.Contains(imageExtensions, strings.ToLower(ext))
		})
		opts.AI.Model = plan.model
		if opts.AI.Model == "" {
			opts.AI.Model = "configured"
		}
		opts.AI.Invoke = "all"
	}
	if plan.ScanInstructions != "" {
		instructions := strings.TrimSpace(opts.AI.Instructions + "\n" + plan.ScanInstructions)
		if len(instructions) > 1200 {
			return errors.New("Use up to 1,200 bytes of combined profile and chat naming instructions")
		}
		opts.AI.Instructions = instructions
	}
	return validateSettings(*opts)
}

func (p chatPlan) scanSetup() (scanStartOptions, error) {
	setup := scanStartOptions{ScopeMode: p.ScopeMode, Fresh: p.Fresh, FallbackAI: !p.UseImageScanner}
	switch p.Subfolders {
	case "", "default":
	case "include", "exclude":
		value := p.Subfolders == "include"
		setup.Subfolders = &value
	default:
		return setup, errors.New("Choose whether to include subfolders")
	}
	return setup, nil
}

func (a *application) saveChatDefaults(plan chatPlan, message string) (string, error) {
	if !explicitDefaultsRequest.MatchString(message) {
		return "", errors.New("Say explicitly if these settings are for future scans")
	}
	setup, err := plan.scanSetup()
	if err != nil {
		return "", err
	}
	setup.Fresh = false
	info, err := a.settingsInfo("")
	if err != nil {
		return "", err
	}
	settings := info.Effective
	if plan.ScopeMode == "" && setup.Subfolders == nil && len(plan.Include) == 0 && len(plan.Exclude) == 0 && !plan.WithoutAI && plan.ScanAI == "" && len(plan.Settings) == 0 {
		if info.Run == nil {
			return "", errors.New("Specify the default settings to save or select a saved run first")
		}
		settings.Scope = info.Run.Scope
	} else {
		if err := applyChatScope(&settings, plan, setup); err != nil {
			return "", err
		}
	}
	if err := a.saveProfile(info.Revision, info.Active, &settings, true); err != nil {
		return "", err
	}
	summary := "Saved defaults for " + info.Active + ": " + settings.Scope.description() + "."
	if plan.WithoutAI || plan.ScanAI == "off" {
		summary += " New scans will use built-in analysis."
	}
	for _, change := range plan.Settings {
		if spec, ok := settingsSpecs[change.Key]; ok {
			summary += "\n" + spec.Label + " = " + change.Value
		}
	}
	return summary, nil
}

func applyChatScope(opts *scanSettings, plan chatPlan, setup scanStartOptions) error {
	if err := setup.configure(opts, plan.Include); err != nil {
		return err
	}
	if len(plan.Exclude) > 0 {
		opts.Scope.ExcludeExtensions = append(slices.Clone(opts.Scope.ExcludeExtensions), plan.Exclude...)
	}
	switch plan.ScanAI {
	case "":
	case "off":
		opts.AI.Invoke = "never"
	case "on":
		if opts.AI.Invoke == "never" {
			opts.AI.Invoke = "unresolved"
		}
		if opts.AI.Model == "off" {
			opts.AI.Model = "configured"
		}
	default:
		return errors.New("Choose whether to use local AI")
	}
	if err := applyChatSettings(opts, plan.Settings); err != nil {
		return err
	}
	if plan.WithoutAI {
		opts.AI.Invoke = "never"
	}
	return nil
}

type chatSettingChange struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

func applyChatSettings(opts *scanSettings, changes []chatSettingChange) error {
	if len(changes) == 0 {
		return nil
	}
	if len(changes) > 8 {
		return errors.New("Change up to eight settings at a time")
	}
	raw, err := json.Marshal(opts)
	if err != nil {
		return err
	}
	var sections map[string]map[string]json.RawMessage
	if err := json.Unmarshal(raw, &sections); err != nil {
		return err
	}
	for _, change := range changes {
		group, key, _ := strings.Cut(change.Key, ".")
		current, exists := sections[group][key]
		spec, known := settingsSpecs[change.Key]
		if !exists || !known {
			return fmt.Errorf("Unknown scan setting %q", change.Key)
		}
		value := []byte(strings.TrimSpace(change.Value))
		if current[0] == '"' {
			value, _ = json.Marshal(change.Value)
		}
		if !json.Valid(value) || string(value) == "null" {
			return fmt.Errorf("Provide a value for %s in the correct format", spec.Label)
		}
		sections[group][key] = value
	}
	raw, err = json.Marshal(sections)
	if err != nil {
		return err
	}
	var updated scanSettings
	if err := json.Unmarshal(raw, &updated); err != nil {
		return errors.New("One of the settings used a value with the wrong type")
	}
	*opts = updated
	return nil
}

func (a *application) startChatScan(v view, plan chatPlan, selected string) (chatReply, error) {
	folder := strings.TrimSpace(selected)
	var lines []string
	var recoveryScope *scanScope
	if plan.RetryModelFailure {
		diagnosis, err := a.chatDiagnostics(v)
		if err != nil {
			return chatReply{}, err
		}
		if !a.savedModelFailure(v) {
			diagnosis.Message += "\nThe saved run has no recorded model failure."
			return diagnosis, nil
		}
		info, err := a.settingsInfo("")
		if err != nil || info.Run == nil {
			return chatReply{}, errors.New("Open the failed run before retrying it")
		}
		recoveryScope = &info.Run.Scope
		plan.WithoutAI = true
		plan.Operation = v.Operation
		plan.Run, plan.Folder = "", ""
		folder = v.Root
		lines = append(lines, diagnosis.Message)
	}
	switch {
	case plan.Run != "":
		run, err := chatRun(v.Jobs, plan.Run, plan.Folder)
		if err != nil {
			return chatReply{}, err
		}
		folder = run.Root
	case strings.TrimSpace(plan.Folder) != "":
		folder = strings.TrimSpace(plan.Folder)
		normalise := func(value string) string { return strings.ToLower(strings.ReplaceAll(value, "\\", "/")) }
		if plan.userText != "" && !samePath(folder, selected) && !samePath(folder, v.Root) &&
			!strings.Contains(normalise(plan.userText), normalise(folder)) {
			return chatReply{}, errors.New("Choose the folder or give its full path in your message")
		}
	case folder == "":
		folder = v.Root
	}
	if !filepath.IsAbs(folder) {
		return chatReply{}, errors.New("Choose the full folder path in New scan or give it in Local chat")
	}
	if plan.Operation == "" {
		plan.Operation = v.Operation
		if plan.Operation == "" {
			plan.Operation = scanRename
		}
	}
	setup, err := plan.scanSetup()
	if err != nil {
		return chatReply{}, err
	}
	setup.RequestID = token()
	if plan.Diagnose {
		message, err := a.describeScanScope(v)
		if err != nil {
			return chatReply{}, err
		}
		lines = append(lines, message)
	}
	if plan.SaveDefaults {
		message, err := a.saveChatDefaults(plan, plan.userText)
		if err != nil {
			return chatReply{}, err
		}
		lines = append(lines, message)
	}

	err = a.launchScan(folder, plan.WithoutAI, "", plan.Operation, setup, func(opts *scanSettings) error {
		if recoveryScope != nil {
			opts.Scope = *recoveryScope
		}
		if err := applyChatScope(opts, plan, setup); err != nil {
			return err
		}
		// The shared configurator also accepts extension rules from older callers.
		config := plan
		config.Include, config.Exclude = nil, nil
		if err := configureChatScan(opts, config); err != nil {
			return err
		}
		if plan.UseImageScanner && !modelReadyFor(a.modelDir, opts.AI.Model) {
			name, _, _ := modelProfileFor(opts.AI.Model)
			return fmt.Errorf("Download %s in Scan settings before starting an image scan", name)
		}
		return nil
	})
	if err != nil {
		if plan.SaveDefaults {
			lines = append(lines, "Scan could not start. "+err.Error())
			return chatReply{Message: strings.Join(lines, "\n\n"), SettingsChanged: true}, nil
		}
		return chatReply{}, err
	}
	description := "The preview scan started for " + folder + "."
	if plan.Fresh {
		description = "Started a fresh preview scan in " + folder + "."
	}
	if plan.UseImageScanner {
		description = "Started an image-only preview in " + folder + " using the image scanner and your naming instructions."
	}
	lines = append(lines, description)
	return chatReply{Message: strings.Join(lines, "\n\n"), Folder: folder, ScanID: setup.RequestID,
		SettingsChanged: plan.SaveDefaults, ExactOnly: plan.ExactOnly, ShowResults: plan.ShowResults || plan.ExactOnly}, nil
}

func (a *application) savedModelFailure(v view) bool {
	if v.Job == "" || v.Busy || v.Partial {
		return false
	}
	report, err := a.diagnostic(v.Job, true)
	if err != nil {
		return false
	}
	if strings.Contains(strings.ToLower(report.LastError), "local ai failures") {
		return true
	}
	for _, issue := range report.RecentIssues {
		switch issue.Inspection.AI {
		case modelTimeout, modelUnavailable, modelProcess, modelInvalid:
			return true
		}
	}
	return false
}

func (a *application) resumeChatScan(id string, partial bool) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.s != nil && a.s.manifest.Auto {
		return errors.New("This saved scan applies eligible changes automatically. Resume it from the Scan tab.")
	}
	return a.resumeLocked(id, partial, true)
}
