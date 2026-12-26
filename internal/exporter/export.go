package exporter

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"aidomainminer/internal/store"
)

func Write(path string, rows []store.Domain, prefixOnly bool) error {
	ext := strings.ToLower(filepath.Ext(path))
	if ext == ".xlsx" {
		return writeXLSX(path, rows, prefixOnly)
	}
	if ext == ".csv" {
		return writeCSV(path, rows, prefixOnly)
	}
	return writeTXT(path, rows, prefixOnly)
}

func writeTXT(path string, rows []store.Domain, prefixOnly bool) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(f)
	for _, row := range rows {
		name := row.Domain
		if prefixOnly {
			name = row.Prefix
		}
		if _, err := w.WriteString(name + "\n"); err != nil {
			f.Close()
			return err
		}
	}
	if err := w.Flush(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func writeCSV(path string, rows []store.Domain, prefixOnly bool) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	w := csv.NewWriter(f)
	_, _ = f.WriteString("\ufeff")
	header := []string{"域名", "AI评分", "字母数量", "注册状态", "中文含义", "推荐理由", "潜在缺点", "生成时间", "查询时间"}
	if prefixOnly {
		header[0] = "域名前缀"
	}
	if err := w.Write(header); err != nil {
		f.Close()
		return err
	}
	for _, row := range rows {
		name := row.Domain
		if prefixOnly {
			name = row.Prefix
		}
		score := ""
		if row.Score != nil {
			score = fmt.Sprintf("%.1f", *row.Score)
		}
		checked := ""
		if row.CheckedAt != nil {
			checked = *row.CheckedAt
		}
		record := []string{
			safeCSV(name), score, fmt.Sprint(row.LabelLen), StatusLabel(row.Status), safeCSV(row.Meaning),
			safeCSV(row.Reason), safeCSV(row.Weakness), row.GeneratedAt, checked,
		}
		if err := w.Write(record); err != nil {
			f.Close()
			return err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func safeCSV(s string) string {
	if s == "" {
		return ""
	}
	switch s[0] {
	case '=', '+', '-', '@':
		return "'" + s
	}
	return s
}

func StatusLabel(status string) string {
	switch status {
	case store.StatusPending:
		return "待查询"
	case store.StatusAvailable:
		return "可以注册"
	case store.StatusPremium:
		return "溢价可注册"
	case store.StatusRegistered:
		return "已被注册"
	case store.StatusReserved:
		return "保留域名"
	case store.StatusFailed:
		return "查询失败"
	case store.StatusUnknown:
		return "状态未知"
	default:
		return status
	}
}
