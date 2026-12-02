package main

import (
	"fmt"
	"path/filepath"
)

// The caller holds the shared model slot.
func (a *application) prepareChatModel(selection string, opts scanSettings) (*localModel, error) {
	c := &a.chat
	// A scan that starts after this check waits for the same model slot.
	opts.AI.Model = selection
	if c.model != nil {
		active := c.model.options()
		if active.AI != opts.AI || active.Resources != opts.Resources || active.Recovery != opts.Recovery {
			c.closeModel()
		}
	}
	if c.model == nil {
		if !modelReadyFor(a.modelDir, selection) {
			name, _, _ := modelProfileFor(selection)
			return nil, fmt.Errorf("Download %s in the Renamer before using it in chat", name)
		}

		var err error
		c.model, err = startModelWith(c.lifetime, a.backend, a.modelDir, filepath.Join(a.home, "chat-model.log"), opts, false)
		if err != nil {
			return nil, err
		}
	}
	return c.model, nil
}
