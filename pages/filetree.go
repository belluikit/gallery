package pages

import (
	"os"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/storage"
	"github.com/belluikit/bellui/v2/widget"
)

// FileTreePage demos widget.FileTree (fyne #445): a filesystem browser with
// asynchronous listings, hidden-file filtering and live file-system watching
// (fyne #454) — create or delete a file in the shown directory from another
// app and the branch re-lists itself.
func FileTreePage(_ bellui.Window) core.CanvasObject {
	home, err := os.UserHomeDir()
	if err != nil {
		home = os.TempDir()
	}
	root := storage.NewFileURI(home)

	treeSlot := container.NewStack()
	selected := widget.NewLabel("Select a file…")
	selected.SetWrapping(bellui.TextWrapWord)

	showHidden := false
	buildTree := func() {
		tree := widget.NewFileTree(root)
		tree.SetShowHidden(showHidden)
		tree.SetShowRootPath(true)
		tree.SetWatch(true) // live: external changes re-list the open branches
		tree.SetOnSelected(func(id widget.TreeNodeID) {
			selected.SetText(id)
		})
		Show(treeSlot, tree)
	}

	hiddenSwitch := widget.NewSwitch(func(on bool) {
		showHidden = on
		buildTree()
	})
	buildTree()

	controls := container.NewHBox(
		widget.NewLabel("Show hidden files"), hiddenSwitch,
		widget.NewLabel("   Watching: try creating a file in a visible folder"),
	)

	return container.NewBorder(controls, selected, nil, nil, treeSlot)
}
