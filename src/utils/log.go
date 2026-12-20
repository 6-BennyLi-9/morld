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

type LogMessage string

func Stamp(x rune) string {
	return time.Now().Format("2006-01-02 15:04:05.00") + fmt.Sprintf(" [%c] ", x)
}

func Fmt(x rune, s string, a ...any) LogMessage {
	return LogMessage(Stamp(x) + fmt.Sprintf(s, a...))
}

func InfoF(s string, a ...any) LogMessage {
	return Fmt('I', s, a...)
}

func WarnF(s string, a ...any) LogMessage {
	return Fmt('W', s, a...)
}

func ErrF(s string, a ...any) LogMessage {
	return Fmt('E', s, a...)
}

func DbgF(s string, a ...any) LogMessage {
	return Fmt('D', s, a...)
}

// Log 将日志同时写入文件和标准输出
type Log struct {
	mu        sync.Mutex
	redirect  sync.Mutex
	closeOnce sync.Once
	wg        sync.WaitGroup
	file      *os.File
	out       io.Writer
	path      string
	stdout    *os.File
	pipeR     *os.File
	pipeW     *os.File
	closeErr  error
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

	l := &Log{file: file, path: path, stdout: os.Stdout}
	l.SetOutput(os.Stdout)
	if err := l.redirectStdout(); err != nil {
		log.Fatalf("redirect stdout: %s", err)
	}
	return l
}

func (l *Log) Path() string {
	return l.path
}

// 将进程标准输出接入管道, 转发到日志文件和打印目标
func (l *Log) redirectStdout() error {
	r, w, err := os.Pipe()
	if err != nil {
		return err
	}
	l.pipeR, l.pipeW = r, w
	os.Stdout = w
	l.wg.Add(1)
	go func() {
		defer l.wg.Done()
		buf := make([]byte, 32*1024)
		for {
			n, readErr := r.Read(buf)
			if n > 0 {
				_ = l.writeRaw(buf[:n])
			}
			if readErr != nil {
				return
			}
		}
	}()
	return nil
}

// 恢复原始标准输出, 等待管道转发结束后关闭两端
func (l *Log) stopStdout() {
	l.redirect.Lock()
	defer l.redirect.Unlock()
	if l.pipeW == nil {
		return
	}
	if l.stdout != nil {
		os.Stdout = l.stdout
	}
	_ = l.pipeW.Close()
	l.pipeW = nil
	l.wg.Wait()
	if l.pipeR != nil {
		_ = l.pipeR.Close()
		l.pipeR = nil
	}
}

// 归一化打印目标, 避免指向管道写端形成回环
func (l *Log) outputTarget(w io.Writer) io.Writer {
	l.redirect.Lock()
	defer l.redirect.Unlock()
	if w == nil {
		if l.stdout != nil {
			return l.stdout
		}
		return os.Stdout
	}
	if l.pipeW != nil && w == l.pipeW {
		return l.stdout
	}
	return w
}

// SetOutput 设置打印目标, 传 nil 时恢复为原始标准输出
// 标准库 log 同时切换到该输出流
func (l *Log) SetOutput(w io.Writer) {
	w = l.outputTarget(w)
	l.mu.Lock()
	defer l.mu.Unlock()
	l.out = w
	log.SetOutput(w)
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

// Close 停止 stdout 转发并关闭日志文件, 重复调用是安全的
func (l *Log) Close() error {
	if l == nil {
		return nil
	}
	l.closeOnce.Do(func() {
		l.stopStdout()
		l.mu.Lock()
		defer l.mu.Unlock()
		if l.file == nil {
			return
		}
		err := l.file.Close()
		l.file = nil
		if err != nil {
			l.closeErr = fmt.Errorf("close log file %q: %w", l.path, err)
		}
	})
	return l.closeErr
}

// writeRaw 将字节原样写入日志文件和打印目标
func (l *Log) writeRaw(p []byte) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file != nil {
		if _, err := l.file.Write(p); err != nil {
			return fmt.Errorf("write log file %q: %w", l.path, err)
		}
	}
	if l.out != nil {
		// 双击启动时 stdout 可能无有效句柄, 写入失败不应中断日志记录
		_, _ = l.out.Write(p)
	}
	return nil
}

func (l *Log) write(msg LogMessage) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if _, err := fmt.Fprintln(l.file, msg); err != nil {
		return fmt.Errorf("write log file %q: %w", l.path, err)
	}
	if l.out != nil {
		// 双击启动时 stdout 可能无有效句柄, 写入失败不应触发错误递归
		_, _ = fmt.Fprintln(l.out, msg)
	}
	return nil
}

// AssertOk 将错误直接写入文件, 不走 Err 以避免写入失败时再次触发 AssertOk 造成递归
func (l *Log) AssertOk(e error) {
	if e == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file == nil {
		return
	}
	_, _ = fmt.Fprintln(l.file, ErrF("assertion failed: error existed"))
	_, _ = fmt.Fprintln(l.file, ErrF("error info: %s", e))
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
