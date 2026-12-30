//go:build ignore

package pages

import (
	"fmt"
	"slices"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"

	"github.com/belluikit/bellui/x/tables/v2"
)

// unreadMark is the Unread column's cell for a message not yet read.
const unreadMark = "•"

// sampleInbox is the Swipe tab's messages, newest first.
func sampleInbox() []map[string]any {
	senders := []string{
		"Ana Costa", "Build bot", "Ben Okafor", "Calendar", "Dana Lee",
		"Support", "Eli Novak", "Newsletter", "Fatima Rahman", "Gus Weber",
	}
	subjects := []string{
		"Lunch on Friday?", "Nightly build passed", "Notes from the review",
		"Reminder: design sync at 10:00", "Photos from the trip", "Your ticket was answered",
		"Draft for the release post", "This week in Bellui", "Can you check my numbers?",
		"Moving the meeting",
	}
	inbox := make([]map[string]any, 30)
	for i := range inbox {
		mark := ""
		if i%3 != 2 {
			mark = unreadMark
		}
		inbox[i] = map[string]any{
			"unread":  mark,
			"from":    senders[i%len(senders)],
			"subject": subjects[(i*7)%len(subjects)],
		}
	}
	return inbox
}

// makeSwipeTab is an inbox whose rows slide sideways to show buttons, as a
// mail app's do (bellui#1483). Reply is on the leading side. Delete and
// Mark read are on the trailing side, and a swipe most of the way across
// deletes at once. The same actions are in the context menu, for a mouse,
// and are each cell's actions for a screen reader.
func makeSwipeTab() core.CanvasObject {
	inbox := sampleInbox()
	status := widget.NewLabel("Last action: none yet.")
	status.SetWrapping(bellui.TextWrapWord)

	grid := tables.NewDataGrid(
		[]*tables.ColumnDef{
			// The dot says what the column is, so its header is blank. A
			// screen reader and the column menu still call it "Unread".
			{Field: "unread", HeaderName: "Unread", HideHeaderText: true, Width: 36, Align: tables.AlignCenter},
			{Field: "from", HeaderName: "From", Width: 130},
			// Subject takes the width the others leave.
			{Field: "subject", HeaderName: "Subject", Flex: 1, MinWidth: 180},
		},
		func() int { return len(inbox) },
		func(row int) any { return inbox[row] },
	)

	grid.LeadingSwipeActions = func(int) []tables.RowSwipeAction {
		return []tables.RowSwipeAction{{
			Label:      "Reply",
			Icon:       theme.MailReplyIcon(),
			Importance: widget.HighImportance,
			OnTriggered: func(row int) {
				status.SetText(fmt.Sprintf("Last action: reply to %s.", inbox[row]["from"]))
			},
		}}
	}
	// The first action of a side is the outermost; only it can be FullSwipe.
	grid.TrailingSwipeActions = func(row int) []tables.RowSwipeAction {
		read := tables.RowSwipeAction{
			Label: "Mark read",
			Icon:  theme.VisibilityIcon(),
			OnTriggered: func(row int) {
				inbox[row]["unread"] = ""
				grid.RefreshData()
				status.SetText(fmt.Sprintf("Last action: marked %q read.", inbox[row]["subject"]))
			},
		}
		if inbox[row]["unread"] == "" {
			read = tables.RowSwipeAction{
				Label: "Mark unread",
				Icon:  theme.VisibilityOffIcon(),
				OnTriggered: func(row int) {
					inbox[row]["unread"] = unreadMark
					grid.RefreshData()
					status.SetText(fmt.Sprintf("Last action: marked %q unread.", inbox[row]["subject"]))
				},
			}
		}
		return []tables.RowSwipeAction{
			{
				Label:      "Delete",
				Icon:       theme.DeleteIcon(),
				Importance: widget.DangerImportance,
				FullSwipe:  true,
				OnTriggered: func(row int) {
					subject := inbox[row]["subject"]
					inbox = slices.Delete(inbox, row, row+1)
					grid.RefreshData()
					status.SetText(fmt.Sprintf("Last action: deleted %q.", subject))
				},
			},
			read,
		}
	}

	restore := widget.NewButtonWithIcon("Restore inbox", theme.ViewRefreshIcon(), func() {
		inbox = sampleInbox()
		grid.RefreshData()
		status.SetText("Last action: inbox restored.")
	})

	info := note("Swipe a row sideways on a touch screen, or with two fingers on a Mac trackpad. " +
		"Swipe right to reply. Swipe left for Delete and Mark read, or most of the way across to delete at once. " +
		"With a mouse, right-click a row for the same actions.")
	top := container.NewVBox(info, container.NewBorder(nil, nil, nil, restore, status))
	return container.NewBorder(top, nil, nil, nil, grid)
}
