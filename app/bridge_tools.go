package main

func toolSchema(properties map[string]any, required ...string) map[string]any {
	schema := map[string]any{"type": "object", "properties": properties, "additionalProperties": false}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

func bridgeTool(action, description string, properties map[string]any, required ...string) map[string]any {
	if properties == nil {
		properties = map[string]any{}
	}
	tool := map[string]any{"name": "renamer_" + action, "description": description, "inputSchema": toolSchema(properties, required...)}
	switch action {
	case "status", "capabilities", "diagnostics", "scan_results", "proposals", "inspections", "report", "compare_runs", "get_settings", "get_rules", "consolidation_review", "reference_review", "model_comparison_plan":
		tool["annotations"] = map[string]bool{"readOnlyHint": true}
	}
	return tool
}

func bridgeToolList() []map[string]any {
	str := map[string]string{"type": "string"}
	integer := map[string]any{"type": "integer", "minimum": 0}
	flag := map[string]string{"type": "boolean"}
	indices := map[string]any{"type": "array", "items": integer}
	rules := toolSchema(map[string]any{"normalize_spacing": flag, "replace_underscores": flag, "normalize_uppercase": flag,
		"prefer_specific_title": flag, "spelling": map[string]any{"type": "object", "additionalProperties": str}},
		"normalize_spacing", "replace_underscores", "normalize_uppercase", "prefer_specific_title")
	return []map[string]any{
		bridgeTool("test_start", "Start a user-approved local experiment from a saved test job or an explicit test plan. Returns a compact receipt. Passing a completed job reruns its saved plan.", map[string]any{"job": str, "test_plan": testPlanToolSchema(), "authorized": flag}, "authorized"),
		bridgeTool("test_status", "Check the progress or completion receipt of a local experiment. Open History in the Windows app to download the report.", map[string]any{"job": str}, "job"),
		bridgeTool("status", "Read the compact operation receipt by job ID. A completed duplicate scan can include its exact-copy approval plan.", map[string]any{"job": str}),
		bridgeTool("capabilities", "Check the STDIO bridge version and the running Windows app version separately.", nil),
		bridgeTool("diagnostics", "Read timing and recent issues for a selected or saved run. Set include_names only when the user requests per-file detail.", map[string]any{"job": str, "include_names": flag}),
		bridgeTool("pause", "Pause the active scan.", nil),
		bridgeTool("resume", "Resume the explicitly authorized selected paused scan using its saved settings. Read its job and revision from status first.", map[string]any{"job": str, "revision": integer, "authorized": flag}, "job", "revision", "authorized"),
		bridgeTool("start", "Start a scan of a user-selected local folder. Select operation rename, move, or duplicates. without_ai disables local inference.", map[string]any{"root": str, "operation": map[string]any{"type": "string", "enum": []scanOperation{scanRename, scanMove, scanDuplicates}}, "without_ai": flag, "rename_folders": flag, "repair_metadata": flag, "suggest_moves": flag, "media_samples": flag, "profile": str, "authorized": flag, "include_extensions": map[string]any{"type": "array", "items": str}, "scope_mode": map[string]any{"type": "string", "enum": []string{"all", "selected", "profile"}}, "subfolders": flag, "fresh": flag, "changes": map[string]string{"type": "object"}}, "root"),
		bridgeTool("scan_results", "Read filtered Move or Duplicate Check rows by job. Pass NextOffset and Revision for the next page. Set include_names only when the user requests paths.", map[string]any{"job": str, "include_names": flag, "offset": integer, "revision": integer, "limit": map[string]any{"type": "integer", "minimum": 1, "maximum": 100}, "filter": map[string]any{"type": "string", "enum": bridgeResultFilters}}, "job"),
		bridgeTool("proposals", "Read a page of proposals including paths, scan indices and draft markers. Pass NextOffset for the next page. Re-read the revision before applying.", map[string]any{"job": str, "offset": integer}),
		bridgeTool("inspections", "Read a page of per-file naming evidence summaries and timings, with paths but no excerpts or image data.", map[string]any{"job": str, "include_names": flag, "offset": integer}, "include_names"),
		bridgeTool("report", "Read compact counts, classifications, decisions and timings for the selected run.", map[string]any{"job": str, "include_names": flag}),
		bridgeTool("compare_runs", "Compare saved scans with verified identical starting copies. Returns changes in naming, classes, warnings, receipts and local AI contribution. Set include_names when requested.", map[string]any{"first": str, "second": str, "offset": integer, "include_names": flag}, "first", "second"),
		bridgeTool("get_settings", "Read the effective profile and current run settings, defaults, allowed values, and when changes take effect.", map[string]any{"profile": str, "fields": map[string]any{"type": "array", "items": str}}),
		bridgeTool("patch_settings", "Save only the supplied setting fields using dotted keys such as execution.mode. Reset restores defaults for that profile.", map[string]any{"profile": str, "revision": integer, "changes": map[string]string{"type": "object"}, "reset": flag, "authorized": flag}, "revision", "authorized"),
		bridgeTool("save_profile", "Save a named profile using the complete settings returned by get_settings. Optionally activate it. Obtain explicit user authorization before saving.", map[string]any{"profile": str, "revision": integer, "settings": map[string]string{"type": "object"}, "activate": flag, "authorized": flag}, "profile", "revision", "settings", "authorized"),
		bridgeTool("restore_profile", "Activate a saved profile for future scans. Obtain explicit user authorization before saving.", map[string]any{"profile": str, "revision": integer, "authorized": flag}, "profile", "revision", "authorized"),
		bridgeTool("get_rules", "Read structured naming options, citation formats and the current rule revision.", nil),
		bridgeTool("update_rules", "Save complete naming options at their current rule revision. New scans and explicit reassessments use the updated rules. Obtain explicit user authorization before saving.", map[string]any{"revision": integer, "rules": rules, "authorized": flag}, "revision", "rules", "authorized"),
		bridgeTool("correct", "Correct a classification or a proposed basename in an assessed, unapplied item. A classification-only correction clears the proposal until reassessment.", map[string]any{"job": str, "revision": integer, "index": integer, "classification": map[string]any{"type": "string", "enum": classifications}, "filename": str}, "job", "revision", "index"),
		bridgeTool("change_location", "Revise a file’s proposed destination inside the scan root. An empty destination keeps the current folder. This edits the proposal only.", map[string]any{"job": str, "revision": integer, "index": integer, "destination": str}, "job", "revision", "index"),
		bridgeTool("consolidation_review", "Inspect two available TXT/Markdown files in the selected duplicate run. Return relationship and literal-preservation manifest only; original contents are never returned through MCP. Use Local Chat to download the working copy. Requires job, current revision, two indices, and explicit request for names.", map[string]any{"job": str, "revision": integer, "indices": indices, "include_names": flag}, "job", "revision", "indices", "include_names"),
		bridgeTool("reference_review", "Find possible incoming and outgoing references for one assessed file in the selected run. Read-only, bounded Markdown inspection; not a guarantee that a move is safe. Set include_names only after the user requests paths.", map[string]any{"job": str, "index": integer, "include_names": flag}, "job", "index", "include_names"),
		bridgeTool("model_comparison_plan", "Return a controlled experiment plan comparing deterministic analysis, Qwen 4B, 9B and selective escalation on a user-selected folder. Does not run the experiment or change defaults.", map[string]any{"root": str}, "root"),
		bridgeTool("semantic_sort", "Refine unresolved Sorter rows using saved local semantic evidence. Changes review proposals only; never applies a move. Requires the current run revision and user authorization.", map[string]any{"job": str, "revision": integer, "authorized": flag}, "job", "revision", "authorized"),
		bridgeTool("reassess", "Use cached evidence for assessed file indices, or a group keyed by classification, extension or decision. refresh_assessment requests fresh inference if needed.", map[string]any{"job": str, "revision": integer, "indices": indices, "group": map[string]any{"type": "string", "enum": []string{"classification", "extension", "decision"}}, "value": str, "refresh_assessment": flag}, "job", "revision"),
		bridgeTool("apply", "Apply authorised indices, optionally overriding Move destinations, or apply an explicitly approved exact duplicate plan_id. Retry that plan with its original revision. Use resume_saved_selection for a saved move or rename selection.", map[string]any{"job": str, "revision": integer, "indices": indices, "plan_id": str, "destinations": map[string]any{"type": "array",
			"items": toolSchema(map[string]any{"index": integer, "destination": str}, "index", "destination")}, "resume_saved_selection": flag, "authorized": flag}, "job", "revision", "authorized"),
		bridgeTool("undo", "Undo applied changes for the specified run and current revision from status. Set authorized only with the user's authorization.", map[string]any{"job": str, "revision": integer, "authorized": flag}, "job", "revision", "authorized"),
	}
}

var bridgeTools = append(bridgeToolList(), githubBridgeTool())
