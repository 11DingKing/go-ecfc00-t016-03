package domain

import "time"

type EvidenceType string

const (
	EvidencePhoto    EvidenceType = "photo"
	EvidenceVideo    EvidenceType = "video"
	EvidenceDocument EvidenceType = "document"
)

type EvidenceStatus string

const (
	EvidenceLocalPending EvidenceStatus = "local_pending"
	EvidenceUploading    EvidenceStatus = "uploading"
	EvidenceUploaded     EvidenceStatus = "uploaded"
	EvidenceUploadFailed EvidenceStatus = "upload_failed"
)

type Evidence struct {
	ID             string         `json:"id"`
	CaseFileID     string         `json:"case_file_id"`
	InspectionID   string         `json:"inspection_id"`
	Type           EvidenceType   `json:"type"`
	Description    string         `json:"description"`
	Data           []byte         `json:"data,omitempty"`
	CapturedAt     time.Time      `json:"captured_at"`
	UploadedAt     *time.Time     `json:"uploaded_at,omitempty"`
	Status         EvidenceStatus `json:"status"`
	UploadAttempts int            `json:"upload_attempts"`
	PartySigned    bool           `json:"party_signed"`
	SignedAt       *time.Time     `json:"signed_at,omitempty"`
}

func (e *Evidence) MarkUploaded(now time.Time) {
	e.Status = EvidenceUploaded
	e.UploadedAt = &now
}

func (e *Evidence) MarkFailed() {
	e.Status = EvidenceUploadFailed
	e.UploadAttempts++
}

func (e *Evidence) SignByParty(now time.Time) {
	e.PartySigned = true
	e.SignedAt = &now
}
