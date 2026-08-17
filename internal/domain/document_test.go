package domain

import (
	"errors"
	"testing"
	"time"
)

func TestDocument_DualSign(t *testing.T) {
	now := time.Date(2026, 8, 16, 12, 0, 0, 0, time.UTC)
	doc := &Document{Type: DocPunishmentDecision, Status: DocDraft}
	if err := doc.SignByReviewer("reviewer-1", "approved", now); err != nil {
		t.Fatalf("first sign failed: %v", err)
	}
	if doc.Status != DocFirstSigned {
		t.Fatalf("expected DocFirstSigned, got %s", doc.Status)
	}
	if doc.IsApproved() {
		t.Fatal("should not be approved with only one signature")
	}
	if err := doc.SignByReviewer("reviewer-2", "approved", now); err != nil {
		t.Fatalf("second sign failed: %v", err)
	}
	if doc.Status != DocApproved {
		t.Fatalf("expected DocApproved, got %s", doc.Status)
	}
	if !doc.IsApproved() {
		t.Fatal("should be approved with two signatures")
	}
}

func TestDocument_DuplicateReviewer(t *testing.T) {
	now := time.Date(2026, 8, 16, 12, 0, 0, 0, time.UTC)
	doc := &Document{Type: DocPunishmentDecision, Status: DocDraft}
	_ = doc.SignByReviewer("reviewer-1", "ok", now)
	err := doc.SignByReviewer("reviewer-1", "ok", now)
	if !errors.Is(err, ErrDuplicateReviewer) {
		t.Fatalf("expected ErrDuplicateReviewer, got %v", err)
	}
}

func TestDocument_IssueRequiresApproval(t *testing.T) {
	now := time.Date(2026, 8, 16, 12, 0, 0, 0, time.UTC)
	doc := &Document{Type: DocPunishmentDecision, Status: DocDraft}
	err := doc.Issue(now)
	if !errors.Is(err, ErrDocumentNotApproved) {
		t.Fatalf("expected ErrDocumentNotApproved, got %v", err)
	}
	_ = doc.SignByReviewer("r1", "", now)
	_ = doc.SignByReviewer("r2", "", now)
	if err := doc.Issue(now); err != nil {
		t.Fatalf("issue after approval failed: %v", err)
	}
	if doc.Status != DocIssued {
		t.Fatalf("expected DocIssued, got %s", doc.Status)
	}
}

func TestDocument_RectificationExpired(t *testing.T) {
	past := time.Date(2026, 8, 15, 12, 0, 0, 0, time.UTC)
	now := time.Date(2026, 8, 17, 12, 0, 0, 0, time.UTC)
	doc := &Document{
		Type:     DocRectificationNotice,
		Status:   DocServed,
		Deadline: &past,
	}
	if !doc.IsExpired(now) {
		t.Fatal("expected rectification notice to be expired")
	}
	doc.PartySign("张三", now)
	if doc.IsExpired(now) {
		t.Fatal("signed rectification notice should not be expired")
	}
}
