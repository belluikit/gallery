package pages

import (
	"fmt"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/widget"
)

// FontPickerPage returns the Font Picker demo page.
func FontPickerPage(w bellui.Window) core.CanvasObject {
	// Inline picker
	config := widget.FontPickerConfig{
		Family: "Roboto",
		Size:   16,
		Weight: bellui.WeightNormal,
	}
	resultLabel := widget.NewLabel("Selected: Roboto, 16pt, Normal")
	picker := widget.NewFontPickerWithSystemFonts(config, func(c widget.FontPickerConfig) {
		resultLabel.SetText(fmt.Sprintf("Selected: %s, %.0fpt, %s, bold=%v, italic=%v, underline=%v",
			c.Family, c.Size, nameForWeight(c.Weight), c.Bold, c.Italic, c.Underline))
	})
	inlineCard := widget.NewCard("Inline Font Picker", "Select font properties inline", container.NewVBox(picker, resultLabel))
	inlineCard.SetStyle(widget.CardStyleOutlined)

	// Popup picker
	popupLabel := widget.NewLabel("No font selected yet")
	popupBtn := bellui.With(widget.NewButton("Open Font Picker", func() {
		widget.ShowFontPickerPopup(config, nil, func(c widget.FontPickerConfig) {
			popupLabel.SetText(fmt.Sprintf("%s, %.0fpt, %s", c.Family, c.Size, nameForWeight(c.Weight)))
		}, w.Canvas())
	}), func(b *widget.Button) {
		b.SetStyle(widget.ButtonStyleOutlined)
	})
	popupCard := widget.NewCard("Font Picker Popup", "Modal dialog variant", container.NewVBox(popupBtn, popupLabel))
	popupCard.SetStyle(widget.CardStyleOutlined)

	return container.NewVBox(inlineCard, popupCard)
}

func nameForWeight(w bellui.TextWeight) string {
	switch w {
	case bellui.WeightThin:
		return "Thin"
	case bellui.WeightExtraLight:
		return "ExtraLight"
	case bellui.WeightLight:
		return "Light"
	case bellui.WeightNormal:
		return "Normal"
	case bellui.WeightMedium:
		return "Medium"
	case bellui.WeightSemiBold:
		return "SemiBold"
	case bellui.WeightBold:
		return "Bold"
	case bellui.WeightExtraBold:
		return "ExtraBold"
	case bellui.WeightBlack:
		return "Black"
	default:
		return fmt.Sprintf("W%.0f", float32(w))
	}
}
