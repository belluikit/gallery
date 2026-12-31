package pages

import (
	"fmt"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// GesturesPage shows SwipeArea (a card swiped away, and a plain swipe
// detector), trackpad scroll phases, pinch and drag speed (bellui v1.7.0),
// ContextMenu and FABMenu (gallery#38), and the MD3 pressed state on a widget
// of the gallery's own, built on PressTarget (gallery#49).
func GesturesPage(w bellui.Window) core.CanvasObject {
	// --- Swipe card ---
	cardNo := 1
	makeCard := func() core.CanvasObject {
		c := widget.NewCard(fmt.Sprintf("Card %d", cardNo), "Swipe me", widget.NewLabel("Left or right throws me off."))
		return c
	}
	cardStatus := widget.NewLabel("Not swiped yet")
	swipeCard := widget.NewSwipeArea(makeCard(), nil)
	swipeCard.SetFollow(true)
	// Down follows the finger over the widgets below the card, which since
	// bellui v1.9.0 no longer cover it.
	swipeCard.SetDirections(map[widget.SwipeDirection]widget.SwipeCardMode{
		widget.SwipeDown: widget.SwipeStay,   // springs back, still reported
		widget.SwipeUp:   widget.SwipeIgnore, // does not move at all
	})
	swipeCard.SetOnSwiped(func(d widget.SwipeDirection) {
		if d == widget.SwipeDown {
			cardStatus.SetText(fmt.Sprintf("Card %d: swiped down, and it sprang back", cardNo))
			return
		}
		cardStatus.SetText(fmt.Sprintf("Card %d: thrown %s", cardNo, d))
		cardNo++
		swipeCard.SetContent(makeCard())
	})

	// --- Plain swipe detector ---
	areaStatus := widget.NewLabel("Swipe across the box")
	plainBox := swipeHint("Swipe here, any way")
	plain := widget.NewSwipeArea(plainBox, func(d widget.SwipeDirection) { areaStatus.SetText("Swiped " + string(d)) })

	swipeCardBox := container.NewGridWrap(geo.NewSize(300, 150), swipeCard)
	plainBoxRow := container.NewGridWrap(geo.NewSize(300, 80), plain)
	swipeSection := widget.NewCard("Swipe Area", "Swipes, with a finger or the mouse", container.NewVBox(
		note("A card that follows the drag. Down carries it over what's below, then springs it back and is only reported; up does nothing."),
		swipeCardBox, cardStatus,
		widget.NewSeparator(),
		note("Without Follow the area stays put and only reports the swipe."),
		plainBoxRow, areaStatus,
	))
	swipeSection.SetStyle(widget.CardStyleOutlined)

	// --- Context menu ---
	menuStatus := widget.NewLabel("Nothing chosen")
	choose := func(what string) func() {
		return func() { menuStatus.SetText("Chose " + what + " on report.pdf") }
	}
	file := widget.NewCard("", "", container.NewHBox(widget.NewIcon(theme.DocumentIcon()), widget.NewLabel("report.pdf")))
	withMenu := widget.NewContextMenu(file,
		bellui.NewMenuItem("Copy", choose("Copy")),
		bellui.NewMenuItem("Rename", choose("Rename")),
		bellui.NewMenuItemSeparator(),
		bellui.NewMenuItem("Delete", choose("Delete")),
	)
	menuCard := widget.NewCard("Context Menu", "A menu on right-click", container.NewVBox(
		note("Right-click the file (a secondary tap). Other taps go to the content as usual."),
		container.NewHBox(withMenu), menuStatus,
	))
	menuCard.SetStyle(widget.CardStyleOutlined)

	// --- FAB menu ---
	fabStatus := widget.NewLabel("Nothing created")
	create := func(what string) func() { return func() { fabStatus.SetText("Created a " + what) } }
	speedDial := widget.NewFABMenu(theme.ContentAddIcon(), []*widget.FABMenuItem{
		{Label: "Note", Icon: theme.DocumentCreateIcon(), OnTapped: create("note")},
		{Label: "List", Icon: theme.ListIcon(), OnTapped: create("list")},
		{Label: "Upload", Icon: theme.UploadIcon(), OnTapped: create("upload")},
	})
	var fab *widget.FAB
	fab = widget.NewFAB(theme.ContentAddIcon(), func() {
		// The menu opens above the FAB's top corner on its trailing side:
		// the top-right one, opening up and to the left, or in a
		// right-to-left window the top-left one, opening up and to the
		// right. The card keeps the FAB at the trailing edge, where MD3
		// puts it.
		pos := bellui.CurrentApp().Driver().AbsolutePositionForObject(fab)
		if bellui.CurrentLayoutDirection() != bellui.DirectionRTL {
			pos = pos.AddXY(fab.Size().Width, 0)
		}
		speedDial.Toggle(w.Canvas(), pos)
	})
	fabCard := widget.NewCard("FAB Menu", "A speed dial", container.NewVBox(
		note("The button opens its actions beside it; pick one, or tap the button again to close them."),
		container.NewHBox(fabStatus, layout.NewSpacer(), fab),
	))
	fabCard.SetStyle(widget.CardStyleOutlined)

	// --- Press state on a widget of your own ---
	presses := 0
	pressStatus := widget.NewLabel("Not tapped yet")
	tile := newPressTile("Play", theme.MediaPlayIcon(), func() {
		presses++
		if presses == 1 {
			pressStatus.SetText("Tapped once")
		} else {
			pressStatus.SetText(fmt.Sprintf("Tapped %d times", presses))
		}
	})
	pressCard := widget.NewCard("Press State", "Your own widget, bellui's ripple", container.NewVBox(
		note("This tile isn't a bellui widget: it embeds widget.PressTarget, which gives it the ripple, timing and colours of bellui's own. Press and hold to see it spread; drag off to cancel."),
		container.NewGridWrap(geo.NewSize(160, tile.MinSize().Height), tile), pressStatus,
	))
	pressCard.SetStyle(widget.CardStyleOutlined)

	disable := widget.NewCheck("Disable the swipe areas, the FAB and the tile", func(on bool) {
		for _, d := range []core.Disableable{swipeCard, plain, fab, tile} {
			if on {
				d.Disable()
			} else {
				d.Enable()
			}
		}
	})

	return container.NewVBox(disable, swipeSection, trackpadCard(), menuCard, fabCard, pressCard)
}

// swipeHint is a framed area with a hint in the middle, for a swipe to
// start on.
func swipeHint(hint string) core.CanvasObject {
	return widget.NewCard("", "", container.NewCenter(widget.NewLabel(hint)))
}
