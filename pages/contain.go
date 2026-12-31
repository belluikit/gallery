package pages

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// ContainmentPage shows Cards, Carousel, Bottom/Side Sheets, Dividers.
func ContainmentPage(w bellui.Window) core.CanvasObject {
	// --- Cards ---
	elevated := widget.NewCard("Elevated Card", "Shadow + surface fill", widget.NewLabel("CardStyleElevated (default)"))
	filled := widget.NewCard("Filled Card", "No shadow, filled surface", widget.NewLabel("CardStyleFilled"))
	filled.SetStyle(widget.CardStyleFilled)
	outlined := widget.NewCard("Outlined Card", "Border, no shadow", widget.NewLabel("CardStyleOutlined"))
	outlined.SetStyle(widget.CardStyleOutlined)

	// On a phone the page stacks: the card styles in one column, and the
	// TreeView above the cards instead of beside them. Side by side the
	// page was 840 dp wide (gallery#51).
	phone := bellui.CurrentDevice().IsMobile()
	styleColumns := 3
	if phone {
		styleColumns = 1
	}
	cardsCard := widget.NewCard("Cards", "3 MD3 card styles", container.NewGridWithColumns(
		styleColumns,
		elevated, filled, outlined,
	))
	cardsCard.SetStyle(widget.CardStyleOutlined)

	// --- Carousel ---
	items := []core.CanvasObject{
		widget.NewCard("Slide 1", "", widget.NewLabel("First slide content")),
		widget.NewCard("Slide 2", "", widget.NewLabel("Second slide content")),
		widget.NewCard("Slide 3", "", widget.NewLabel("Third slide content")),
	}
	carousel := widget.NewCarousel(items...)
	carouselCard := widget.NewCard("Carousel", "Swipeable showcase", carousel)
	carouselCard.SetStyle(widget.CardStyleOutlined)

	// --- Bottom Sheet ---
	bottomSheetCard := widget.NewCard("Bottom Sheet", "Content from bottom", container.NewVBox(
		widget.NewButton("Show Bottom Sheet", func() {
			sheet := widget.NewBottomSheet(nil)
			content := container.NewVBox(
				widget.NewLabel("Bottom Sheet Content"),
				widget.NewLabel("Add your content here"),
				widget.NewButton("Close", func() { sheet.Hide() }),
			)
			sheet.SetContent(content)
			sheet.ShowOn(w.Canvas())
		}),
	))
	bottomSheetCard.SetStyle(widget.CardStyleOutlined)

	// --- Side Sheet ---
	sideSheetCard := widget.NewCard("Side Sheet", "Panel from right", container.NewVBox(
		widget.NewButton("Show Side Sheet", func() {
			content := container.NewVBox(
				widget.NewLabel("Side Sheet Content"),
				widget.NewLabel("Supplementary information"),
			)
			widget.ShowSideSheet(content, w.Canvas())
		}),
	))
	sideSheetCard.SetStyle(widget.CardStyleOutlined)

	// --- Divider ---
	dividerCard := widget.NewCard("Divider", "Visual separator", container.NewVBox(
		widget.NewLabel("Content above"),
		widget.NewSeparator(),
		widget.NewLabel("Content below"),
	))
	dividerCard.SetStyle(widget.CardStyleOutlined)

	// --- Lists ---
	data := []string{"Inbox", "Starred", "Sent", "Drafts", "Trash"}
	list := widget.NewList(
		func() int { return len(data) },
		func() core.CanvasObject { return widget.NewLabel("") },
		func(id widget.ListItemID, obj core.CanvasObject) {
			obj.(*widget.Label).SetText(data[id])
		},
	)
	// Inside the page's VBox the list gets its minimum height, one row, so
	// give it the height of all its rows: each row is a label, with the
	// theme's padding between rows, as the list lays them out (gallery#61).
	rowHeight := widget.NewLabel("").MinSize().Height
	padding := theme.Padding()
	rows := float32(len(data))
	listCard := widget.NewCard("Lists", "Scrollable item list",
		pageMinSize(0, rows*(rowHeight+padding)-padding, list))
	listCard.SetStyle(widget.CardStyleOutlined)

	// --- TreeView (left rail) ---
	tv := newDemoTreeView()
	treeTitle := widget.NewLabelWithStyle("TreeView", bellui.TextAlignLeading, bellui.TextStyle{Bold: true})
	treeSub := widget.NewLabel("Drag reorder · rename · delete")
	treeSub.SetWrapping(bellui.TextWrapWord)
	treeHeader := container.NewVBox(treeTitle, treeSub, widget.NewSeparator())
	treeRail := container.NewBorder(treeHeader, nil, nil, nil, tv)

	cards := container.NewVBox(cardsCard, carouselCard, bottomSheetCard, sideSheetCard, dividerCard, listCard)
	if phone {
		// The page scrolls, so the tree gets a height of its own rather
		// than its one-row minimum.
		return container.NewVBox(pageMinSize(0, 400, treeRail), cards)
	}
	split := container.NewHSplit(treeRail, cards)
	split.SetOffset(0.25)
	return split
}

func newDemoTreeView() *widget.TreeView {
	tv := widget.NewTreeView()
	tv.SetAllowReorder(true)
	tv.SetAllowReparent(true)
	tv.SetAllowRename(true)
	tv.SetAllowDelete(true)
	tv.SetShowGuideLines(true)

	_ = tv.AddNode("", widget.TreeViewNode{ID: "src", Text: "src", Icon: theme.FolderIcon()})
	_ = tv.AddNode("src", widget.TreeViewNode{ID: "main.go", Text: "main.go", Icon: theme.DocumentIcon()})
	_ = tv.AddNode("src", widget.TreeViewNode{ID: "utils.go", Text: "utils.go", Icon: theme.DocumentIcon()})
	_ = tv.AddNode("src", widget.TreeViewNode{ID: "widgets", Text: "widgets", Icon: theme.FolderIcon()})
	_ = tv.AddNode("widgets", widget.TreeViewNode{ID: "button.go", Text: "button.go", Icon: theme.DocumentIcon()})
	_ = tv.AddNode("widgets", widget.TreeViewNode{ID: "label.go", Text: "label.go", Icon: theme.DocumentIcon()})
	_ = tv.AddNode("", widget.TreeViewNode{ID: "docs", Text: "docs", Icon: theme.FolderIcon()})
	_ = tv.AddNode("docs", widget.TreeViewNode{ID: "readme", Text: "README.md", Icon: theme.DocumentIcon()})
	_ = tv.AddNode("docs", widget.TreeViewNode{ID: "api", Text: "api", Icon: theme.FolderIcon()})
	_ = tv.AddNode("api", widget.TreeViewNode{ID: "spec", Text: "spec.yaml", Icon: theme.DocumentIcon()})
	_ = tv.AddNode("", widget.TreeViewNode{ID: "tests", Text: "tests", Icon: theme.FolderIcon()})
	_ = tv.AddNode("tests", widget.TreeViewNode{ID: "main_test.go", Text: "main_test.go", Icon: theme.DocumentIcon()})
	_ = tv.AddNode("", widget.TreeViewNode{ID: "go.mod", Text: "go.mod", Icon: theme.FileIcon()})
	_ = tv.AddNode("", widget.TreeViewNode{ID: "go.sum", Text: "go.sum", Icon: theme.FileIcon()})
	_ = tv.AddNode("", widget.TreeViewNode{ID: "Makefile", Text: "Makefile", Icon: theme.FileIcon()})

	tv.OpenBranch("src")
	tv.OpenBranch("docs")

	return tv
}
