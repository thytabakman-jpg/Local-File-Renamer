package main

import (
	"context"
	"errors"
)

// Single admission and model-slot owner for every semantic task.
// validate runs under a.mu and may impose operation-specific constraints.
// The caller owns finishSemanticWork after successful admission.
func (a *application) beginSemanticWork(phase, job string, validate func(*session) error) (context.Context, *session, scanSettings, error) {
	select {
	case a.chat.slot <- struct{}{}:
	default:
		return nil, nil, scanSettings{}, errors.New("The local model is busy")
	}
	a.mu.Lock()
	s := a.s
	if a.v.Busy || a.v.Closing || job != "" && (s == nil || a.v.Job != job) {
		a.mu.Unlock()
		<-a.chat.slot
		return nil, nil, scanSettings{}, errors.New("Select the saved run again and pause any active operation")
	}
	if validate != nil {
		if err := validate(s); err != nil {
			a.mu.Unlock()
			<-a.chat.slot
			return nil, nil, scanSettings{}, err
		}
	}
	opts := a.activeSettings()
	if s != nil && phase == "semantic-sort" {
		opts = s.settings()
	}
	ctx := a.begin(phase)
	a.mu.Unlock()
	return ctx, s, opts, nil
}

func (a *application) finishSemanticWork(err error, message string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	<-a.chat.slot
	a.finishLocked(err, message)
}
