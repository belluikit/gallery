//go:build !android

package pages_test

import (
	"testing"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"

	"github.com/belluikit/gallery/pages"
)

// The Navigation page's drawer reports the destination tapped, and its
// switch disables it (bellui v1.7.0): the drawer still opens, but a
// destination tap does nothing and the header's Compose is disabled, until
// the switch is turned off again.
func TestNavigationDrawerDisable(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, nil)
	page := pages.NavigationPage(w)
	w.SetContent(page)
	w.Resize(geo.NewSize(phoneWidth, page.MinSize().Height))

	var show *widget.Button
	var disable *widget.Switch
	var status *widget.Label
	walk(page, func(o core.CanvasObject) {
		switch v := o.(type) {
		case *widget.Button:
			if v.Text() == "Show Drawer" {
				show = v
			}
		case *widget.Switch:
			disable = v
		case *widget.Label:
			if v.Text() == "Showing Inbox" {
				status = v
			}
		}
	})
	if show == nil || disable == nil || status == nil {
		t.Fatalf("Show Drawer %v, switch %v, status %v", show != nil, disable != nil, status != nil)
	}

	// open shows the drawer and finds its Settings row and Compose button.
	open := func() (event.Tappable, *widget.Button) {
		t.Helper()
		test.Tap(show)
		var row event.Tappable
		var compose *widget.Button
		walk(w.Canvas().Overlays().Top(), func(o core.CanvasObject) {
			if a, ok := o.(core.Accessible); ok && a.AccessibleLabel() == "Settings" {
				if tp, ok := o.(event.Tappable); ok {
					row = tp
				}
			}
			if b, ok := o.(*widget.Button); ok && b.Text() == "Compose" {
				compose = b
			}
		})
		if row == nil || compose == nil {
			t.Fatalf("the drawer shows Settings %v, Compose %v", row != nil, compose != nil)
		}
		return row, compose
	}

	row, _ := open()
	test.Tap(row)
	if status.Text() != "Showing Settings" {
		t.Errorf("after Settings was tapped the status says %q", status.Text())
	}

	test.Tap(disable)
	status.SetText("Showing Inbox")
	row, compose := open()
	if !compose.Disabled() {
		t.Error("Compose stays enabled in a disabled drawer")
	}
	test.Tap(row)
	if status.Text() != "Showing Inbox" {
		t.Errorf("a disabled drawer's row was taken: the status says %q", status.Text())
	}
	if len(w.Canvas().Overlays().List()) == 0 {
		t.Error("a tap on a disabled row closed the drawer")
	}
	w.Canvas().Overlays().Top().(*widget.PopUp).Hide()

	test.Tap(disable)
	row, compose = open()
	if compose.Disabled() {
		t.Error("Compose stays disabled after the switch was turned off")
	}
	test.Tap(row)
	if status.Text() != "Showing Settings" {
		t.Errorf("an enabled drawer's row was not taken: the status says %q", status.Text())
	}
}
