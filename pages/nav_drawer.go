package pages

import (
	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/container"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/theme"
	"github.com/belluikit/bellui/widget"
)

// navDrawerDemo is the Navigation page's drawer: one drawer, kept between
// openings so it remembers its destination, and a switch that disables it
// (bellui v1.7.0). Disabled, it still opens and closes, but its rows are
// dimmed and take no tap, and the button in its header is disabled with it.
func navDrawerDemo(w bellui.Window) core.CanvasObject {
	status := widget.NewLabel("Showing Inbox")
	items := []*widget.NavigationDrawerItem{
		{Label: "Inbox", Icon: theme.MailComposeIcon()},
		{Label: "Settings", Icon: theme.SettingsIcon()},
		{IsDivider: true},
		{Label: "Help", Icon: theme.HelpIcon()},
	}
	var drawer *widget.NavigationDrawer
	drawer = widget.NewNavigationDrawer(items, func(i int) {
		status.SetText("Showing " + items[i].Label)
	})
	drawer.Header = container.NewVBox(
		widget.NewLabelWithStyle("Mail", bellui.TextAlignLeading, bellui.TextStyle{Bold: true}),
		widget.NewButtonWithIcon("Compose", theme.DocumentCreateIcon(), func() {
			status.SetText("Composing a message")
			drawer.Hide()
		}),
	)

	disable := widget.NewSwitch(func(on bool) {
		if on {
			drawer.Disable()
		} else {
			drawer.Enable()
		}
	})
	return container.NewVBox(
		widget.NewButton("Show Drawer", func() { drawer.Show(w.Canvas()) }),
		container.NewHBox(disable, widget.NewLabel("Disable the drawer")),
		note("Disabled, the drawer still opens and closes, but its rows are dimmed and take no tap, and so is Compose."),
		status,
	)
}
