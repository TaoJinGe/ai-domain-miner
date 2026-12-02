package store

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"
)

// SnapshotTo writes a consistent copy of the live database using VACUUM INTO.
func (d *DB) SnapshotTo(ctx context.Context, path string) error {
	_ = os.Remove(path)
	if err := d.Checkpoint(ctx); err != nil {
		return err
	}
	escaped := strings.ReplaceAll(path, "'", "''")
	if _, err := d.sql.ExecContext(ctx, "VACUUM INTO '"+escaped+"'"); err != nil {
		return fmt.Errorf("创建数据库快照失败: %w", err)
	}
	return nil
}

// ReplaceFrom atomically replaces all application tables from another DB file.
func (d *DB) ReplaceFrom(ctx context.Context, sourcePath string) error {
	if err := d.Checkpoint(ctx); err != nil {
		return err
	}
	conn, err := d.sql.Conn(ctx)
	if err != nil {
		return err
	}
	attached := false
	if _, err := conn.ExecContext(ctx, `ATTACH DATABASE ? AS restored`, sourcePath); err != nil {
		conn.Close()
		return fmt.Errorf("挂载备份数据库失败: %w", err)
	}
	attached = true
	release := func() {
		if attached {
			_, _ = conn.ExecContext(context.Background(), `DETACH DATABASE restored`)
			attached = false
		}
		_ = conn.Close()
	}
	defer release()
	var integrity string
	if err := conn.QueryRowContext(ctx, `PRAGMA restored.integrity_check`).Scan(&integrity); err != nil {
		return fmt.Errorf("备份数据库完整性检查失败: %w", err)
	}
	if integrity != "ok" {
		return fmt.Errorf("备份数据库完整性检查失败: %s", integrity)
	}
	var version string
	if err := conn.QueryRowContext(ctx, `SELECT value FROM restored.schema_meta WHERE key='version'`).Scan(&version); err != nil {
		return fmt.Errorf("读取备份版本失败: %w", err)
	}
	if version != fmt.Sprint(SchemaVersion) {
		return fmt.Errorf("备份数据库版本 %s 与当前版本 %d 不兼容", version, SchemaVersion)
	}
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, table := range []string{"queue", "domains", "ai_usage", "prompts", "app_state"} {
		if _, err := tx.ExecContext(ctx, `DELETE FROM `+table); err != nil {
			return fmt.Errorf("清空当前数据失败: %w", err)
		}
	}
	steps := []string{
		`INSERT INTO prompts(id, content, hash, created_at, last_used_at)
			SELECT id, content, hash, created_at, last_used_at FROM restored.prompts`,
		`INSERT INTO domains(id, domain, prefix, suffix, label_len, letter_len, status, registrable,
			check_message, last_error, check_attempts, generated_at, checked_at, scored_at, score,
			second_score, meaning, reason, weakness, prompt_id, score_prompt_id, score_stale, source, tokens)
			SELECT id, domain, prefix, suffix, label_len, letter_len, status, registrable,
			check_message, last_error, check_attempts, generated_at, checked_at, scored_at, score,
			second_score, meaning, reason, weakness, prompt_id, score_prompt_id, score_stale, source, tokens
			FROM restored.domains`,
		`INSERT INTO queue(id, domain_id, action, created_at, attempts)
			SELECT id, domain_id, action, created_at, attempts FROM restored.queue`,
		`INSERT INTO ai_usage(id, prompt_id, kind, model, prompt_tokens, completion_tokens, created_at)
			SELECT id, prompt_id, kind, model, prompt_tokens, completion_tokens, created_at FROM restored.ai_usage`,
		`INSERT INTO app_state(key, value) SELECT key, value FROM restored.app_state`,
	}
	for _, step := range steps {
		if _, err := tx.ExecContext(ctx, step); err != nil {
			return fmt.Errorf("恢复备份数据失败: %w", err)
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM sqlite_sequence WHERE name IN ('domains','prompts','queue','ai_usage')`); err != nil && err != sql.ErrNoRows {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	release()
	return d.RebuildQueues(ctx)
}
