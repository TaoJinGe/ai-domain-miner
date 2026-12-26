package exporter

import (
	"archive/zip"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"aidomainminer/internal/store"
)

const xlsxContentTypes = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
<Default Extension="xml" ContentType="application/xml"/>
<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>
<Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>
</Types>`

const xlsxRels = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/>
</Relationships>`

const xlsxWorkbook = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
<sheets><sheet name="域名" sheetId="1" r:id="rId1"/></sheets>
</workbook>`

const xlsxWorkbookRels = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/>
</Relationships>`

func writeXLSX(path string, rows []store.Domain, prefixOnly bool) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	zw := zip.NewWriter(f)
	for name, body := range map[string]string{
		"[Content_Types].xml":        xlsxContentTypes,
		"_rels/.rels":                xlsxRels,
		"xl/workbook.xml":            xlsxWorkbook,
		"xl/_rels/workbook.xml.rels": xlsxWorkbookRels,
		"xl/worksheets/sheet1.xml":   sheetXML(rows, prefixOnly),
	} {
		w, err := zw.Create(name)
		if err != nil {
			zw.Close()
			f.Close()
			return err
		}
		if _, err := w.Write([]byte(body)); err != nil {
			zw.Close()
			f.Close()
			return err
		}
	}
	if err := zw.Close(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func sheetXML(rows []store.Domain, prefixOnly bool) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	b.WriteString(`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">`)
	b.WriteString(`<sheetViews><sheetView workbookViewId="0"><pane ySplit="1" topLeftCell="A2" activePane="bottomLeft" state="frozen"/></sheetView></sheetViews>`)
	b.WriteString(`<cols><col min="1" max="2" width="28"/><col min="3" max="4" width="12"/><col min="5" max="7" width="36"/><col min="8" max="9" width="22"/></cols>`)
	b.WriteString(`<sheetData>`)
	header := []string{"域名", "AI评分", "字母数", "注册状态", "中文含义", "推荐理由", "潜在缺点", "生成时间", "查询时间"}
	if prefixOnly {
		header[0] = "域名前缀"
	}
	writeRow(&b, 1, header)
	for i, row := range rows {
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
		writeRow(&b, i+2, []string{
			name, score, fmt.Sprint(row.LabelLen), StatusLabel(row.Status),
			row.Meaning, row.Reason, row.Weakness, row.GeneratedAt, checked,
		})
	}
	b.WriteString(`</sheetData>`)
	b.WriteString(`<autoFilter ref="A1:I` + fmt.Sprint(len(rows)+1) + `"/>`)
	b.WriteString(`</worksheet>`)
	return b.String()
}

func writeRow(b *strings.Builder, row int, values []string) {
	b.WriteString(fmt.Sprintf(`<row r="%d">`, row))
	for col, value := range values {
		cell := columnName(col) + fmt.Sprint(row)
		if value == "" {
			b.WriteString(fmt.Sprintf(`<c r="%s"/>`, cell))
			continue
		}
		if row > 1 && (col == 1 || col == 2) && isNumber(value) {
			b.WriteString(fmt.Sprintf(`<c r="%s"><v>%s</v></c>`, cell, value))
			continue
		}
		b.WriteString(fmt.Sprintf(`<c r="%s" t="inlineStr"><is><t xml:space="preserve">%s</t></is></c>`, cell, xmlEscape(value)))
	}
	b.WriteString(`</row>`)
}

func columnName(index int) string {
	name := ""
	for index >= 0 {
		name = string(rune('A'+index%26)) + name
		index = index/26 - 1
	}
	return name
}

func isNumber(s string) bool {
	for _, r := range s {
		if (r < '0' || r > '9') && r != '.' && r != '-' {
			return false
		}
	}
	return s != "" && s != "-"
}

func xmlEscape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&apos;")
	return r.Replace(s)
}

func XLSXPath(path string) string {
	if strings.EqualFold(filepath.Ext(path), ".xlsx") {
		return path
	}
	return path + ".xlsx"
}
