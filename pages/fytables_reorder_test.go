//go:build ignore

package pages

import (
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
	"github.com/belluikit/bellui/x/tables/v2"
)

// reorderTabParts finds the Reorder tab's grid, its "Moved" line and its
// switches.
func reorderTabParts(t *testing.T, tab core.CanvasObject) (*tables.DataGrid, *widget.Label, map[string]*widget.Check) {
	t.Helper()
	var grid *tables.DataGrid
	var moved *widget.Label
	checks := map[string]*widget.Check{}
	var walk func(core.CanvasObject)
	walk = func(o core.CanvasObject) {
		switch w := o.(type) {
		case *tables.DataGrid:
			grid = w
		case *widget.Label:
			if len(w.Text()) >= 6 && w.Text()[:6] == "Moved:" {
				moved = w
			}
		case *widget.Check:
			checks[w.Text] = w
		case *bellui.Container:
			for _, c := range w.Objects {
				walk(c)
			}
		}
	}
	walk(tab)
	if grid == nil || moved == nil || len(checks) != 3 {
		t.Fatalf("Reorder tab: grid %v, moved line %v, switches %v", grid != nil, moved != nil, len(checks))
	}
	return grid, moved, checks
}

// canMove reports whether display row row offers a screen reader's moves.
func canMove(g *tables.DataGrid, row int) bool {
	return len(g.AccessibleRowActions(row)) > 0
}

// The Reorder tab moves rows, reports each move, and stops moving them while
// they are sorted or grouped (bellui#1592).
func TestReorderTab(t *testing.T) {
	test.NewTempApp(t)
	grid, moved, checks := reorderTabParts(t, makeReorderTab())
	if moved.Text() != "Moved: nothing yet." {
		t.Fatalf("moved line before any move: %q", moved.Text())
	}

	grid.PerformAccessibleRowAction(1, "move-row-down")
	if want := "Moved: ID 2, from place 2 to place 3."; moved.Text() != want {
		t.Fatalf("after Move down on place 2: %q, want %q", moved.Text(), want)
	}
	// The data moved too: moving the same row back up names it again.
	grid.PerformAccessibleRowAction(2, "move-row-up")
	if want := "Moved: ID 2, from place 3 to place 2."; moved.Text() != want {
		t.Fatalf("after Move up on place 3: %q, want %q", moved.Text(), want)
	}

	for _, name := range []string{"Sort by Company", "Group by Sector"} {
		if !canMove(grid, 5) {
			t.Fatalf("before %s: rows cannot be moved", name)
		}
		checks[name].SetChecked(true)
		if canMove(grid, 5) {
			t.Errorf("%s on: rows can still be moved", name)
		}
		checks[name].SetChecked(false)
		if !canMove(grid, 5) {
			t.Errorf("%s off again: rows cannot be moved", name)
		}
	}

	gripHidden := func() bool {
		for _, c := range grid.API().GetGridState().Columns {
			if c.ColID == "grip" {
				return c.Hidden
			}
		}
		t.Fatal("no grip column")
		return false
	}
	if !checks["Grip column"].Checked() || gripHidden() {
		t.Error("the grip column starts hidden")
	}
	checks["Grip column"].SetChecked(false)
	if !gripHidden() {
		t.Error("the switch off leaves the grip column showing")
	}
	checks["Grip column"].SetChecked(true)
	if gripHidden() {
		t.Error("the switch on leaves the grip column hidden")
	}
}
