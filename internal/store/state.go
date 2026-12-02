package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

func (d *DB) PutState(ctx context.Context, key, value string) error {
	_, err := d.sql.ExecContext(ctx, `INSERT INTO app_state(key, value) VALUES(?, ?)
		ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, value)
	if err != nil {
		return fmt.Errorf("保存运行状态失败: %w", err)
	}
	return nil
}

func (d *DB) GetState(ctx context.Context, key string) (string, error) {
	var value string
	err := d.sql.QueryRowContext(ctx, `SELECT value FROM app_state WHERE key=?`, key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return value, nil
}

func (d *DB) SetActivePromptID(ctx context.Context, id int64) error {
	return d.PutState(ctx, "active_prompt_id", fmt.Sprint(id))
}
