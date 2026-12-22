package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

var (
	saveButton = widget.NewButton("Save", saveMe)
	loadButton = widget.NewButton("Load", loadMe)
	// We have plenty of setttings so break 'em into 2
	settings       *widget.Form
	secondSettings *widget.Form
	// and all the details in one panel after that
	details    *fyne.Container
	noneString = "None"
)

func saveMe() {
}

func loadMe() {
}
