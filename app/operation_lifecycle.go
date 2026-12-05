package main

import (
	"context"
	"errors"
	"time"
)

// operationState owns active work, cancellation, completion and transient
// cleanup proposals. Its fields are protected by the application mutex.
type operationState struct {
	scanActive           bool
	cleanup              []proposalRow
	cleanupThrough       int
	cancel, pickerCancel context.CancelFunc
	jobDone, pickerDone  chan struct{}
	pause                bool
}

func (a *application) begin(phase string) context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel
	a.jobDone = make(chan struct{})
	a.v.Phase = phase
	a.v.Busy = true
	a.v.Pausing = false
	a.v.Message = ""
	a.pause = false
	return ctx
}
func (a *application) startClock(s *session, now time.Time) error {
	c := s.clock
	if c.Stopped.IsZero() && !c.Started.IsZero() {
		c = stoppedClock(c, s.clockLast, true)
	}
	if !c.Stopped.IsZero() {
		c.PausedMS += durationMS(now.Sub(c.Stopped))
	}
	c.Started, c.Stopped, c.Paused = now, time.Time{}, false
	if err := s.append(record{Type: "scan-start", Clock: c}); err != nil {
		return err
	}
	a.v.Clock, a.scanActive = c, true
	return nil
}

func (a *application) finish(err error) { a.finishWithMessage(err, "") }

func (a *application) finishWithMessage(err error, message string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.finishLocked(err, message)
}

// finishLocked requires a.mu. Callers with additional operation resources can
// release those resources before exposing idle state or signalling completion.
func (a *application) finishLocked(err error, message string) {
	if a.scanActive {
		now := time.Now()
		c := stoppedClock(a.s.clock, now, len(a.s.plans) < len(a.s.manifest.Items) || a.s.automaticRenamePending())
		var note string
		if err != nil && !errors.Is(err, context.Canceled) {
			note = err.Error()
		}
		if saveErr := a.s.append(record{Type: "scan-stop", Clock: c, Note: note}); saveErr != nil {
			err = errors.Join(err, saveErr)
		}
		a.scanActive = false
	} else if a.s != nil && err != nil && !errors.Is(err, context.Canceled) && (a.v.Phase == "applying" || a.v.Phase == "metadata" || a.v.Phase == "undo") {
		err = errors.Join(err, a.s.append(record{Type: "operation-error", Note: err.Error()}))
	}
	a.v.Busy = false
	a.cleanup, a.cleanupThrough = nil, 0
	a.v.Pausing = false
	a.v.Current = ""
	if a.s != nil {
		a.syncSession(true)
	} else {
		a.v.Phase = "ready"
	}
	if err != nil && !errors.Is(err, context.Canceled) {
		a.v.Message = err.Error()
	} else if err == nil && message != "" {
		a.v.Message = message
	}
	if a.cancel != nil {
		a.cancel()
		a.cancel = nil
	}
	if a.jobDone != nil {
		close(a.jobDone)
		a.jobDone = nil
	}
}
func (a *application) pauseRun() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.pauseLocked()
}

// pauseScan is the scan-specific pause contract shared by MCP and local chat.
// The browser's general pauseRun entry point retains its existing wider scope.
func (a *application) pauseScan() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.scanActive || a.v.Phase == "indexing" || a.v.Phase == "semantic-sort" || a.v.Phase == "semantic-experiment" {
		a.pauseLocked()
		return nil
	}
	return errors.New("No active scan to pause")
}

func (a *application) pauseLocked() {
	if a.v.Busy {
		a.pause = true
		a.v.Pausing = true
		if a.cancel != nil {
			a.cancel()
		}
	}
}

func (a *application) pick(ctx context.Context, folder string) (string, error) {
	a.mu.Lock()
	if a.v.Closing || a.v.Busy || a.pickerDone != nil {
		a.mu.Unlock()
		return "", errors.New("The app is busy or a folder picker is already open")
	}
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	a.pickerCancel, a.pickerDone = cancel, done
	a.mu.Unlock()
	defer func() {
		cancel()
		a.mu.Lock()
		a.pickerCancel, a.pickerDone = nil, nil
		close(done)
		a.mu.Unlock()
	}()
	return pickFolder(ctx, folder)
}

func (a *application) requestClose() (work, picker <-chan struct{}) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.v.Closing = true
	if a.chat.cancel != nil {
		a.chat.cancel()
	}
	a.pauseLocked()
	if a.pickerCancel != nil {
		a.pickerCancel()
	}
	return a.jobDone, a.pickerDone
}
