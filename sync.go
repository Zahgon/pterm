package pterm

import (
	"io"
	"sync"
)

var globalMu sync.RWMutex

func outputEnabled() bool { _ = "STUB: not implemented"; return false }

func rawOutput() bool { _ = "STUB: not implemented"; return false }

func printColorEnabled() bool { _ = "STUB: not implemented"; return false }

func printDebugMessages() bool { _ = "STUB: not implemented"; return false }

func getDefaultWriter() io.Writer { _ = "STUB: not implemented"; return *new(io.Writer) }

func GetDefaultOutput() io.Writer { _ = "STUB: not implemented"; return *new(io.Writer) }

var activeProgressBarsMu sync.RWMutex

func registerProgressBar(p *ProgressbarPrinter) { _ = "STUB: not implemented"; return }

func snapshotProgressBars() []*ProgressbarPrinter { _ = "STUB: not implemented"; return nil }

var activeSpinnersMu sync.RWMutex

func registerSpinner(s *SpinnerPrinter) { _ = "STUB: not implemented"; return }

func snapshotSpinners() []*SpinnerPrinter { _ = "STUB: not implemented"; return nil }
