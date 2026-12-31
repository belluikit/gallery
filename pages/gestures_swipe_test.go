//go:build !android

package pages_test

import (
	"strings"
	"testing"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"

	"github.com/belluikit/gallery/pages"
)

// The swipe card follows a downward drag above the widgets below it (bellui
// v1.9.0 draws a card away from rest on a layer over the window), springs
// back and reports it, and doesn't move up at all.
func TestSwipeCardDown(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, nil)
	page := pages.GesturesPage(w)
	w.SetContent(page)
	w.Resize(geo.NewSize(phoneWidth, page.MinSize().Height))

	var card *widget.SwipeArea
	walk(page, func(o core.CanvasObject) {
		if a, ok := o.(*widget.SwipeArea); ok && a.Follow() {
			card = a
		}
	})
	if card == nil {
		t.Fatal("no swipe card")
	}
	label := func(prefix string) string {
		got := ""
		walk(page, func(o core.CanvasObject) {
			if l, ok := o.(*widget.Label); ok && strings.HasPrefix(l.Text(), prefix) {
				got = l.Text()
			}
		})
		return got
	}
	overlays := func() int { return len(w.Canvas().Overlays().List()) }

	card.Dragged(&event.DragEvent{Dragged: geo.NewDelta(0, -100)})
	if overlays() != 0 {
		t.Error("an upward drag moved the card off its rest")
	}
	card.DragEnd()

	card.Dragged(&event.DragEvent{Dragged: geo.NewDelta(0, 100)})
	if overlays() == 0 {
		t.Error("a downward drag didn't lift the card above the window")
	}
	card.DragEnd()
	if got := label("Card "); got != "Card 1: swiped down, and it sprang back" {
		t.Errorf("after a downward swipe: %q", got)
	}
	if overlays() != 0 {
		t.Error("the card stays lifted after springing back")
	}
}
