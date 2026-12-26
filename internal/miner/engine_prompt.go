package miner

import (
	"context"

	"aidomainminer/internal/config"
	"aidomainminer/internal/store"
)

// preparePrompt records the active prompt and marks scores stale when the
// prompt changes, so old scores cannot silently mix with a new brief.
func (e *Engine) preparePrompt(prompt string) (store.Prompt, error) {
	ctx := context.Background()
	p, created, err := e.db.EnsurePrompt(ctx, prompt)
	if err != nil {
		return p, err
	}
	settings := e.cfg.Get()
	if created || settings.ActivePromptID != p.ID {
		if err := e.db.MarkScoreStaleness(ctx, p.ID); err != nil {
			return p, err
		}
		_ = e.db.SetActivePromptID(ctx, p.ID)
		_, err = e.cfg.Update(func(s *config.Settings) error {
			s.ActivePromptID = p.ID
			s.LastPrompt = prompt
			return nil
		})
		return p, err
	}
	if settings.LastPrompt != prompt {
		_, err = e.cfg.Update(func(s *config.Settings) error {
			s.LastPrompt = prompt
			return nil
		})
	}
	return p, err
}
