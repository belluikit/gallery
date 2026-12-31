//go:build !android

package pages_test

import (
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"

	"github.com/belluikit/gallery/pages"
)

// TestComponentPagesConstruct builds and renders each component page under
// the test driver, catching construction-time panics and renderer errors.
func TestComponentPagesConstruct(t *testing.T) {
	componentPages := map[string]func(bellui.Window) core.CanvasObject{
		"Animated GIF":  pages.AnimatedGifPage,
		"Charts":        pages.FychartsPage,
		"Choice":        pages.ChoicePage,
		"Pickers":       pages.PickersPage,
		"Text":          pages.TextPage,
		"Gestures":      pages.GesturesPage,
		"Structure":     pages.StructurePage,
		"Containers":    pages.ContainersPage,
		"File Tree":     pages.FileTreePage,
		"Responsive":    pages.ResponsivePage,
		"Scrolling":     pages.ScrollingPage,
		"Code Editor":   pages.FycoderPage,
		"Data Grid":     pages.FytablesPage,
		"File Transfer": pages.UploaderPage,
		"Theme":         pages.ThemePage,
		"Communication": pages.CommunicationPage,
		"DAG Editor":    pages.DAGEditorPage,
	}

	for name, page := range componentPages {
		t.Run(name, func(t *testing.T) {
			a := test.NewApp()
			defer a.Quit()
			defer pages.LeavePage()

			// Pages like File Tree finish loading through bellui.Do, which
			// the test driver runs under its lock. Building the page inside
			// DoAndWait takes the same lock, so the two never touch the
			// page at once (belluikit/bellui#639).
			var obj core.CanvasObject
			bellui.DoAndWait(func() {
				w := test.NewWindow(nil)
				defer w.Close()
				w.Resize(geo.NewSize(1200, 800))

				obj = page(w)
				if obj != nil {
					w.SetContent(obj)
				}
			})
			if obj == nil {
				t.Fatalf("%s page returned nil content", name)
			}
		})
	}
}
