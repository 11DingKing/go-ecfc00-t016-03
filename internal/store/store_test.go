package store

import (
	"testing"
	"time"

	"hualong-pecms/internal/domain"
)

func TestStore_CaseNumberSequential(t *testing.T) {
	clock := time.Date(2026, 8, 16, 10, 0, 0, 0, time.UTC)
	st := New(func() time.Time { return clock })

	n1 := st.NextCaseNumber()
	n2 := st.NextCaseNumber()
	n3 := st.NextCaseNumber()

	if n1 != "HL-2026-000001" {
		t.Fatalf("expected HL-2026-000001, got %s", n1)
	}
	if n2 != "HL-2026-000002" {
		t.Fatalf("expected HL-2026-000002, got %s", n2)
	}
	if n3 != "HL-2026-000003" {
		t.Fatalf("expected HL-2026-000003, got %s", n3)
	}
}

func TestStore_CreateClueAndCase(t *testing.T) {
	clock := time.Date(2026, 8, 16, 10, 0, 0, 0, time.UTC)
	st := New(func() time.Time { return clock })

	clue := &domain.Clue{
		ID:            "clue-1",
		ReporterID:    "officer-1",
		ViolationType: domain.ViolationPoaching,
		Latitude:      30.0,
		Longitude:     100.0,
		DiscoveredAt:  clock,
		RegisteredAt:  clock,
		Status:        domain.ClueStatusRegistered,
	}

	isPrimary, cf := st.CreateClueAndCase(clue, domain.DefaultDedupConfig)
	if !isPrimary {
		t.Fatal("expected primary")
	}
	if cf.CaseNumber != "HL-2026-000001" {
		t.Fatalf("expected HL-2026-000001, got %s", cf.CaseNumber)
	}
	if cf.PrimaryClueID != "clue-1" {
		t.Fatal("primary clue ID mismatch")
	}

	clue2 := &domain.Clue{
		ID:            "clue-2",
		ReporterID:    "officer-2",
		ViolationType: domain.ViolationPoaching,
		Latitude:      30.0,
		Longitude:     100.0,
		DiscoveredAt:  clock,
		RegisteredAt:  clock,
		Status:        domain.ClueStatusRegistered,
	}

	isPrimary2, cf2 := st.CreateClueAndCase(clue2, domain.DefaultDedupConfig)
	if isPrimary2 {
		t.Fatal("expected co-investigator")
	}
	if cf2.ID != cf.ID {
		t.Fatal("co-investigator should link to same case")
	}
	if len(cf2.CoClueIDs) != 1 {
		t.Fatalf("expected 1 co-clue, got %d", len(cf2.CoClueIDs))
	}
}

func TestStore_OfflineQueue(t *testing.T) {
	clock := time.Date(2026, 8, 16, 10, 0, 0, 0, time.UTC)
	st := New(func() time.Time { return clock })

	e1 := &domain.Evidence{ID: "e1", Status: domain.EvidenceLocalPending}
	e2 := &domain.Evidence{ID: "e2", Status: domain.EvidenceLocalPending}

	st.EnqueueOfflineEvidence(e1)
	st.EnqueueOfflineEvidence(e2)

	if st.OfflineQueueLen() != 2 {
		t.Fatalf("expected 2 items, got %d", st.OfflineQueueLen())
	}

	pending := st.DequeueOfflineEvidence()
	if len(pending) != 2 {
		t.Fatalf("expected 2 pending, got %d", len(pending))
	}
	if st.OfflineQueueLen() != 0 {
		t.Fatal("queue should be empty after dequeue")
	}
}

func TestStore_UploadToggle(t *testing.T) {
	clock := time.Date(2026, 8, 16, 10, 0, 0, 0, time.UTC)
	st := New(func() time.Time { return clock })
	if !st.IsUploadEnabled() {
		t.Fatal("uploads should be enabled by default")
	}
	st.SetUploadEnabled(false)
	if st.IsUploadEnabled() {
		t.Fatal("uploads should be disabled after SetUploadEnabled(false)")
	}
	st.SetUploadEnabled(true)
	if !st.IsUploadEnabled() {
		t.Fatal("uploads should be re-enabled")
	}
}
