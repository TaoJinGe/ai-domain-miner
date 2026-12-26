package app

import (
	"errors"

	"aidomainminer/internal/miner"
)

// SetLengthRange pins the prefix length from the home-page control. Once the
// user picks a range it overrides any length mentioned in the prompt text.
func (s *Service) SetLengthRange(minLen, maxLen int) (int, int, error) {
	c := s.controller
	if minLen < 1 || maxLen < 1 {
		return 0, 0, errors.New("前缀长度必须至少 1 位")
	}
	if minLen > maxLen {
		minLen, maxLen = maxLen, minLen
	}
	next := c.Config.Get()
	next.AI.MinPrefixLen = minLen
	next.AI.MaxPrefixLen = maxLen
	next.AI.LengthPinned = true
	if err := next.Normalize(); err != nil {
		return 0, 0, err
	}
	if err := next.Validate(); err != nil {
		return 0, 0, err
	}
	saved, err := c.Config.Save(next)
	if err != nil {
		return 0, 0, err
	}
	if c.Engine.Snapshot().Status == miner.StatusRunning {
		c.Engine.Pause("前缀长度已更新，任务已暂停；点击继续后按新长度生成")
	}
	return saved.AI.MinPrefixLen, saved.AI.MaxPrefixLen, nil
}
