package pages

import (
	"testing"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/container"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/test"
	"github.com/belluikit/bellui/widget"

	"github.com/belluikit/bellui/x/charts/chart"
)

// walkChartTabs calls f for every object under o: through containers, and
// through every tab of an AppTabs, shown or not. It does not enter widgets.
func walkChartTabs(o core.CanvasObject, f func(core.CanvasObject)) {
	f(o)
	switch v := o.(type) {
	case *bellui.Container:
		for _, c := range v.Objects {
			walkChartTabs(c, f)
		}
	case *container.AppTabs:
		for _, item := range v.Items {
			walkChartTabs(item.Content, f)
		}
	}
}

// "Fit the Y axis to the zoom" turns RescaleY on and off on the chart the
// zoom slider drives; it starts on.
func TestChartsFitYToZoom(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, nil)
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
			if v.Text == "Fit the Y axis to the zoom" {
				fit = v
			}
		}
	})
	if dashed == nil || fit == nil {
		t.Fatalf("dashed chart %v, fit check %v", dashed != nil, fit != nil)
	}
	rescale := func() bool { return dashed.Option().DataZoom.RescaleY }
	if !fit.Checked || !rescale() {
		t.Errorf("at first the check is %v and RescaleY %v, want both on", fit.Checked, rescale())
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
