package pages

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/dialog"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// CommunicationPage shows Badges, Snackbar, Tooltips, Progress, Loading,
// Toast, and the dialogs: the standard ones, the colour picker, and custom
// dialogs with content of the app's own.
func CommunicationPage(w bellui.Window) core.CanvasObject {
	// --- Badges ---
	dot := widget.NewBadge(widget.NewIconButton(theme.MailComposeIcon(), func() {}))
	count := widget.NewBadgeWithCount(widget.NewIconButton(theme.InfoIcon(), func() {}), 3)
	large := widget.NewBadgeWithCount(widget.NewIconButton(theme.WarningIcon(), func() {}), 999)

	badgeCard := widget.NewCard("Badges", "Dot and count indicators", container.NewHBox(
		container.NewVBox(widget.NewLabel("Dot"), dot),
		container.NewVBox(widget.NewLabel("Count"), count),
		container.NewVBox(widget.NewLabel("Large"), large),
	))
	badgeCard.SetStyle(widget.CardStyleOutlined)

	// --- Snackbar ---
	snackLabel := widget.NewLabel("—")
	snackCard := widget.NewCard("Snackbar", "Brief message at bottom", container.NewVBox(
		widget.NewButton("Show Snackbar", func() {
			widget.ShowSnackbar("Changes saved", "", nil, w.Canvas())
		}),
		widget.NewButton("Snackbar with Action", func() {
			widget.ShowSnackbar("Item archived", "Undo", func() {
				snackLabel.SetText("Undo clicked!")
			}, w.Canvas())
		}),
		snackLabel,
	))
	snackCard.SetStyle(widget.CardStyleOutlined)

	// --- Progress ---
	progress := widget.NewProgressBar()
	progress.SetValue(0.65)
	infinite := widget.NewProgressBarInfinite()
	activity := widget.NewActivity()
	activity.Start()

	progressCard := widget.NewCard("Progress Indicators", "Linear and circular", container.NewVBox(
		widget.NewLabel("Determinate (65%)"),
		progress,
		widget.NewLabel("Indeterminate"),
		infinite,
		container.NewHBox(widget.NewLabel("Activity"), activity),
	))
	progressCard.SetStyle(widget.CardStyleOutlined)

	// --- Loading ---
	loadRect := widget.NewLoadingIndicator(widget.LoadingShapeRect)
	loadCircle := widget.NewLoadingIndicator(widget.LoadingShapeCircle)
	loadText := widget.NewLoadingIndicator(widget.LoadingShapeText)

	// The card placeholder sits above an avatar and a line of text, the way
	// a list item loads. Side by side the three were 472 dp, more than a
	// phone has (gallery#51).
	loadCard := widget.NewCard("Loading Indicators", "Skeleton placeholders", container.NewVBox(
		widget.NewLabel("Card"),
		container.NewHBox(loadRect),
		widget.NewLabel("Avatar and text"),
		container.NewHBox(loadCircle, container.NewVBox(layout.NewSpacer(), loadText, layout.NewSpacer())),
	))
	loadCard.SetStyle(widget.CardStyleOutlined)

	// --- Tooltip ---
	tooltipTarget := widget.NewTooltip(widget.NewButton("Hover me", func() {}), "This is a tooltip")
	tooltipCard := widget.NewCard("Tooltip", "Hover text after delay", tooltipTarget)
	tooltipCard.SetStyle(widget.CardStyleOutlined)

	// --- Dialogs ---
	dialogCard := widget.NewCard("Dialogs", "Confirm, information, entry, file open/save", container.NewVBox(
		widget.NewButton("Confirm Dialog", func() {
			dialog.ShowConfirm("Confirm", "Are you sure you want to proceed?", func(ok bool) {}, w)
		}),
		widget.NewButton("Information Dialog", func() {
			dialog.ShowInformation("Information", "This is an informational message.", w)
		}),
		widget.NewButton("Entry Dialog", func() {
			entry := widget.NewEntry()
			dialog.ShowForm("Input", "OK", "Cancel",
				[]*widget.FormItem{widget.NewFormItem("Enter your name:", entry)},
				func(bool) {}, w)
		}),
		widget.NewButton("File Open Dialog", func() {
			dialog.ShowFileOpen(func(reader bellui.URIReadCloser, err error) {
				if reader != nil {
					reader.Close()
				}
			}, w)
		}),
		widget.NewButton("File Save Dialog", func() {
			dialog.ShowFileSave(func(writer bellui.URIWriteCloser, err error) {
				if writer != nil {
					writer.Close()
				}
			}, w)
		}),
		widget.NewButton("Folder Open Dialog", func() {
			dialog.ShowFolderOpen(func(uri bellui.ListableURI, err error) {}, w)
		}),
	))
	dialogCard.SetStyle(widget.CardStyleOutlined)

	// --- Colour picker and custom dialogs (gallery#47) ---
	customCard := widget.NewCard("More Dialogs", "A colour picker, and dialogs with your own content",
		moreDialogs(w))
	customCard.SetStyle(widget.CardStyleOutlined)

	// --- Toast ---
	toastCard := widget.NewCard("Toast", "Transient notification", container.NewVBox(
		widget.NewButton("Show Toast", func() {
			widget.ShowToast("Action completed", w.Canvas())
		}),
	))
	toastCard.SetStyle(widget.CardStyleOutlined)

	return container.NewVBox(badgeCard, snackCard, progressCard, loadCard, tooltipCard, dialogCard, customCard, toastCard)
}
