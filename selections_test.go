package main

import (
	"slices"
	"strconv"
	"strings"
	"testing"
)

// These tests go through the widgets, as a user would.

func TestHullSelectionResizesShip(t *testing.T) {
	setupUI(t)
	hullSelect.SetSelected("5000")

	if hullDetails.tons != 5000 || hullDetails.tonString != "5000" {
		t.Fatalf("hull = %+v, want 5000 tons", hullDetails)
	}
	assertClose(t, "maneuver tons", drives.m.tons, 62.5)
	assertClose(t, "power tons", drives.p.tons, 100)
	if staffStateroom.count != 10 {
		t.Errorf("crew = %d, want 10", staffStateroom.count)
	}
	assertClose(t, "cargo", getCargo(), 5000-getTons())
	if !strings.HasPrefix(summaryLabel.Text, "Hull tonnage: 5000 ") {
		t.Errorf("summary not updated: %q", summaryLabel.Text)
	}
}

func TestHullSelectionKeepsArmor(t *testing.T) {
	setupUI(t)
	armorSelect.SetSelected("5")
	hullSelect.SetSelected("5000")
	if !hullDetails.isArmored || hullDetails.armor != 5 {
		t.Errorf("armor lost: %+v", hullDetails)
	}
}

func TestTechSelection(t *testing.T) {
	setupUI(t)
	techSelect.SetSelected("L")
	if techDetails.level != "L" || techDetails.offset != tlL {
		t.Fatalf("tech = %+v, want L", techDetails)
	}
	assertClose(t, "electronics tons", electronics.getTons(), 3.3+computerMass[2])

	pSelect.SetSelected("4")
	jSelect.SetSelected("4")
	best := armorSelect.Options[len(armorSelect.Options)-1]
	armorSelect.SetSelected(best)
	electronicsSelect.SetSelected(AdvancedMilitaryElectronics.description)
	if drives.j.perf != 4 || strconv.Itoa(hullDetails.armor) != best ||
		electronics.description != AdvancedMilitaryElectronics.description {
		t.Fatalf("tech L choices not applied: %+v %+v %s", drives, hullDetails, electronics.description)
	}

	// Going back down has to drop everything tech A does not support.
	techSelect.SetSelected("A")
	if drives.j.perf != 0 || drives.j.tons != 0 || drives.j.cost != 0 || jSelect.Selected != "0" {
		t.Errorf("jump drive kept at tech A: %+v, selection %q", drives.j, jSelect.Selected)
	}
	if armorSelect.Selected != strconv.Itoa(hullDetails.armor) ||
		!slices.Contains(armorSelect.Options, armorSelect.Selected) {
		t.Errorf("armor %d, selection %q, choices %v", hullDetails.armor, armorSelect.Selected, armorSelect.Options)
	}
	if electronics.description != CommercialElectronics.description ||
		electronicsSelect.Selected != CommercialElectronics.description {
		t.Errorf("electronics %q, selection %q", electronics.description, electronicsSelect.Selected)
	}
}

func TestDriveSelectionsApply(t *testing.T) {
	setupUI(t)
	techSelect.SetSelected("L")
	pSelect.SetSelected("3")
	jSelect.SetSelected("3")
	mSelect.SetSelected("1")

	want := driveDetails{
		j: drive{40, 80, 3, 1}, m: drive{10, 5, 1, 0}, p: drive{25, 12.5, 3, 0}, fuel: 43,
	}
	for _, tc := range []struct {
		name      string
		got, want drive
	}{{"jump", drives.j, want.j}, {"maneuver", drives.m, want.m}, {"power", drives.p, want.p}} {
		if tc.got.perf != tc.want.perf {
			t.Errorf("%s = %d, want %d", tc.name, tc.got.perf, tc.want.perf)
		}
		assertClose(t, tc.name+" tons", tc.got.tons, tc.want.tons)
		assertClose(t, tc.name+" cost", tc.got.cost, tc.want.cost)
	}
	assertClose(t, "total", drives.getTons(), 40+10+25+43)
}

func TestEveryDriveSelectionIsSafe(t *testing.T) {
	setupUI(t)
	for _, level := range techLevels {
		techSelect.SetSelected(level)
		for _, power := range powerSelections {
			pSelect.SetSelected(power)
			if strconv.Itoa(drives.p.perf) != power {
				t.Fatalf("power plant = %d, want %s", drives.p.perf, power)
			}
			for _, choice := range driveSelections {
				jSelect.SetSelected(choice)
				mSelect.SetSelected(choice)
				if drives.j.perf > drives.p.perf || drives.m.perf > drives.p.perf {
					t.Fatalf("tech %s: J-%d M-%d exceed P-%s", level, drives.j.perf, drives.m.perf, power)
				}
				if jSelect.Selected != strconv.Itoa(drives.j.perf) || mSelect.Selected != strconv.Itoa(drives.m.perf) {
					t.Fatalf("tech %s: showing J-%s M-%s for J-%d M-%d",
						level, jSelect.Selected, mSelect.Selected, drives.j.perf, drives.m.perf)
				}
			}
		}
	}
}

func TestAntimatterToggle(t *testing.T) {
	setupUI(t)
	before := getTons()
	amCheck.SetChecked(true)
	if !drives.anti {
		t.Fatal("antimatter not applied")
	}
	assertClose(t, "fuel", drives.fuel, 4.3)
	assertClose(t, "tons", getTons(), before-38.7)
	amCheck.SetChecked(false)
	assertClose(t, "fuel after clearing", drives.fuel, 43)
}

func TestElectronicsSelection(t *testing.T) {
	setupUI(t)
	hullSelect.SetSelected("900")
	electronicsSelect.SetSelected(LowElectronics.description)
	if electronics.description != LowElectronics.description || electronics.computer != 1 {
		t.Fatalf("suite %q with computer %d", electronics.description, electronics.computer)
	}
	if computerSelect.Selected != "1" {
		t.Errorf("computer selection %q, want 1", computerSelect.Selected)
	}
	assertClose(t, "tons", electronics.getTons(), 3+computerMass[1])

	computerSelect.SetSelected("4")
	assertClose(t, "tons with model 4", electronics.getTons(), 3+computerMass[4])

	// Low end suites are not offered on capital ships.
	hullSelect.SetSelected("1000")
	if electronics.description != CommercialElectronics.description {
		t.Errorf("suite %q on a capital ship", electronics.description)
	}
	electronicsSelect.SetSelected(CommercialWithArrayElectronics.description)
	if !electronics.array {
		t.Error("sensor array suite not applied")
	}
}
