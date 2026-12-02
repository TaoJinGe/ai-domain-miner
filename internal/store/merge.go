package store

import (
	"context"
	"database/sql"
	"fmt"
)

// MergeSource imports rows from another SQLite database using ATTACH.
func (d *DB) MergeSource(ctx context.Context, sourcePath string) (int64, error) {
	if err := d.Checkpoint(ctx); err != nil {
		return 0, err
	}
	conn, err := d.sql.Conn(ctx)
	if err != nil {
		return 0, err
	}
	attached := false
	if _, err := conn.ExecContext(ctx, `ATTACH DATABASE ? AS backup`, sourcePath); err != nil {
		conn.Close()
		return 0, fmt.Errorf("挂载备份数据库失败: %w", err)
	}
	attached = true
	release := func() {
		if attached {
			_, _ = conn.ExecContext(context.Background(), `DETACH DATABASE backup`)
			attached = false
		}
		_ = conn.Close()
	}
	defer release()

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	if err := buildPromptMap(ctx, tx); err != nil {
		return 0, err
	}
	res, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO domains
		(domain, prefix, suffix, label_len, letter_len, status, registrable, check_message,
		 last_error, check_attempts, generated_at, checked_at, scored_at, score, second_score,
		 meaning, reason, weakness, prompt_id, score_prompt_id, score_stale, source, tokens)
		SELECT bd.domain, bd.prefix, bd.suffix, bd.label_len, bd.letter_len, bd.status, bd.registrable,
		 bd.check_message, bd.last_error, bd.check_attempts, bd.generated_at, bd.checked_at, bd.scored_at,
		 bd.score, bd.second_score, bd.meaning, bd.reason, bd.weakness,
		 COALESCE((SELECT new_id FROM temp.prompt_map WHERE old_id=bd.prompt_id), 0),
		 COALESCE((SELECT new_id FROM temp.prompt_map WHERE old_id=bd.score_prompt_id), 0),
		 bd.score_stale, bd.source, bd.tokens
		FROM backup.domains bd`)
	if err != nil {
		return 0, fmt.Errorf("合并域名数据失败: %w", err)
	}
	inserted, _ := res.RowsAffected()
	_, err = tx.ExecContext(ctx, `INSERT INTO ai_usage(prompt_id, kind, model, prompt_tokens, completion_tokens, created_at)
		SELECT COALESCE((SELECT new_id FROM temp.prompt_map WHERE old_id=bu.prompt_id),0),
			bu.kind, bu.model, bu.prompt_tokens, bu.completion_tokens, bu.created_at
		FROM backup.ai_usage bu WHERE NOT EXISTS (
			SELECT 1 FROM ai_usage a WHERE a.created_at=bu.created_at AND a.kind=bu.kind
			AND a.prompt_tokens=bu.prompt_tokens AND a.completion_tokens=bu.completion_tokens
		)`)
	if err != nil {
		return 0, fmt.Errorf("合并 Token 记录失败: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	release()
	if err := d.RebuildQueues(ctx); err != nil {
		return 0, err
	}
	return inserted, nil
}

func buildPromptMap(ctx context.Context, tx *sql.Tx) error {
	if _, err := tx.ExecContext(ctx, `CREATE TEMP TABLE IF NOT EXISTS prompt_map(
		old_id INTEGER PRIMARY KEY, new_id INTEGER NOT NULL)`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM temp.prompt_map`); err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, `SELECT id, content, hash, created_at, last_used_at FROM backup.prompts`)
	if err != nil {
		return fmt.Errorf("读取备份提示词失败: %w", err)
	}
	type row struct {
		id      int64
		content string
		hash    string
		created string
		used    string
	}
	var items []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.id, &r.content, &r.hash, &r.created, &r.used); err != nil {
			rows.Close()
			return err
		}
		items = append(items, r)
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for _, r := range items {
		var localID int64
		err := tx.QueryRowContext(ctx, `INSERT INTO prompts(content, hash, created_at, last_used_at)
			VALUES(?, ?, ?, ?) ON CONFLICT(hash) DO UPDATE SET last_used_at=excluded.last_used_at
			RETURNING id`, r.content, r.hash, r.created, r.used).Scan(&localID)
		if err != nil {
			return fmt.Errorf("合并提示词失败: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO temp.prompt_map(old_id, new_id) VALUES(?, ?)`, r.id, localID); err != nil {
			return err
		}
	}
	return nil
}
