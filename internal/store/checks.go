package store

import (
	"context"
	"fmt"
)

type CheckUpdate struct {
	ID     int64
	Result CheckResult
}

func (d *DB) MarkCheckResults(ctx context.Context, updates []CheckUpdate) error {
	if len(updates) == 0 {
		return nil
	}
	tx, err := d.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := Now()
	for _, u := range updates {
		reg := 0
		if u.Result.Registrable {
			reg = 1
		}
		if _, err := tx.ExecContext(ctx, `UPDATE domains SET status=?, registrable=?,
			check_message=?, last_error=?, check_attempts=check_attempts+1, checked_at=? WHERE id=?`,
			u.Result.Status, reg, u.Result.Message, u.Result.Error, now, u.ID); err != nil {
			return fmt.Errorf("保存查询结果失败: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM queue WHERE domain_id=? AND action='scan'`, u.ID); err != nil {
			return err
		}
		if u.Result.Registrable {
			if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO queue(domain_id, action, created_at)
				VALUES(?, 'score', ?)`, u.ID, now); err != nil {
				return err
			}
		} else {
			if _, err := tx.ExecContext(ctx, `DELETE FROM queue WHERE domain_id=? AND action='score'`, u.ID); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}
