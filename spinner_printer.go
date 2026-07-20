package pterm

import (
	"io"
	"os"
	"sync"
	"time"
)

var activeSpinnerPrinters []*SpinnerPrinter

var DefaultSpinner = SpinnerPrinter{
	Sequence:            []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"},
	Style:               &ThemeDefault.SpinnerStyle,
	Delay:               time.Millisecond * 100,
	ShowTimer:           true,
	TimerRoundingFactor: time.Second,
	TimerStyle:          &ThemeDefault.TimerStyle,
	MessageStyle:        &ThemeDefault.SpinnerTextStyle,
	InfoPrinter:         &Info,
	SuccessPrinter:      &Success,
	FailPrinter:         &Error,
	WarningPrinter:      &Warning,
	Writer:              os.Stderr,
}

type SpinnerPrinter struct {
	Text                string
	Sequence            []string
	Style               *Style
	Delay               time.Duration
	MessageStyle        *Style
	InfoPrinter         TextPrinter
	SuccessPrinter      TextPrinter
	FailPrinter         TextPrinter
	WarningPrinter      TextPrinter
	RemoveWhenDone      bool
	ShowTimer           bool
	TimerRoundingFactor time.Duration
	TimerStyle          *Style

	IsActive bool

	startedAt       time.Time
	currentSequence string

	Writer io.Writer

	mu *sync.RWMutex

	wg *sync.WaitGroup

	stopCh   chan struct{}
	stopOnce *sync.Once
}

func (s *SpinnerPrinter) lock() { _ = "STUB: not implemented"; return }

func (s *SpinnerPrinter) unlock() { _ = "STUB: not implemented"; return }

func (s *SpinnerPrinter) rlock() { _ = "STUB: not implemented"; return }

func (s *SpinnerPrinter) runlock() { _ = "STUB: not implemented"; return }

func (s *SpinnerPrinter) isActive() bool { _ = "STUB: not implemented"; return false }

func (s *SpinnerPrinter) writer() io.Writer { _ = "STUB: not implemented"; return *new(io.Writer) }

func (s SpinnerPrinter) WithText(text string) *SpinnerPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (s SpinnerPrinter) WithSequence(sequence ...string) *SpinnerPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (s SpinnerPrinter) WithStyle(style *Style) *SpinnerPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (s SpinnerPrinter) WithDelay(delay time.Duration) *SpinnerPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (s SpinnerPrinter) WithMessageStyle(style *Style) *SpinnerPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (s SpinnerPrinter) WithRemoveWhenDone(b ...bool) *SpinnerPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (s SpinnerPrinter) WithShowTimer(b ...bool) *SpinnerPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (s SpinnerPrinter) WithStartedAt(t time.Time) *SpinnerPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (s SpinnerPrinter) WithTimerRoundingFactor(factor time.Duration) *SpinnerPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (s SpinnerPrinter) WithTimerStyle(style *Style) *SpinnerPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (s SpinnerPrinter) WithWriter(writer io.Writer) *SpinnerPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (s *SpinnerPrinter) SetWriter(writer io.Writer) { _ = "STUB: not implemented"; return }

func (s *SpinnerPrinter) ResetTimer() { _ = "STUB: not implemented"; return }

func (s *SpinnerPrinter) SetStartedAt(t time.Time) { _ = "STUB: not implemented"; return }

func (s *SpinnerPrinter) UpdateText(text string) { _ = "STUB: not implemented"; return }

func (s SpinnerPrinter) Start(text ...any) (*SpinnerPrinter, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *SpinnerPrinter) sleepOrStop(d time.Duration) bool { _ = "STUB: not implemented"; return false }

func (s *SpinnerPrinter) runAnimation() { _ = "STUB: not implemented"; return }

func (s *SpinnerPrinter) Stop() error { _ = "STUB: not implemented"; return nil }

func (s *SpinnerPrinter) GenericStart() (*LivePrinter, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *SpinnerPrinter) GenericStop() (*LivePrinter, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *SpinnerPrinter) Info(message ...any) { _ = "STUB: not implemented"; return }

func (s *SpinnerPrinter) Success(message ...any) { _ = "STUB: not implemented"; return }

func (s *SpinnerPrinter) Fail(message ...any) { _ = "STUB: not implemented"; return }

func (s *SpinnerPrinter) Warning(message ...any) { _ = "STUB: not implemented"; return }
