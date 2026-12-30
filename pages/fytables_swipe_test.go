//go:build ignore

package pages

import (
	"strings"
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
	"github.com/belluikit/bellui/x/tables/v2"
)

// swipeTabParts finds the Swipe tab's grid, its "Last action" line and its
// Restore button.
func swipeTabParts(t *testing.T, tab core.CanvasObject) (*tables.DataGrid, *widget.Label, *widget.Button) {
	t.Helper()
	var grid *tables.DataGrid
	var status *widget.Label
	var restore *widget.Button
	var walk func(core.CanvasObject)
	walk = func(o core.CanvasObject) {
		switch w := o.(type) {
		case *tables.DataGrid:
			grid = w
		case *widget.Label:
			if strings.HasPrefix(w.Text(), "Last action:") {
				status = w
			}
		case *widget.Button:
			if w.Text() == "Restore inbox" {
				restore = w
			}
		case *bellui.Container:
			for _, c := range w.Objects {
				walk(c)
			}
		}
	}
	walk(tab)
	if grid == nil || status == nil || restore == nil {
		t.Fatalf("Swipe tab: grid %v, status line %v, Restore button %v", grid != nil, status != nil, restore != nil)
	}
	return grid, status, restore
}

// rowActions is the labels of display row row's swipe actions, as a screen
// reader and the context menu offer them, and their names.
func rowActions(g *tables.DataGrid, row int) (labels []string, names map[string]string) {
	names = map[string]string{}
	for _, a := range g.AccessibleRowActions(row) {
		labels = append(labels, a.Description)
		names[a.Description] = a.Name
	}
	return labels, names
}

// The Swipe tab's rows offer Reply, Delete and Mark read (or Mark unread),
// each does what it says and reports it, and Restore brings the inbox back
// (bellui#1483).
func TestSwipeTab(t *testing.T) {
	test.NewTempApp(t)
	grid, status, restore := swipeTabParts(t, makeSwipeTab())
	rows := func() int { return grid.RowCount() }
	start := rows()
	if start != 30 {
		t.Fatalf("the inbox shows %d rows, want 30", start)
	}

	labels, names := rowActions(grid, 0)
	if got := strings.Join(labels, ", "); got != "Reply, Delete, Mark read" {
		t.Fatalf("row 1 (unread) offers %q", got)
	}
	if n := len(grid.RowSwipeMenuItems(0)); n != 3 {
		t.Errorf("row 1's context menu lists %d actions, want 3", n)
	}

	grid.PerformAccessibleRowAction(0, names["Reply"])
	if want := "Last action: reply to Ana Costa."; status.Text() != want {
		t.Errorf("after Reply: %q, want %q", status.Text(), want)
	}

	grid.PerformAccessibleRowAction(0, names["Mark read"])
	if labels, _ := rowActions(grid, 0); strings.Join(labels, ", ") != "Reply, Delete, Mark unread" {
		t.Errorf("after Mark read, row 1 offers %q", strings.Join(labels, ", "))
	}
	_, names = rowActions(grid, 0)
	grid.PerformAccessibleRowAction(0, names["Mark unread"])
	if labels, _ := rowActions(grid, 0); labels[2] != "Mark read" {
		t.Errorf("after Mark unread, row 1 offers %q", labels[2])
	}

	grid.PerformAccessibleRowAction(0, names["Delete"])
	if rows() != start-1 {
		t.Fatalf("after Delete the inbox shows %d rows, want %d", rows(), start-1)
	}
	if want := `Last action: deleted "Lunch on Friday?".`; status.Text() != want {
		t.Errorf("after Delete: %q, want %q", status.Text(), want)
	}

	test.Tap(restore)
	if rows() != start {
		t.Errorf("after Restore the inbox shows %d rows, want %d", rows(), start)
	}
}
