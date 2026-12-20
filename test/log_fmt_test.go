package test

import (
	"strings"
	"testing"
	"time"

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
		if strings.Contains(c.value, "UTC") {
			t.Errorf("%s() = %q, should not contain UTC", c.name, c.value)
		}
		if !strings.HasSuffix(c.value, c.suffix) {
			t.Errorf("%s() = %q, want suffix %q", c.name, c.value, c.suffix)
			continue
		}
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
