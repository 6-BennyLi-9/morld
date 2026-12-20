package scripts

import (
	"strings"
	"testing"
	"time"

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

// 验证 Fmt 对参数执行格式化且 Stamp 使用本地时间格式
func TestLogFmtStamp(t *testing.T) {
	msg := utils.Fmt('X', "value=%d %s", 7, "end")
	stamp := utils.Stamp('D')
	cases := []struct {
		name   string
		value  string
		suffix string
	}{
		{"Fmt", string(msg), " [X] value=7 end"},
		{"Stamp", stamp, " [D] "},
	}
	for _, c := range cases {
		tests.AssertFalse(t, strings.Contains(c.value, "UTC"), "%s() should not contain UTC", c.name)
		tests.AssertHasSuffix(t, c.value, c.suffix, "%s() suffix", c.name)
		stampText := strings.TrimSuffix(c.value, c.suffix)
		got, err := time.ParseInLocation("2006-01-02 15:04:05.00", stampText, time.Local)
		if err != nil {
			t.Errorf("%s() timestamp = %q, want layout 2006-01-02 15:04:05.00: %v", c.name, stampText, err)
			continue
		}
		if diff := time.Since(got); diff < -time.Second || diff > 2*time.Second {
			t.Errorf("%s() timestamp = %q, want time near now", c.name, stampText)
		}
	}
}
