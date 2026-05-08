package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
)

func main() {
	a := app.New()
	w := a.NewWindow("Chấm Công")
	w.Resize(fyne.NewSize(300, 260))
	w.SetFixedSize(true)

	newAppUI(w)

	w.ShowAndRun()
}
