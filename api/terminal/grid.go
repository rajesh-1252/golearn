package terminal

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func Grid() {
	app := tview.NewApplication()

	// Create some text widgets so we can see where things go
	header := tview.NewTextView().SetText("HEADER").SetTextAlign(tview.AlignCenter)
	header.SetBackgroundColor(tcell.ColorBlue)

	left := tview.NewTextView().SetText("LEFT PANEL").SetTextAlign(tview.AlignCenter)
	left.SetBackgroundColor(tcell.ColorGreen)

	mainContent := tview.NewTextView().SetText("MAIN CONTENT").SetTextAlign(tview.AlignCenter)
	mainContent.SetBackgroundColor(tcell.ColorYellow)

	footer := tview.NewTextView().SetText("FOOTER").SetTextAlign(tview.AlignCenter)
	footer.SetBackgroundColor(tcell.ColorRed)

	// Create the grid layout
	grid := tview.NewGrid().
		SetRows(3, 0, 3). // Top row = 3 high, middle flexible, bottom 3 high
		SetColumns(30, 0) // First col fixed width 30, second flexible

	// Play with AddItem positions here:
	grid.AddItem(header, 0, 0, 1, 2, 0, 0, false)     // Top row, both cols
	grid.AddItem(left, 1, 0, 1, 1, 0, 0, false)       // Middle row, left col
	grid.AddItem(mainContent, 1, 1, 1, 1, 0, 0, true) // Middle row, right col
	grid.AddItem(footer, 2, 0, 1, 2, 0, 0, false)     // Bottom row, both cols

	// Show instructions in main content
	mainContent.SetText(`MAIN CONTENT
Try changing grid.AddItem parameters in code:

AddItem(widget,
   row,     // starting row index
   col,     // starting col index
   rowSpan, // rows to cover
   colSpan, // cols to cover
   minHeight,
   minWidth,
   focus
)`)

	if err := app.SetRoot(grid, true).EnableMouse(true).Run(); err != nil {
		panic(err)
	}
}
