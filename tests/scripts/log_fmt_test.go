package scripts

import (
	"strings"
	"testing"

	"github.com/6-BennyLi-9/morld/src/utils"
)

// 验证日志格式函数带有正确的级别标记
func TestLogFormatMarkers(t *testing.T) {
	cases := []struct {
		name string
		msg  utils.LogMessage
		mark string
	}{
		{"InfoF", utils.InfoF("hello %d", 1), "[I] "},
		{"WarnF", utils.WarnF("hello %d", 2), "[W] "},
		{"ErrF", utils.ErrF("hello %d", 3), "[E] "},
		{"DbgF", utils.DbgF("hello %d", 4), "[D] "},
	}
	for _, c := range cases {
		if !strings.Contains(string(c.msg), c.mark) {
			t.Errorf("%s() = %q, want marker %q", c.name, c.msg, c.mark)
		}
	}
}

// 验证 Fmt 对参数执行格式化且 Stamp 使用 UTC 时间
func TestLogFmtStamp(t *testing.T) {
	msg := utils.Fmt('X', "value=%d %s", 7, "end")
	if !strings.Contains(string(msg), "[X] ") {
		t.Errorf("Fmt() = %q, want marker %q", msg, "[X] ")
	}
	if !strings.HasSuffix(string(msg), "value=7 end") {
		t.Errorf("Fmt() = %q, want formatted suffix", msg)
	}
	if !strings.Contains(string(msg), "UTC") {
		t.Errorf("Fmt() = %q, want UTC timestamp", msg)
	}

	stamp := utils.Stamp('D')
	if !strings.Contains(stamp, "[D] ") || !strings.Contains(stamp, "UTC") {
		t.Errorf("Stamp() = %q, want marker and UTC", stamp)
	}
}
