package backup

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"

	"aidomainminer/internal/store"
)

func validateSQLite(path string) error {
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path)+"?mode=ro&immutable=1")
	if err != nil {
		return err
	}
	defer db.Close()
	var integrity string
	if err := db.QueryRow(`PRAGMA integrity_check`).Scan(&integrity); err != nil {
		return fmt.Errorf("备份数据库校验失败: %w", err)
	}
	if integrity != "ok" {
		return fmt.Errorf("备份数据库损坏: %s", integrity)
	}
	var version string
	if err := db.QueryRow(`SELECT value FROM schema_meta WHERE key='version'`).Scan(&version); err != nil {
		return errors.New("备份不是有效的 AI 域名挖掘器数据库")
	}
	if version != fmt.Sprint(store.SchemaVersion) {
		return fmt.Errorf("备份数据库版本 %s 与当前版本 %d 不兼容", version, store.SchemaVersion)
	}
	stat, err := os.Stat(path)
	if err != nil || stat.Size() == 0 {
		return errors.New("备份数据库为空")
	}
	return nil
}
