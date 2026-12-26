package app

import (
	"context"
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"strings"
	"time"

	"aidomainminer/internal/config"
	"aidomainminer/internal/domain"
	"aidomainminer/internal/exporter"
	"aidomainminer/internal/miner"
	"aidomainminer/internal/quality"
	"aidomainminer/internal/store"
)

func (s *Service) ListDomains(query store.DomainQuery) (store.Page, error) {
	return s.controller.DB.ListDomains(context.Background(), query)
}

func (s *Service) RequeryDomains(ids []int64) error {
	if len(ids) == 0 {
		return errors.New("请先选择域名")
	}
	if len(ids) > 500 {
		return errors.New("一次最多重新查询 500 个域名")
	}
	return s.controller.Engine.Requery(context.Background(), ids)
}

func (s *Service) RescoreDomains(ids []int64) error {
	if len(ids) == 0 {
		return errors.New("请先选择域名")
	}
	if len(ids) > 200 {
		return errors.New("一次最多重新评分 200 个域名")
	}
	return s.controller.Engine.Rescore(context.Background(), ids)
}

// RescoreAllAvailable scores every domain that does not have a score yet.
// Scoring can happen before detection; registrability is not required.
func (s *Service) RescoreAllAvailable() (int, error) {
	ids, err := s.controller.DB.IDsForScoring(context.Background(), 200, quality.RuleVersion)
	if err != nil {
		return 0, err
	}
	if len(ids) == 0 {
		return 0, errors.New("当前没有未评分的域名")
	}
	if err := s.controller.Engine.Rescore(context.Background(), ids); err != nil {
		return 0, err
	}
	return len(ids), nil
}

// ScoreCategoryIDs lists every domain in the current category that still needs
// scoring, so the UI can walk the whole category in batches instead of one page.
func (s *Service) ScoreCategoryIDs(tab string, quality float64) ([]int64, error) {
	if quality <= 0 {
		quality = 8
	}
	return s.controller.DB.IDsForScoreCategory(context.Background(), tab, quality, 5000)
}

// CopyCategoryDomains copies every domain in the current category and filters
// as a single newline-separated column. Nothing else is added.
func (s *Service) CopyCategoryDomains(query store.DomainQuery) (int, error) {
	names, err := s.controller.DB.ListNames(context.Background(), query, 1_000_000)
	if err != nil {
		return 0, err
	}
	if len(names) == 0 {
		return 0, errors.New("当前分类没有可复制的域名")
	}
	if err := s.CopyText(strings.Join(names, "\n")); err != nil {
		return 0, err
	}
	return len(names), nil
}

// StartScanningCategory re-queues the still-unchecked domains of the current
// category and runs the lookup loop until the queue is empty, then stops.
// Domains that already produced a result keep it, so an interrupted run simply
// continues with the remaining ones next time.
func (s *Service) StartScanningCategory(query store.DomainQuery) (int, error) {
	ids, err := s.controller.DB.IDsNeedingCheck(context.Background(), query, 1_000_000)
	if err != nil {
		return 0, err
	}
	if len(ids) == 0 {
		return 0, errors.New("当前分类的域名都已检测完成")
	}
	if err := s.controller.DB.RequeueChecks(context.Background(), ids); err != nil {
		return 0, err
	}
	if err := s.controller.Engine.StartScanningCategory(); err != nil {
		return 0, err
	}
	return len(ids), nil
}

func (s *Service) StopScoring() error {
	if !s.controller.Engine.CancelScoring() {
		return errors.New("当前没有正在进行的批量打分")
	}
	return nil
}

// SetQualityScore persists the score threshold used to decide which domains
// are worth a paid registration lookup. It is shared by the table filters and
// the mining loop.
func (s *Service) SetQualityScore(value float64) (float64, error) {
	if value < 5 {
		value = 5
	}
	if value > 10 {
		value = 10
	}
	value = math.Round(value*10) / 10
	_, err := s.controller.Config.Update(func(settings *config.Settings) error {
		settings.AI.QualityScore = value
		return nil
	})
	if err != nil {
		return 0, err
	}
	return value, nil
}

// RequeryAllDomains requeues every stored domain for an explicit duplicate
// detection. The normal "start detection" action only scans pending domains.
func (s *Service) RequeryAllDomains() (int, error) {
	ids, err := s.controller.DB.AllIDs(context.Background(), 500)
	if err != nil {
		return 0, err
	}
	if len(ids) == 0 {
		return 0, errors.New("当前没有可重复检测的域名")
	}
	if err := s.controller.Engine.Requery(context.Background(), ids); err != nil {
		return 0, err
	}
	return len(ids), nil
}

