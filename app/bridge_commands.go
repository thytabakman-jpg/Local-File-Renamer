package main

import (
	"context"
	"errors"
	"path/filepath"
	"time"
)

func (a *application) startBridgeScan(cmd bridgeCommand) (any, error) {
	if !filepath.IsAbs(cmd.Root) {
		return nil, errors.New("Provide the full path of the folder to preview")
	}
	jobID := time.Now().UTC().Format("20060102T150405.000000000") + "-" + token()[:12]
	setup := scanStartOptions{ScopeMode: cmd.ScopeMode, Subfolders: cmd.Subfolders, Fresh: cmd.Fresh, FallbackAI: true, JobID: jobID}
	err := a.launchScan(cmd.Root, cmd.Partial, cmd.Profile, cmd.Operation, setup, func(opts *scanSettings) error {
		updated, patchErr := patchSettings(*opts, cmd.Changes)
		if patchErr != nil {
			return patchErr
		}
		*opts = updated
		if err := setup.configure(opts, cmd.Extensions); err != nil {
			return err
		}
		if opts.Execution.Mode == "automatic" && cmd.Operation != scanMove && cmd.Operation != scanDuplicates && !cmd.Authorized {
			return errors.New("This profile applies some naming rules automatically. Use an authorised start or a preview profile.")
		}
		if cmd.Folders != nil {
			opts.Execution.FolderRenames = *cmd.Folders
		}
		if cmd.Repair != nil {
			opts.Execution.Metadata = *cmd.Repair
		}
		if cmd.Sort != nil {
			opts.Execution.Moves = *cmd.Sort
		}
		if cmd.MediaSamples != nil {
			opts.Evidence.MediaSamples = *cmd.MediaSamples
		}
		return validateSettings(*opts)
	})
	return map[string]any{"job": jobID, "phase": "indexing"}, err
}

func (a *application) applyBridgeCommand(cmd bridgeCommand, revision uint64) (any, error) {
	if cmd.PlanID != "" {
		if !cmd.Authorized || cmd.Revision == nil || len(cmd.Indices) != 0 || len(cmd.Destinations) != 0 || cmd.Resume {
			return nil, errors.New("Apply the exact duplicate plan only with explicit authorization, its original revision, and no other selection")
		}
		if !recycleAvailable {
			return nil, errors.New("The Windows Recycle Bin is unavailable")
		}
		return a.applyExactBatch(context.Background(), cmd.Job, cmd.PlanID, revision, recycleFile)
	}
	if !cmd.Authorized || cmd.Revision == nil {
		return nil, errors.New("Apply requires an authorized selection and the current proposal revision")
	}
	return a.bridgeApplySelection(cmd.Job, revision, cmd.Indices, cmd.Resume, cmd.Destinations)
}

// Persistent settings writes require explicit user approval through MCP.
func bridgeSettingsAuthorized(cmd bridgeCommand) bool {
	switch cmd.Action {
	case "patch_settings", "save_profile", "restore_profile", "update_rules":
		return cmd.Authorized
	default:
		return true
	}
}

