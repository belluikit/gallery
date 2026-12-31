//go:build !android

package pages_test

import (
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"

	"github.com/belluikit/gallery/pages"
)

// The Actions page's Share button carries theme.ShareIcon and Block
// theme.AccountCancelIcon; Block turns into Unblock and back, and both
// report what they did.
func TestContactActions(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, nil)
	page := pages.ActionsPage(w)
	w.SetContent(page)
	w.Resize(geo.NewSize(phoneWidth, page.MinSize().Height))

	var share, block *widget.Button
	var status *widget.Label
	walk(page, func(o core.CanvasObject) {
		switch v := o.(type) {
		case *widget.Button:
			switch v.Text() {
			case "Share":
				share = v
			case "Block":
				block = v
			}
		case *widget.Label:
			if v.Text() == "Ada Lovelace" {
				status = v
			}
		}
	})
	if share == nil || block == nil || status == nil {
		t.Fatalf("Share %v, Block %v, status %v", share != nil, block != nil, status != nil)
	}
	iconIs := func(b *widget.Button, want bellui.Resource) {
		t.Helper()
		if b.Icon() == nil || b.Icon().Name() != want.Name() {
			t.Errorf("%s has icon %v, want %s", b.Text(), b.Icon(), want.Name())
		}
	}
	iconIs(share, theme.ShareIcon())
	iconIs(block, theme.AccountCancelIcon())
	if block.Importance() != widget.DangerImportance {
		t.Error("Block is not a danger action")
	}

	test.Tap(share)
	if status.Text() != "Shared Ada's contact" {
		t.Errorf("after Share the status says %q", status.Text())
	}
	test.Tap(block)
	if status.Text() != "Ada is blocked" || block.Text() != "Unblock" {
		t.Errorf("after Block: status %q, button %q", status.Text(), block.Text())
	}
	iconIs(block, theme.AccountIcon())
	test.Tap(block)
	if status.Text() != "Ada is unblocked" || block.Text() != "Block" {
		t.Errorf("after Unblock: status %q, button %q", status.Text(), block.Text())
	}
	iconIs(block, theme.AccountCancelIcon())
}

// The Actions and Navigation pages fit a phone's width, as the pages in
// TestPagesFitAPhone do, measured the same way.
func TestActionsAndNavigationFitAPhone(t *testing.T) {
	a := test.NewTempApp(t)
	a.Settings().SetTheme(theme.DefaultTheme())
	w := test.NewTempWindow(t, nil)
	for name, page := range map[string]func(bellui.Window) core.CanvasObject{
		"Actions":    pages.ActionsPage,
		"Navigation": pages.NavigationPage,
	} {
		if got := container.NewPadded(page(w)).MinSize().Width; got > phoneWidth {
			t.Errorf("%s page needs %.0f dp with its padding, more than a phone's %d", name, got, phoneWidth)
		}
	}
}
