package terminal

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func ShortCuts() {
	app := tview.NewApplication()

	app.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyCtrlC:
			app.Stop()
			return nil
		case tcell.KeyTab:
			fmt.Println("Tab is pressed")
			return nil
		case tcell.KeyRune:
			switch event.Rune() {
			case 'j':
				fmt.Println("go down")
				return nil
			}
		}
		return event
	})

	header := tview.NewTextView().SetText("hello world")

	if err := app.SetRoot(header, true).Run(); err != nil {
		panic(err)
	}
}
