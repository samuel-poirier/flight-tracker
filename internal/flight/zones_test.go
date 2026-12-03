package flight

import "testing"

func TestZoneCoversEveryCity(t *testing.T) {
	if len(zoneNames) != len(cities) {
		t.Fatalf("zones=%d cities=%d", len(zoneNames), len(cities))
	}
	for code := range cities {
		loc, ok := Zone(code)
		if !ok || loc == nil || loc.String() == "" {
			t.Errorf("%s has no zone", code)
		}
		if _, listed := zoneNames[code]; !listed {
			t.Errorf("%s missing from zone names", code)
		}
	}
}
