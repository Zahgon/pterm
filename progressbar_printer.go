package pterm

import (
	"io"
	"os"
	"sync"
	"time"

	"atomicgo.dev/schedule"
)

var ActiveProgressBarPrinters []*ProgressbarPrinter

var DefaultProgressbar = ProgressbarPrinter{
	Total:         100,
	BarCharacter:  "█",
	LastCharacter: "█",

	BarPartialCharacters:      []string{"▏", "▎", "▍", "▌", "▋", "▊", "▉"},
	BarFiller:                 "░",
	BarFillerStyle:            &ThemeDefault.ProgressbarFillerStyle,
	ElapsedTimeRoundingFactor: time.Second,
	BarStyle:                  &ThemeDefault.ProgressbarBarStyle,
	TitleStyle:                &ThemeDefault.ProgressbarTitleStyle,
	ShowTitle:                 true,
	ShowCount:                 true,
	ShowPercentage:            true,
	ShowElapsedTime:           true,
	MaxWidth:                  80,
	Writer:                    os.Stderr,
}

type ProgressbarPrinter struct {
	Title                     string
	Total                     int
	Current                   int
	BarCharacter              string
	LastCharacter             string
	ElapsedTimeRoundingFactor time.Duration

	BarFiller string

	BarFillerStyle *Style

	BarPartialCharacters []string

	MaxWidth int

	ShowElapsedTime bool
	ShowCount       bool
	ShowTitle       bool
	ShowPercentage  bool
	RemoveWhenDone  bool

	TitleStyle *Style
	BarStyle   *Style

	IsActive bool

	startedAt    time.Time
	rerenderTask *schedule.Task

	Writer io.Writer

	mu *sync.RWMutex
}

func (p *ProgressbarPrinter) lock() { _ = "STUB: not implemented"; return }

func (p *ProgressbarPrinter) unlock() { _ = "STUB: not implemented"; return }

func (p *ProgressbarPrinter) rlock() { _ = "STUB: not implemented"; return }

func (p *ProgressbarPrinter) runlock() { _ = "STUB: not implemented"; return }

func (p *ProgressbarPrinter) isActive() bool { _ = "STUB: not implemented"; return false }

func (p *ProgressbarPrinter) title() string { _ = "STUB: not implemented"; return "" }

func (p *ProgressbarPrinter) writer() io.Writer { _ = "STUB: not implemented"; return *new(io.Writer) }

func (p ProgressbarPrinter) WithTitle(name string) *ProgressbarPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p ProgressbarPrinter) WithMaxWidth(maxWidth int) *ProgressbarPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p ProgressbarPrinter) WithTotal(total int) *ProgressbarPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p ProgressbarPrinter) WithCurrent(current int) *ProgressbarPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p ProgressbarPrinter) WithBarCharacter(char string) *ProgressbarPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p ProgressbarPrinter) WithLastCharacter(char string) *ProgressbarPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p ProgressbarPrinter) WithElapsedTimeRoundingFactor(duration time.Duration) *ProgressbarPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p ProgressbarPrinter) WithShowElapsedTime(b ...bool) *ProgressbarPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p ProgressbarPrinter) WithShowCount(b ...bool) *ProgressbarPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p ProgressbarPrinter) WithShowTitle(b ...bool) *ProgressbarPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p ProgressbarPrinter) WithShowPercentage(b ...bool) *ProgressbarPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p ProgressbarPrinter) WithStartedAt(t time.Time) *ProgressbarPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p ProgressbarPrinter) WithTitleStyle(style *Style) *ProgressbarPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p ProgressbarPrinter) WithBarStyle(style *Style) *ProgressbarPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p ProgressbarPrinter) WithRemoveWhenDone(b ...bool) *ProgressbarPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p ProgressbarPrinter) WithBarFiller(char string) *ProgressbarPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p ProgressbarPrinter) WithBarFillerStyle(style *Style) *ProgressbarPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p ProgressbarPrinter) WithBarPartialCharacters(chars []string) *ProgressbarPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p ProgressbarPrinter) WithWriter(writer io.Writer) *ProgressbarPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p *ProgressbarPrinter) SetWriter(writer io.Writer) { _ = "STUB: not implemented"; return }

func (p *ProgressbarPrinter) SetStartedAt(t time.Time) { _ = "STUB: not implemented"; return }

func (p *ProgressbarPrinter) ResetTimer() { _ = "STUB: not implemented"; return }

func (p *ProgressbarPrinter) Increment() *ProgressbarPrinter { _ = "STUB: not implemented"; return nil }

func (p *ProgressbarPrinter) UpdateTitle(title string) *ProgressbarPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p *ProgressbarPrinter) updateProgress() *ProgressbarPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p *ProgressbarPrinter) renderAndWriter() (string, io.Writer) {
	_ = "STUB: not implemented"
	return "", *new(io.Writer)
}

func (p *ProgressbarPrinter) getStringLocked() string { _ = "STUB: not implemented"; return "" }

func (p *ProgressbarPrinter) lineWidthLocked() int { _ = "STUB: not implemented"; return 0 }

func (p *ProgressbarPrinter) decoratorsBeforeLocked() string { _ = "STUB: not implemented"; return "" }

func (p *ProgressbarPrinter) decoratorsAfterLocked() string { _ = "STUB: not implemented"; return "" }

func (p *ProgressbarPrinter) renderBar(width int) string { _ = "STUB: not implemented"; return "" }

func (p *ProgressbarPrinter) sprintFiller(filler string, n int) string {
	_ = "STUB: not implemented"
	return ""
}

func (p *ProgressbarPrinter) renderSmoothBar(ratio float64, width int, filler string) string {
	_ = "STUB: not implemented"
	return ""
}

func (p *ProgressbarPrinter) Add(count int) *ProgressbarPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p ProgressbarPrinter) Start(title ...any) (*ProgressbarPrinter, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (p *ProgressbarPrinter) Stop() (*ProgressbarPrinter, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (p *ProgressbarPrinter) GenericStart() (*LivePrinter, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (p *ProgressbarPrinter) GenericStop() (*LivePrinter, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (p *ProgressbarPrinter) GetElapsedTime() time.Duration {
	_ = "STUB: not implemented"
	return *new(time.Duration)
}

func (p *ProgressbarPrinter) parseElapsedTimeLocked() string { _ = "STUB: not implemented"; return "" }
