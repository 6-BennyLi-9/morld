package scripts

import (
	"testing"

	"github.com/6-BennyLi-9/morld/src/utils"
	"github.com/6-BennyLi-9/morld/tests"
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
		tests.AssertContains(t, string(c.msg), c.mark, "%s()", c.name)
	}
}

// 验证 Fmt 对参数执行格式化且 Stamp 使用 UTC 时间
func TestLogFmtStamp(t *testing.T) {
	msg := utils.Fmt('X', "value=%d %s", 7, "end")
	tests.AssertContains(t, string(msg), "[X] ", "Fmt() marker")
	tests.AssertHasSuffix(t, string(msg), "value=7 end", "Fmt() formatted suffix")
	tests.AssertContains(t, string(msg), "UTC", "Fmt() timestamp")

	stamp := utils.Stamp('D')
	tests.AssertContains(t, stamp, "[D] ", "Stamp() marker")
	tests.AssertContains(t, stamp, "UTC", "Stamp() timestamp")
}
