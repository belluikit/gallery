package pages

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// ActionsPage shows Buttons, FAB, Icon Buttons, Segmented Buttons, Button Groups,
// and buttons with the theme's share and blocked-contact icons.
func ActionsPage(_ bellui.Window) core.CanvasObject {
	// --- Buttons ---
	buttonsCard := widget.NewCard("Buttons", "5 MD3 button styles", container.NewVBox(
		container.NewHBox(
			bellui.With(widget.NewButton("Filled", func() {}), func(b *widget.Button) {
				b.SetStyle(widget.ButtonStyleFilled)
			}),
			bellui.With(widget.NewButton("Filled Tonal", func() {}), func(b *widget.Button) {
				b.SetStyle(widget.ButtonStyleFilledTonal)
			}),
			bellui.With(widget.NewButton("Elevated", func() {}), func(b *widget.Button) {
				b.SetStyle(widget.ButtonStyleElevated)
			}),
		),
		container.NewHBox(
			bellui.With(widget.NewButton("Outlined", func() {}), func(b *widget.Button) {
				b.SetStyle(widget.ButtonStyleOutlined)
			}),
			bellui.With(widget.NewButton("Text", func() {}), func(b *widget.Button) {
				b.SetStyle(widget.ButtonStyleText)
			}),
		),
	))
	buttonsCard.SetStyle(widget.CardStyleOutlined)

	// --- FAB ---
	fabCard := widget.NewCard("Floating Action Button", "Standard and Extended", container.NewHBox(
		widget.NewFAB(theme.ContentAddIcon(), func() {}),
		widget.NewExtendedFAB("Create", theme.ContentAddIcon(), func() {}),
	))
	fabCard.SetStyle(widget.CardStyleOutlined)

	// --- Icon Buttons ---
	standard := widget.NewIconButton(theme.SettingsIcon(), func() {})
	filled := widget.NewIconButton(theme.SettingsIcon(), func() {})
	filled.SetStyle(widget.IconButtonStyleFilled)
	tonal := widget.NewIconButton(theme.SettingsIcon(), func() {})
	tonal.SetStyle(widget.IconButtonStyleFilledTonal)
	outlined := widget.NewIconButton(theme.SettingsIcon(), func() {})
	outlined.SetStyle(widget.IconButtonStyleOutlined)

	iconBtnCard := widget.NewCard("Icon Buttons", "Standard, Filled, Tonal, Outlined", container.NewHBox(
		container.NewVBox(widget.NewLabel("Standard"), standard),
		container.NewVBox(widget.NewLabel("Filled"), filled),
		container.NewVBox(widget.NewLabel("Tonal"), tonal),
		container.NewVBox(widget.NewLabel("Outlined"), outlined),
	))
	iconBtnCard.SetStyle(widget.CardStyleOutlined)

	// --- Danger ---
	dangerIcon := func(style widget.IconButtonStyle) *widget.IconButton {
		b := widget.NewIconButton(theme.DeleteIcon(), func() {})
		b.SetStyle(style)
		b.SetImportance(widget.DangerImportance)
		return b
	}
	dangerCard := widget.NewCard("Danger", "Destructive actions in every style", container.NewVBox(
		container.NewHBox(
			bellui.With(widget.NewButton("Text", func() {}), func(b *widget.Button) {
				b.SetStyle(widget.ButtonStyleText)
				b.SetImportance(widget.DangerImportance)
			}),
			bellui.With(widget.NewButton("Outlined", func() {}), func(b *widget.Button) {
				b.SetStyle(widget.ButtonStyleOutlined)
				b.SetImportance(widget.DangerImportance)
			}),
			bellui.With(widget.NewButton("Filled", func() {}), func(b *widget.Button) {
				b.SetStyle(widget.ButtonStyleFilled)
				b.SetImportance(widget.DangerImportance)
			}),
		),
		container.NewHBox(
			container.NewVBox(widget.NewLabel("Standard"), dangerIcon(widget.IconButtonStyleStandard)),
			container.NewVBox(widget.NewLabel("Filled"), dangerIcon(widget.IconButtonStyleFilled)),
			container.NewVBox(widget.NewLabel("Tonal"), dangerIcon(widget.IconButtonStyleFilledTonal)),
			container.NewVBox(widget.NewLabel("Outlined"), dangerIcon(widget.IconButtonStyleOutlined)),
		),
	))
	dangerCard.SetStyle(widget.CardStyleOutlined)

	// --- Segmented Button ---
	seg := widget.NewSegmentedButton([]string{"Day", "Week", "Month", "Year"}, func(int) {})
	segCard := widget.NewCard("Segmented Button", "Single-select toggle group", seg)
	segCard.SetStyle(widget.CardStyleOutlined)

	// --- Button Group ---
	bg := widget.NewButtonGroup(
		bellui.With(widget.NewButton("Cut", func() {}), func(b *widget.Button) {
			b.SetStyle(widget.ButtonStyleOutlined)
		}),
		bellui.With(widget.NewButton("Copy", func() {}), func(b *widget.Button) {
			b.SetStyle(widget.ButtonStyleOutlined)
		}),
		bellui.With(widget.NewButton("Paste", func() {}), func(b *widget.Button) {
			b.SetStyle(widget.ButtonStyleOutlined)
		}),
	)
	bgCard := widget.NewCard("Button Group", "Connected action buttons", bg)
	bgCard.SetStyle(widget.CardStyleOutlined)

	// --- Split Button ---
	split := widget.NewSplitButton("Save", func() {}, []*bellui.MenuItem{
		bellui.NewMenuItem("Save As...", func() {}),
		bellui.NewMenuItem("Export PDF", func() {}),
	})
	splitCard := widget.NewCard("Split Button", "Primary action + dropdown menu", split)
	splitCard.SetStyle(widget.CardStyleOutlined)

	return container.NewVBox(buttonsCard, fabCard, iconBtnCard, contactActionsCard(), dangerCard, segCard, bgCard, splitCard)
}
