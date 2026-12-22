package main

import "testing"

func TestElectronicsTablesCoverEveryTechLevel(t *testing.T) {
	for _, list := range [][]electronicsDetails{generalSelections, capitalSelections} {
		for _, e := range list {
			if len(e.massByTL) < len(techLevels) || len(e.costByTL) < len(techLevels) {
				t.Errorf("%s: %d masses and %d costs for %d tech levels",
					e.description, len(e.massByTL), len(e.costByTL), len(techLevels))
			}
		}
	}
}

func TestComputerTablesCoverEverySelection(t *testing.T) {
	// Selections are model numbers starting at 1, used directly as an index.
	if n := len(computerSelections); len(computerMass) <= n || len(computerCost) <= n {
		t.Errorf("%d masses and %d costs for models up to %d", len(computerMass), len(computerCost), n)
	}
}

func TestElectronicsFilteredByTech(t *testing.T) {
	setupUI(t)
	for _, list := range []struct {
		tons   int
		suites []electronicsDetails
	}{{900, generalSelections}, {1000, capitalSelections}} {
		hullDetails.tons = list.tons
		for offset := range techLevels {
			techDetails.offset = offset
			for _, e := range list.suites {
				_, err := electronics.getDetails(e.description)
				available := err == nil
				if want := e.tlMin <= offset; available != want {
					t.Errorf("%d tons, tech %d: %s available = %v, want %v",
						list.tons, offset, e.description, available, want)
				}
			}
		}
	}
}

func TestElectronicsLookup(t *testing.T) {
	setupUI(t)
	hullDetails.tons = 900
	got, err := electronics.getDetails(LowElectronics.description)
	if err != nil || got.description != LowElectronics.description {
		t.Errorf("getDetails = %q, %v", got.description, err)
	}
	_, err = electronics.getDetails("Tin cans and string")
	if err == nil || err.Error() != "No matching electronics found" {
		t.Errorf("unknown suite: error %v", err)
	}
	if got := electronics.electronicsIndex("Tin cans and string"); got != -1 {
		t.Errorf("unknown suite: index %d, want -1", got)
	}
}

func TestComputerChanged(t *testing.T) {
	setupUI(t)
	electronics.computerChanged("5")
	if electronics.computer != 5 {
		t.Fatalf("computer = %d, want 5", electronics.computer)
	}
	assertClose(t, "tons", electronics.getTons(), CommercialElectronics.massByTL[tlA]+computerMass[5])
	assertClose(t, "cost", electronics.getCost(), CommercialElectronics.costByTL[tlA]+computerCost[5])

	electronics.computerChanged("99")
	if electronics.computer != 5 {
		t.Errorf("invalid model changed the computer to %d", electronics.computer)
	}
}
