package pages

import (
	"strings"
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"

	"github.com/belluikit/bellui/x/charts/v2/chart"
	"github.com/belluikit/bellui/x/charts/v2/interact"
)

// walkChartTabs calls f for every object under o: through containers, and
// through every tab of an AppTabs, shown or not. It does not enter widgets.
func walkChartTabs(o core.CanvasObject, f func(core.CanvasObject)) {
	f(o)
	switch v := o.(type) {
	case *bellui.Container:
		for _, c := range v.Objects() {
			walkChartTabs(c, f)
		}
	case *container.AppTabs:
		for _, item := range v.Items() {
			walkChartTabs(item.Content, f)
		}
	}
}

// The drawing chart on the Trading tab goes back to Select after one
// drawing, keeps the tool while "Keep the tool after a drawing" is checked,
// and its status line says when a drawing was dragged somewhere else.
func TestChartsDrawingToolAndMove(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, nil)
	t.Cleanup(LeavePage)
	page := FychartsPage(w)
	w.SetContent(page)

	var draw *chart.Chart
	var keep *widget.Check
	var status *canvas.Text
	walkChartTabs(page, func(o core.CanvasObject) {
		switch v := o.(type) {
		case *chart.Chart:
			if opt := v.Option(); opt.Title != nil && opt.Title.Text == "Drawing Tools" {
				draw = v
			}
		case *widget.Check:
			if v.Text() == "Keep the tool after a drawing" {
				keep = v
			}
		case *canvas.Text:
			if strings.HasPrefix(v.Text(), "Tool: ") {
				status = v
			}
		}
	})
	if draw == nil || keep == nil || status == nil {
		t.Fatalf("drawing chart %v, keep check %v, status line %v", draw != nil, keep != nil, status != nil)
	}
	draw.Resize(geo.NewSize(600, 400))
	test.TempWidgetRenderer(t, draw).Refresh()
	tap := func(x, y float32) { draw.Tapped(&event.PointEvent{Position: geo.NewPos(x, y)}) }
	drag := func(x, y float32) {
		draw.Dragged(&event.DragEvent{PointEvent: event.PointEvent{Position: geo.NewPos(x, y)}})
	}

	draw.SetDrawingTool(interact.DrawingToolHLine)
	tap(300, 200)
	if n := len(draw.Drawings()); n != 1 {
		t.Fatalf("one tap with H-Line made %d drawings, want 1", n)
	}
	if got := draw.DrawingTool(); got != interact.DrawingToolNone {
		t.Errorf("after a drawing the tool is %s, want Select", got)
	}
	if !strings.HasPrefix(status.Text(), "Created: ") || !strings.HasSuffix(status.Text(), "back to Select") {
		t.Errorf("after a drawing the status says %q", status.Text())
	}

	// The new line is selected: dragging it moves it, and the status line
	// says so once the drag ends.
	for _, y := range []float32{200, 230, 260} {
		drag(300, y)
	}
	draw.DragEnd()
	if !strings.HasPrefix(status.Text(), "Moved: ") {
		t.Errorf("after dragging the line the status says %q", status.Text())
	}

	keep.SetChecked(true)
	draw.SetDrawingTool(interact.DrawingToolHLine)
	tap(300, 320)
	if n := len(draw.Drawings()); n != 2 {
		t.Fatalf("%d drawings after the second tap, want 2", n)
	}
	if got := draw.DrawingTool(); got != interact.DrawingToolHLine {
		t.Errorf("with the tool kept, after a drawing the tool is %s, want H-Line", got)
	}
}

// "Fit the Y axis to the zoom" turns RescaleY on and off on the chart the
// zoom slider drives; it starts on.
func TestChartsFitYToZoom(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, nil)
	t.Cleanup(LeavePage)
	page := FychartsPage(w)

	var dashed *chart.Chart
	var fit *widget.Check
	walkChartTabs(page, func(o core.CanvasObject) {
		switch v := o.(type) {
		case *chart.Chart:
			if opt := v.Option(); opt.Title != nil && opt.Title.Text == "Dashed Lines" {
				dashed = v
			}
		case *widget.Check:
			if v.Text() == "Fit the Y axis to the zoom" {
				fit = v
			}
		}
	})
	if dashed == nil || fit == nil {
		t.Fatalf("dashed chart %v, fit check %v", dashed != nil, fit != nil)
	}
	rescale := func() bool { return dashed.Option().DataZoom.RescaleY }
	if !fit.Checked() || !rescale() {
		t.Errorf("at first the check is %v and RescaleY %v, want both on", fit.Checked(), rescale())
	}
	fit.SetChecked(false)
	if rescale() {
		t.Error("unchecked, RescaleY is still on")
	}
	fit.SetChecked(true)
	if !rescale() {
		t.Error("checked again, RescaleY is off")
	}
}
