package main

import (
	"context"
	"errors"
	"path/filepath"
	"regexp"
	"strings"
)

func (a *application) requireOnline() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.activeSettings().Evidence.OnlineDates == "off" {
		return errors.New("Online lookup is off in the active profile. Enable it in Scan settings.")
	}
	return nil
}

var privateSearchPath = regexp.MustCompile(`(?i)(?:file://|\b[a-z]:[\\/]|\\\\|/(?:home|users|mnt|workspace)/)`)

func looksLikeLocalPath(value string) bool { return privateSearchPath.MatchString(value) }

func (a *application) checkChatDate(ctx context.Context, plan chatPlan) (chatReply, error) {
	if err := a.requireOnline(); err != nil {
		return chatReply{}, err
	}
	file, root, opts, err := a.dateCheckTarget(plan)
	if err != nil {
		return chatReply{}, err
	}
	if err = safeParent(root, file); err != nil {
		return chatReply{}, err
	}
	st, err := fingerprint(file)
	if err != nil || st.Dir {
		return chatReply{}, errors.New("The selected file is unavailable")
	}
	e := readEvidenceWith(file, false, opts)
	d, err := a.online.publicationDate(ctx, filepath.Base(file), e)
	label := filepath.Base(file) + ": "
	if err != nil {
		if ctx.Err() != nil {
			return chatReply{}, ctx.Err()
		}
		d.Reason = err.Error()
	}
	if d.Year != "" {
		label += "Publication year " + d.Year + " confirmed by " + d.Provider + "."
	} else {
		label += d.Reason
		if d.LocalYear != "" {
			label += " Local publication-year evidence: " + d.LocalYear + "."
		}
	}
	response := chatReply{Message: label}
	if d.Source.URL != "" {
		response.Sources = []onlineSource{d.Source}
	}
	return response, nil
}

func (a *application) dateCheckTarget(plan chatPlan) (file, root string, opts scanSettings, err error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.s
	if a.v.Busy && !a.scanActive {
		return "", "", opts, errors.New("Wait for the current file operation to finish")
	}
	if s == nil {
		return "", "", opts, errors.New("Start a preview scan first, then identify the file by name or proposal number")
	}
	index := -1
	if len(plan.Indices) == 1 {
		index = plan.Indices[0]
	} else if len(plan.Indices) == 0 && plan.Query != "" {
		for i, item := range s.manifest.Items {
			if !item.Folder && strings.EqualFold(filepath.Base(s.currentPath(item.Path, i)), plan.Query) {
				if index != -1 {
					return "", "", opts, errors.New("More than one file has this name. Use its proposal number.")
				}
				index = i
			}
		}
	}
	if index < 0 || index >= len(s.manifest.Items) || s.manifest.Items[index].Folder || s.manifest.Items[index].Skip {
		return "", "", opts, errors.New("Identify one file in the scan by its exact name or proposal number")
	}
	return s.currentPath(s.manifest.Items[index].Path, index), s.manifest.Root, a.activeSettings(), nil
}
