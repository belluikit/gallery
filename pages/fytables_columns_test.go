//go:build ignore

package pages

import (
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
	"github.com/belluikit/bellui/x/tables/v2"
)

// The Columns tab's Name column takes the width the others leave, so it
// grows with the window (bellui#1659), and the Price alignment picker moves
// Price's header title (bellui#1670).
func TestColumnsTabFlexAndAlign(t *testing.T) {
	test.NewTempApp(t)
	tab := makeColumnsTab()
	var grid *tables.DataGrid
	var align *widget.Select
	var walk func(core.CanvasObject)
	walk = func(o core.CanvasObject) {
		switch w := o.(type) {
		case *tables.DataGrid:
			grid = w
		case *widget.Select:
			align = w
		case *bellui.Container:
			for _, c := range w.Objects {
				walk(c)
			}
		}
	}
	walk(tab)
	if grid == nil || align == nil {
		t.Fatalf("Columns tab: grid %v, alignment picker %v", grid != nil, align != nil)
	}

	w := test.NewTempWindow(t, tab)
	nameWidth := func(width float32) float32 {
		w.Resize(geo.NewSize(width, 600))
		return grid.ColumnWidths()[0] // the main band's first column
	}
	narrow, wide := nameWidth(900), nameWidth(1300)
	if narrow < 160 {
		t.Errorf("Name is %.0f wide in a 900 window, under its 160 minimum", narrow)
	}
	if wide-narrow < 300 {
		t.Errorf("Name grows from %.0f to %.0f when the window grows by 400: it does not flex", narrow, wide)
	}
	if small := nameWidth(500); small != 160 {
		t.Errorf("Name is %.0f wide in a 500 window, want its 160 minimum", small)
	}

	priceCol := -1
	for c := range grid.HeaderColumnCount() {
		if grid.ColumnHeader(c) == "Price" {
			priceCol = c
		}
	}
	if priceCol < 0 {
		t.Fatal("no Price column")
	}
	for _, c := range []struct {
		pick string
		want bellui.TextAlign
	}{
		{"Center", bellui.TextAlignCenter},
		{"End", bellui.TextAlignTrailing},
		{"Start", bellui.TextAlignLeading},
		{"Auto", bellui.TextAlignLeading},
	} {
		align.SetSelected(c.pick)
		if got := grid.ColumnHeaderAlign(priceCol); got != c.want {
			t.Errorf("Price alignment %s: header title at %v, want %v", c.pick, got, c.want)
		}
	}
}
