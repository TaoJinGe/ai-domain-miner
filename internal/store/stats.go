package store

import (
	"context"
	"fmt"
)

func (d *DB) Stats(ctx context.Context) (Stats, error) {
	var s Stats
	err := d.sql.QueryRowContext(ctx, `SELECT
		COUNT(*),
		COALESCE(SUM(CASE WHEN checked_at IS NOT NULL THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN status='pending' THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN status IN ('registered','reserved') THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN registrable=1 THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN score IS NULL THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN score IS NOT NULL THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN score >= 9 THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN score >= 8 AND status IN ('pending','available','premium') THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN score < 8 AND status IN ('pending','available','premium') THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN status IN ('failed','unknown') THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN status='reserved' THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN status='premium' THEN 1 ELSE 0 END),0)
		FROM domains`).Scan(
		&s.Generated, &s.Scanned, &s.Pending, &s.Unavailable, &s.Available,
		&s.Unscored, &s.Scored, &s.HighScore, &s.High8, &s.Low8,
		&s.Failed, &s.Reserved, &s.Premium,
	)
	if err != nil {
		return s, fmt.Errorf("读取统计失败: %w", err)
	}
	err = d.sql.QueryRowContext(ctx, `SELECT COALESCE(SUM(prompt_tokens + completion_tokens), 0) FROM ai_usage`).Scan(&s.Tokens)
	if err != nil {
		return s, fmt.Errorf("读取 Token 统计失败: %w", err)
	}
	s.Records = s.Generated
	return s, nil
}

func (d *DB) TabCounts(ctx context.Context, quality float64) (TabCounts, error) {
	if quality <= 0 {
		quality = 8
	}
	var c TabCounts
	err := d.sql.QueryRowContext(ctx, `SELECT
		COALESCE(SUM(CASE WHEN score >= ? AND status IN ('pending','failed','unknown') THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN registrable=1 AND (score IS NULL OR score >= ?) THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN status IN ('registered','reserved') THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN score IS NULL AND status IN ('pending','failed','unknown') THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN score < ? THEN 1 ELSE 0 END),0)
		FROM domains`, quality, quality, quality).Scan(
		&c.Query, &c.Available, &c.Unavailable, &c.Unscored, &c.Low,
	)
	return c, err
}

func (d *DB) CountDomains(ctx context.Context) (int64, error) {
	var n int64
	err := d.sql.QueryRowContext(ctx, `SELECT COUNT(*) FROM domains`).Scan(&n)
	return n, err
}

func (d *DB) CountPrompts(ctx context.Context) (int64, error) {
	var n int64
	err := d.sql.QueryRowContext(ctx, `SELECT COUNT(*) FROM prompts`).Scan(&n)
	return n, err
}
