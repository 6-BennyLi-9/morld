package utils

import (
	"fmt"
	"time"
)

type LogMessage string

func Stamp(x rune) string {
	return time.Now().UTC().String() + fmt.Sprintf(" [%c] ", x)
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
