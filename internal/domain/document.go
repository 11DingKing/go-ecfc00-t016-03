package domain

import (
	"fmt"
	"time"
)

type DocumentType string

const (
	DocPunishmentDecision  DocumentType = "punishment_decision"
	DocRectificationNotice DocumentType = "rectification_notice"
)

type DocumentStatus string

const (
	DocDraft       DocumentStatus = "draft"
	DocFirstSigned DocumentStatus = "first_signed"
	DocApproved    DocumentStatus = "approved"
	DocIssued      DocumentStatus = "issued"
	DocServed      DocumentStatus = "served"
	DocPartySigned DocumentStatus = "party_signed"
	DocExpired     DocumentStatus = "expired"
)

type Reviewer struct {
	ReviewerID string    `json:"reviewer_id"`
	SignedAt   time.Time `json:"signed_at"`
	Comment    string    `json:"comment"`
}

type Document struct {
	ID            string         `json:"id"`
	CaseFileID    string         `json:"case_file_id"`
	Type          DocumentType   `json:"type"`
	Title         string         `json:"title"`
	Content       string         `json:"content"`
	CreatedAt     time.Time      `json:"created_at"`
	Reviewers     []Reviewer     `json:"reviewers"`
	Status        DocumentStatus `json:"status"`
	Deadline      *time.Time     `json:"deadline,omitempty"`
	Amount        float64        `json:"amount,omitempty"`
	PartySignedAt *time.Time     `json:"party_signed_at,omitempty"`
	PartyName     string         `json:"party_name,omitempty"`
}

const maxReviewers = 2

func (d *Document) SignByReviewer(reviewerID, comment string, now time.Time) error {
	for _, r := range d.Reviewers {
		if r.ReviewerID == reviewerID {
			return ErrDuplicateReviewer
		}
	}
	if len(d.Reviewers) >= maxReviewers {
		return fmt.Errorf("%w: already has %d signatures", ErrDualSignRequired, len(d.Reviewers))
	}
	d.Reviewers = append(d.Reviewers, Reviewer{
		ReviewerID: reviewerID,
		SignedAt:   now,
		Comment:    comment,
	})
	if len(d.Reviewers) == 1 {
		d.Status = DocFirstSigned
	} else {
		d.Status = DocApproved
	}
	return nil
}

func (d *Document) IsApproved() bool {
	switch d.Status {
	case DocApproved, DocIssued, DocServed, DocPartySigned:
		return true
	}
	return false
}

func (d *Document) Issue(now time.Time) error {
	if !d.IsApproved() {
		return ErrDocumentNotApproved
	}
	d.Status = DocIssued
	return nil
}

func (d *Document) Serve(now time.Time) {
	d.Status = DocServed
}

func (d *Document) PartySign(partyName string, now time.Time) {
	d.Status = DocPartySigned
	d.PartySignedAt = &now
	d.PartyName = partyName
}

func (d *Document) IsExpired(now time.Time) bool {
	if d.Type != DocRectificationNotice || d.Deadline == nil {
		return false
	}
	return now.After(*d.Deadline) && d.Status != DocPartySigned
}
