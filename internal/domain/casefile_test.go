package domain

import (
	"errors"
	"testing"
	"time"
)

func TestCaseFile_ValidTransitions(t *testing.T) {
	now := time.Date(2026, 8, 16, 12, 0, 0, 0, time.UTC)
	cf := &CaseFile{Status: CaseRegistered}
	transitions := []CaseStatus{
		CaseInvestigating,
		CaseUnderReview,
		CaseDecided,
		CaseServed,
		CaseComplying,
		CaseVerified,
		CaseClosed,
	}
	for _, target := range transitions {
		if err := cf.Transition(target, now); err != nil {
			t.Fatalf("transition to %s failed: %v", target, err)
		}
	}
}

func TestCaseFile_InvalidTransition(t *testing.T) {
	now := time.Date(2026, 8, 16, 12, 0, 0, 0, time.UTC)
	cf := &CaseFile{Status: CaseRegistered}
	err := cf.Transition(CaseClosed, now)
	if !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("expected ErrInvalidTransition, got %v", err)
	}
}

func TestCaseFile_TransferFromAnyState(t *testing.T) {
	now := time.Date(2026, 8, 16, 12, 0, 0, 0, time.UTC)
	states := []CaseStatus{
		CaseRegistered,
		CaseInvestigating,
		CaseUnderReview,
		CaseDecided,
		CaseServed,
		CaseComplying,
		CaseVerified,
	}
	for _, status := range states {
		cf := &CaseFile{Status: status}
		if err := cf.Transition(CaseTransferred, now); err != nil {
			t.Fatalf("transfer from %s failed: %v", status, err)
		}
	}
}

func TestCaseFile_TransferOverdue(t *testing.T) {
	flagged := time.Date(2026, 8, 16, 12, 0, 0, 0, time.UTC)
	cf := &CaseFile{
		IsCriminal:        true,
		CriminalFlaggedAt: &flagged,
	}
	if !cf.TransferOverdue(flagged.Add(73 * time.Hour)) {
		t.Fatal("expected transfer to be overdue after 73h")
	}
	if cf.TransferOverdue(flagged.Add(48 * time.Hour)) {
		t.Fatal("expected transfer to not be overdue within 72h")
	}
	cf.TransferredAt = &flagged
	if cf.TransferOverdue(flagged.Add(73 * time.Hour)) {
		t.Fatal("transferred case should not be overdue")
	}
}
