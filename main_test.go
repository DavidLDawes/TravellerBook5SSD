package main

import (
	"fmt"
	"testing"
)

func TestSetupBuildsEveryControl(t *testing.T) {
	setupUI(t)
	// tech, hull, armor, jump, maneuver, power, antimatter, weeks
	if got := len(settings.Items); got != 8 {
		t.Errorf("%d settings, want 8", got)
	}
	// electronics, computer, staterooms, low berths
	if got := len(secondSettings.Items); got != 4 {
		t.Errorf("%d second settings, want 4", got)
	}
}

func TestShipTotals(t *testing.T) {
	setupUI(t)
	// M-2 12.5, P-2 20, no jump drive at tech A so fuel is 10,
	// commercial electronics 6, model 2 computer 3, crew berths 15
	assertClose(t, "tons", getTons(), 66.5)
	assertClose(t, "cargo", getCargo(), 1000-66.5)
	// M-2 6.25, P-2 10, electronics 6, computer 12, berths 5
	assertClose(t, "cost", getCost(), 39.25)
}

func TestSummaryFollowsBerths(t *testing.T) {
	setupUI(t)
	before := getCargo()
	stateroomsChanged(10)
	assertClose(t, "cargo", getCargo(), before-40)
	want := fmt.Sprintf("Hull tonnage: 1000 - %.1f tons used, leaving %.1f tons for cargo", getTons(), getCargo())
	if summaryLabel.Text != want {
		t.Errorf("summary %q, want %q", summaryLabel.Text, want)
	}
}
