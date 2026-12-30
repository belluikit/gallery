//go:build !ignore

package pages

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/widget"
)

// These pages need a Bellui module that is still on v1, whose widgets can't go in a
// v2 window (bellui#2127). Their real code builds with -tags ignore, a tag go mod tidy skips, once x/tables,
// x/editor and x/mmedia are on v2.

func FycoderPage(bellui.Window) core.CanvasObject     { return pending("x/editor") }
func FytablesPage(bellui.Window) core.CanvasObject    { return pending("x/tables") }
func CameraPage(bellui.Window) core.CanvasObject      { return pending("x/mmedia") }
func MediaPlayerPage(bellui.Window) core.CanvasObject { return pending("x/mmedia") }
func VideoPlayerPage(bellui.Window) core.CanvasObject { return pending("x/mmedia") }

func pending(module string) core.CanvasObject {
	return container.NewCenter(widget.NewLabel(module + " is not on Bellui v2 yet."))
}
