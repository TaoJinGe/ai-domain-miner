package store

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

const SchemaVersion = 3

// DB owns the single SQLite connection pool used by the application.
type DB struct {
	sql  *sql.DB
	path string
}

func Open(path string) (*DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("创建数据库目录失败: %w", err)
	}
	dsn := "file:" + filepath.ToSlash(path) + "?" + url.Values{
		"_pragma": []string{"busy_timeout(5000)", "journal_mode(WAL)", "synchronous(NORMAL)", "foreign_keys(ON)", "temp_store(MEMORY)"},
	}.Encode()
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("数据库连接失败: %w", err)
	}
	d := &DB{sql: db, path: path}
	if err := d.migrate(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return d, nil
}

func (d *DB) Close() error { return d.sql.Close() }

func (d *DB) Path() string { return d.path }

func (d *DB) SQL() *sql.DB { return d.sql }

func (d *DB) migrate(ctx context.Context) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS schema_meta (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS prompts (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			content TEXT NOT NULL,
			hash TEXT NOT NULL UNIQUE,
			created_at TEXT NOT NULL,
			last_used_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS domains (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			domain TEXT NOT NULL UNIQUE COLLATE NOCASE,
			prefix TEXT NOT NULL,
			suffix TEXT NOT NULL,
			label_len INTEGER NOT NULL DEFAULT 0,
			letter_len INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'pending',
			registrable INTEGER NOT NULL DEFAULT 0,
			check_message TEXT NOT NULL DEFAULT '',
			last_error TEXT NOT NULL DEFAULT '',
			check_attempts INTEGER NOT NULL DEFAULT 0,
			generated_at TEXT NOT NULL,
			checked_at TEXT,
			scored_at TEXT,
			score REAL,
			second_score REAL,
			score_initial REAL,
			score_review REAL,
			score_confidence REAL,
			score_qualified INTEGER NOT NULL DEFAULT 1,
			score_review_passed INTEGER NOT NULL DEFAULT 0,
			score_rule_version TEXT NOT NULL DEFAULT '',
			score_detail TEXT NOT NULL DEFAULT '',
			meaning TEXT NOT NULL DEFAULT '',
			reason TEXT NOT NULL DEFAULT '',
			weakness TEXT NOT NULL DEFAULT '',
			prompt_id INTEGER NOT NULL DEFAULT 0,
			score_prompt_id INTEGER NOT NULL DEFAULT 0,
			score_stale INTEGER NOT NULL DEFAULT 0,
			source TEXT NOT NULL DEFAULT 'ai',
			tokens INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE INDEX IF NOT EXISTS idx_domains_status ON domains(status)`,
		`CREATE INDEX IF NOT EXISTS idx_domains_registrable ON domains(registrable, status)`,
		`CREATE INDEX IF NOT EXISTS idx_domains_score ON domains(registrable, score DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_domains_generated ON domains(generated_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_domains_len ON domains(label_len)`,
		`CREATE INDEX IF NOT EXISTS idx_domains_checked ON domains(checked_at)`,
		`CREATE INDEX IF NOT EXISTS idx_domains_prompt ON domains(prompt_id)`,
		`CREATE INDEX IF NOT EXISTS idx_domains_score_prompt ON domains(score_prompt_id)`,
		`CREATE TABLE IF NOT EXISTS queue (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			domain_id INTEGER NOT NULL,
			action TEXT NOT NULL,
			created_at TEXT NOT NULL,
			attempts INTEGER NOT NULL DEFAULT 0,
			UNIQUE(domain_id, action),
			FOREIGN KEY(domain_id) REFERENCES domains(id) ON DELETE CASCADE
		)`,
		`CREATE INDEX IF NOT EXISTS idx_queue_action ON queue(action, id)`,
		`CREATE TABLE IF NOT EXISTS ai_usage (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			prompt_id INTEGER NOT NULL DEFAULT 0,
			kind TEXT NOT NULL,
			model TEXT NOT NULL,
			prompt_tokens INTEGER NOT NULL DEFAULT 0,
			completion_tokens INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_ai_usage_created ON ai_usage(created_at)`,
		`CREATE TABLE IF NOT EXISTS app_state (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL
		)`,
		`INSERT INTO schema_meta(key, value) VALUES('version', '3')
			ON CONFLICT(key) DO NOTHING`,
	}
	tx, err := d.sql.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("开启数据库迁移事务失败: %w", err)
	}
	defer tx.Rollback()
	for _, stmt := range stmts {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("数据库迁移失败: %w", err)
		}
	}
	var version string
	if err := tx.QueryRowContext(ctx, `SELECT value FROM schema_meta WHERE key='version'`).Scan(&version); err != nil {
		return err
	}
	if version == "1" {
		for _, stmt := range []string{
			`ALTER TABLE domains ADD COLUMN score_initial REAL`,
			`ALTER TABLE domains ADD COLUMN score_review REAL`,
			`ALTER TABLE domains ADD COLUMN score_confidence REAL`,
			`ALTER TABLE domains ADD COLUMN score_qualified INTEGER NOT NULL DEFAULT 1`,
			`ALTER TABLE domains ADD COLUMN score_review_passed INTEGER NOT NULL DEFAULT 0`,
			`ALTER TABLE domains ADD COLUMN score_rule_version TEXT NOT NULL DEFAULT ''`,
			`ALTER TABLE domains ADD COLUMN score_detail TEXT NOT NULL DEFAULT ''`,
		} {
			if _, err := tx.ExecContext(ctx, stmt); err != nil {
				return fmt.Errorf("升级评分字段失败: %w", err)
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE schema_meta SET value='2' WHERE key='version'`); err != nil {
			return err
		}
		version = "2"
	}
	if version == "2" {
		// v3 repairs legacy rows: a stored 0 meant "score parser failed" and
		// blocked re-scoring. Clearing it puts the domain back in the queue so
		// the normal AI scoring action produces a real score.
		if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO queue(domain_id, action, created_at)
			SELECT id, 'score', ? FROM domains WHERE score IS NOT NULL AND score <= 0`, Now()); err != nil {
			return fmt.Errorf("修复 0 分历史数据失败: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE domains SET score=NULL, score_initial=NULL,
			score_review=NULL, score_detail='', score_rule_version=''
			WHERE score IS NOT NULL AND score <= 0`); err != nil {
			return fmt.Errorf("修复 0 分历史数据失败: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE schema_meta SET value='3' WHERE key='version'`); err != nil {
			return err
		}
		version = "3"
	}
	if version != fmt.Sprint(SchemaVersion) {
		return fmt.Errorf("不支持的数据库版本 %s（当前程序支持 %d）", version, SchemaVersion)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交数据库迁移失败: %w", err)
	}
	return nil
}

func (d *DB) IntegrityCheck(ctx context.Context) error {
	var result string
	if err := d.sql.QueryRowContext(ctx, `PRAGMA integrity_check`).Scan(&result); err != nil {
		return err
	}
	if result != "ok" {
		return fmt.Errorf("数据库完整性检查失败: %s", result)
	}
	return nil
}

func (d *DB) Checkpoint(ctx context.Context) error {
	_, err := d.sql.ExecContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`)
	return err
}

func Now() string {
	return time.Now().UTC().Format(time.RFC3339Nano)
}

func NullString(v sql.NullString) *string {
	if !v.Valid {
		return nil
	}
	s := v.String
	return &s
}

func NullFloat(v sql.NullFloat64) *float64 {
	if !v.Valid {
		return nil
	}
	f := v.Float64
	return &f
}
