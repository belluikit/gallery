package pages

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// contactActionsCard puts two of the theme's newer icons on the actions a
// contact has: Share (theme.ShareIcon, bellui v1.6.0) and Block
// (theme.AccountCancelIcon, the blocked-contact icon, v1.7.0). Block is a
// danger action; once blocked, the button offers Unblock instead.
func contactActionsCard() *widget.Card {
	status := widget.NewLabel("Ada Lovelace")
	share := bellui.With(widget.NewButton("Share", nil), func(b *widget.Button) {
		b.SetIcon(theme.ShareIcon())
		b.SetStyle(widget.ButtonStyleFilledTonal)
	})
	share.SetOnTapped(func() { status.SetText("Shared Ada's contact") })

	block := bellui.With(widget.NewButton("", nil), func(b *widget.Button) {
		b.SetStyle(widget.ButtonStyleOutlined)
	})
	blocked := false
	show := func() {
		if blocked {
			block.SetText("Unblock")
			block.SetIcon(theme.AccountIcon())
			block.SetImportance(widget.MediumImportance)
		} else {
			block.SetText("Block")
			block.SetIcon(theme.AccountCancelIcon())
			block.SetImportance(widget.DangerImportance)
		}
	}
	block.SetOnTapped(func() {
		blocked = !blocked
		show()
		if blocked {
			status.SetText("Ada is blocked")
		} else {
			status.SetText("Ada is unblocked")
		}
	})
	show()

	card := widget.NewCard("Buttons with Icons", "Share and block a contact", container.NewVBox(
		status,
		container.NewHBox(share, block),
	))
	card.SetStyle(widget.CardStyleOutlined)
	return card
}
