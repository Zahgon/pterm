package pterm

import (
	"bytes"
	"io"
	"os"
	"sync"
	"time"

	"atomicgo.dev/schedule"
)

var DefaultMultiPrinter = MultiPrinter{
	printers:    []LivePrinter{},
	Writer:      os.Stdout,
	UpdateDelay: time.Millisecond * 200,

	buffers: []*multiPrinterBuffer{},
	area:    DefaultArea,
}

type multiPrinterBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *multiPrinterBuffer) Write(p []byte) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (b *multiPrinterBuffer) String() string { _ = "STUB: not implemented"; return "" }

type MultiPrinter struct {
	IsActive    bool
	Writer      io.Writer
	UpdateDelay time.Duration

	printers []LivePrinter
	buffers  []*multiPrinterBuffer
	area     AreaPrinter

	updateTask *schedule.Task

	mu *sync.Mutex
}

func (p *MultiPrinter) lock() { _ = "STUB: not implemented"; return }

func (p *MultiPrinter) unlock() { _ = "STUB: not implemented"; return }

func (p *MultiPrinter) SetWriter(writer io.Writer) { _ = "STUB: not implemented"; return }

func (p MultiPrinter) WithWriter(writer io.Writer) *MultiPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p MultiPrinter) WithUpdateDelay(delay time.Duration) *MultiPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p *MultiPrinter) NewWriter() io.Writer { _ = "STUB: not implemented"; return *new(io.Writer) }

func (p *MultiPrinter) getStringLocked() string { _ = "STUB: not implemented"; return "" }

func (p *MultiPrinter) Start() (*MultiPrinter, error) { _ = "STUB: not implemented"; return nil, nil }

func (p *MultiPrinter) Stop() (*MultiPrinter, error) { _ = "STUB: not implemented"; return nil, nil }

func (p MultiPrinter) GenericStart() (*LivePrinter, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (p MultiPrinter) GenericStop() (*LivePrinter, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
