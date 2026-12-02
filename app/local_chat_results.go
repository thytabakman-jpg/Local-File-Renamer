package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func (a *application) chatFilteredProposals(plan chatPlan) (chatReply, error) {
	response := chatReply{}
	filter := "auto"
	if plan.Flagged {
		filter = "flagged"
	}
	page, err := a.reviewInspections(max(0, plan.Offset), false, filter)
	if err != nil {
		return response, err
	}
	for _, row := range page.Rows {
		from, to, note := row.Path, row.Proposed, row.Note
		if !plan.Flagged {
			from, to, note = row.AutomaticFrom, row.AutomaticTo, row.AutomaticReason
			if row.AutomaticUndone {
				note = joinNote(note, "Automatic change undone")
			}
		}
		response.Proposals = append(response.Proposals, proposalRow{Index: row.Index, From: from, To: to, Note: note})
	}
	label := "flagged"
	if !plan.Flagged {
		label = "automatically renamed"
	}
	response.Message = fmt.Sprintf("%d %s files. Showing %d.", page.Total, label, len(page.Rows))
	return response, nil
}

func (a *application) chatProposalPage(v view, plan chatPlan) (chatReply, error) {
	response := chatReply{}
	if v.Operation == scanMove || v.Operation == scanDuplicates {
		return a.chatResults(v, plan.ExactOnly)
	}
	page, err := a.proposalPage(v.Job, max(0, plan.Offset))
	if err != nil {
		return response, err
	}
	response.Proposals = page.Rows
	response.Message = fmt.Sprintf("%d proposal(s). The numbers beside the rows identify the files for this run.", page.Total)
	if page.NextOffset != 0 {
		response.Message += fmt.Sprintf(" Say “show proposals from offset %d” for the next page.", page.NextOffset)
	}
	return response, nil
}

func (a *application) describeScanScope(v view) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	settings := a.activeSettings()
	active := "Active profile " + a.profiles.Active + " · " + settings.Scope.description()
	if v.Job == "" {
		return active + ". Choose a folder to start a scan.", nil
	}
	if a.s == nil || v.Job != a.v.Job {
		return "", errors.New("The selected run changed. Ask for scan settings again.")
	}
	saved := a.s.settings()
	lines := []string{"Saved run in " + v.Root, saved.Scope.description(), active}
	if v.Inventory != nil {
		lines = append(lines, v.Inventory.summary()+".")
	} else {
		lines = append(lines, fmt.Sprintf("%d entries on the saved list. This older run did not record counts before filtering.", v.Total))
	}
	lines = append(lines, fmt.Sprintf("%d files assessed, %d skipped, %d proposals. Status: %s.", v.FilesAssessed, v.FilesSkipped, v.Proposed, v.Phase))
	if v.Partial && v.Operation != scanDuplicates {
		lines = append(lines, "The saved run uses built-in analysis.")
	}
	if v.StartError != "" {
		lines = append(lines, "Most recent start error: "+v.StartError)
	} else if v.Message != "" {
		lines = append(lines, v.Message)
	}
	return strings.Join(lines, "\n"), nil
}

func chatRun(jobs []job, ref, folder string) (job, error) {
	ref, folder = strings.TrimSpace(ref), strings.TrimSpace(folder)
	for _, candidate := range jobs {
		if candidate.ID == ref {
			return candidate, nil
		}
	}
	var matching []job
	for _, candidate := range jobs {
		if folder == "" || strings.EqualFold(filepath.Base(candidate.Root), folder) || samePath(folder, candidate.Root) {
			matching = append(matching, candidate)
		}
	}
	if len(matching) == 0 && folder != "" && !filepath.IsAbs(folder) {
		prefix := strings.ToLower(folder) + " "
		var root string
		for _, candidate := range jobs {
			if !strings.HasPrefix(strings.ToLower(filepath.Base(candidate.Root)), prefix) {
				continue
			}
			if root != "" && !samePath(root, candidate.Root) {
				return job{}, errors.New("Several saved folders match. Give the full folder path or choose it in New scan.")
			}
			root = candidate.Root
			matching = append(matching, candidate)
		}
	}
	switch strings.ToLower(ref) {
	case "", "latest":
		if len(matching) > 0 {
			return matching[0], nil
		}
	case "previous":
		if len(matching) > 1 {
			return matching[1], nil
		}
	case "today", "yesterday":
		date := time.Now()
		if strings.EqualFold(ref, "yesterday") {
			date = date.AddDate(0, 0, -1)
		}
		for _, candidate := range matching {
			if strings.HasPrefix(candidate.Date, date.Format("2006-01-02")) {
				return candidate, nil
			}
		}
	default:
		return chatRun(matching, "latest", ref)
	}
	return job{}, errors.New("No matching saved scan was found. Show scan history to see the available runs.")
}

func (a *application) compareChatRuns(left, right job) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.v.Busy || a.v.Closing {
		return "", errors.New("Wait for the current operation to finish before comparing scans")
	}
	if left.ID == right.ID {
		return "", errors.New("Choose two distinct saved scans")
	}
	lines := make([]string, 0, 2)
	for _, run := range []job{left, right} {
		s, err := openSession(filepath.Join(a.home, "runs", run.ID))
		if err != nil {
			return "", err
		}
		receipt, scope := s.receipt(), s.settings().Scope.description()
		line := fmt.Sprintf("%s · %s · %d file entries, %d assessed, %d skipped, %d pending, %d pending changes. %s.",
			run.Date, run.Root, s.fileCount, receipt.Assessments.Completed, receipt.Assessments.Skipped, receipt.Assessments.Pending, receipt.Renames.Pending, scope)
		s.close()
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n"), nil
}

