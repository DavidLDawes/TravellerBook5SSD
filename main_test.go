package main

import (
	"fmt"
	"testing"
)

func TestSetupBuildsEveryControl(t *testing.T) {
	setupUI(t)
	// tech, hull, armor, jump, maneuver, power, antimatter
	if got := len(settings.Items); got != 7 {
		t.Errorf("%d settings, want 7", got)
	}
	// electronics, computer, staterooms, low berths
	if got := len(secondSettings.Items); got != 4 {
		t.Errorf("%d second settings, want 4", got)
	}
}

func TestShipTotals(t *testing.T) {
	setupUI(t)
	// Drives and fuel 55.5, commercial electronics 6, model 2 computer 3, crew berths 15
	assertClose(t, "tons", getTons(), 79.5)
	assertClose(t, "cargo", getCargo(), 1000-79.5)
	// Drives 15.3, electronics 6, computer 12, berths 5
	assertClose(t, "cost", getCost(), 38.3)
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
