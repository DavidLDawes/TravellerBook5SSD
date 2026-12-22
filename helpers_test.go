package main

import (
	"os"
	"testing"

	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// TestMain installs Fyne's headless test driver so widgets work without a display.
func TestMain(m *testing.M) {
	test.NewApp()
	os.Exit(m.Run())
}

// setupUI builds the same widgets main() does and restores the package level
// design state when the test ends, so tests do not affect each other.
func setupUI(t *testing.T) {
	t.Helper()

	oldTech, oldHull, oldDrives, oldElectronics := techDetails, hullDetails, drives, electronics
	oldStaterooms, oldLow, oldStaff := stateroom.count, low.count, staffStateroom.count
	oldTons, oldCost := berthTons, berthCost
	t.Cleanup(func() {
		techDetails, hullDetails, drives, electronics = oldTech, oldHull, oldDrives, oldElectronics
		stateroom.count, low.count, staffStateroom.count = oldStaterooms, oldLow, oldStaff
		berthTons, berthCost = oldTons, oldCost
	})

	settings = widget.NewForm()
	secondSettings = widget.NewForm()
	details = container.NewVBox()

	techDetails.init(settings, details)
	hullDetails.init(settings, details)
	drives.init(settings, details)
	electronics.init(secondSettings, details)
	berths.init(secondSettings, details)
	summary.init(settings, details)
}

func assertClose(t *testing.T, name string, got, want float32) {
	t.Helper()
	if diff := got - want; diff > 0.001 || diff < -0.001 {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}