func (a *application) chatResults(v view, exact bool) (chatReply, error) {
	if v.Operation != scanMove && v.Operation != scanDuplicates {
		if v.Job == "" {
			return chatReply{}, errors.New("Start a scan or open a saved run first")
		}
		page, err := a.proposalPage(v.Job, 0)
		return chatReply{Message: fmt.Sprintf("%d proposals for %s.", page.Total, v.Root), Proposals: page.Rows}, err
	}
	results, err := a.scanResults(v.Job)
	if err != nil {
		return chatReply{}, err
	}
	if v.Operation == scanDuplicates {
		response := chatReply{Message: fmt.Sprintf("%d exact duplicate groups. %d files skipped.", len(results.Exact), results.Skipped)}
		if !exact {
			response.Message += fmt.Sprintf(" %d cleanup recommendations. %d candidate groups left alone.", len(results.Verified), results.Unresolved)
		}
		for _, group := range results.Exact[:min(25, len(results.Exact))] {
			response.Groups = append(response.Groups, chatResultGroup{"Exact duplicate", group.Files})
		}
		if !exact {
			for _, group := range results.Verified[:min(25, len(results.Verified))] {
				response.Groups = append(response.Groups, chatResultGroup{group.Finding, group.Files})
			}
		}
		if len(results.Exact) > 25 || !exact && len(results.Verified) > 25 {
			response.Message += " Open Review for all groups."
		}
		return response, nil
	}
	response := chatReply{}
	total := 0
	for _, folder := range results.Folders {
		total += len(folder.Proposals)
		room := 50 - len(response.Proposals)
		response.Proposals = append(response.Proposals, folder.Proposals[:min(room, len(folder.Proposals))]...)
	}
	response.Message = fmt.Sprintf("%d proposed moves for %s.", total, v.Root)
	if total > len(response.Proposals) {
		response.Message += " Open Review for all moves."
	}
	return response, nil
}

func (a *application) chatScanUpdate(id string, exact, results bool) (chatReply, error) {
	v := a.snapshot()
	if id == "" || v.StartID != id {
		return chatReply{}, errors.New("A different scan has started. Open History to see the earlier run.")
	}
	if v.Busy {
		return chatReply{ScanID: id}, nil
	}
	if v.StartError != "" {
		return chatReply{Message: "Scan could not start. " + v.StartError}, nil
	}
	if v.StartJob == "" || v.Job != v.StartJob {
		return chatReply{}, errors.New("The selected run changed. Open History to see the scan.")
	}
	summary := fmt.Sprintf("Scan %s in %s. %d files assessed, %d skipped, %d proposals.", v.Phase, v.Root, v.FilesAssessed, v.FilesSkipped, v.Proposed)
	if v.Inventory != nil {
		summary += "\n" + v.Inventory.summary() + "."
	}
	if v.Message != "" {
		summary += "\n" + v.Message
	}
	if !results || v.Phase == "paused" {
		return chatReply{Message: summary}, nil
	}
	response, err := a.chatResults(v, exact)
	if err != nil {
		return chatReply{}, err
	}
	response.Message = summary + "\n" + response.Message
	return response, nil
}

func chatPickerStart(requested, selected, saved string) string {
	if filepath.IsAbs(requested) {
		return requested
	}
	for _, common := range []string{"Desktop", "Documents", "Downloads", "Pictures", "Videos"} {
		if strings.EqualFold(strings.TrimSpace(requested), common) {
			if home, err := os.UserHomeDir(); err == nil {
				return filepath.Join(home, common)
			}
		}
	}
	if selected != "" {
		return selected
	}
	return saved
}

func chatHistory(jobs []job) string {
	if len(jobs) == 0 {
		return "There are no saved scans yet."
	}
	lines := []string{"Recent scans"}
	for _, run := range jobs[:min(10, len(jobs))] {
		operation := string(run.Operation)
		if operation == "" {
			operation = string(scanRename)
		}
		lines = append(lines, fmt.Sprintf("%s · %s · %s · %s", run.Date, operation, run.Root, run.ID))
	}
	return strings.Join(lines, "\n")
}

func (a *application) chatDiagnostics(v view) (chatReply, error) {
	if v.StartError != "" {
		return chatReply{Message: "The latest scan could not start. " + v.StartError}, nil
	}
	if v.Job == "" {
		return chatReply{Message: "There is no saved scan to diagnose."}, nil
	}
	d, err := a.diagnostic(v.Job, true)
	if err != nil {
		return chatReply{}, err
	}
	lines := []string{fmt.Sprintf("Scan %s in %s. %d of %d items processed.", v.Phase, v.Root, v.Done, v.Total)}
	if d.LastError != "" {
		lines = append(lines, d.LastError)
	} else if v.Message != "" {
		lines = append(lines, v.Message)
	}
	for _, issue := range d.RecentIssues[:min(3, len(d.RecentIssues))] {
		note := strings.TrimSpace(issue.Note + " " + issue.Inspection.Detail)
		if note != "" {
			lines = append(lines, filepath.Base(issue.Path)+" · "+note)
		}
	}
	lines = append(lines, fmt.Sprintf("Reading %.1f s · model startup %.1f s · model analysis %.1f s.",
		float64(d.ReadMS)/1000, float64(d.StartupMS)/1000, float64(d.ModelMS)/1000))
	return chatReply{Message: strings.Join(lines, "\n")}, nil
}
