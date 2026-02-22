package main

import (
	"fmt"
	"math/rand"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func main() {
	// Create a new Fyne application instance
	a := app.New()

	// Create a new window and set its title
	w := a.NewWindow("Hello First Window : Fyne")
	// Set a default size for the window
	w.Resize(fyne.NewSize(400, 300))

	// Create a label widget with the text "Hello, World!"
	label := widget.NewLabel("Hello, World!")

	// Welcome messages for random selection
	welcomes := []string{
		"Welcome :)",
		"Glad you're here!",
		"Greetings, traveler!",
		"Howdy, partner!",
		"Aloha!",
	}

	// Create a button widget
	button := widget.NewButton("Click Me!", func() {
		// Change welcome text to something random each time the button is clicked
		msg := welcomes[rand.Intn(len(welcomes))]
		label.SetText(msg)
	})

	// Create another button widget
	exitButton := widget.NewButton("Exit", func() {
		// Show a confirmation dialog before exiting
		dialog.ShowConfirm("Exit", "Are you sure you want to quit?", func(ok bool) {
			if ok {
				// Add time before exiting and display the exit timer
				go func() {
					for i := 3; i > 0; i-- {
						count := i
						// UI updates MUST happen on the main thread
						fyne.Do(func() {
							label.SetText(fmt.Sprintf("Exiting in %d...", count))
						})
						time.Sleep(1 * time.Second)
					}
					// Quitting the app must also happen on the main thread
					fyne.Do(func() {
						a.Quit()
					})
				}()
			}
		}, w)
	})

	// Set the window's content using a vertical box container
	// Buttons are placed in a horizontal box (same line)
	w.SetContent(container.NewVBox(
		label,
		container.NewHBox(
			button,
			exitButton,
		),
	))

	// Show the window and run the application loop
	w.ShowAndRun()
}
