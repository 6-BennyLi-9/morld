package utils

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Log 将日志同时写入文件和标准输出
type Log struct {
	mu   sync.Mutex
	file *os.File
	out  io.Writer
	path string
}

// New 在 dir 下按当前时间创建日志文件, 并返回 Log
// dir 为空时使用 logs 目录
func New(dir string) *Log {
	if dir == "" {
		dir = "logs"
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Fatalf("create log directory %q: %s", dir, err)
	}

	path := filepath.Join(dir, "morld-"+time.Now().Format("20060102-150405")+".log")
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		log.Fatalf("open log file %q: %s", path, err)
	}

	return &Log{file: file, out: os.Stdout, path: path}
}

func (l *Log) Path() string {
	return l.path
}

// SetOutput 设置打印目标, 传 nil 时恢复为标准输出
func (l *Log) SetOutput(w io.Writer) {
	if w == nil {
		w = os.Stdout
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.out = w
}

func (l *Log) InfoUnchecked(s string, a ...any) error {
	return l.write(InfoF(s, a...))
}
func (l *Log) WarnUnchecked(s string, a ...any) error {
	return l.write(WarnF(s, a...))
}
func (l *Log) ErrUnchecked(s string, a ...any) error {
	return l.write(ErrF(s, a...))
}
func (l *Log) DbgUnchecked(s string, a ...any) error {
	return l.write(DbgF(s, a...))
}

func (l *Log) Info(s string, a ...any) {
	AssertOk(l.InfoUnchecked(s, a...))
}
func (l *Log) Warn(s string, a ...any) {
	AssertOk(l.WarnUnchecked(s, a...))
}
func (l *Log) Err(s string, a ...any) {
	AssertOk(l.ErrUnchecked(s, a...))
}
func (l *Log) Dbg(s string, a ...any) {
	AssertOk(l.DbgUnchecked(s, a...))
}

// Close 关闭日志文件, 重复调用是安全的
func (l *Log) Close() error {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file == nil {
		return nil
	}
	err := l.file.Close()
	l.file = nil
	if err != nil {
		return fmt.Errorf("close log file %q: %w", l.path, err)
	}
	return nil
}

func (l *Log) write(msg LogMessage) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if _, err := fmt.Fprintln(l.file, msg); err != nil {
		return fmt.Errorf("write log file %q: %w", l.path, err)
	}
	if _, err := fmt.Fprintln(l.out, msg); err != nil {
		return fmt.Errorf("print log: %w", err)
	}
	return nil
}

func (l *Log) AssertOk(e error) {
	if e != nil {
		l.Err("assertion failed: error existed")
		l.Err("error info: %s", e)
	}
}

func (l *Log) Parse[T any](x T, e error) T {
	l.AssertOk(e)
	return x
}

func (l *Log) Assert(expr bool) {
	if !expr {
		l.AssertOk(fmt.Errorf("unexpected statement"))
	}
}

func (l *Log) Fatal(s string, a ...any) {
	l.Err("fatal: %s", fmt.Sprintf(s, a...))
	os.Exit(1)
}
