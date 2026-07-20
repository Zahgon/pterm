package pterm

import (
	"io"

	"atomicgo.dev/cursor"
)

var DefaultArea = AreaPrinter{}

type AreaPrinter struct {
	RemoveWhenDone bool
	Fullscreen     bool
	Center         bool

	content  string
	isActive bool
	writer   cursor.Writer

	area *cursor.Area
}

func (p *AreaPrinter) GetContent() string { _ = "STUB: not implemented"; return "" }

func (p AreaPrinter) WithRemoveWhenDone(b ...bool) *AreaPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p AreaPrinter) WithFullscreen(b ...bool) *AreaPrinter { _ = "STUB: not implemented"; return nil }

func (p AreaPrinter) WithCenter(b ...bool) *AreaPrinter { _ = "STUB: not implemented"; return nil }

func (p *AreaPrinter) SetWriter(writer io.Writer) { _ = "STUB: not implemented"; return }

func (p *AreaPrinter) newArea() cursor.Area { _ = "STUB: not implemented"; return *new(cursor.Area) }

func (p *AreaPrinter) Update(text ...any) { _ = "STUB: not implemented"; return }

func (p *AreaPrinter) Start(text ...any) (*AreaPrinter, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (p *AreaPrinter) Stop() error { _ = "STUB: not implemented"; return nil }

func (p *AreaPrinter) GenericStart() (*LivePrinter, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (p *AreaPrinter) GenericStop() (*LivePrinter, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (p *AreaPrinter) Clear() { _ = "STUB: not implemented"; return }
