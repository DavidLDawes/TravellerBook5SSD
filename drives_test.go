package main

import (
	"strings"
	"testing"
)

func TestEngineersFromDriveTonnage(t *testing.T) {
	setupUI(t)
	for _, tc := range []struct {
		offset int
		tons   float32
		want   int
	}{
		{tlA, 0, 0},
		{tlA, 1, 1},
		{tlA, 100, 1},
		{tlA, 101, 2},
		{tlF, 200, 1},
		{tlF, 201, 2},
		{tlG, 250, 1},
		{tlG, 251, 2},
		{tlJ, 425, 1},
		{tlJ, 426, 2},
	} {
		techDetails.offset = tc.offset
		if got := engineersFromDriveTonnage(tc.tons); got != tc.want {
			t.Errorf("tech %d, %v tons: %d engineers, want %d", tc.offset, tc.tons, got, tc.want)
		}
	}
}

func TestGetCrewSumsEveryDrive(t *testing.T) {
	setupUI(t)
	drives.j.tons, drives.m.tons, drives.p.tons = 250, 0, 150
	count, description := getCrew()
	if count != 5 {
		t.Errorf("count = %d, want 5", count)
	}
	want := "3xJump Engineers, 0xManeuver Engineers, 2xPower Engineers\n"
	if description != want {
		t.Errorf("description = %q, want %q", description, want)
	}
}

func TestUpdateDrivesLimits(t *testing.T) {
	setupUI(t)
	for _, tc := range []struct {
		name               string
		offset, j, m, p    int
		jChanged, mChanged bool
		jWant, mWant       string // selection, when changed
	}{
		{"within limits", tlD, 3, 6, 6, false, false, "", ""},
		{"jump limited by tech", tlD, 5, 2, 6, true, false, "3", ""},
		{"no jump drive at tech A", tlA, 1, 2, 6, true, false, "0", ""},
		{"maneuver limited by tech", tlA, 0, 6, 8, false, true, "", "5"},
		{"both limited by power", tlH, 5, 5, 2, true, true, "2", "2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			techDetails.offset = tc.offset
			d := driveDetails{j: drive{perf: tc.j}, m: drive{perf: tc.m}, p: drive{perf: tc.p}}
			jChanged, mChanged := d.updateDrives()
			if jChanged != tc.jChanged || mChanged != tc.mChanged {
				t.Errorf("changed = %v, %v, want %v, %v", jChanged, mChanged, tc.jChanged, tc.mChanged)
			}
			if tc.jChanged && jSelect.Selected != tc.jWant {
				t.Errorf("jump selection %q, want %q", jSelect.Selected, tc.jWant)
			}
			if tc.mChanged && mSelect.Selected != tc.mWant {
				t.Errorf("maneuver selection %q, want %q", mSelect.Selected, tc.mWant)
			}
		})
	}
}

func TestDriveDetailsText(t *testing.T) {
	d := driveDetails{
		j: drive{tons: 20, cost: 40, perf: 1}, p: drive{tons: 15, cost: 30, perf: 1}, fuel: 10,
	}
	want := "Jump Drive J-1, 20.0 tons costing 40.0 MCr\n" +
		"Power Plant P-1, 15.0 tons costing 30.0 MCr\n" +
		"Fuel 10.0 tons costing 1.0 MCr\n"
	if got := d.getDriveDetails(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	d.anti = true
	if got := d.getDriveDetails(); !strings.HasSuffix(got, "Antimatter stacks 10.0 tons costing 200.0 MCr\n") {
		t.Errorf("antimatter missing from %q", got)
	}
}

func TestDriveTotals(t *testing.T) {
	d := driveDetails{
		j: drive{tons: 1, cost: 10}, m: drive{tons: 2, cost: 20}, p: drive{tons: 3, cost: 30}, fuel: 4,
	}
	assertClose(t, "tons", d.getTons(), 10)
	assertClose(t, "cost", d.getCost(), 60)
}

func TestDriveIndexRoundTrip(t *testing.T) {
	for i, letter := range TrvIndex {
		if got := drives.getIndexFromDrive(letter); got != i {
			t.Errorf("getIndexFromDrive(%q) = %d, want %d", letter, got, i)
		}
		if got := drives.getDriveFromIndex(i); got != letter {
			t.Errorf("getDriveFromIndex(%d) = %q, want %q", i, got, letter)
		}
	}
	// I and O are skipped in Traveller lettering
	for _, letter := range []string{"I", "O", ""} {
		if got := drives.getIndexFromDrive(letter); got != -1 {
			t.Errorf("getIndexFromDrive(%q) = %d, want -1", letter, got)
		}
	}
}