func (a *application) bridgeAction(cmd bridgeCommand) (any, error) {
	if cmd.Action == "github_migration" {
		if cmd.GitHub == nil { return nil, errors.New("Provide a structured GitHub migration command") }
		return a.githubAction(*cmd.GitHub)
	}
	if !bridgeSettingsAuthorized(cmd) {
		return nil, errors.New("Saving settings or rules requires explicit user authorization")
	}
	var response any = map[string]bool{"ok": true}
	var err error
	revision := func() uint64 {
		if cmd.Revision != nil {
			return *cmd.Revision
		}
		return 0
	}
	switch cmd.Action {
	case "test_status":
		response, err = a.testStatus(cmd.Job)
	case "test_start":
		if !cmd.Authorized {
			return nil, errors.New("Review the test plan and obtain approval before starting it")
		}
		if cmd.Test != nil {
			if cmd.Job != "" {
				return nil, errors.New("Supply a saved job ID or a test plan")
			}
			saved, err := a.saveTestPlan(*cmd.Test)
			if err != nil {
				return nil, err
			}
			cmd.Job = saved.Job
		}
		response, err = a.startTest(cmd.Job)
	case "status":
		response, err = a.bridgeStatus(cmd.Job)
	case "capabilities":
		names := make([]string, 0, len(bridgeTools))
		for _, tool := range bridgeTools {
			names = append(names, tool["name"].(string))
		}
		response = map[string]any{"version": appVersion, "running_app_version": appVersion, "stdio_bridge_version": cmd.ClientVersion,
			"connection_api": bridgeVersion, "tools": names, "page_size": 100, "max_reassessment": 200}
	case "start":
		return a.startBridgeScan(cmd)
	case "get_settings":
		info, infoErr := a.settingsInfo(cmd.Profile)
		if infoErr != nil || len(cmd.Fields) == 0 {
			return info, infoErr
		}
		fields := make(map[string]any)
		for _, field := range cmd.Fields {
			spec, ok := info.Fields[field]
			if !ok {
				return nil, errors.New("Unknown setting: " + field)
			}
			if field == "execution.auto_kinds" {
				spec.Values = classifications
			}
			value, err := settingValue(info.Effective, field)
			if err != nil {
				return nil, err
			}
			def, err := settingValue(info.Defaults, field)
			if err != nil {
				return nil, err
			}
			fields[field] = map[string]any{"value": value, "default": def, "spec": spec}
		}
		response = map[string]any{"revision": info.Revision, "active": info.Active, "fields": fields}
	case "patch_settings":
		if cmd.Revision == nil {
			return nil, errors.New("Saving profile changes requires authorization and the current settings revision")
		}
		value, patchErr := a.patchProfile(revision(), cmd.Profile, cmd.Changes, cmd.Reset)
		response, err = map[string]uint64{"revision": value}, patchErr
	case "save_profile", "restore_profile":
		err = a.changeProfile(cmd.Revision, cmd.Profile, cmd.Settings, cmd.Activate, cmd.Action == "restore_profile")
	case "scan_results":
		response, err = a.bridgeResults(cmd)
	case "proposals":
		response, err = a.proposalPage(cmd.Job, max(0, cmd.Offset))
	case "inspections":
		a.mu.Lock()
		if cmd.Job != "" && cmd.Job != a.v.Job {
			err = errors.New("The selected run changed")
		} else if !cmd.IncludeNames {
			err = errors.New("Set include_names after the user requests per-file details")
		} else {
			response, err = a.inspectionPageLocked(max(0, cmd.Offset), false)
		}
		a.mu.Unlock()
	case "report":
		report, reportErr := a.report(cmd.Job)
		if !cmd.IncludeNames && report.Receipt.LastError != "" {
			report.Receipt.LastError = "The run reported an error. See local details."
		}
		response, err = report, reportErr
	case "compare_runs":
		report, reportErr := a.compareRuns(cmd.First, cmd.Second, max(0, cmd.Offset), cmd.IncludeNames)
		if !cmd.IncludeNames {
			report.FirstReceipt.LastError = ""
			report.SecondReceipt.LastError = ""
		}
		response, err = report, reportErr
	case "get_rules":
		response = a.getRules()
	case "update_rules":
		err = a.changeRules(cmd.Revision, cmd.Rules)
	case "correct":
		if cmd.Index == nil || cmd.Revision == nil {
			return nil, errors.New("Provide the assessed file index and current revision")
		}
		err = a.correct(cmd.Job, revision(), *cmd.Index, cmd.Kind, cmd.Name)
	case "change_location":
		if cmd.Index == nil || cmd.Revision == nil {
			return nil, errors.New("Provide the assessed file index and current revision")
		}
		err = a.changeLocation(cmd.Job, revision(), *cmd.Index, cmd.Destination)
	case "consolidation_review":
		if !cmd.IncludeNames || cmd.Revision == nil || len(cmd.Indices) != 2 {
			return nil, errors.New("Provide the current job revision, two file indices and explicit request for names")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		draft, draftErr := a.previewConsolidation(ctx, cmd.Job, *cmd.Revision, cmd.Indices[0], cmd.Indices[1])
		draft.Text = ""
		return draft, draftErr
	case "reference_review":
		if !cmd.IncludeNames || cmd.Index == nil {
			return nil, errors.New("Provide a file index and explicit request for names")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		return a.checkFileReferences(ctx, cmd.Job, *cmd.Index)
	case "model_comparison_plan":
		if !filepath.IsAbs(cmd.Root) {
			return nil, errors.New("Choose an absolute representative test folder")
		}
		return modelComparisonPlan(filepath.Clean(cmd.Root)), nil
	case "semantic_sort":
		if !cmd.Authorized || cmd.Revision == nil || cmd.Job == "" {
			return nil, errors.New("Semantic refinement requires an approved run and its current revision")
		}
		err = a.startSemanticSort(cmd.Job, revision())
	case "reassess":
		if cmd.Revision == nil {
			return nil, errors.New("Provide the current proposal revision")
		}
		err = a.reassess(cmd.Job, revision(), cmd.Indices, cmd.Group, cmd.Value, cmd.Refresh)
	case "apply":
		return a.applyBridgeCommand(cmd, revision())
	case "undo":
		if !cmd.Authorized {
			return nil, errors.New("Undo requires authorization for the specified run and revision")
		}
		err = a.undoJobRevision(cmd.Job, cmd.Revision)
	case "diagnostics":
		response, err = a.diagnostic(cmd.Job, cmd.IncludeNames)
	case "pause":
		a.mu.Lock()
		if a.scanActive || a.v.Phase == "indexing" || a.v.Phase == "semantic-sort" || a.v.Phase == "semantic-experiment" {
			a.pauseLocked()
		} else {
			err = errors.New("No active scan to pause")
		}
		a.mu.Unlock()
	case "resume":
		err = a.resumeBridgeScan(cmd)
	default:
		err = errors.New("Unknown renamer command")
	}
	return response, err
}

func (a *application) resumeBridgeScan(cmd bridgeCommand) error {
	if !cmd.Authorized || cmd.Job == "" || cmd.Revision == nil {
		return errors.New("Resume requires authorization, the selected job ID and its current revision")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.s == nil || a.v.Job != cmd.Job || a.s.planRevision != *cmd.Revision {
		return errors.New("The selected run or its revision changed; read status again")
	}
	return a.resumeLocked(cmd.Job, a.v.Partial, true)
}
