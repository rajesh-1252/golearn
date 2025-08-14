package terminal

import (
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"

	tvieweg "learn/api/terminal/tviewEg"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func scrollableText() {
	app := tview.NewApplication()
	textView := tview.NewTextView().SetText("hello this is a text view").SetChangedFunc(func() {
		app.Draw()
	})
	if err := app.SetRoot(textView, true).Run(); err != nil {
		panic(err)
	}
}

func table() {
	app := tview.NewApplication()

	table := tview.NewTable()

	table.SetBorder(true)
	table.SetCell(0, 0, tview.NewTableCell("name"))
	table.SetCell(0, 1, tview.NewTableCell("age"))
	table.SetCell(0, 2, tview.NewTableCell("marks"))

	for i := 1; i < 10; i++ {
		table.SetCell(i, 0, tview.NewTableCell("madhan"))
		table.SetCell(i, 1, tview.NewTableCell("26"))
		table.SetCell(i, 2, tview.NewTableCell("88"))
	}

	if err := app.SetRoot(table, true).Run(); err != nil {
		panic(err)
	}
}

func selectionExample() {
	app := tview.NewApplication()
	list := tview.NewList()
	textView := tview.NewTextView().SetDynamicColors(true).SetWrap(true)

	currentDir, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}

	// Helper to load files/folders and populate list
	var loadDir func(dir string)
	loadDir = func(dir string) {
		list.Clear()

		// Add "Go Back" option if not root
		if dir != "/" && dir != filepath.VolumeName(dir)+`\` {
			list.AddItem("..", "Go to parent directory", 'b', func() {
				parent := filepath.Dir(dir)
				loadDir(parent)
			})
		}

		files, err := ioutil.ReadDir(dir)
		if err != nil {
			textView.SetText(fmt.Sprintf("Error reading directory: %v", err))
			return
		}

		for _, file := range files {
			name := file.Name()
			desc := "File"
			if file.IsDir() {
				desc = "Directory"
			}
			// Capture variable for closure
			filePath := filepath.Join(dir, name)

			list.AddItem(name, desc, 0, func() {
				if file.IsDir() {
					loadDir(filePath)
					textView.SetText(fmt.Sprintf("Entered directory: [yellow]%s", filePath))
				} else {
					// Read and display file contents (limit size)
					content, err := ioutil.ReadFile(filePath)
					if err != nil {
						textView.SetText(fmt.Sprintf("Error reading file: %v", err))
					} else {
						display := string(content)
						if len(display) > 1000 {
							display = display[:1000] + "\n\n[gray](File too large to display completely)[-]"
						}
						textView.SetText(fmt.Sprintf("[green]File: %s\n\n%s", filePath, display))
					}
				}
			})
		}
	}

	loadDir(currentDir)

	// Layout: Left side list, right side file contents
	flex := tview.NewFlex().
		AddItem(list, 0, 1, true).
		AddItem(textView, 0, 2, false)

	if err := app.SetRoot(flex, true).EnableMouse(true).Run(); err != nil {
		panic(err)
	}
}

func selectionList() {
	app := tview.NewApplication()
	list := tview.NewList()
	list.AddItem("option1 ", " hello this is the first item", '1', func() {
		fmt.Println("hello")
	})

	list.AddItem("option2", "this is option 2", '2', func() {
		fmt.Println("hello from option 2")
	})

	if err := app.SetRoot(list, true).Run(); err != nil {
		panic(err)
	}
}

func treeView() {
	app := tview.NewApplication()

	root := tview.NewTreeNode("root")
	child1 := tview.NewTreeNode("child 1")
	child2 := tview.NewTreeNode("child 2")
	root.AddChild(child1).AddChild(child2)

	tree := tview.NewTreeView().SetRoot(root).SetCurrentNode(root)

	if err := app.SetRoot(tree, true).Run(); err != nil {
		panic(err)
	}
}

func layout() {
	app := tview.NewApplication()

	header := tview.NewTextView()
	header.SetText("[::b]Header - Transparent Background[::-]")
	header.SetTextColor(tcell.ColorYellow)
	header.SetBackgroundColor(tcell.ColorDefault)
	header.SetTextAlign(tview.AlignCenter)

	content := tview.NewTextView()
	content.SetText("Content area\nWith transparent background")
	content.SetTextColor(tcell.ColorWhite)
	content.SetBackgroundColor(tcell.ColorDefault)

	flex := tview.NewFlex().SetDirection(tview.FlexRow)
	flex.SetBackgroundColor(tcell.ColorDefault)
	flex.AddItem(header, 3, 1, false)
	flex.AddItem(content, 0, 10, true)

	if err := app.SetRoot(flex, true).Run(); err != nil {
		panic(err)
	}
}

func TviewBasic() {
	tvieweg.FocusManagement()
}
