package domain

import (
	"fmt"
	"time"
)

type CaseStatus string

const (
	CaseRegistered    CaseStatus = "registered"
	CaseInvestigating CaseStatus = "investigating"
	CaseUnderReview   CaseStatus = "under_review"
	CaseDecided       CaseStatus = "decided"
	CaseServed        CaseStatus = "served"
	CaseComplying     CaseStatus = "complying"
	CaseVerified      CaseStatus = "verified"
	CaseClosed        CaseStatus = "closed"
	CaseTransferred   CaseStatus = "transferred"
)

type CaseFile struct {
	ID                string     `json:"id"`
	CaseNumber        string     `json:"case_number"`
	PrimaryClueID     string     `json:"primary_clue_id"`
	CoClueIDs         []string   `json:"co_clue_ids"`
	Status            CaseStatus `json:"status"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
	InspectionIDs     []string   `json:"inspection_ids"`
	EvidenceIDs       []string   `json:"evidence_ids"`
	DocumentIDs       []string   `json:"document_ids"`
	IsCriminal        bool       `json:"is_criminal"`
	CriminalFlaggedAt *time.Time `json:"criminal_flagged_at,omitempty"`
	TransferredAt     *time.Time `json:"transferred_at,omitempty"`
	TransferredTo     string     `json:"transferred_to,omitempty"`
	ReportedToBureau  bool       `json:"reported_to_bureau"`
	ClosedAt          *time.Time `json:"closed_at,omitempty"`
	CloseReason       string     `json:"close_reason,omitempty"`
}

var validTransitions = map[CaseStatus][]CaseStatus{
	CaseRegistered:    {CaseInvestigating, CaseTransferred},
	CaseInvestigating: {CaseUnderReview, CaseTransferred},
	CaseUnderReview:   {CaseDecided, CaseInvestigating, CaseTransferred},
	CaseDecided:       {CaseServed, CaseTransferred},
	CaseServed:        {CaseComplying, CaseTransferred},
	CaseComplying:     {CaseVerified, CaseTransferred},
	CaseVerified:      {CaseClosed, CaseTransferred},
}

func (cf *CaseFile) CanTransitionTo(target CaseStatus) bool {
	if cf.Status == target {
		return false
	}
	if target == CaseTransferred {
		return cf.Status != CaseClosed && cf.Status != CaseTransferred
	}
	allowed, ok := validTransitions[cf.Status]
	if !ok {
		return false
	}
	for _, s := range allowed {
		if s == target {
			return true
		}
	}
	return false
}

func (cf *CaseFile) Transition(target CaseStatus, now time.Time) error {
	if !cf.CanTransitionTo(target) {
		return fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, cf.Status, target)
	}
	cf.Status = target
	cf.UpdatedAt = now
	return nil
}

func (cf *CaseFile) TransferOverdue(now time.Time) bool {
	if !cf.IsCriminal || cf.CriminalFlaggedAt == nil || cf.TransferredAt != nil {
		return false
	}
	return now.Sub(*cf.CriminalFlaggedAt) > 72*time.Hour
}

func (cf *CaseFile) AddCoClue(clueID string) {
	cf.CoClueIDs = append(cf.CoClueIDs, clueID)
}

func (cf *CaseFile) AddInspection(id string) {
	cf.InspectionIDs = append(cf.InspectionIDs, id)
}

func (cf *CaseFile) AddEvidence(id string) {
	cf.EvidenceIDs = append(cf.EvidenceIDs, id)
}

func (cf *CaseFile) AddDocument(id string) {
	cf.DocumentIDs = append(cf.DocumentIDs, id)
}
