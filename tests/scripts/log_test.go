package scripts

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/6-BennyLi-9/morld/morld_tests"
	"github.com/6-BennyLi-9/morld/src/utils"
)

// 验证日志创建, 分级写入, 断言辅助, 输出重定向与重复关闭
func TestLogLifecycle(t *testing.T) {
	dir := t.TempDir()
	l := utils.New(dir)
	path := l.Path()

	// 断言延后到 Close 之后, 避免 stdout 被重定向期间丢失测试输出
	l.Info("info %d", 1)
	l.Warn("warn %d", 2)
	l.Err("err %d", 3)
	l.Dbg("dbg %d", 4)

	uncheckedErr := l.InfoUnchecked("unchecked %s", "ok")
	l.WarnUnchecked("unchecked warn")
	l.ErrUnchecked("unchecked err")
	l.DbgUnchecked("unchecked dbg")

	l.AssertOk(nil)
	l.Assert(true)
	parsed := l.Parse(42, nil)
	l.AssertOk(errors.New("boom"))
	l.Assert(false)

	var buf bytes.Buffer
	l.SetOutput(&buf)
	l.Info("to buffer")
	l.SetOutput(nil)

	closeErr := l.Close()
	secondCloseErr := l.Close()

	if !strings.HasPrefix(filepath.Base(path), "morld-") {
		t.Errorf("Path() = %q, want a morld-*.log file", path)
	}
	morld_tests.AssertEq(t, filepath.Ext(path), ".log", "Path() extension")
	morld_tests.AssertEq(t, filepath.Dir(path), dir, "log path dir")
	if uncheckedErr != nil {
		t.Errorf("InfoUnchecked() error = %v, want nil", uncheckedErr)
	}
	morld_tests.AssertEq(t, parsed, 42, "Parse()")
	if closeErr != nil {
		t.Errorf("Close() error = %v", closeErr)
	}
	if secondCloseErr != nil {
		t.Errorf("second Close() error = %v, want nil", secondCloseErr)
	}
	if !strings.Contains(buf.String(), "to buffer") {
		t.Errorf("SetOutput buffer = %q, want logged message", buf.String())
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read log file: %v", err)
	}
	text := string(data)
	for _, want := range []string{
		"info 1", "warn 2", "err 3", "dbg 4",
		"unchecked ok", "unchecked warn", "unchecked err", "unchecked dbg",
		"assertion failed", "error info: boom", "unexpected statement", "to buffer",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("log file missing %q", want)
		}
	}
}

// 验证把当前 stdout 设为打印目标时不会形成回环
func TestLogOutputNoLoop(t *testing.T) {
	l := utils.New(t.TempDir())
	done := make(chan struct{})
	go func() {
		l.SetOutput(os.Stdout)
		l.Info("no loop")
		_ = l.Close()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("SetOutput(os.Stdout) appears to loop")
	}
}
