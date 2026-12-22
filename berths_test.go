package main

import "testing"

func TestOperationsCrewByHullSize(t *testing.T) {
	setupUI(t)
	for _, tc := range []struct{ tons, want int }{
		{999, 2},
		{1000, 5},
		{4999, 5},
		{5000, 10},
		{25000, 19},
		{100000, 28},
		{500000, 46},
		{2500000, 96},
		{5000000, 190},
		{10000000, 308},
		{25000000, 490},
	} {
		hullDetails.tons = tc.tons
		if got, _ := getOperationsCrew(); got != tc.want {
			t.Errorf("%d tons: crew %d, want %d", tc.tons, got, tc.want)
		}
	}
}

func TestStewards(t *testing.T) {
	for _, tc := range []struct {
		staff, want int
		description string
	}{
		{0, 1, "1 stewards"},
		{7, 1, "1 stewards"},
		{8, 2, "2 stewards"},
	} {
		if got, description := getBerthsCrew(tc.staff); got != tc.want || description != tc.description {
			t.Errorf("staff %d: %d, %q", tc.staff, got, description)
		}
	}
}

func TestBerthsLookup(t *testing.T) {
	if got := getBerthsDetails("Low Berth"); got != low {
		t.Errorf("got %+v, want %+v", got, low)
	}
	if got := getBerthsDetails("Hammock"); got != (berthDetails{}) {
		t.Errorf("unknown berth returned %+v", got)
	}
}

func TestBerthSlidersUpdateTotals(t *testing.T) {
	setupUI(t)
	// The default 1000 ton hull has 5 operations crew in staff staterooms.
	assertClose(t, "crew only tons", berths.getTons(), 15)
	assertClose(t, "crew only cost", berths.getCost(), 5)

	stateroomsChanged(10)
	lowBerthChanged(20)
	assertClose(t, "tons", berths.getTons(), 15+40+10)
	assertClose(t, "cost", berths.getCost(), 5+10+1)

	stateroomsChanged(0)
	lowBerthChanged(0)
	assertClose(t, "tons after clearing", berths.getTons(), 15)
}
