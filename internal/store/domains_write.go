package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

type InsertInput struct {
	Full      string
	Prefix    string
	Suffix    string
	LabelLen  int
	LetterLen int
	PromptID  int64
	Source    string
}

type InsertResult struct {
	Inserted   int
	Duplicates int
	IDs        []int64
}

type CheckResult struct {
	Status      string
	Registrable bool
	Message     string
	Error       string
}

type ScoreResult struct {
	Score        float64
	InitialScore *float64
	ReviewScore  *float64
	Confidence   *float64
	Qualified    *bool
	ReviewPassed *bool
	RuleVersion  string
	Detail       string
	Meaning      string
	Reason       string
	Weakness     string
	PromptID     int64
	Tokens       int64
	SecondScore  *float64
}

func (d *DB) InsertDomains(ctx context.Context, inputs []InsertInput) (InsertResult, error) {
	var result InsertResult
	if len(inputs) == 0 {
		return result, nil
	}
	tx, err := d.sql.BeginTx(ctx, nil)
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	now := Now()
	for _, in := range inputs {
		source := in.Source
		if source == "" {
			source = "ai"
		}
		var id int64
		err := tx.QueryRowContext(ctx, `INSERT OR IGNORE INTO domains
			(domain, prefix, suffix, label_len, letter_len, status, registrable, generated_at, prompt_id, source)
			VALUES (?, ?, ?, ?, ?, 'pending', 0, ?, ?, ?) RETURNING id`,
			in.Full, in.Prefix, in.Suffix, in.LabelLen, in.LetterLen, now, in.PromptID, source).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			result.Duplicates++
			continue
		}
		if err != nil {
			return result, fmt.Errorf("写入域名 %s 失败: %w", in.Full, err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO queue(domain_id, action, created_at) VALUES(?, 'scan', ?)`, id, now); err != nil {
			return result, err
		}
		// New domains are scored before any paid registration lookup.
		if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO queue(domain_id, action, created_at) VALUES(?, 'score', ?)`, id, now); err != nil {
			return result, err
		}
		result.Inserted++
		result.IDs = append(result.IDs, id)
	}
	if err := tx.Commit(); err != nil {
		return result, err
	}
	return result, nil
}

func (d *DB) MarkCheckResult(ctx context.Context, id int64, result CheckResult) error {
	tx, err := d.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := Now()
	reg := 0
	if result.Registrable {
		reg = 1
	}
	_, err = tx.ExecContext(ctx, `UPDATE domains SET status=?, registrable=?, check_message=?,
		last_error=?, check_attempts=check_attempts+1, checked_at=? WHERE id=?`,
		result.Status, reg, result.Message, result.Error, now, id)
	if err != nil {
		return fmt.Errorf("保存查询结果失败: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM queue WHERE domain_id=? AND action='scan'`, id); err != nil {
		return err
	}
	if result.Registrable {
		if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO queue(domain_id, action, created_at) VALUES(?, 'score', ?)`, id, now); err != nil {
			return err
		}
	} else {
		if _, err := tx.ExecContext(ctx, `DELETE FROM queue WHERE domain_id=? AND action='score'`, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (d *DB) MarkScored(ctx context.Context, id int64, result ScoreResult) error {
	tx, err := d.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := Now()
	_, err = tx.ExecContext(ctx, `UPDATE domains SET score=?, second_score=?, meaning=?, reason=?,
		weakness=?, scored_at=?, score_prompt_id=?, score_stale=0, tokens=tokens+?,
		score_initial=?, score_review=?, score_confidence=?, score_qualified=COALESCE(?,1),
		score_review_passed=COALESCE(?,0), score_rule_version=?, score_detail=?
		WHERE id=?`,
		result.Score, result.SecondScore, result.Meaning, result.Reason, result.Weakness,
		now, result.PromptID, result.Tokens,
		result.InitialScore, result.ReviewScore, result.Confidence, result.Qualified,
		result.ReviewPassed, result.RuleVersion, result.Detail, id)
	if err != nil {
		return fmt.Errorf("保存评分失败: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM queue WHERE domain_id=? AND action='score'`, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (d *DB) RecordTokenUsage(ctx context.Context, promptID int64, kind, model string, promptTokens, completionTokens int64) error {
	if promptTokens <= 0 && completionTokens <= 0 {
		return nil
	}
	_, err := d.sql.ExecContext(ctx, `INSERT INTO ai_usage(prompt_id, kind, model, prompt_tokens, completion_tokens, created_at)
		VALUES(?, ?, ?, ?, ?, ?)`, promptID, kind, model, promptTokens, completionTokens, Now())
	return err
}

func (d *DB) RequeueChecks(ctx context.Context, ids []int64) error {
	return d.requeue(ctx, ids, "scan")
}

func (d *DB) RequeueScores(ctx context.Context, ids []int64) error {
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
		if _, err := tx.ExecContext(ctx, `UPDATE domains SET score=NULL, second_score=NULL, meaning='',
			reason='', weakness='', scored_at=NULL, score_stale=0
			WHERE id=? AND status IN ('pending','failed','unknown','available','premium')`, id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO queue(domain_id, action, created_at)
			SELECT id, 'score', ? FROM domains
			WHERE id=? AND status IN ('pending','failed','unknown','available','premium')`, now, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (d *DB) requeue(ctx context.Context, ids []int64, action string) error {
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
		if _, err := tx.ExecContext(ctx, `UPDATE domains SET status='pending', registrable=0,
			checked_at=NULL, check_message='', last_error='' WHERE id=?`, id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO queue(domain_id, action, created_at) VALUES(?, ?, ?)`, id, action, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// RequeueFailedChecks puts failed/unknown domains back into the scan queue so
// the explicit "start detection" action can retry a failed batch.
func (d *DB) RequeueFailedChecks(ctx context.Context) (int64, error) {
	tx, err := d.sql.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `UPDATE domains SET status='pending', registrable=0,
		checked_at=NULL, check_message='', last_error='' WHERE status IN ('failed','unknown')`)
	if err != nil {
		return 0, err
	}
	affected, _ := res.RowsAffected()
	now := Now()
	if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO queue(domain_id, action, created_at)
		SELECT id, 'scan', ? FROM domains WHERE status='pending'`, now); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return affected, nil
}

func (d *DB) RebuildQueues(ctx context.Context) error {
	now := Now()
	if _, err := d.sql.ExecContext(ctx, `INSERT OR IGNORE INTO queue(domain_id, action, created_at)
		SELECT id, 'scan', ? FROM domains WHERE status='pending'`, now); err != nil {
		return err
	}
	_, err := d.sql.ExecContext(ctx, `INSERT OR IGNORE INTO queue(domain_id, action, created_at)
		SELECT id, 'score', ? FROM domains
		WHERE score IS NULL AND status IN ('pending','failed','unknown')`, now)
	return err
}

func (d *DB) ClearDomains(ctx context.Context, scope string) (int64, error) {
	where := ""
	switch scope {
	case "all":
		where = ""
	case "unavailable":
		where = " WHERE status IN ('registered','reserved')"
	case "failed":
		where = " WHERE status IN ('failed','unknown')"
	case "pending":
		where = " WHERE status = 'pending'"
	default:
		return 0, fmt.Errorf("未知清理范围: %s", scope)
	}
	res, err := d.sql.ExecContext(ctx, "DELETE FROM domains"+where)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
