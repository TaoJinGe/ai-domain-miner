package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

const defaultPageSize = 100

func (d *DB) ListDomains(ctx context.Context, q DomainQuery) (Page, error) {
	q.Tab = validTab(q.Tab)
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize < 1 {
		q.PageSize = defaultPageSize
	}
	if q.PageSize > 200 {
		q.PageSize = 200
	}
	where, args := buildWhere(q)
	countSQL := "SELECT COUNT(*) FROM domains" + where
	var total int
	if err := d.sql.QueryRowContext(ctx, countSQL, args...).Scan(&total); err != nil {
		return Page{}, fmt.Errorf("统计域名失败: %w", err)
	}
	order := buildOrder(q)
	offset := (q.Page - 1) * q.PageSize
	query := "SELECT " + domainColumns + " FROM domains" + where + " ORDER BY " + order + " LIMIT ? OFFSET ?"
	rows, err := d.sql.QueryContext(ctx, query, append(args, q.PageSize, offset)...)
	if err != nil {
		return Page{}, fmt.Errorf("查询域名失败: %w", err)
	}
	defer rows.Close()
	items, err := scanDomains(rows)
	if err != nil {
		return Page{}, err
	}
	return Page{Items: items, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

func (d *DB) ListForExport(ctx context.Context, q DomainQuery, limit int) ([]Domain, error) {
	q.Tab = validTab(q.Tab)
	if limit <= 0 || limit > 1_000_000 {
		limit = 1_000_000
	}
	where, args := buildWhere(q)
	order := buildOrder(q)
	query := "SELECT " + domainColumns + " FROM domains" + where + " ORDER BY " + order + " LIMIT ?"
	rows, err := d.sql.QueryContext(ctx, query, append(args, limit)...)
	if err != nil {
		return nil, fmt.Errorf("导出查询失败: %w", err)
	}
	defer rows.Close()
	return scanDomains(rows)
}

// ListNames returns only the domain strings of a query, across every page.
// Used by the column header copy action so the clipboard stays a clean list.
func (d *DB) ListNames(ctx context.Context, q DomainQuery, limit int) ([]string, error) {
	q.Tab = validTab(q.Tab)
	if limit <= 0 || limit > 1_000_000 {
		limit = 1_000_000
	}
	where, args := buildWhere(q)
	order := buildOrder(q)
	query := "SELECT domain FROM domains" + where + " ORDER BY " + order + " LIMIT ?"
	rows, err := d.sql.QueryContext(ctx, query, append(args, limit)...)
	if err != nil {
		return nil, fmt.Errorf("读取域名列表失败: %w", err)
	}
	defer rows.Close()
	names := make([]string, 0, 256)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, rows.Err()
}

// IDsForCategory returns every id matching the current category and filters,
// so a whole category can be re-checked without walking pages.
func (d *DB) IDsForCategory(ctx context.Context, q DomainQuery, limit int) ([]int64, error) {
	q.Tab = validTab(q.Tab)
	if limit <= 0 || limit > 1_000_000 {
		limit = 1_000_000
	}
	where, args := buildWhere(q)
	query := "SELECT id FROM domains" + where + " ORDER BY " + buildOrder(q) + " LIMIT ?"
	rows, err := d.sql.QueryContext(ctx, query, append(args, limit)...)
	if err != nil {
		return nil, fmt.Errorf("读取分类域名失败: %w", err)
	}
	defer rows.Close()
	return scanIDs(rows)
}

// IDsNeedingCheck returns the ids in the current category that have not been
// checked yet. Domains that already produced a result are skipped, so a
// restarted detection only continues the remaining work.
func (d *DB) IDsNeedingCheck(ctx context.Context, q DomainQuery, limit int) ([]int64, error) {
	q.Tab = validTab(q.Tab)
	if limit <= 0 || limit > 1_000_000 {
		limit = 1_000_000
	}
	q.Page = 1
	q.PageSize = limit
	where, args := buildWhere(q)
	where += " AND status IN ('pending','failed','unknown')"
	query := "SELECT id FROM domains" + where + " ORDER BY " + buildOrder(q) + " LIMIT ?"
	rows, err := d.sql.QueryContext(ctx, query, append(args, limit)...)
	if err != nil {
		return nil, fmt.Errorf("读取待检测域名失败: %w", err)
	}
	defer rows.Close()
	return scanIDs(rows)
}

func (d *DB) ByIDs(ctx context.Context, ids []int64) ([]Domain, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	if len(ids) > 10000 {
		ids = ids[:10000]
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	query := "SELECT " + domainColumns + " FROM domains WHERE id IN (" + placeholders + ") ORDER BY score DESC"
	rows, err := d.sql.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanDomains(rows)
}

const domainColumns = `id, domain, prefix, suffix, label_len, letter_len, status, registrable,
	check_message, last_error, check_attempts, generated_at, checked_at, scored_at,
	score, second_score, meaning, reason, weakness, prompt_id, score_prompt_id,
	score_stale, source, tokens`

func scanDomains(rows *sql.Rows) ([]Domain, error) {
	items := make([]Domain, 0, 64)
	for rows.Next() {
		var (
			item               Domain
			registrable, stale int
			checked, scored    sql.NullString
			score, second      sql.NullFloat64
		)
		err := rows.Scan(
			&item.ID, &item.Domain, &item.Prefix, &item.Suffix, &item.LabelLen, &item.LetterLen,
			&item.Status, &registrable, &item.CheckMessage, &item.LastError, &item.CheckAttempts,
			&item.GeneratedAt, &checked, &scored, &score, &second, &item.Meaning, &item.Reason,
			&item.Weakness, &item.PromptID, &item.ScorePromptID, &stale, &item.Source, &item.Tokens,
		)
		if err != nil {
			return nil, fmt.Errorf("读取域名记录失败: %w", err)
		}
		item.Registrable = registrable == 1
		item.ScoreStale = stale == 1
		item.CheckedAt = NullString(checked)
		item.ScoredAt = NullString(scored)
		item.Score = NullFloat(score)
		item.SecondScore = NullFloat(second)
		items = append(items, item)
	}
	return items, rows.Err()
}

func buildWhere(q DomainQuery) (string, []any) {
	conds := make([]string, 0, 8)
	args := make([]any, 0, 8)
	quality := q.Quality
	if quality <= 0 {
		quality = 8
	}
	switch q.Tab {
	case TabAvailable:
		conds = append(conds, "registrable = 1 AND (score IS NULL OR score >= ?)")
		args = append(args, quality)
	case TabUnavailable:
		conds = append(conds, "status IN ('registered','reserved')")
	case TabQuery:
		conds = append(conds, "score >= ? AND status IN ('pending','failed','unknown')")
		args = append(args, quality)
	case TabScanned:
		conds = append(conds, "checked_at IS NOT NULL")
	case TabPending:
		conds = append(conds, "status = 'pending'")
	case TabUnscored:
		// Only domains that still need AI scoring. Already-detected registered
		// domains must never appear here; they belong to the unavailable tab.
		conds = append(conds, "score IS NULL AND status IN ('pending','failed','unknown')")
	case TabHigh:
		conds = append(conds, "score >= ? AND status IN ('pending','available','premium')")
		args = append(args, quality)
	case TabLow:
		conds = append(conds, "score < ?")
		args = append(args, quality)
	case TabFailed:
		conds = append(conds, "status IN ('failed','unknown')")
	}
	if s := strings.TrimSpace(q.Search); s != "" {
		conds = append(conds, `domain LIKE ? ESCAPE '\'`)
		args = append(args, "%"+escapeLike(strings.ToLower(s))+"%")
	}
	if q.Status != "" && q.Status != "all" {
		conds = append(conds, "status = ?")
		args = append(args, q.Status)
	}
	if q.MinScore != nil {
		conds = append(conds, "score >= ?")
		args = append(args, *q.MinScore)
	}
	if q.MaxScore != nil {
		conds = append(conds, "score <= ?")
		args = append(args, *q.MaxScore)
	}
	if q.MinLen > 0 {
		conds = append(conds, "label_len >= ?")
		args = append(args, q.MinLen)
	}
	if q.MaxLen > 0 {
		conds = append(conds, "label_len <= ?")
		args = append(args, q.MaxLen)
	}
	if len(conds) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(conds, " AND "), args
}

func buildOrder(q DomainQuery) string {
	if q.SortBy == "" {
		return "score IS NULL ASC, score DESC, id DESC"
	}
	col := "score"
	switch q.SortBy {
	case "domain":
		col = "domain"
	case "score":
		col = "score"
	case "labelLen":
		col = "label_len"
	case "status":
		col = "status"
	case "generatedAt":
		col = "generated_at"
	case "checkedAt":
		col = "checked_at"
	}
	dir := "DESC"
	if !q.SortDesc {
		dir = "ASC"
	}
	if col == "score" {
		if q.SortDesc {
			return "score IS NULL ASC, score DESC, id DESC"
		}
		return "score IS NULL DESC, score ASC, id ASC"
	}
	return col + " " + dir + ", id " + dir
}

func (d *DB) IDsForScoring(ctx context.Context, limit int, ruleVersion string) ([]int64, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	rows, err := d.sql.QueryContext(ctx, `SELECT id FROM domains
		WHERE score IS NULL
			OR (score <= 0 AND COALESCE(score_rule_version, '') <> ?)
		ORDER BY generated_at DESC LIMIT ?`, ruleVersion, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanIDs(rows)
}

func (d *DB) IDsForScoreCategory(ctx context.Context, tab string, quality float64, limit int) ([]int64, error) {
	if limit <= 0 || limit > 5000 {
		limit = 5000
	}
	where := "score IS NULL OR score <= 0"
	args := []any{}
	switch tab {
	case TabLow:
		where = "score IS NOT NULL AND score < ?"
		args = append(args, quality)
	case TabUnscored:
		where = "score IS NULL AND status IN ('pending','failed','unknown')"
	case TabAvailable:
		where = "registrable = 1 AND (score IS NULL OR score <= 0)"
	case TabUnavailable:
		where = "status IN ('registered','reserved') AND (score IS NULL OR score <= 0)"
	case TabQuery:
		where = "status IN ('pending','failed','unknown') AND (score IS NULL OR score <= 0)"
	}
	args = append(args, limit)
	rows, err := d.sql.QueryContext(ctx, "SELECT id FROM domains WHERE "+where+" ORDER BY generated_at DESC LIMIT ?", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanIDs(rows)
}

func (d *DB) AllIDs(ctx context.Context, limit int) ([]int64, error) {
	if limit <= 0 || limit > 1000 {
		limit = 500
	}
	rows, err := d.sql.QueryContext(ctx, `SELECT id FROM domains ORDER BY generated_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanIDs(rows)
}

func scanIDs(rows *sql.Rows) ([]int64, error) {
	out := make([]int64, 0)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func escapeLike(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	s = strings.ReplaceAll(s, `_`, `\_`)
	return s
}
