package main

import (
	"strconv"
	"testing"
)

func TestHullSizesAreAscendingNumbers(t *testing.T) {
	previous := 0
	for _, size := range hullSizes {
		tons, err := strconv.Atoi(size)
		if err != nil {
			t.Fatalf("hull size %q is not a number: %v", size, err)
		}
		if tons <= previous {
			t.Errorf("hull size %d follows %d", tons, previous)
		}
		previous = tons
	}
}

func TestHullSections(t *testing.T) {
	// Each limit is the first tonnage that needs one more section.
	limits := []int{
		2000, 10000, 40000, 200000, 700000, 1500000, 2500000, 4000000, 6000000,
		9000000, 15000000, 22000000, 30000000, 40000000,
	}
	for i, limit := range limits {
		if got := (hull{tons: limit - 1}).getSections(); got != i+1 {
			t.Errorf("%d tons: %d sections, want %d", limit-1, got, i+1)
		}
		if got := (hull{tons: limit}).getSections(); got != i+2 {
			t.Errorf("%d tons: %d sections, want %d", limit, got, i+2)
		}
	}
}

func TestHullSizeClasses(t *testing.T) {
	for _, tc := range []struct {
		tons           int
		small, capital bool
	}{
		{100, true, false},
		{499, true, false},
		{500, false, false},
		{999, false, false},
		{1000, false, true},
	} {
		h := hull{tons: tc.tons}
		if h.isSmall() != tc.small || h.isCapital() != tc.capital {
			t.Errorf("%d tons: small=%v capital=%v, want %v %v",
				tc.tons, h.isSmall(), h.isCapital(), tc.small, tc.capital)
		}
	}
}

func TestArmorRange(t *testing.T) {
	setupUI(t)
	previous := 0
	for offset := range techLevels {
		techDetails.offset = offset
		armor := hullDetails.getArmorRangeFromTech()
		if armor[0] != "None" {
			t.Errorf("tech %d: first choice %q, want None", offset, armor[0])
		}
		for i, choice := range armor[1:] {
			if choice != strconv.Itoa(i+1) {
				t.Errorf("tech %d: choice %d is %q", offset, i+1, choice)
			}
		}
		if len(armor) <= previous {
			t.Errorf("tech %d: %d choices, no more than the %d of the level below", offset, len(armor), previous)
		}
		previous = len(armor)
	}
}

func TestArmorChanged(t *testing.T) {
	setupUI(t)

	hullDetails.armorChanged("5")
	if !hullDetails.isArmored || hullDetails.armor != 5 || hullDetails.armorString != "5" {
		t.Errorf("after choosing 5: %+v", hullDetails)
	}
	if hullDetails.getArmorTons() <= 0 {
		t.Error("armor should use tonnage")
	}

	before := hullDetails
	hullDetails.armorChanged("not a number")
	if hullDetails != before {
		t.Errorf("invalid armor changed the hull: %+v", hullDetails)
	}

	hullDetails.armorChanged("None")
	if hullDetails.isArmored || hullDetails.armor != 0 || hullDetails.getArmorTons() != 0 {
		t.Errorf("after choosing None: %+v", hullDetails)
	}
	if armorLabel.Text != "Unarmored" {
		t.Errorf("armor label %q, want Unarmored", armorLabel.Text)
	}
}
