package tvieweg

import (
	"fmt"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func WidgetComposition() {
	app := tview.NewApplication()

	header := tview.NewTextView().
		SetText("Dynamic Dashboard").
		SetTextAlign(tview.AlignCenter).
		SetDynamicColors(true)

	footer := tview.NewTextView().
		SetText("[yellow]Press Q to Quit").
		SetTextAlign(tview.AlignCenter)

	sidebar := tview.NewList().
		AddItem("Home", "", 'h', nil).
		AddItem("Settings", "", 's', nil)

	// ✅ This is a TextView, NOT a Box
	mainContent := tview.NewTextView().
		SetTextAlign(tview.AlignCenter).
		SetDynamicColors(true)

	// Layout
	contentFlex := tview.NewFlex().
		AddItem(sidebar, 20, 0, true).
		AddItem(mainContent, 0, 1, false)

	layout := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(header, 3, 0, false).
		AddItem(contentFlex, 0, 1, true).
		AddItem(footer, 1, 0, false)

	app.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Rune() == 'q' {
			app.Stop()
		}
		return event
	})

	// Live updates
	go func() {
		counter := 0
		for {
			time.Sleep(time.Second)
			counter++
			app.QueueUpdateDraw(func() {
				mainContent.SetText(fmt.Sprintf("[green]Counter:[white] %d", counter))
			})
		}
	}()

	if err := app.SetRoot(layout, true).Run(); err != nil {
		panic(err)
	}
}
