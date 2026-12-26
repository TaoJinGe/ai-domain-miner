package app

import (
	"errors"
	"reflect"

	"aidomainminer/internal/miner"
)

// SetSuffixes replaces the allowed domain suffixes from the home-page picker.
// The selection wins over any suffix mentioned in the prompt text: generation
// prompts only advertise these suffixes and normalization drops anything else.
func (s *Service) SetSuffixes(suffixes []string) ([]string, error) {
	c := s.controller
	next := c.Config.Get()
	next.AI.Suffixes = suffixes
	if err := next.Normalize(); err != nil {
		return nil, err
	}
	if err := next.Validate(); err != nil {
		return nil, err
	}
	if reflect.DeepEqual(next.AI.Suffixes, c.Config.Get().AI.Suffixes) {
		return next.AI.Suffixes, nil
	}
	saved, err := c.Config.Save(next)
	if err != nil {
		return nil, err
	}
	if c.Engine.Snapshot().Status == miner.StatusRunning {
		c.Engine.Pause("域名后缀已更新，任务已暂停；点击继续后按新后缀生成")
	}
	if len(saved.AI.Suffixes) == 0 {
		return nil, errors.New("至少需要一个域名后缀")
	}
	return saved.AI.Suffixes, nil
}
