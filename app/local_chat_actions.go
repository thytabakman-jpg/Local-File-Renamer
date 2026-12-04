package main

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

func (a *application) executeChat(ctx context.Context, plan chatPlan, folder string) (chatReply, error) {
	v := a.snapshot()
	response := chatReply{}
	switch plan.Action {
	case "preview_consolidation":
		fields := strings.Fields(strings.ReplaceAll(plan.Query, ",", " "))
		if len(fields) != 2 {
			return response, errors.New("Use: preview consolidation for files N M (two duplicate scan file indices)")
		}
		first, firstErr := strconv.Atoi(fields[0])
		second, secondErr := strconv.Atoi(fields[1])
		if firstErr != nil || secondErr != nil || first < 0 || second < 0 {
			return response, errors.New("Supply two numeric file indices")
		}
		draft, err := a.previewConsolidation(ctx, v.Job, v.Revision, first, second)
		if err != nil {
			return response, err
		}
		return chatReply{Message: "Complete source transfer verified. Download the working copy and provenance manifest for review. " + draft.Relationship.Detail + " No synthesis, reference rewriting, retirement or replacement has been approved. Both originals remain unchanged.", Consolidation: &draft}, nil
	case "compare_ai_models":
		root := strings.TrimSpace(folder)
		if root == "" { root = v.Root }
		return chatReply{Message: "Review the comparison plan, select a representative folder and enter expected filenames. The test uses frozen copies, reports accuracy and time, and tries a selective larger-model second pass. Install the listed models before approving. No default is changed.", TestDraft: modelComparisonPlan(root)}, nil
	case "semantic_sort":
		if err := a.startSemanticSort(v.Job, v.Revision); err != nil {
			return response, err
		}
		return chatReply{Message: "Semantic refinement started. Review new move suggestions after it completes; no files will be moved automatically."}, nil
	case "download_embedding":
		return a.downloadEmbedding(ctx)
	case "compare_semantic_folders":
		index, err := strconv.Atoi(plan.Query)
		if err != nil || index < 0 {
			return response, errors.New("Use: compare semantic folders for file N, where N is the saved run's file index")
		}
		return a.compareSemanticFolders(ctx, v.Job, index)
	case "check_file_references":
		index, err := strconv.Atoi(plan.Query)
		if err != nil || index < 0 {
			return response, errors.New("Use: check references to file N, where N is the saved run's file index")
		}
		return a.checkFileReferences(ctx, v.Job, index)
	case "search_run_evidence":
		return a.searchRunEvidence(ctx, v.Job, plan.Query)
	case "search":
		if err := a.requireOnline(); err != nil {
			return response, err
		}
		if looksLikeLocalPath(plan.Query) {
			return response, errors.New("Use public search terms rather than a local file path")
		}
		message, sources, err := a.online.search(ctx, plan.Query)
		return chatReply{Message: message, Sources: sources}, err
	case "verify_date":
		return a.checkChatDate(ctx, plan)
	case "reply":
		response.Message = strings.TrimSpace(plan.Message)
		if response.Message == "" {
			return response, errors.New("The local model returned an empty reply")
		}
	case "status":
		response.Message = fmt.Sprintf("Scan status: %s. %d of %d items assessed, %d proposals, %d flagged.", v.Phase, v.Done, v.Total, v.Proposed, v.Flagged)
	case "scope":
		message, err := a.describeScanScope(v)
		return chatReply{Message: message}, err
	case "diagnostics":
		return a.chatDiagnostics(v)
	case "pick_folder":
		root, err := a.pick(ctx, chatPickerStart(plan.Folder, folder, v.Root))
		if err != nil {
			return response, err
		}
		if root == "" {
			response.Message = "Folder selection cancelled."
			return response, nil
		}
		return chatReply{Message: "Selected " + root + ".", Folder: root}, nil
	case "history":
		return chatReply{Message: chatHistory(v.Jobs)}, nil
	case "use_folder", "open_run":
		run, err := chatRun(v.Jobs, plan.Run, plan.Folder)
		if err != nil {
			return response, err
		}
		if plan.Action == "use_folder" {
			return chatReply{Message: "Selected " + run.Root + ".", Folder: run.Root}, nil
		}
		if err := a.selectJob(run.ID); err != nil {
			return response, err
		}
		return chatReply{Message: "Opened " + run.Date + " · " + run.Root + ".", Folder: run.Root, OpenReview: true}, nil
	case "compare":
		first, err := chatRun(v.Jobs, plan.Run, plan.Folder)
		if err != nil {
			return response, err
		}
		second, err := chatRun(v.Jobs, plan.OtherRun, plan.Folder)
		if err != nil {
			return response, err
		}
		message, err := a.compareChatRuns(first, second)
		return chatReply{Message: message}, err
	case "results":
		return a.chatResults(v, plan.ExactOnly)
	case "explain", "rename_proposal", "keep_name", "change_destination":
		return a.editChatProposal(v, plan)
	case "reassess":
		if err := a.chatReassess(v, plan); err != nil {
			return response, err
		}
		return chatReply{Message: "Reassessment started. Use scan status to check progress."}, nil
	case "save_defaults":
		message, err := a.saveChatDefaults(plan, plan.userText)
		return chatReply{Message: message, SettingsChanged: err == nil}, err
	case "report":
		report, err := a.report(v.Job)
		if err != nil {
			return response, err
		}
		r := report.Receipt
		response.Message = fmt.Sprintf("%d assessments completed, %d pending, %d skipped, %d failed, and %d files not assessed. %d renames completed and %d pending.", r.Assessments.Completed, r.Assessments.Pending, r.Assessments.Skipped, r.Assessments.Failed, r.NotAssessed, r.Renames.Completed, r.Renames.Pending)
	case "show_filtered":
		return a.chatFilteredProposals(plan)
	case "proposals":
		return a.chatProposalPage(v, plan)
	case "start":
		return a.startChatScan(v, plan, folder)
	case "pause":
		if _, err := a.bridgeAction(bridgeCommand{Action: plan.Action}); err != nil {
			return response, err
		}
		response.Message = "Requested a pause for the current scan."
	case "resume":
		if err := a.resumeChatScan(v.Job, v.Partial); err != nil {
			return response, err
		}
		response.Message = "The saved scan resumed."
	case "apply", "undo":
		approval, err := a.prepareChatApproval(v, plan)
		if err != nil {
			return response, err
		}
		response.Approval = approval
		response.Proposals = approval.proposals
		response.Message = "Review the selection below."
	default:
		return response, errors.New("The local model proposed an unsupported action")
	}
	return response, nil
}

