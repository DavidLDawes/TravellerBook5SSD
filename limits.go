package main

import (
	"fmt"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// overweightTolerance hides float rounding; tonnage is shown to one decimal.
const overweightTolerance = 0.05

var overweightLabel = newOverweightLabel()

func newOverweightLabel() *widget.Label {
	label := widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	label.Importance = widget.DangerImportance
	label.Hide()

	return label
}

func isOverweight() bool {
	return getCargo() < -overweightTolerance
}

// updateOverweightWarning shows the warning while the ship is over its tonnage.
func updateOverweightWarning() {
	if !isOverweight() {
		overweightLabel.Hide()

		return
	}
	overweightLabel.SetText(fmt.Sprintf("OVERWEIGHT by %.1f tons\nIncreases are blocked: remove something or use a larger hull",
		-getCargo()))
	overweightLabel.Show()
}

// shipState is everything the user can change, apart from the hull size.
type shipState struct {
	tech                tech
	hull                hull
	drives              driveDetails
	electronics         electronicsDetails
	staterooms, lowOnes int
}

func currentShip() shipState {
	return shipState{techDetails, hullDetails, drives, electronics, stateroom.count, low.count}
}

// restore puts back the ship, and the controls and text that show it.
func (s shipState) restore() {
	techDetails, hullDetails, drives, electronics = s.tech, s.hull, s.drives, s.electronics
	stateroom.count, low.count = s.staterooms, s.lowOnes

	// Set the values directly: SetSelected and friends would call the handlers.
	for control, selected := range map[*widget.Select]string{
		techSelect:        techDetails.level,
		armorSelect:       hullDetails.armorString,
		jSelect:           strconv.Itoa(drives.j.perf),
		mSelect:           strconv.Itoa(drives.m.perf),
		pSelect:           strconv.Itoa(drives.p.perf),
		weeksSelect:       strconv.Itoa(drives.weeks),
		electronicsSelect: electronics.description,
		computerSelect:    strconv.Itoa(int(electronics.computer)),
	} {
		control.Selected = selected
		control.Refresh()
	}
	amCheck.Checked = drives.anti
	amCheck.Refresh()
	stateroomSlider.Value = float64(stateroom.count)
	stateroomSlider.Refresh()
	lowBerthSlider.Value = float64(low.count)
	lowBerthSlider.Refresh()

	techDetails.setTech(techDetails.level)
	hullDetails.techLimitsChanged()
	hullDetails.updateArmorDetails()
	drives.updateDrives()
	electronics.refreshSelections()
	computerLabel.SetText(electronics.updateComputer())
	updateBerths()
}

// limited wraps a control's handler so that, once the ship is overweight, any
// choice that adds mass is undone. The change that first makes the ship
// overweight is allowed. The hull is not limited, since it is what has to grow.
func limited[T any](change func(T)) func(T) {
	return func(choice T) {
		overweight, tons, before := isOverweight(), getTons(), currentShip()
		change(choice)
		if overweight && getTons() > tons {
			before.restore()
		}
	}
}
