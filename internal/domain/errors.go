package domain

import "errors"

var (
	ErrCaseNotFound           = errors.New("case file not found")
	ErrClueNotFound           = errors.New("clue not found")
	ErrInvalidTransition      = errors.New("invalid case status transition")
	ErrDualSignRequired       = errors.New("punishment decision requires dual sign by two reviewers")
	ErrDuplicateReviewer      = errors.New("same reviewer cannot sign twice")
	ErrDocumentNotApproved    = errors.New("document must be approved before issuing")
	ErrEvidenceNotLinked      = errors.New("evidence must be linked to an inspection record")
	ErrPartySignatureRequired = errors.New("party signature required on the spot")
	ErrRectificationOverdue   = errors.New("rectification deadline exceeded")
	ErrTransferOverdue        = errors.New("criminal case transfer exceeds 3 day limit")
	ErrClueOverdue            = errors.New("clue registration exceeds 24 hour deadline")
	ErrNotCriminalCase        = errors.New("case is not flagged as criminal")
	ErrAlreadyTransferred     = errors.New("case already transferred")
	ErrInspectionNotFound     = errors.New("inspection not found")
	ErrEvidenceNotFound       = errors.New("evidence not found")
	ErrDocumentNotFound       = errors.New("document not found")
)
