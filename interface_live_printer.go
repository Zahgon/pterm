package pterm

import "io"

type LivePrinter interface {
	GenericStart() (*LivePrinter, error)

	GenericStop() (*LivePrinter, error)

	SetWriter(writer io.Writer)
}
