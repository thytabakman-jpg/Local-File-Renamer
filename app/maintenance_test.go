package main

import (
	"context"
	"errors"
	"slices"
	"testing"
)

func TestBridgeResumeRequiresCurrentAuthorizedRun(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, root+"/document.txt", "Reading and Study Skills\nSample body.")
	s, err := createSession(context.Background(), t.TempDir(), root, manifest{Preview: true})
	if err != nil {
		t.Fatal(err)
	}
	defer s.close()
	a := &application{s: s}
	a.chat.init()
	defer a.chat.cancel()
	a.syncSession(true)
	v := a.snapshot()
	rev := s.planRevision
	stale := rev + 1
	for _, cmd := range []bridgeCommand{
		{Action: "resume"},
		{Action: "resume", Job: v.Job, Revision: &rev},
		{Action: "resume", Job: v.Job, Authorized: true},
		{Action: "resume", Job: "different", Revision: &rev, Authorized: true},
		{Action: "resume", Job: v.Job, Revision: &stale, Authorized: true},
	} {
		if _, err := a.bridgeAction(cmd); err == nil || a.snapshot().Busy {
			t.Fatalf("stale or unauthorized resume admitted: %+v %v", cmd, err)
		}
	}
	for _, tool := range bridgeTools {
		if tool["name"] == "renamer_resume" {
			required := tool["inputSchema"].(map[string]any)["required"].([]string)
			for _, key := range []string{"job", "revision", "authorized"} {
				if !slices.Contains(required, key) {
					t.Fatalf("resume schema missing %s", key)
				}
			}
		}
	}
	// No model is installed; saved scan safely falls back to built-in analysis.
	if _, err := a.bridgeAction(bridgeCommand{Action: "resume", Job: v.Job, Revision: &rev, Authorized: true}); err != nil {
		t.Fatal(err)
	}
	waitForPhase(t, a, "preview")
}

func TestSemanticLifecycleReleasesSlotBeforeCompletion(t *testing.T) {
	a := &application{}
	a.chat.init()
	defer a.chat.cancel()
	// Failed admission must not consume a model slot.
	if _, _, _, err := a.beginSemanticWork("semantic-experiment", "", func(*session) error { return errors.New("reject") }); err == nil || len(a.chat.slot) != 0 {
		t.Fatal("failed admission leaked the model slot")
	}
	for i := 0; i < 2; i++ {
		ctx, _, _, err := a.beginSemanticWork("semantic-experiment", "", nil)
		if err != nil {
			t.Fatal(err)
		}
		a.mu.Lock()
		done := a.jobDone
		a.mu.Unlock()
		a.pauseRun()
		if ctx.Err() != context.Canceled {
			t.Fatal("pause failed to cancel semantic work")
		}
		a.finishSemanticWork(ctx.Err(), "")
		<-done
		if a.snapshot().Busy || len(a.chat.slot) != 0 {
			t.Fatal("completion exposed a busy operation or retained the model slot")
		}
	}
}
