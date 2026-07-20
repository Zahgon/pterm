package pterm

var (
	_ TextPrinter = &BasicTextPrinter{}
	_ TextPrinter = BoxPrinter{}
	_ TextPrinter = CenterPrinter{}
	_ TextPrinter = &HeaderPrinter{}
	_ TextPrinter = &ParagraphPrinter{}
	_ TextPrinter = &PrefixPrinter{}
	_ TextPrinter = &SectionPrinter{}
	_ TextPrinter = FgDefault
	_ TextPrinter = RGB{}
	_ TextPrinter = RGBStyle{}

	_ RenderPrinter = BarChartPrinter{}
	_ RenderPrinter = BigTextPrinter{}
	_ RenderPrinter = BulletListPrinter{}
	_ RenderPrinter = HeatmapPrinter{}
	_ RenderPrinter = PanelPrinter{}
	_ RenderPrinter = TablePrinter{}
	_ RenderPrinter = TreePrinter{}

	_ LivePrinter = &AreaPrinter{}
	_ LivePrinter = &MultiPrinter{}
	_ LivePrinter = &ProgressbarPrinter{}
	_ LivePrinter = &SpinnerPrinter{}
)

func printOnError(p TextPrinter, a ...any) { _ = "STUB: not implemented"; return }

func printOnErrorf(p TextPrinter, format string, a ...any) { _ = "STUB: not implemented"; return }
