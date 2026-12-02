package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

func PromptHash(content string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(content)))
	return hex.EncodeToString(sum[:])
}

// EnsurePrompt returns the stable version row for a prompt, creating it once.
func (d *DB) EnsurePrompt(ctx context.Context, content string) (Prompt, bool, error) {
	content = strings.TrimSpace(content)
	if content == "" {
		return Prompt{}, false, errors.New("提示词不能为空")
	}
	hash := PromptHash(content)
	now := Now()
	tx, err := d.sql.BeginTx(ctx, nil)
	if err != nil {
		return Prompt{}, false, err
	}
	defer tx.Rollback()

	var p Prompt
	err = tx.QueryRowContext(ctx, `SELECT id, content, hash, created_at, last_used_at FROM prompts WHERE hash=?`, hash).
		Scan(&p.ID, &p.Content, &p.Hash, &p.CreatedAt, &p.LastUsedAt)
	created := false
	if errors.Is(err, sql.ErrNoRows) {
		err = tx.QueryRowContext(ctx, `INSERT INTO prompts(content, hash, created_at, last_used_at)
			VALUES(?, ?, ?, ?) RETURNING id, content, hash, created_at, last_used_at`,
			content, hash, now, now).Scan(&p.ID, &p.Content, &p.Hash, &p.CreatedAt, &p.LastUsedAt)
		created = true
	}
	if err != nil {
		return Prompt{}, false, fmt.Errorf("保存提示词版本失败: %w", err)
	}
	if !created {
		if _, err := tx.ExecContext(ctx, `UPDATE prompts SET last_used_at=? WHERE id=?`, now, p.ID); err != nil {
			return Prompt{}, false, err
		}
		p.LastUsedAt = now
	}
	if err := tx.Commit(); err != nil {
		return Prompt{}, false, err
	}
	return p, created, nil
}

func (d *DB) PromptHistory(ctx context.Context, limit int) ([]Prompt, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := d.sql.QueryContext(ctx, `SELECT id, content, hash, created_at, last_used_at
		FROM prompts ORDER BY last_used_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Prompt, 0, limit)
	for rows.Next() {
		var p Prompt
		if err := rows.Scan(&p.ID, &p.Content, &p.Hash, &p.CreatedAt, &p.LastUsedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (d *DB) PromptByID(ctx context.Context, id int64) (Prompt, error) {
	var p Prompt
	err := d.sql.QueryRowContext(ctx, `SELECT id, content, hash, created_at, last_used_at FROM prompts WHERE id=?`, id).
		Scan(&p.ID, &p.Content, &p.Hash, &p.CreatedAt, &p.LastUsedAt)
	return p, err
}

// MarkScoreStaleness recalculates which saved scores belong to the active prompt.
// It is only called when the active prompt version changes.
func (d *DB) MarkScoreStaleness(ctx context.Context, activePromptID int64) error {
	if activePromptID <= 0 {
		return nil
	}
	_, err := d.sql.ExecContext(ctx, `UPDATE domains SET score_stale =
		CASE WHEN score_prompt_id=? THEN 0 ELSE 1 END
		WHERE score IS NOT NULL AND score_prompt_id != 0`, activePromptID)
	return err
}

func (d *DB) ActivePromptID(ctx context.Context) (int64, error) {
	var v string
	err := d.sql.QueryRowContext(ctx, `SELECT value FROM app_state WHERE key='active_prompt_id'`).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	var id int64
	_, err = fmt.Sscan(v, &id)
	return id, err
}
