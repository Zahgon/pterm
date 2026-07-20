package pterm

import (
	"io"
	"os"
	"sync"
)

type LogLevel int

func (l LogLevel) Style() Style { _ = "STUB: not implemented"; return *new(Style) }

func (l LogLevel) String() string { _ = "STUB: not implemented"; return "" }

const (
	LogLevelDisabled LogLevel = iota

	LogLevelTrace

	LogLevelDebug

	LogLevelInfo

	LogLevelWarn

	LogLevelError

	LogLevelFatal

	LogLevelPrint
)

type LogFormatter int

const (
	LogFormatterColorful LogFormatter = iota

	LogFormatterJSON
)

var DefaultLogger = Logger{
	Formatter:  LogFormatterColorful,
	Writer:     os.Stdout,
	Level:      LogLevelInfo,
	ShowTime:   true,
	TimeFormat: "2006-01-02 15:04:05",
	MaxWidth:   80,
	KeyStyles: map[string]Style{
		"error":  *NewStyle(FgRed, Bold),
		"err":    *NewStyle(FgRed, Bold),
		"caller": *NewStyle(FgGray, Bold),
	},
}

var loggerMutex sync.Mutex

type Logger struct {
	Formatter LogFormatter

	Writer io.Writer

	Level LogLevel

	ShowCaller bool

	CallerOffset int

	ShowTime bool

	TimeFormat string

	KeyStyles map[string]Style

	MaxWidth int
}

func (l Logger) WithFormatter(formatter LogFormatter) *Logger {
	_ = "STUB: not implemented"
	return nil
}

func (l Logger) WithWriter(writer io.Writer) *Logger { _ = "STUB: not implemented"; return nil }

func (l Logger) WithLevel(level LogLevel) *Logger { _ = "STUB: not implemented"; return nil }

func (l Logger) WithCaller(b ...bool) *Logger { _ = "STUB: not implemented"; return nil }

func (l Logger) WithCallerOffset(offset int) *Logger { _ = "STUB: not implemented"; return nil }

func (l Logger) WithTime(b ...bool) *Logger { _ = "STUB: not implemented"; return nil }

func (l Logger) WithTimeFormat(format string) *Logger { _ = "STUB: not implemented"; return nil }

func (l Logger) WithKeyStyles(styles map[string]Style) *Logger {
	_ = "STUB: not implemented"
	return nil
}

func (l Logger) WithMaxWidth(width int) *Logger { _ = "STUB: not implemented"; return nil }

func (l Logger) AppendKeyStyles(styles map[string]Style) *Logger {
	_ = "STUB: not implemented"
	return nil
}

func (l Logger) AppendKeyStyle(key string, style Style) *Logger {
	_ = "STUB: not implemented"
	return nil
}

func (l Logger) CanPrint(level LogLevel) bool { _ = "STUB: not implemented"; return false }

func (l Logger) Args(args ...any) []LoggerArgument { _ = "STUB: not implemented"; return nil }

func (l Logger) ArgsFromMap(m map[string]any) []LoggerArgument {
	_ = "STUB: not implemented"
	return nil
}

func (l Logger) sanitizeArgs(args []any) []any { _ = "STUB: not implemented"; return nil }

func (l Logger) getCallerInfo() (path string, line int) { _ = "STUB: not implemented"; return "", 0 }

func (l Logger) combineArgs(args ...[]LoggerArgument) []LoggerArgument {
	_ = "STUB: not implemented"
	return nil
}

func (l Logger) print(level LogLevel, msg string, args []LoggerArgument) {
	_ = "STUB: not implemented"
	return
}

const loggerLevelWidth = 5

const loggerMinContentWidth = 16

func (l Logger) lineWidth() int { _ = "STUB: not implemented"; return 0 }

func (l Logger) quoteValue(value string) string { _ = "STUB: not implemented"; return "" }

func (l Logger) renderColorful(level LogLevel, msg string, args []LoggerArgument) string {
	_ = "STUB: not implemented"
	return ""
}

func (l Logger) renderBlock(prefix, msg string, keys, values []string, width int) string {
	_ = "STUB: not implemented"
	return ""
}

func (l Logger) renderJSON(level LogLevel, msg string, args []LoggerArgument) string {
	_ = "STUB: not implemented"
	return ""
}

func (l Logger) argsToMap(args []LoggerArgument) map[string]any {
	_ = "STUB: not implemented"
	return nil
}

func (l Logger) Trace(msg string, args ...[]LoggerArgument) { _ = "STUB: not implemented"; return }

func (l Logger) Debug(msg string, args ...[]LoggerArgument) { _ = "STUB: not implemented"; return }

func (l Logger) Info(msg string, args ...[]LoggerArgument) { _ = "STUB: not implemented"; return }

func (l Logger) Warn(msg string, args ...[]LoggerArgument) { _ = "STUB: not implemented"; return }

func (l Logger) Error(msg string, args ...[]LoggerArgument) { _ = "STUB: not implemented"; return }

func (l Logger) Fatal(msg string, args ...[]LoggerArgument) { _ = "STUB: not implemented"; return }

func (l Logger) Print(msg string, args ...[]LoggerArgument) { _ = "STUB: not implemented"; return }

type LoggerArgument struct {
	Key string

	Value any
}
