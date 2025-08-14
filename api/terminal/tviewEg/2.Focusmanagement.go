package tvieweg

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func FocusManagement() {
	app := tview.NewApplication()

	// Create some focusable widgets
	input1 := tview.NewInputField().SetLabel("Name: ")
	input2 := tview.NewInputField().SetLabel("Email: ")
	textView := tview.NewTextView()
	textView.SetDynamicColors(true)
	textView.SetBorder(true)
	textView.SetTitle("Output")

	// Array of widgets for cycling focus
	widgets := []tview.Primitive{input1, input2, textView}
	currentFocus := 0

	// Local keyboard handling for each widget
	input1.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEnter {
			textView.SetText(fmt.Sprintf("[green]Name entered:[white] %s", input1.GetText()))
			return nil
		}
		return event
	})

	input2.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEnter {
			textView.SetText(fmt.Sprintf("[green]Email entered:[white] %s", input2.GetText()))
			return nil
		}
		return event
	})

	// Global keyboard handling for cycling focus
	app.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyTab {
			// Move forward
			currentFocus = (currentFocus + 1) % len(widgets)
			app.SetFocus(widgets[currentFocus])
			return nil
		}
		if event.Key() == tcell.KeyBacktab { // Shift+Tab
			// Move backward
			currentFocus = (currentFocus - 1 + len(widgets)) % len(widgets)
			app.SetFocus(widgets[currentFocus])
			return nil
		}
		return event
	})

	// Layout
	flex := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(input1, 1, 0, true). // First widget focused initially
		AddItem(input2, 1, 0, false).
		AddItem(textView, 5, 0, false)

	// Set initial focus
	app.SetFocus(widgets[currentFocus])

	if err := app.SetRoot(flex, true).Run(); err != nil {
		panic(err)
	}
}