func (a *application) chatProposal(v view, plan chatPlan) (proposalRow, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.s
	if s == nil || v.Job != a.v.Job || v.Revision != a.v.Revision {
		return proposalRow{}, errors.New("Open the run and ask for the proposal again")
	}
	index := -1
	if len(plan.Indices) == 1 {
		index = plan.Indices[0]
	} else if name := strings.TrimSpace(plan.Query); name != "" {
		for _, row := range s.plans {
			if strings.EqualFold(filepath.Base(row.Path), name) || samePath(row.Path, name) {
				if index != -1 {
					return proposalRow{}, errors.New("Several files match that name. Use the proposal number or full path.")
				}
				index = row.Index
			}
		}
	}
	if index < 0 || index >= len(s.plans) {
		return proposalRow{}, errors.New("Supply one assessed file name or proposal number")
	}
	row := s.plans[index]
	proposal := proposalRow{Index: index, From: s.currentPath(row.Path, index), Decision: planOutcome(row), Reason: row.Reason, Note: row.Note}
	if row.Move != nil {
		proposal.To = row.Move.To
	}
	return proposal, nil
}

func (a *application) chatReassess(v view, plan chatPlan) error {
	indices := plan.Indices
	if plan.Flagged || len(indices) == 0 && len(plan.Include) > 0 {
		a.mu.Lock()
		if a.s == nil || v.Job != a.v.Job || v.Revision != a.v.Revision {
			a.mu.Unlock()
			return errors.New("The run changed. Review the current run before reassessing.")
		}
		for _, row := range a.s.plans {
			if row.Index >= a.s.fileCount || plan.Flagged && !flaggedPlan(row) {
				continue
			}
			if len(plan.Include) > 0 && !slices.ContainsFunc(plan.Include, func(ext string) bool { return strings.EqualFold(ext, extension(row.Path)) }) {
				continue
			}
			if _, err := a.s.checkEditable(row.Index); err == nil {
				indices = append(indices, row.Index)
			}
		}
		a.mu.Unlock()
	}
	return a.reassess(v.Job, v.Revision, indices, "", "", true)
}

func (a *application) editChatProposal(v view, plan chatPlan) (chatReply, error) {
	row, err := a.chatProposal(v, plan)
	if err != nil {
		return chatReply{}, err
	}
	switch plan.Action {
	case "explain":
		message := strings.Join([]string{row.Decision, row.Reason, row.Note}, " ")
		return chatReply{Message: strings.TrimSpace(message), Proposals: []proposalRow{row}}, nil
	case "keep_name", "rename_proposal":
		name := strings.TrimSpace(plan.Name)
		if plan.Action == "keep_name" {
			name = filepath.Base(row.From)
		}
		if err := a.correct(v.Job, v.Revision, row.Index, "", &name); err != nil {
			return chatReply{}, err
		}
		return chatReply{Message: fmt.Sprintf("Updated the proposed name for file %d to %s.", row.Index, name)}, nil
	case "change_destination":
		destination := strings.TrimSpace(plan.Destination)
		if destination != "" && !filepath.IsAbs(destination) {
			destination = filepath.Join(v.Root, destination)
		}
		if err := a.changeLocation(v.Job, v.Revision, row.Index, destination); err != nil {
			return chatReply{}, err
		}
		return chatReply{Message: fmt.Sprintf("Updated the proposed destination for file %d.", row.Index)}, nil
	}
	return chatReply{}, errors.New("Choose how to edit the proposal")
}
