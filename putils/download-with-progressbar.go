package putils

import (
	"os"

	"github.com/pterm/pterm"
)

type progressbarWriter struct {
	pb *pterm.ProgressbarPrinter
}

func (w *progressbarWriter) Write(p []byte) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func DownloadFileWithProgressbar(progressbar *pterm.ProgressbarPrinter, outputPath, url string, mode os.FileMode) error {
	_ = "STUB: not implemented"
	return nil
}

//nolint:gosec // the URL is intentionally caller-provided

func DownloadFileWithDefaultProgressbar(title, outputPath, url string, mode os.FileMode) error {
	_ = "STUB: not implemented"
	return nil
}
