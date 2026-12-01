package seed_test

import (
	"testing"

	"github.com/diuk-solution/best-fleet/internal/pms/seed"
)

func TestEngineTemplateCountsInSource(t *testing.T) {
	tasks := map[string]int{}
	advisory := map[string]int{}
	for _, tmpl := range seed.EngineTemplates {
		if tmpl.IsAdvisory {
			advisory[tmpl.EquipmentTypeCode]++
			continue
		}
		tasks[tmpl.EquipmentTypeCode]++
	}
	for code, want := range seed.ExpectedTaskCounts {
		if tasks[code] != want {
			t.Errorf("%s tasks in seed file: got %d want %d", code, tasks[code], want)
		}
	}
	if advisory[seed.TypeMainEngine] != 0 {
		t.Errorf("MAIN_ENGINE advisory: got %d want 0", advisory[seed.TypeMainEngine])
	}
	// KAPAL A / B math from plan
	a := 2*tasks[seed.TypeMainEngine] +
		2*tasks[seed.TypeGearBox] +
		3*tasks[seed.TypeAuxEngine] +
		tasks[seed.TypeSteeringGear] +
		5*tasks[seed.TypePump] +
		tasks[seed.TypeOWS] +
		tasks[seed.TypeTank]
	b := a - tasks[seed.TypeAuxEngine]
	if a != 143 {
		t.Errorf("KAPAL A expected bindings: got %d want 143", a)
	}
	if b != 124 {
		t.Errorf("KAPAL B/C expected bindings: got %d want 124", b)
	}
}
