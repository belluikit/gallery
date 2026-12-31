package pages

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/auth"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/widget"
)

// ShowAuthDialog opens a dialog with branded sign-in buttons for all
// supported OIDC/OAuth providers.
func ShowAuthDialog(w bellui.Window) {
	statusLabel := widget.NewLabel("")

	onAuth := func(result auth.OIDCResult) {
		statusLabel.SetText("Welcome, " + result.Name + " (" + result.Email + ")")
	}

	google := widget.NewAuthButton("google", "demo-client-id", onAuth)
	microsoft := widget.NewAuthButton("microsoft", "demo-client-id", onAuth)
	apple := widget.NewAuthButton("apple", "demo-client-id", onAuth)
	github := widget.NewAuthButton("github", "demo-client-id", onAuth)
	okta := widget.NewAuthButton("okta", "demo-client-id", onAuth)
	okta.SetIssuer("https://dev-example.okta.com")

	custom := widget.NewAuthButton("custom", "demo-client-id", onAuth)
	custom.SetText("Sign in with Corporate SSO")
	custom.SetIssuer("https://auth.example.com")

	var dialog *widget.PopUp
	closeBtn := bellui.With(widget.NewButton("Cancel", func() {
		dialog.Hide()
	}), func(b *widget.Button) {
		b.SetStyle(widget.ButtonStyleText)
	})

	content := container.NewVBox(
		widget.NewLabel("Choose a sign-in provider:"),
		google,
		microsoft,
		apple,
		github,
		okta,
		widget.NewSeparator(),
		custom,
		statusLabel,
		widget.NewSeparator(),
		container.NewHBox(closeBtn),
	)

	dialog = widget.NewModalPopUp(
		container.NewPadded(content),
		w.Canvas(),
	)
	dialog.Resize(geo.NewSize(360, 500))
	dialog.Show()
}

// AuthPage is kept for direct page navigation (optional).
func AuthPage(w bellui.Window) core.CanvasObject {
	btn := widget.NewButton("Open Auth Dialog", func() {
		ShowAuthDialog(w)
	})
	btn.SetStyle(widget.ButtonStyleFilled)

	card := widget.NewCard("Authentication", "OIDC/OAuth sign-in with branded provider buttons", container.NewVBox(
		widget.NewLabel("Choose Account in the top bar, or:"),
		btn,
	))
	card.SetStyle(widget.CardStyleOutlined)

	return container.NewVBox(card)
}
