1. Widget Composition & Nesting

    Combine widgets into layouts (Flex, Grid) effectively.

    Understand widget nesting (putting a Flex inside another Flex).

    Learn to reuse widgets (pass them around instead of recreating).

2. Focus Management

    app.SetFocus(widget) to move keyboard focus.

    Use widget.SetInputCapture for local keyboard handling.

    Cycle through focusable widgets (good for forms & dashboards).

3. Event Handling

    Keyboard: Capture global and widget-specific key events.

    Mouse: Some widgets support mouse events (clicking table cells, selecting lists).

    Widget events:

        List → SetSelectedFunc

        Form → AddButton(..., func())

        TreeView → SetSelectedFunc

4. Styling & Theming

    Borders: .SetBorder(true).SetTitle("Title")

    Alignment: .SetTitleAlign(tview.AlignCenter)

    Colors: .SetTextColor(tcell.ColorGreen)

    Dynamic colors: .SetDynamicColors(true) for [red]Colored Text

5. Dynamic Data Updates

    SetText for updating text in TextView.

    SetCell for updating a Table.

    AddItem / RemoveItem for List.

    Use app.QueueUpdateDraw for thread-safe updates from goroutines.

6. Modals & Overlays

    Create popups with tview.NewModal().

    Use tview.NewPages() to layer widgets over each other (modals, loading spinners).

7. Async & Background Work

    Fetch data in a goroutine.

    Update UI with app.QueueUpdateDraw(func() { ... }) so you don’t break the event loop.

8. Advanced Layout Tricks

    Flex grow/shrink: Play with AddItem(widget, fixedSize, proportion, focusable).

    Grid spanning: Add items that span multiple rows/columns.

9. Structuring Large TUIs

    Separate UI creation into functions.

    Keep business logic separate from UI updates.

    Use channels or pub/sub to pass data between goroutines and UI.

10. Real Project Practice

Once you know the above, try building:

    Interactive dashboard (stats updating live).

    Terminal chat client.

    Form-based CRUD tool.

    Tree-based file explorer.
