package pterm

type RenderPrinter interface {
	Render() error

	Srender() (string, error)
}
