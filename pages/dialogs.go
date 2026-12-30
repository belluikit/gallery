package pages

import (
	"fmt"
	"image/color"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/dialog"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// moreDialogs shows the dialogs #38 didn't list (gallery#47): the colour
// picker, simple and advanced, the three custom dialogs, which take content
// of the app's own, a dialog sized as a share of the window with a cap, and
// one with no title (bellui v1.9.0).
func moreDialogs(w bellui.Window) core.CanvasObject {
	status := widget.NewLabel("Nothing chosen yet")
	status.SetWrapping(bellui.TextWrapWord)

	// --- Colour picker ---
	swatch := canvas.NewRectangle(theme.Color(theme.ColorNamePrimary))
	swatch.SetCornerRadius(8)
	swatch.SetMinSize(geo.NewSize(40, 40))
	picked := func(c color.Color) {
		swatch.SetFillColor(c)
		r, g, b, _ := c.RGBA()
		status.SetText(fmt.Sprintf("Colour: #%02X%02X%02X", r>>8, g>>8, b>>8))
	}
	simple := widget.NewButton("Colour Picker", func() {
		dialog.ShowColorPicker("Pick a Colour", "Tap a swatch", picked, w)
	})
	advanced := widget.NewButton("Advanced Colour Picker", func() {
		p := dialog.NewColorPicker("Pick a Colour", "A swatch, or set it exactly", picked, w)
		p.SetAdvanced(true)
		p.Show()
		p.SetColor(swatch.FillColor())
	})

	// --- Custom dialog: content of your own, one button that closes it ---
	custom := widget.NewButton("Custom", func() {
		dialog.ShowCustom("Photo Details", "Close", container.NewVBox(
			widget.NewLabel("Lake at dawn.jpg"),
			widget.NewLabel("4032 × 3024, 3.1 MB"),
			widget.NewLabel("Taken 12 May, 05:42"),
		), w)
	})

	// --- Custom confirm: your content, with confirm and dismiss ---
	confirm := widget.NewButton("Custom Confirm", func() {
		name := widget.NewEntry()
		name.SetText("Lake at dawn")
		dialog.ShowCustomConfirm("Rename Photo", "Rename", "Cancel", container.NewVBox(
			widget.NewLabel("New name:"), name,
		), func(ok bool) {
			if ok {
				status.SetText("Renamed to " + name.Text())
			} else {
				status.SetText("Rename cancelled")
			}
		}, w)
	})

	// --- Custom without buttons: the content closes it ---
	noButtons := widget.NewButton("Custom, No Buttons", func() {
		var d *dialog.CustomDialog
		choose := func(what string) func() {
			return func() {
				status.SetText("Shared by " + what)
				d.Hide()
			}
		}
		d = dialog.NewCustomWithoutButtons("Share", container.NewVBox(
			note("No button row: each choice closes the dialog itself."),
			widget.NewButtonWithIcon("Email", theme.MailSendIcon(), choose("email")),
			widget.NewButtonWithIcon("Link", theme.ContentCopyIcon(), choose("link")),
		), w)
		d.Show()
	})

	return container.NewVBox(
		container.NewHBox(container.NewCenter(swatch), container.NewVBox(simple, advanced)),
		widget.NewSeparator(),
		custom, confirm, noButtons,
		widget.NewSeparator(),
		sizedDialogButton(w), untitledDialogButton(w, status),
		status,
	)
}

// sizedDialogWidth is the share of the window's width the sized dialog asks
// for, and sizedDialogMax its cap in dp: on a phone it spans most of the
// screen, on a desktop window it stops at a width that still reads well.
const (
	sizedDialogWidth = 0.9
	sizedDialogMax   = 560
)

// sizedDialogButton opens a dialog that is a share of the window's width with
// a cap (SetSizeShare and SetMaxSize, bellui v1.9.0). Resize the window while
// it is open and it follows.
func sizedDialogButton(w bellui.Window) *widget.Button {
	return widget.NewButton("Sized Dialog", func() {
		text := widget.NewLabel("This dialog is 90% of the window's width, and never wider than 560. " +
			"Make the window narrower or wider while it is open: the dialog follows.")
		text.SetWrapping(bellui.TextWrapWord)
		d := dialog.NewCustom("What's New", "Close", text, w)
		d.SetSizeShare(geo.NewSize(sizedDialogWidth, 0))
		d.SetMaxSize(geo.NewSize(sizedDialogMax, 0))
		d.Show()
	})
}

// untitledDialogButton opens a confirmation with no title: the question is
// the whole dialog, and since bellui v1.9.0 no blank title row sits above it.
func untitledDialogButton(w bellui.Window, status *widget.Label) *widget.Button {
	return widget.NewButton("Dialog Without a Title", func() {
		dialog.ShowCustomConfirm("", "Delete", "Cancel",
			widget.NewLabel("Delete Lake at dawn.jpg?"),
			func(ok bool) {
				if ok {
					status.SetText("Photo deleted")
				} else {
					status.SetText("Delete cancelled")
				}
			}, w)
	})
}
