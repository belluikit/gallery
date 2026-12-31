package pages

import (
	"fmt"
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"

	"github.com/belluikit/bellui/x/charts/v2/chart"
)

// TestChartLegendsClearAxisLabels: no chart on the Charts page draws its
// legend over its X axis's tick labels (#72). x/charts keeps a bottom X
// axis's tick labels within Grid.Bottom and puts the legend below that, so a
// chart with a legend needs a Grid.Bottom the labels fit in. The price pane
// of the Trading tab had 10, and its legend covered "9:30".
//
// It runs at a desktop window's size and at a phone's; with -tags mobile the
// page also lays itself out as on a phone.
func TestChartLegendsClearAxisLabels(t *testing.T) {
	for _, size := range []geo.Size{geo.NewSize(1124, 650), geo.NewSize(411, 923)} {
		t.Run(fmtSize(size), func(t *testing.T) { chartLegendsClearAxisLabels(t, size) })
	}
}

func fmtSize(s geo.Size) string { return fmt.Sprintf("%gx%g", s.Width, s.Height) }

func chartLegendsClearAxisLabels(t *testing.T, size geo.Size) {
	test.NewTempApp(t)
	test.ApplyTheme(t, theme.DefaultTheme())
	w := test.NewWindow(nil)
	t.Cleanup(w.Close)
	w.Resize(size)
	t.Cleanup(LeavePage)
	page := FychartsPage(w)
	w.SetContent(container.NewScroll(container.NewPadded(page)))
	var tabs *container.AppTabs
	walkCharts(page, func(o core.CanvasObject) {
		if v, ok := o.(*container.AppTabs); ok {
			tabs = v
		}
	})
	if tabs == nil {
		t.Fatal("no tabs on the Charts page")
	}
	checked := 0
	for _, it := range tabs.Items() {
		tabs.Select(it)
		test.Frame(w.Canvas())
		walkCharts(it.Content, func(o core.CanvasObject) {
			var charts []*chart.Chart
			switch v := o.(type) {
			case *chart.Chart:
				charts = append(charts, v)
			case *chart.ChartGroup:
				for _, p := range v.Panes() {
					charts = append(charts, p.Chart)
				}
			}
			for _, c := range charts {
				if legendOverAxis(t, it.Text, c) {
					checked++
				}
			}
		})
	}
	// A positive marker: the check found charts that have both a legend and
	// X axis labels, rather than passing on finding none.
	if checked < 4 {
		t.Fatalf("checked %d charts with a legend and X axis labels; the check is not finding them", checked)
	}
}

// legendOverAxis reports an overlap between c's legend labels and its X axis
// tick labels as an error, and returns whether c had both to check.
func legendOverAxis(t *testing.T, tab string, c *chart.Chart) bool {
	t.Helper()
	opt := c.Option()
	if len(opt.XAxis) == 0 || len(opt.XAxis[0].Data) == 0 {
		return false
	}
	ticks := map[string]bool{}
	for _, d := range opt.XAxis[0].Data {
		ticks[d] = true
	}
	names := map[string]bool{}
	for _, s := range opt.Series {
		names[s.Name()] = true
	}
	var legend, axisLabels []*canvas.Text
	var walk func(o core.CanvasObject)
	walk = func(o core.CanvasObject) {
		switch v := o.(type) {
		case *canvas.Text:
			if names[v.Text()] {
				legend = append(legend, v)
			} else if ticks[v.Text()] {
				axisLabels = append(axisLabels, v)
			}
		case *bellui.Container:
			for _, k := range v.Objects() {
				walk(k)
			}
		}
	}
	for _, o := range test.TempWidgetRenderer(t, c).Objects() {
		walk(o)
	}
	if len(legend) == 0 || len(axisLabels) == 0 {
		return false
	}
	title := ""
	if opt.Title != nil {
		title = opt.Title.Text
	}
	for _, l := range legend {
		for _, a := range axisLabels {
			if overlap(l, a) {
				t.Errorf("%s, %q: legend label %q at %v overlaps axis label %q at %v",
					tab, title, l.Text(), l.Position(), a.Text(), a.Position())
			}
		}
	}
	return true
}

func overlap(a, b *canvas.Text) bool {
	ap, as := a.Position(), a.MinSize()
	bp, bs := b.Position(), b.MinSize()
	return ap.X < bp.X+bs.Width && bp.X < ap.X+as.Width &&
		ap.Y < bp.Y+bs.Height && bp.Y < ap.Y+as.Height
}
