package store

import (
	"context"
	"fmt"
	"strings"
)

// RecentDomainNames returns a bounded sample used to steer the generator away
// from recently repeated roots. It is intentionally not an exhaustive list.
func (d *DB) RecentDomainNames(ctx context.Context, limit int) ([]string, error) {
	if limit <= 0 || limit > 500 {
		limit = 120
	}
	rows, err := d.sql.QueryContext(ctx, `SELECT domain FROM domains ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]string, 0, limit)
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (d *DB) DomainStatus(ctx context.Context, id int64) (string, error) {
	var status string
	err := d.sql.QueryRowContext(ctx, `SELECT status FROM domains WHERE id=?`, id).Scan(&status)
	if err != nil {
		return "", fmt.Errorf("读取域名状态失败: %w", err)
	}
	return status, nil
}

func (d *DB) PendingOrUnscoredByIDs(ctx context.Context, ids []int64, wantScores bool) ([]Domain, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	where := "status='pending'"
	if wantScores {
		where = "registrable=1 AND score IS NULL"
	}
	query := "SELECT " + domainColumns + " FROM domains WHERE id IN (" + placeholders + ") AND " + where + " ORDER BY id"
	rows, err := d.sql.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanDomains(rows)
}
