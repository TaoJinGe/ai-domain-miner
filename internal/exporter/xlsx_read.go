package exporter

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// readXLSX extracts the first non-empty cell of every row from the first
// worksheet. Excel files are common for hand-maintained domain lists, so the
// importer accepts them instead of forcing a CSV conversion first.
func readXLSX(path string) ([]string, error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return nil, fmt.Errorf("无法读取 Excel 文件: %w", err)
	}
	defer zr.Close()
	shared, err := readSharedStrings(zr)
	if err != nil {
		return nil, err
	}
	sheet, err := firstWorksheet(zr)
	if err != nil {
		return nil, err
	}
	return parseSheetRows(sheet, shared)
}

func readSharedStrings(zr *zip.ReadCloser) ([]string, error) {
	for _, f := range zr.File {
		if f.Name != "xl/sharedStrings.xml" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer rc.Close()
		var doc struct {
			Items []struct {
				Text string `xml:"t"`
				Runs []struct {
					Text string `xml:"t"`
				} `xml:"r"`
			} `xml:"si"`
		}
		if err := xml.NewDecoder(rc).Decode(&doc); err != nil {
			return nil, fmt.Errorf("Excel 共享字符串解析失败: %w", err)
		}
		out := make([]string, 0, len(doc.Items))
		for _, item := range doc.Items {
			text := item.Text
			if text == "" {
				var b strings.Builder
				for _, run := range item.Runs {
					b.WriteString(run.Text)
				}
				text = b.String()
			}
			out = append(out, text)
		}
		return out, nil
	}
	return nil, nil
}

func firstWorksheet(zr *zip.ReadCloser) ([]byte, error) {
	var target *zip.File
	for _, f := range zr.File {
		if strings.HasPrefix(f.Name, "xl/worksheets/sheet") && strings.HasSuffix(f.Name, ".xml") {
			if target == nil || f.Name < target.Name {
				target = f
			}
		}
	}
	if target == nil {
		return nil, fmt.Errorf("Excel 文件缺少工作表")
	}
	rc, err := target.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	if target.UncompressedSize64 > maxImportBytes {
		return nil, fmt.Errorf("导入文件超过 64MB 限制")
	}
	return io.ReadAll(io.LimitReader(rc, maxImportBytes))
}

type sheetCell struct {
	Ref    string `xml:"r,attr"`
	Type   string `xml:"t,attr"`
	Value  string `xml:"v"`
	Inline string `xml:"is>t"`
}

func parseSheetRows(data []byte, shared []string) ([]string, error) {
	type sheetRow struct {
		Cells []sheetCell `xml:"c"`
	}
	var doc struct {
		Rows []sheetRow `xml:"sheetData>row"`
	}
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("Excel 工作表解析失败: %w", err)
	}
	out := make([]string, 0, len(doc.Rows))
	for _, row := range doc.Rows {
		value := ""
		for _, cell := range row.Cells {
			value = strings.TrimSpace(cellText(cell, shared))
			if value != "" {
				break
			}
		}
		if value != "" {
			out = append(out, value)
		}
	}
	return out, nil
}

func cellText(cell sheetCell, shared []string) string {
	switch cell.Type {
	case "s":
		index, err := strconv.Atoi(strings.TrimSpace(cell.Value))
		if err == nil && index >= 0 && index < len(shared) {
			return shared[index]
		}
		return ""
	case "inlineStr":
		return cell.Inline
	default:
		return cell.Value
	}
}
