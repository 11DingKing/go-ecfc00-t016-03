package worker

import (
	"context"
	"testing"
	"time"

	"hualong-pecms/internal/domain"
	"hualong-pecms/internal/store"
)

func TestWorker_SyncOfflineEvidence(t *testing.T) {
	clock := time.Date(2026, 8, 16, 10, 0, 0, 0, time.UTC)
	st := store.New(func() time.Time { return clock })
	wkr := New(st, 10*time.Millisecond)

	captured := clock.Add(-2 * time.Hour)
	e := &domain.Evidence{
		ID:           "ev-1",
		CaseFileID:   "case-1",
		InspectionID: "insp-1",
		Type:         domain.EvidencePhoto,
		CapturedAt:   captured,
		Status:       domain.EvidenceLocalPending,
	}
	st.EnqueueOfflineEvidence(e)

	synced := wkr.SyncOfflineEvidence()
	if synced != 1 {
		t.Fatalf("expected 1 synced, got %d", synced)
	}

	got, ok := st.GetEvidence("ev-1")
	if !ok {
		t.Fatal("evidence not found in store after sync")
	}
	if got.Status != domain.EvidenceUploaded {
		t.Fatalf("expected EvidenceUploaded, got %s", got.Status)
	}
	if !got.CapturedAt.Equal(captured) {
		t.Fatal("original capture timestamp not preserved")
	}
}

func TestWorker_SyncRetryOnFailure(t *testing.T) {
	clock := time.Date(2026, 8, 16, 10, 0, 0, 0, time.UTC)
	st := store.New(func() time.Time { return clock })
	wkr := New(st, 10*time.Millisecond)

	st.SetUploadEnabled(false)

	e := &domain.Evidence{
		ID:           "ev-2",
		CaseFileID:   "case-2",
		InspectionID: "insp-2",
		Type:         domain.EvidencePhoto,
		CapturedAt:   clock.Add(-1 * time.Hour),
		Status:       domain.EvidenceLocalPending,
	}
	st.EnqueueOfflineEvidence(e)

	synced := wkr.SyncOfflineEvidence()
	if synced != 0 {
		t.Fatalf("expected 0 synced, got %d", synced)
	}
	if st.OfflineQueueLen() != 1 {
		t.Fatalf("expected 1 item in queue, got %d", st.OfflineQueueLen())
	}

	st.SetUploadEnabled(true)

	synced = wkr.SyncOfflineEvidence()
	if synced != 1 {
		t.Fatalf("expected 1 synced after retry, got %d", synced)
	}

	got, ok := st.GetEvidence("ev-2")
	if !ok {
		t.Fatal("evidence not found after retry")
	}
	if got.Status != domain.EvidenceUploaded {
		t.Fatalf("expected EvidenceUploaded, got %s", got.Status)
	}
	if got.UploadAttempts != 2 {
		t.Fatalf("expected 2 attempts, got %d", got.UploadAttempts)
	}
}

func TestWorker_RunCancellation(t *testing.T) {
	st := store.New(time.Now)
	wkr := New(st, 10*time.Millisecond)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		wkr.Run(ctx)
		close(done)
	}()

	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("worker did not stop after context cancellation")
	}
}

func TestWorker_CheckDeadlines(t *testing.T) {
	now := time.Date(2026, 8, 17, 12, 0, 0, 0, time.UTC)
	st := store.New(func() time.Time { return now })
	wkr := New(st, time.Hour)

	discovered := time.Date(2026, 8, 16, 10, 0, 0, 0, time.UTC)
	clue := &domain.Clue{
		ID:            "clue-overdue",
		ReporterID:    "officer-1",
		ViolationType: domain.ViolationPoaching,
		Latitude:      30.0,
		Longitude:     100.0,
		DiscoveredAt:  discovered,
		RegisteredAt:  discovered.Add(1 * time.Hour),
		Status:        domain.ClueStatusRegistered,
	}
	st.CreateClueAndCase(clue, domain.DefaultDedupConfig)

	overdueClues, _ := wkr.CheckDeadlines()
	if overdueClues != 1 {
		t.Fatalf("expected 1 overdue clue, got %d", overdueClues)
	}
	got, _ := st.GetClue("clue-overdue")
	if got.Status != domain.ClueStatusOverdue {
		t.Fatalf("expected ClueStatusOverdue, got %s", got.Status)
	}
}