func (s *Service) ExportDomains(req ExportRequest) (ExportResult, error) {
	c := s.controller
	var rows []store.Domain
	var err error
	if len(req.IDs) > 0 {
		rows, err = c.DB.ByIDs(context.Background(), req.IDs)
	} else {
		rows, err = c.DB.ListForExport(context.Background(), req.Query, 1_000_000)
	}
	if err != nil {
		return ExportResult{}, err
	}
	if len(rows) == 0 {
		return ExportResult{}, errors.New("当前筛选条件没有可导出的域名")
	}
	c.mu.Lock()
	app := c.app
	c.mu.Unlock()
	if app == nil {
		return ExportResult{}, errors.New("窗口尚未就绪")
	}
	name := "domains-" + time.Now().Format("20060102-150405") + ".xlsx"
	path, err := app.Dialog.SaveFile().
		SetMessage("导出域名表格").
		SetFilename(name).
		AddFilter("Excel 工作簿", "*.xlsx").
		AddFilter("CSV 表格", "*.csv").
		AddFilter("TXT 文本", "*.txt").
		PromptForSingleSelection()
	if err != nil {
		return ExportResult{}, err
	}
	if strings.TrimSpace(path) == "" {
		return ExportResult{Cancelled: true}, nil
	}
	switch ext := strings.ToLower(filepath.Ext(path)); ext {
	case ".xlsx", ".csv", ".txt":
	default:
		path += ".xlsx"
	}
	if err := exporter.Write(path, rows, req.PrefixOnly); err != nil {
		return ExportResult{}, fmt.Errorf("导出失败: %w", err)
	}
	return ExportResult{Path: path, Count: len(rows)}, nil
}

func (s *Service) ImportDomains() (ImportResult, error) {
	c := s.controller
	c.mu.Lock()
	app := c.app
	c.mu.Unlock()
	if app == nil {
		return ImportResult{}, errors.New("窗口尚未就绪")
	}
	path, err := app.Dialog.OpenFile().
		SetTitle("导入历史域名").
		AddFilter("域名文件", "*.txt;*.csv;*.xlsx").
		PromptForSingleSelection()
	if err != nil {
		return ImportResult{}, err
	}
	if strings.TrimSpace(path) == "" {
		return ImportResult{Cancelled: true}, nil
	}
	candidates, err := exporter.ReadCandidates(path)
	if err != nil {
		return ImportResult{}, err
	}
	settings := c.Config.Get()
	constraints := domain.Constraints{
		Suffixes: settings.AI.Suffixes, MinPrefixLen: settings.AI.MinPrefixLen,
		MaxPrefixLen: settings.AI.MaxPrefixLen, AllowDigits: settings.AI.AllowDigits,
		AllowHyphens: settings.AI.AllowHyphens,
	}
	inputs := make([]store.InsertInput, 0, len(candidates))
	invalid := 0
	for _, raw := range candidates {
		n, err := domain.Normalize(raw, constraints)
		if err != nil {
			invalid++
			continue
		}
		inputs = append(inputs, store.InsertInput{
			Full: n.Full, Prefix: n.Prefix, Suffix: n.Suffix, LabelLen: n.LabelLen,
			LetterLen: n.LetterLen, PromptID: settings.ActivePromptID, Source: "import",
		})
	}
	result, err := c.DB.InsertDomains(context.Background(), inputs)
	if err != nil {
		return ImportResult{}, err
	}
	c.Hub.Publish(c.Engine.Snapshot())
	return ImportResult{
		Path: path, Inserted: result.Inserted, Duplicates: result.Duplicates,
		Invalid: invalid, Total: len(candidates),
	}, nil
}

func (s *Service) ClearData(scope string) (int64, error) {
	c := s.controller
	if c.Engine.Snapshot().Status == miner.StatusRunning {
		return 0, errors.New("请先暂停或停止任务，再清理历史数据")
	}
	count, err := c.DB.ClearDomains(context.Background(), scope)
	if err != nil {
		return 0, err
	}
	if err := c.DB.RebuildQueues(context.Background()); err != nil {
		return count, err
	}
	c.Hub.Publish(c.Engine.Snapshot())
	return count, nil
}
