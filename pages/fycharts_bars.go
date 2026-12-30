package pages

import (
	"image/color"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"

	"github.com/belluikit/bellui/x/charts/v2/axis"
	"github.com/belluikit/bellui/x/charts/v2/chart"
	"github.com/belluikit/bellui/x/charts/v2/component"
	"github.com/belluikit/bellui/x/charts/v2/series"
)

// The Charts page's Bars tab: bar series side by side, horizontal bars, and
// bars coloured by a VisualMap and stepped through by a timeline.

// barsLegend and barsTooltip are the legend and tooltip the bar charts share:
// the axis tooltip lists every bar of the category under the pointer.
var (
	barsLegend  = &component.LegendConfig{Position: component.LegendBottom}
	barsTooltip = &component.TooltipConfig{Trigger: component.TooltipTriggerAxis, Crosshair: component.CrosshairNone}
)

// groupedBarChart shows three bar series side by side in each category. The
// last series is a quarter short, and its bars are as wide as the others'.
func groupedBarChart() *chart.Chart {
	return chart.New(chart.Option{
		Title:     &chart.Title{Text: "Grouped Bars", SubText: "Side by side · BarGap · 2026 has 3 quarters"},
		Legend:    barsLegend,
		Tooltip:   barsTooltip,
		Animation: true,
		XAxis:     []axis.Config{{Type: axis.TypeCategory, Data: []string{"Q1", "Q2", "Q3", "Q4"}}},
		YAxis:     []axis.Config{{Type: axis.TypeValue, SplitCount: 5}},
		Series: []series.Series{
			// No Stack, so the series stand side by side.
			&series.BarSeries{SeriesName: "2024", Data: []float64{320, 410, 380, 450}, CornerRadius: 3},
			&series.BarSeries{SeriesName: "2025", Data: []float64{360, 440, 420, 510}, CornerRadius: 3},
			&series.BarSeries{
				SeriesName:   "2026",
				Data:         []float64{400, 470, 455}, // no Q4 yet
				CornerRadius: 3,
				BarGap:       0.2, // a fifth of a bar between the bars of a quarter
			},
		},
	})
}

// horizontalBarChart puts the categories on the Y axis: the bars lie along the
// X axis, and a line series on the same axes follows them.
func horizontalBarChart() *chart.Chart {
	return chart.New(chart.Option{
		Title:     &chart.Title{Text: "Horizontal Bars", SubText: "Category Y axis · bars + line"},
		Legend:    barsLegend,
		Tooltip:   barsTooltip,
		Animation: true,
		Grid:      &chart.Grid{Left: 70, Right: 20, Top: 50, Bottom: 40},
		XAxis:     []axis.Config{{Type: axis.TypeValue, SplitCount: 5}},
		YAxis: []axis.Config{{
			Type: axis.TypeCategory,
			Data: []string{"Linux", "Windows", "macOS", "Android", "iOS"}, // the first at the bottom
		}},
		Series: []series.Series{
			&series.BarSeries{SeriesName: "This month", Data: []float64{12, 31, 24, 45, 38}, CornerRadius: 4},
			&series.LineSeries{SeriesName: "Last month", Data: []float64{10, 34, 21, 40, 39}, Symbol: series.SymbolCircle},
		},
	})
}

// The errors per service, one row a month, that the timeline steps through.
var (
	errorMonths   = []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun"}
	errorServices = []string{"auth", "search", "billing", "media", "mail"}
	errorCounts   = [][]float64{
		{4, 12, 38, 21, 8},
		{6, 15, 31, 25, 7},
		{3, 22, 24, 30, 9},
		{5, 28, 17, 36, 12},
		{9, 19, 11, 27, 18},
		{7, 10, 6, 18, 26},
	}
)

// errorsOption is the errors chart at month i. The VisualMap colours each bar
// by its value, so a bar darkens as it grows from one month to the next.
func errorsOption(i int) chart.Option {
	zero, top := 0.0, 40.0
	return chart.Option{
		Title:     &chart.Title{Text: "Errors by service, " + errorMonths[i], SubText: "VisualMap colours · Timeline"},
		Tooltip:   &component.TooltipConfig{Trigger: component.TooltipTriggerItem, Crosshair: component.CrosshairNone},
		Animation: true, // SetOption morphs from the month before
		XAxis:     []axis.Config{{Type: axis.TypeCategory, Data: errorServices}},
		YAxis:     []axis.Config{{Type: axis.TypeValue, SplitCount: 4, Min: &zero, Max: &top}},
		Series: []series.Series{
			&series.BarSeries{SeriesName: "Errors", Data: errorCounts[i], CornerRadius: 4},
		},
		VisualMap: []component.VisualMapConfig{{
			Min: 0, Max: 40,
			InRange: component.VisualMapRange{Colors: []color.Color{
				color.NRGBA{R: 255, G: 224, B: 178, A: 255}, // few errors
				color.NRGBA{R: 230, G: 81, B: 0, A: 255},    // many
			}},
			SeriesIndex: -1, // every series; 0 would be only the first
		}},
	}
}

// timelineChart is the errors chart with timeline controls under it. The
// timeline plays by itself when the controls are first on screen.
func timelineChart() core.CanvasObject {
	c := chart.New(errorsOption(0))
	tl := component.NewTimelineState(len(errorMonths),
		component.TimelineConfig{Interval: 1500 * time.Millisecond, Loop: true, AutoPlay: true},
		func(i int) { c.SetOption(errorsOption(i)) })
	controls := component.NewTimelineControls(tl, errorMonths...)
	return container.NewBorder(nil, controls, nil, nil, phoneChart(c))
}

// phoneChart gives a chart that shares its card with controls the height every
// chart has on a phone, so the controls go below it instead of into it.
func phoneChart(c *chart.Chart) core.CanvasObject {
	if bellui.CurrentDevice().IsMobile() {
		return pageMinSize(0, phoneChartHeight, c)
	}
	return c
}
