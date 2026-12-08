package store

import (
	"context"
	"fmt"
)

func (d *DB) PendingForScan(ctx context.Context, limit int) ([]Domain, error) {
	return d.PendingForScanAbove(ctx, limit, 0)
}

// PendingForScanAbove only returns pending domains whose existing score is at
// least minScore. A positive threshold excludes unscored domains.
func (d *DB) PendingForScanAbove(ctx context.Context, limit int, minScore float64) ([]Domain, error) {
	if limit <= 0 {
		limit = 50
	}
	query := "SELECT " + prefixedDomainColumns("d") + ` FROM queue q
		JOIN domains d ON d.id=q.domain_id
		WHERE q.action='scan' AND d.status='pending'`
	args := []any{}
	if minScore > 0 {
		query += " AND d.score >= ?"
		args = append(args, minScore)
	}
	query += " ORDER BY q.id ASC LIMIT ?"
	args = append(args, limit)
	rows, err := d.sql.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("读取待扫描队列失败: %w", err)
	}
	defer rows.Close()
	return scanDomains(rows)
}

// IDsWithZeroScore returns domains whose stored score is zero, so a parser or
// model outage can be repaired without re-scoring the whole table.
func (d *DB) IDsWithZeroScore(ctx context.Context, limit int) ([]int64, error) {
	if limit <= 0 || limit > 200 {
		limit = 200
	}
	rows, err := d.sql.QueryContext(ctx, `SELECT id FROM domains
		WHERE score IS NOT NULL AND score <= 0 ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (d *DB) PendingForScore(ctx context.Context, limit int) ([]Domain, error) {
	if limit <= 0 {
		limit = 20
	}
	query := "SELECT " + prefixedDomainColumns("d") + ` FROM queue q
		JOIN domains d ON d.id=q.domain_id
		WHERE q.action='score' AND d.score IS NULL
			AND d.status IN ('pending','failed','unknown')
		ORDER BY q.id ASC LIMIT ?`
	rows, err := d.sql.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("读取待评分队列失败: %w", err)
	}
	defer rows.Close()
	return scanDomains(rows)
}

func (d *DB) QueueCounts(ctx context.Context) (scan, score int, err error) {
	err = d.sql.QueryRowContext(ctx, `SELECT
		COALESCE(SUM(CASE WHEN action='scan' THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN action='score' THEN 1 ELSE 0 END),0) FROM queue`).Scan(&scan, &score)
	return
}

// DeferScoreQueue moves omitted items to the back of the scoring queue.
func (d *DB) DeferScoreQueue(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	tx, err := d.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := Now()
	for _, id := range ids {
		if _, err := tx.ExecContext(ctx, `DELETE FROM queue WHERE domain_id=? AND action='score'`, id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO queue(domain_id, action, created_at) VALUES(?, 'score', ?)`, id, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func prefixedDomainColumns(alias string) string {
	return alias + `.id, ` + alias + `.domain, ` + alias + `.prefix, ` + alias + `.suffix, ` +
		alias + `.label_len, ` + alias + `.letter_len, ` + alias + `.status, ` + alias + `.registrable, ` +
		alias + `.check_message, ` + alias + `.last_error, ` + alias + `.check_attempts, ` +
		alias + `.generated_at, ` + alias + `.checked_at, ` + alias + `.scored_at, ` +
		alias + `.score, ` + alias + `.second_score, ` + alias + `.meaning, ` + alias + `.reason, ` +
		alias + `.weakness, ` + alias + `.prompt_id, ` + alias + `.score_prompt_id, ` +
		alias + `.score_stale, ` + alias + `.source, ` + alias + `.tokens`
}
