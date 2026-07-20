package pterm

import (
	"io"
	"os"
)

var defaultWriter io.Writer = os.Stdout

func SetDefaultOutput(w io.Writer) { _ = "STUB: not implemented"; return }

func Sprint(a ...any) string { _ = "STUB: not implemented"; return "" }

func Sprintf(format string, a ...any) string { _ = "STUB: not implemented"; return "" }

func Sprintfln(format string, a ...any) string { _ = "STUB: not implemented"; return "" }

func Sprintln(a ...any) string { _ = "STUB: not implemented"; return "" }

func Sprinto(a ...any) string { _ = "STUB: not implemented"; return "" }

func Print(a ...any) { _ = "STUB: not implemented"; return }

func Println(a ...any) { _ = "STUB: not implemented"; return }

func Printf(format string, a ...any) { _ = "STUB: not implemented"; return }

func Printfln(format string, a ...any) { _ = "STUB: not implemented"; return }

func PrintOnError(a ...any) { _ = "STUB: not implemented"; return }

func PrintOnErrorf(format string, a ...any) { _ = "STUB: not implemented"; return }

func Fprint(writer io.Writer, a ...any) { _ = "STUB: not implemented"; return }

func Fprintln(writer io.Writer, a ...any) { _ = "STUB: not implemented"; return }

func Printo(a ...any) { _ = "STUB: not implemented"; return }

func Fprinto(w io.Writer, a ...any) { _ = "STUB: not implemented"; return }

func RemoveColorFromString(a ...any) string { _ = "STUB: not implemented"; return "" }

func fClearLine(writer io.Writer) { _ = "STUB: not implemented"; return }

func sClearLine() string { _ = "STUB: not implemented"; return "" }
