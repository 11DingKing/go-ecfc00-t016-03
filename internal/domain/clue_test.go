package domain

import (
	"testing"
	"time"
)

func TestClueMatch_SameIncident(t *testing.T) {
	base := time.Date(2026, 8, 16, 10, 0, 0, 0, time.UTC)
	c1 := &Clue{
		ViolationType: ViolationPoaching,
		Latitude:      30.0,
		Longitude:     100.0,
		DiscoveredAt:  base,
	}
	c2 := &Clue{
		ViolationType: ViolationPoaching,
		Latitude:      30.001,
		Longitude:     100.0,
		DiscoveredAt:  base.Add(30 * time.Minute),
	}
	if !c1.Match(c2, DefaultDedupConfig) {
		t.Fatal("expected clues at same location/time to match")
	}
}

func TestClueMatch_DifferentLocation(t *testing.T) {
	base := time.Date(2026, 8, 16, 10, 0, 0, 0, time.UTC)
	c1 := &Clue{
		ViolationType: ViolationPoaching,
		Latitude:      30.0,
		Longitude:     100.0,
		DiscoveredAt:  base,
	}
	c2 := &Clue{
		ViolationType: ViolationPoaching,
		Latitude:      31.0,
		Longitude:     100.0,
		DiscoveredAt:  base,
	}
	if c1.Match(c2, DefaultDedupConfig) {
		t.Fatal("expected clues far apart to not match")
	}
}

func TestClueMatch_DifferentType(t *testing.T) {
	base := time.Date(2026, 8, 16, 10, 0, 0, 0, time.UTC)
	c1 := &Clue{
		ViolationType: ViolationPoaching,
		Latitude:      30.0,
		Longitude:     100.0,
		DiscoveredAt:  base,
	}
	c2 := &Clue{
		ViolationType: ViolationIllegalFelling,
		Latitude:      30.0,
		Longitude:     100.0,
		DiscoveredAt:  base,
	}
	if c1.Match(c2, DefaultDedupConfig) {
		t.Fatal("expected clues of different violation types to not match")
	}
}

func TestClueRegistrationOverdue(t *testing.T) {
	discovered := time.Date(2026, 8, 16, 10, 0, 0, 0, time.UTC)
	clue := &Clue{DiscoveredAt: discovered}
	if clue.RegistrationOverdue(discovered.Add(23 * time.Hour)) {
		t.Fatal("expected clue within 24h to not be overdue")
	}
	if !clue.RegistrationOverdue(discovered.Add(25 * time.Hour)) {
		t.Fatal("expected clue after 24h to be overdue")
	}
}
