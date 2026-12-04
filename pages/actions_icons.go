package pages

import (
	"github.com/belluikit/bellui/container"
	"github.com/belluikit/bellui/theme"
	"github.com/belluikit/bellui/widget"
)

// contactActionsCard puts two of the theme's newer icons on the actions a
// contact has: Share (theme.ShareIcon, bellui v1.6.0) and Block
// (theme.AccountCancelIcon, the blocked-contact icon, v1.7.0). Block is a
// danger action; once blocked, the button offers Unblock instead.
func contactActionsCard() *widget.Card {
	status := widget.NewLabel("Ada Lovelace")
	share := &widget.Button{Text: "Share", Icon: theme.ShareIcon(), Style: widget.ButtonStyleFilledTonal}
	share.OnTapped = func() { status.SetText("Shared Ada's contact") }

	block := &widget.Button{Style: widget.ButtonStyleOutlined}
	blocked := false
	show := func() {
		if blocked {
			block.Text, block.Icon, block.Importance = "Unblock", theme.AccountIcon(), widget.MediumImportance
		} else {
			block.Text, block.Icon, block.Importance = "Block", theme.AccountCancelIcon(), widget.DangerImportance
		}
	}
	block.OnTapped = func() {
		blocked = !blocked
		show()
		block.Refresh()
		if blocked {
			status.SetText("Ada is blocked")
		} else {
			status.SetText("Ada is unblocked")
		}
	}
	show()

	card := widget.NewCard("Buttons with Icons", "Share and block a contact", container.NewVBox(
		status,
		container.NewHBox(share, block),
	))
	card.Style = widget.CardStyleOutlined
	return card
}
