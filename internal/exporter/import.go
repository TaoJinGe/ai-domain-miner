package exporter

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const maxImportBytes = 64 << 20

// ReadCandidates returns unique domain-like strings from a TXT or CSV file.
// Validation and normalization are performed by the caller.
func ReadCandidates(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	stat, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if stat.Size() > maxImportBytes {
		return nil, fmt.Errorf("导入文件超过 64MB 限制")
	}
	var raw []string
	switch strings.ToLower(filepath.Ext(path)) {
	case ".csv":
		raw, err = readCSV(f)
	case ".xlsx":
		raw, err = readXLSX(path)
	default:
		raw, err = readTXT(f)
	}
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		item = strings.TrimSpace(strings.TrimPrefix(item, "\ufeff"))
		item = strings.Trim(item, "\"'` ,;")
		if item == "" || strings.EqualFold(item, "域名") || strings.EqualFold(item, "domain") || strings.EqualFold(item, "域名前缀") {
			continue
		}
		key := strings.ToLower(item)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, item)
	}
	return out, nil
}

func readCSV(r io.Reader) ([]string, error) {
	reader := csv.NewReader(bufio.NewReader(r))
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true
	var out []string
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("CSV 解析失败: %w", err)
		}
		for _, field := range record {
			field = strings.TrimSpace(field)
			if field != "" {
				out = append(out, field)
				break
			}
		}
	}
	return out, nil
}

func readTXT(r io.Reader) ([]string, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), 4<<20)
	var out []string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		for _, part := range strings.FieldsFunc(line, func(r rune) bool {
			return r == ',' || r == ';' || r == '\t' || r == ' '
		}) {
			part = strings.TrimSpace(part)
			if part != "" {
				out = append(out, part)
			}
		}
	}
	return out, scanner.Err()
}
