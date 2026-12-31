//go:build !android

package pages_test

import (
	"strings"
	"testing"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"

	"github.com/belluikit/gallery/pages"
)

// The Gestures page's trackpad pad reports a scroll's phase and the fingers
// lifting, a pinch's scale, and a drag's speed from DragEvent.Time (bellui
// v1.7.0).
func TestTrackpadPad(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, nil)
	page := pages.GesturesPage(w)
	w.SetContent(page)
	w.Resize(geo.NewSize(phoneWidth, page.MinSize().Height))

	var pad core.CanvasObject
	var status *widget.Label
	walk(page, func(o core.CanvasObject) {
		if _, ok := o.(event.Pinchable); ok {
			pad = o
		}
		if l, ok := o.(*widget.Label); ok && strings.HasPrefix(l.Text(), "Scroll, pinch or drag") {
			status = l
		}
	})
	if pad == nil || status == nil {
		t.Fatalf("pad %v, status %v", pad != nil, status != nil)
	}
	ender, ok := pad.(event.ScrollEnder)
	if !ok {
		t.Fatal("the pad is not a ScrollEnder")
	}
	pincher := pad.(event.Pinchable)
	dragger, ok := pad.(event.Draggable)
	if !ok {
		t.Fatal("the pad is not Draggable")
	}
	says := func(what, want string) {
		t.Helper()
		if status.Text() != want {
			t.Errorf("after %s the pad says %q, want %q", what, status.Text(), want)
		}
	}

	// A wheel scroll reaches the pad through the canvas, with no phase.
	middle := bellui.CurrentApp().Driver().AbsolutePositionForObject(pad).
		Add(geo.NewPos(pad.Size().Width/2, pad.Size().Height/2))
	test.Scroll(w.Canvas(), middle, 0, 10)
	says("a wheel scroll", "Scrolled, with no phase: a mouse wheel, or a platform that reports none")

	// A trackpad gesture: began, moving, lifted, coasting.
	scroll := func(p event.ScrollPhase) {
		ender.Scrolled(&event.ScrollEvent{Scrolled: geo.NewDelta(0, 5), Source: event.ScrollSourceTouchpad, Phase: p})
	}
	scroll(event.ScrollPhaseBegan)
	says("a began scroll", "Scroll began: the fingers started moving")
	scroll(event.ScrollPhaseChanged)
	says("a changed scroll", "Scrolling: the fingers are moving")
	ender.ScrollEnded()
	says("the fingers lifted", "Fingers lifted: the scroll gesture ended")
	scroll(event.ScrollPhaseMomentum)
	says("a momentum scroll", "Coasting: the fingers have lifted")

	// A pinch multiplies its steps, and the zoom stops at 4×.
	pincher.Pinched(&event.PinchEvent{Scale: 1.5})
	pincher.Pinched(&event.PinchEvent{Scale: 2})
	says("a pinch", "Pinching: 3.00× this pinch, zoom 3.00×")
	pincher.PinchEnded()
	says("the pinch ended", "Pinch ended at 3.00×, zoom 3.00×")
	pincher.Pinched(&event.PinchEvent{Scale: 2})
	says("a pinch past the limit", "Pinching: 2.00× this pinch, zoom 4.00×")
	pincher.PinchEnded()

	// A drag's speed comes from the moves' times: 5 dp in 10 ms.
	t0 := time.Now()
	dragger.Dragged(&event.DragEvent{Dragged: geo.NewDelta(5, 0), Time: t0})
	dragger.Dragged(&event.DragEvent{Dragged: geo.NewDelta(5, 0), Time: t0.Add(10 * time.Millisecond)})
	says("two timed moves", "Dragging at 500 dp/s")
	dragger.DragEnd()
	says("the drag ended", "Let go at 500 dp/s")
	dragger.Dragged(&event.DragEvent{Dragged: geo.NewDelta(5, 0)})
	says("a move with no time", "Dragging (this move carries no time)")
	dragger.DragEnd()
}
