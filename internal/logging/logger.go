package logging

import (
	"archive/zip"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

const maxLogBytes = 5 << 20

var (
	mu      sync.Mutex
	logger  *log.Logger
	logFile *os.File
	logPath string
)

var secretPattern = regexp.MustCompile(`(?i)(sk-[a-z0-9_-]{8,}|bearer\s+[a-z0-9._-]+|ltai[a-z0-9]{8,}|akid[a-z0-9]{8,})`)

func Init(dir string) error {
	mu.Lock()
	defer mu.Unlock()
	if logger != nil {
		return nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	logPath = filepath.Join(dir, "app.log")
	if info, err := os.Stat(logPath); err == nil && info.Size() > maxLogBytes {
		_ = os.Rename(logPath, logPath+".1")
	}
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	logFile = f
	logger = log.New(f, "", log.LstdFlags|log.Lmicroseconds)
	logger.Printf("INFO logging initialized path=%s", logPath)
	return nil
}

func Close() {
	mu.Lock()
	defer mu.Unlock()
	if logFile != nil {
		_ = logFile.Sync()
		_ = logFile.Close()
	}
	logFile = nil
	logger = nil
}

func Path() string {
	mu.Lock()
	defer mu.Unlock()
	return logPath
}

func Infof(format string, args ...any) {
	write("INFO", fmt.Sprintf(format, args...))
}

func Warnf(format string, args ...any) {
	write("WARN", fmt.Sprintf(format, args...))
}

func Errorf(format string, args ...any) {
	write("ERROR", fmt.Sprintf(format, args...))
}

func Event(name string, fields map[string]any) {
	parts := make([]string, 0, len(fields))
	for k, v := range fields {
		parts = append(parts, fmt.Sprintf("%s=%v", k, v))
	}
	write("EVENT", name+" "+strings.Join(parts, " "))
}

func write(level, message string) {
	message = sanitize(message)
	mu.Lock()
	defer mu.Unlock()
	if logger == nil {
		return
	}
	logger.Printf("%s %s", level, message)
}

func sanitize(value string) string {
	value = secretPattern.ReplaceAllString(value, "[redacted]")
	if len(value) > 4000 {
		value = value[:4000] + "...[truncated]"
	}
	return value
}

// ExportZip packages the current log and rotated log into one archive.
func ExportZip(dest string, metadata []byte) error {
	mu.Lock()
	defer mu.Unlock()
	if logPath == "" {
		return fmt.Errorf("日志尚未初始化")
	}
	if logFile != nil {
		_ = logFile.Sync()
	}
	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer out.Close()
	zw := zip.NewWriter(out)
	defer zw.Close()
	files := []string{logPath, logPath + ".1"}
	for _, name := range files {
		if _, err := os.Stat(name); err != nil {
			continue
		}
		if err := addFile(zw, name, filepath.Base(name)); err != nil {
			return err
		}
	}
	if len(metadata) > 0 {
		w, err := zw.Create("diagnostics.txt")
		if err != nil {
			return err
		}
		if _, err := w.Write(metadata); err != nil {
			return err
		}
	}
	return nil
}

func addFile(zw *zip.Writer, path, name string) error {
	src, err := os.Open(path)
	if err != nil {
		return err
	}
	defer src.Close()
	w, err := zw.Create(name)
	if err != nil {
		return err
	}
	_, err = io.Copy(w, src)
	return err
}

func Timestamp() string {
	return time.Now().Format(time.RFC3339)
}
