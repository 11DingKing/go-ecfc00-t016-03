package domain

import "time"

type Inspection struct {
	ID           string    `json:"id"`
	CaseFileID   string    `json:"case_file_id"`
	OfficerID    string    `json:"officer_id"`
	Location     string    `json:"location"`
	Latitude     float64   `json:"latitude"`
	Longitude    float64   `json:"longitude"`
	Description  string    `json:"description"`
	ConductedAt  time.Time `json:"conducted_at"`
	EvidenceIDs  []string  `json:"evidence_ids"`
	PartyPresent bool      `json:"party_present"`
	PartyName    string    `json:"party_name"`
	PartySigned  bool      `json:"party_signed"`
}

func (i *Inspection) LinkEvidence(evidenceID string) {
	i.EvidenceIDs = append(i.EvidenceIDs, evidenceID)
}

func (i *Inspection) PartySign() {
	i.PartySigned = true
}
