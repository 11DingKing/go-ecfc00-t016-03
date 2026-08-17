package domain

import (
	"testing"
	"time"
)

func TestEvidence_MarkUploaded(t *testing.T) {
	captured := time.Date(2026, 8, 16, 10, 0, 0, 0, time.UTC)
	now := time.Date(2026, 8, 16, 14, 0, 0, 0, time.UTC)
	e := &Evidence{CapturedAt: captured, Status: EvidenceLocalPending}
	e.MarkUploaded(now)
	if e.Status != EvidenceUploaded {
		t.Fatalf("expected EvidenceUploaded, got %s", e.Status)
	}
	if e.UploadedAt == nil || !e.UploadedAt.Equal(now) {
		t.Fatal("uploaded timestamp mismatch")
	}
	if !e.CapturedAt.Equal(captured) {
		t.Fatal("original capture timestamp was modified")
	}
}

func TestEvidence_SignByParty(t *testing.T) {
	now := time.Date(2026, 8, 16, 10, 0, 0, 0, time.UTC)
	e := &Evidence{Status: EvidenceUploaded}
	e.SignByParty(now)
	if !e.PartySigned {
		t.Fatal("expected PartySigned to be true")
	}
	if e.SignedAt == nil || !e.SignedAt.Equal(now) {
		t.Fatal("signed timestamp mismatch")
	}
}

func TestEvidence_MarkFailed(t *testing.T) {
	e := &Evidence{Status: EvidenceUploading, UploadAttempts: 2}
	e.MarkFailed()
	if e.Status != EvidenceUploadFailed {
		t.Fatalf("expected EvidenceUploadFailed, got %s", e.Status)
	}
	if e.UploadAttempts != 3 {
		t.Fatalf("expected 3 attempts, got %d", e.UploadAttempts)
	}
}
