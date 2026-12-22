package main

import (
	"reflect"
	"strings"
	"testing"

	"fyne.io/fyne/v2/widget"
)

// overload makes a 100 ton ship that is overweight but has every choice open.
func overload(t *testing.T) {
	t.Helper()
	setupUI(t)
	techSelect.SetSelected("L")
	hullSelect.SetSelected("100")
	pSelect.SetSelected("4")
	jSelect.SetSelected("2")
	amCheck.SetChecked(true)
	if isOverweight() {
		t.Fatalf("overweight too early: cargo %v", getCargo())
	}
	stateroomSlider.SetValue(50)
	if stateroom.count != 50 || !isOverweight() {
		t.Fatalf("the change that goes over should apply: %d staterooms, cargo %v", stateroom.count, getCargo())
	}
}

func TestOverweightWarning(t *testing.T) {
	setupUI(t)
	if overweightLabel.Visible() {
		t.Error("warning shown on the default ship")
	}
	overload(t)
	if !overweightLabel.Visible() || overweightLabel.Importance != widget.DangerImportance ||
		!strings.HasPrefix(overweightLabel.Text, "OVERWEIGHT by ") {
		t.Errorf("warning visible=%v, text %q", overweightLabel.Visible(), overweightLabel.Text)
	}
	stateroomSlider.SetValue(0)
	if isOverweight() || overweightLabel.Visible() {
		t.Errorf("warning kept with cargo %v", getCargo())
	}
}

func TestOverweightBlocksIncreases(t *testing.T) {
	for name, increase := range map[string]func(){
		"staterooms":  func() { stateroomSlider.SetValue(51) },
		"low berths":  func() { lowBerthSlider.SetValue(10) },
		"jump":        func() { jSelect.SetSelected("4") },
		"maneuver":    func() { mSelect.SetSelected("4") },
		"power":       func() { pSelect.SetSelected("9") },
		"weeks":       func() { weeksSelect.SetSelected("6") },
		"antimatter":  func() { amCheck.SetChecked(false) },
		"armor":       func() { armorSelect.SetSelected("5") },
		"electronics": func() { electronicsSelect.SetSelected(MilitaryElectronics.description) },
		"computer":    func() { computerSelect.SetSelected("9") },
		"tech":        func() { techSelect.SetSelected("G") },
	} {
		t.Run(name, func(t *testing.T) {
			overload(t)
			before, controls, tons := currentShip(), shownChoices(), getTons()
			increase()
			if after := currentShip(); !reflect.DeepEqual(after, before) {
				t.Errorf("ship changed from %+v to %+v", before, after)
			}
			if after := shownChoices(); !reflect.DeepEqual(after, controls) {
				t.Errorf("controls changed from %v to %v", controls, after)
			}
			assertClose(t, "tons", getTons(), tons)
		})
	}
}

func TestOverweightAllowsReductions(t *testing.T) {
	overload(t)
	stateroomSlider.SetValue(40)
	jSelect.SetSelected("1")
	mSelect.SetSelected("0")
	if stateroom.count != 40 || drives.j.perf != 1 || drives.m.perf != 0 || !isOverweight() {
		t.Errorf("reductions blocked: %d staterooms, J-%d, M-%d", stateroom.count, drives.j.perf, drives.m.perf)
	}
	hullSelect.SetSelected("1000")
	if hullDetails.tons != 1000 || isOverweight() {
		t.Errorf("larger hull blocked: %d tons, cargo %v", hullDetails.tons, getCargo())
	}
	stateroomSlider.SetValue(60)
	if stateroom.count != 60 {
		t.Error("increase still blocked with cargo space available")
	}
}

func shownChoices() []any {
	return []any{
		techSelect.Selected, hullSelect.Selected, armorSelect.Selected, jSelect.Selected, mSelect.Selected,
		pSelect.Selected, weeksSelect.Selected, electronicsSelect.Selected, computerSelect.Selected,
		amCheck.Checked, stateroomSlider.Value, lowBerthSlider.Value, armorSelect.Options, electronicsSelect.Options,
		driveLabel.Text, armorLabel.Text, electronicsLabel.Text, computerLabel.Text, sum.Text, detailTech.Text,
		summaryLabel.Text, overweightLabel.Text,
	}
}
