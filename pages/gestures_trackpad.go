package pages

import (
	"fmt"
	"math"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// trackpadCard is the Gestures page's pad for the trackpad gestures bellui
// v1.7.0 delivers: a two-finger scroll moves the square and says where it
// stands in the gesture (ScrollEvent.Phase) and when the fingers lift
// (event.ScrollEnder); a pinch zooms it (event.Pinchable), from a trackpad,
// two fingers on a touchscreen, or Ctrl and the wheel; and a drag moves it,
// at a speed measured on DragEvent.Time.
func trackpadCard() *widget.Card {
	status := widget.NewLabel("Scroll, pinch or drag on the pad")
	status.SetWrapping(bellui.TextWrapWord)
	pad := newGesturePad(status.SetText)
	reset := widget.NewButton("Reset", pad.reset)
	card := widget.NewCard("Trackpad and Pinch", "Scroll phases, pinch, drag speed", container.NewVBox(
		note(trackpadHint()),
		pad, status, container.NewHBox(reset),
	))
	card.SetStyle(widget.CardStyleOutlined)
	return card
}

// trackpadHint says what to try on the pad: on a phone, fingers; elsewhere,
// a trackpad or the wheel, and which platforms report a scroll's phase.
func trackpadHint() string {
	if bellui.CurrentDevice().IsMobile() {
		return "Drag the square, pinch it with two fingers, or pan with two. A touchpad on an iPad or Android 14+ also reports when its fingers start, move and lift."
	}
	return "Scroll with two fingers, pinch, or hold Ctrl and turn the wheel. macOS and Wayland report when the fingers start, move and lift, and the coast after; a mouse wheel, Windows and X11 report no phase."
}

// Limits of the pad's zoom, and the square's side at 1×.
const (
	gesturePadMinZoom = 0.5
	gesturePadMaxZoom = 4
	gesturePadSquare  = 40
)

// gesturePad is a box with a square in it that scrolls, pinches and drags.
type gesturePad struct {
	widget.BaseWidget

	report func(string)

	offset geo.Position // the square's centre, from the pad's centre
	zoom   float32
	pinch  float32 // this pinch's scale so far, 1 between pinches

	lastMove time.Time // DragEvent.Time of the drag's previous move
	speed    float64   // dp per second, smoothed over the drag's moves
}

var (
	_ event.ScrollEnder = (*gesturePad)(nil)
	_ event.Pinchable   = (*gesturePad)(nil)
	_ event.Draggable   = (*gesturePad)(nil)
)

func newGesturePad(report func(string)) *gesturePad {
	p := &gesturePad{report: report, zoom: 1, pinch: 1}
	p.ExtendBaseWidget(p)
	return p
}

// Scrolled moves the square with the scroll and reports its phase.
func (p *gesturePad) Scrolled(e *event.ScrollEvent) {
	p.moveBy(e.Scrolled.DX, e.Scrolled.DY)
	switch e.Phase {
	case event.ScrollPhaseBegan:
		p.report("Scroll began: the fingers started moving")
	case event.ScrollPhaseChanged:
		p.report("Scrolling: the fingers are moving")
	case event.ScrollPhaseMomentum:
		p.report("Coasting: the fingers have lifted")
	default:
		if e.Source == event.ScrollSourceTouch {
			p.report("Two fingers panning")
		} else {
			p.report("Scrolled, with no phase: a mouse wheel, or a platform that reports none")
		}
	}
}

// ScrollEnded is told when the fingers of a touchpad scroll lift, before
// any coast.
func (p *gesturePad) ScrollEnded() { p.report("Fingers lifted: the scroll gesture ended") }

// Pinched zooms the square. Each event's Scale is relative to the one before.
func (p *gesturePad) Pinched(e *event.PinchEvent) {
	p.pinch *= e.Scale
	p.zoom = geo.Max(gesturePadMinZoom, geo.Min(gesturePadMaxZoom, p.zoom*e.Scale))
	p.moveBy(0, 0) // a bigger square has less room to move
	p.report(fmt.Sprintf("Pinching: %.2f× this pinch, zoom %.2f×", p.pinch, p.zoom))
}

// PinchEnded comes once, after the last step of a pinch.
func (p *gesturePad) PinchEnded() {
	p.report(fmt.Sprintf("Pinch ended at %.2f×, zoom %.2f×", p.pinch, p.zoom))
	p.pinch = 1
}

// Dragged moves the square with the pointer and reports its speed, measured
// on when the platform saw each move rather than when it was handled.
func (p *gesturePad) Dragged(e *event.DragEvent) {
	p.moveBy(e.Dragged.DX, e.Dragged.DY)
	if e.Time.IsZero() {
		p.report("Dragging (this move carries no time)")
		return
	}
	if !p.lastMove.IsZero() {
		if dt := e.Time.Sub(p.lastMove).Seconds(); dt > 0 {
			v := math.Hypot(float64(e.Dragged.DX), float64(e.Dragged.DY)) / dt
			if p.speed == 0 {
				p.speed = v
			} else {
				p.speed = (p.speed + v) / 2
			}
		}
	}
	p.lastMove = e.Time
	p.report(fmt.Sprintf("Dragging at %.0f dp/s", p.speed))
}

// DragEnd reports the speed the drag was let go at.
func (p *gesturePad) DragEnd() {
	if !p.lastMove.IsZero() {
		p.report(fmt.Sprintf("Let go at %.0f dp/s", p.speed))
	}
	p.lastMove, p.speed = time.Time{}, 0
}

// reset puts the square back in the middle at 1×.
func (p *gesturePad) reset() {
	p.offset, p.zoom, p.pinch = geo.Position{}, 1, 1
	p.Refresh()
	p.report("Scroll, pinch or drag on the pad")
}

// moveBy moves the square, keeping it inside the pad.
func (p *gesturePad) moveBy(dx, dy float32) {
	size := p.Size()
	side := gesturePadSquare * p.zoom
	maxX := geo.Max(0, (size.Width-side)/2)
	maxY := geo.Max(0, (size.Height-side)/2)
	p.offset.X = geo.Max(-maxX, geo.Min(maxX, p.offset.X+dx))
	p.offset.Y = geo.Max(-maxY, geo.Min(maxY, p.offset.Y+dy))
	p.Refresh()
}

func (p *gesturePad) CreateRenderer() core.WidgetRenderer {
	p.ExtendBaseWidget(p)
	r := &gesturePadRenderer{pad: p, bg: canvas.NewRectangle(nil), square: canvas.NewRectangle(nil)}
	r.bg.SetCornerRadius(12)
	r.Refresh()
	return r
}

type gesturePadRenderer struct {
	pad        *gesturePad
	bg, square *canvas.Rectangle
}

func (r *gesturePadRenderer) Layout(size geo.Size) {
	r.bg.Resize(size)
	side := gesturePadSquare * r.pad.zoom
	r.square.SetCornerRadius(side / 5)
	r.square.Resize(geo.NewSquareSize(side))
	r.square.Move(geo.NewPos(
		size.Width/2+r.pad.offset.X-side/2,
		size.Height/2+r.pad.offset.Y-side/2,
	))
}

// MinSize fits the square at its largest zoom: the pad's height on a phone
// as on a desktop.
func (r *gesturePadRenderer) MinSize() geo.Size {
	return geo.NewSize(200, gesturePadSquare*gesturePadMaxZoom)
}

func (r *gesturePadRenderer) Refresh() {
	v := bellui.CurrentApp().Settings().ThemeVariant()
	r.bg.SetFillColor(r.pad.Theme().Color(theme.ColorNameSurfaceContainerHighest, v))
	r.square.SetFillColor(r.pad.Theme().Color(theme.ColorNamePrimary, v))
	r.bg.Refresh()
	r.Layout(r.pad.Size())
	r.square.Refresh()
}

func (r *gesturePadRenderer) Objects() []core.CanvasObject {
	return []core.CanvasObject{r.bg, r.square}
}

func (r *gesturePadRenderer) Destroy() {}
