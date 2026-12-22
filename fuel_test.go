package main

import "testing"

func TestFuel(t *testing.T) {
	for _, tc := range []struct {
		name        string
		hull        float32
		jump, weeks int
		anti        bool
		want        float32
	}{
		{"J-1", 200, 1, 2, false, 20},
		{"J-2", 200, 2, 2, false, 40},
		{"no jump drive", 200, 0, 2, false, 2},
		{"two extra weeks", 200, 1, 4, false, 24},
		{"extra week without jump", 200, 0, 3, false, 4},
		{"antimatter without jump", 1000, 0, 2, true, 1},
		{"antimatter J-2", 200, 2, 2, true, 4},
		{"antimatter with extra weeks", 1000, 1, 5, true, 13},
	} {
		d := driveDetails{j: drive{perf: tc.jump}, weeks: tc.weeks, anti: tc.anti}
		t.Run(tc.name, func(t *testing.T) {
			assertClose(t, "fuel", d.figureFuel(tc.hull), tc.want)
		})
	}
}

func TestFuelFollowsControls(t *testing.T) {
	setupUI(t)
	assertClose(t, "default", drives.fuel, 10)
	techSelect.SetSelected("L")
	jSelect.SetSelected("2")
	assertClose(t, "J-2", drives.fuel, 200)
	weeksSelect.SetSelected("5")
	assertClose(t, "5 weeks", drives.fuel, 230)
	amCheck.SetChecked(true)
	assertClose(t, "antimatter", drives.fuel, 23)
	hullSelect.SetSelected("2000")
	assertClose(t, "2000 ton hull", drives.fuel, 46)
	amCheck.SetChecked(false)
	assertClose(t, "without antimatter", drives.fuel, 460)
}

func TestLargePowerPlants(t *testing.T) {
	if len(pTon) != len(powerSelections) {
		t.Fatalf("%d sizes for %d power plants", len(pTon), len(powerSelections))
	}
	setupUI(t)
	for choice, want := range map[string]float32{"8": 80, "9": 100, "10": 110, "20": 210} {
		pSelect.SetSelected(choice)
		assertClose(t, "P-"+choice, drives.p.tons, want)
	}
}
