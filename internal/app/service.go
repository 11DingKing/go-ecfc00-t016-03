package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync/atomic"
	"time"

	"hualong-pecms/internal/domain"
	"hualong-pecms/internal/store"
)

type IDGenerator func() string

func DefaultIDGenerator() IDGenerator {
	return func() string {
		b := make([]byte, 12)
		if _, err := rand.Read(b); err != nil {
			panic(err)
		}
		return hex.EncodeToString(b)
	}
}

func SequentialIDGenerator() (IDGenerator, *int32) {
	var counter int32
	return func() string {
		n := atomic.AddInt32(&counter, 1)
		return fmt.Sprintf("seq-%d", n)
	}, &counter
}

type Option func(*Service)

func WithIDGenerator(gen IDGenerator) Option {
	return func(s *Service) { s.idGen = gen }
}

func WithDedupConfig(cfg domain.DedupConfig) Option {
	return func(s *Service) { s.dedup = cfg }
}

type Service struct {
	store *store.Store
	idGen IDGenerator
	now   func() time.Time
	dedup domain.DedupConfig
}

func New(s *store.Store, opts ...Option) *Service {
	svc := &Service{
		store: s,
		idGen: DefaultIDGenerator(),
		now:   s.Now,
		dedup: domain.DefaultDedupConfig,
	}
	for _, opt := range opts {
		opt(svc)
	}
	return svc
}

type RegisterClueRequest struct {
	ReporterID    string
	ViolationType domain.ViolationType
	Description   string
	Latitude      float64
	Longitude     float64
	DiscoveredAt  time.Time
}

type RegisterClueResult struct {
	Clue      *domain.Clue     `json:"clue"`
	CaseFile  *domain.CaseFile `json:"case_file"`
	IsPrimary bool             `json:"is_primary"`
	Message   string           `json:"message"`
}

type CreateInspectionRequest struct {
	CaseFileID   string
	OfficerID    string
	Location     string
	Latitude     float64
	Longitude    float64
	Description  string
	PartyPresent bool
	PartyName    string
}

type CreateEvidenceRequest struct {
	CaseFileID   string
	InspectionID string
	Type         domain.EvidenceType
	Description  string
	Data         []byte
	CapturedAt   time.Time
	Offline      bool
	PartySigned  bool
}

type CreateDocumentRequest struct {
	CaseFileID string
	Type       domain.DocumentType
	Title      string
	Content    string
	Amount     float64
	Deadline   *time.Time
}

type ComplianceRequest struct {
	Type string
	Note string
}

type CaseDetail struct {
	CaseFile    *domain.CaseFile     `json:"case_file"`
	Clues       []*domain.Clue       `json:"clues"`
	Inspections []*domain.Inspection `json:"inspections"`
	Evidence    []*domain.Evidence   `json:"evidence"`
	Documents   []*domain.Document   `json:"documents"`
}

func (s *Service) RegisterClue(ctx context.Context, req RegisterClueRequest) (*RegisterClueResult, error) {
	now := s.now()
	clue := &domain.Clue{
		ID:            s.idGen(),
		ReporterID:    req.ReporterID,
		ViolationType: req.ViolationType,
		Description:   req.Description,
		Latitude:      req.Latitude,
		Longitude:     req.Longitude,
		DiscoveredAt:  req.DiscoveredAt,
		RegisteredAt:  now,
		Status:        domain.ClueStatusRegistered,
	}

	if clue.RegistrationOverdue(now) {
		clue.Status = domain.ClueStatusOverdue
	}

	isPrimary, cf := s.store.CreateClueAndCase(clue, s.dedup)

	result := &RegisterClueResult{
		Clue:      clue,
		CaseFile:  cf,
		IsPrimary: isPrimary,
	}
	if isPrimary {
		result.Message = fmt.Sprintf("案卷已创建，编号: %s", cf.CaseNumber)
	} else {
		result.Message = fmt.Sprintf("线索已关联到现有案卷 %s，转为协办", cf.CaseNumber)
	}
	return result, nil
}

func (s *Service) StartInvestigation(ctx context.Context, caseID string) error {
	cf, ok := s.store.GetCaseFile(caseID)
	if !ok {
		return domain.ErrCaseNotFound
	}
	return cf.Transition(domain.CaseInvestigating, s.now())
}

func (s *Service) CreateInspection(ctx context.Context, req CreateInspectionRequest) (*domain.Inspection, error) {
	cf, ok := s.store.GetCaseFile(req.CaseFileID)
	if !ok {
		return nil, domain.ErrCaseNotFound
	}
	if cf.Status != domain.CaseInvestigating && cf.Status != domain.CaseRegistered {
		return nil, fmt.Errorf("%w: cannot create inspection in %s state", domain.ErrInvalidTransition, cf.Status)
	}
	now := s.now()
	insp := &domain.Inspection{
		ID:           s.idGen(),
		CaseFileID:   req.CaseFileID,
		OfficerID:    req.OfficerID,
		Location:     req.Location,
		Latitude:     req.Latitude,
		Longitude:    req.Longitude,
		Description:  req.Description,
		ConductedAt:  now,
		PartyPresent: req.PartyPresent,
		PartyName:    req.PartyName,
	}
	cf.AddInspection(insp.ID)
	cf.UpdatedAt = now
	s.store.SaveInspection(insp)
	return insp, nil
}

func (s *Service) CreateEvidence(ctx context.Context, req CreateEvidenceRequest) (*domain.Evidence, error) {
	cf, ok := s.store.GetCaseFile(req.CaseFileID)
	if !ok {
		return nil, domain.ErrCaseNotFound
	}
	if req.InspectionID == "" {
		return nil, domain.ErrEvidenceNotLinked
	}
	insp, ok := s.store.GetInspection(req.InspectionID)
	if !ok {
		return nil, domain.ErrInspectionNotFound
	}
	if insp.CaseFileID != req.CaseFileID {
		return nil, fmt.Errorf("%w: inspection does not belong to this case", domain.ErrEvidenceNotLinked)
	}

	now := s.now()
	evidence := &domain.Evidence{
		ID:           s.idGen(),
		CaseFileID:   req.CaseFileID,
		InspectionID: req.InspectionID,
		Type:         req.Type,
		Description:  req.Description,
		Data:         req.Data,
		CapturedAt:   req.CapturedAt,
		Status:       domain.EvidenceUploaded,
	}

	if req.Offline {
		evidence.Status = domain.EvidenceLocalPending
		s.store.EnqueueOfflineEvidence(evidence)
	} else {
		s.store.SaveEvidence(evidence)
	}

	if req.PartySigned {
		evidence.SignByParty(now)
	}

	insp.LinkEvidence(evidence.ID)
	cf.AddEvidence(evidence.ID)
	cf.UpdatedAt = now

	return evidence, nil
}

func (s *Service) SubmitForReview(ctx context.Context, caseID string) error {
	cf, ok := s.store.GetCaseFile(caseID)
	if !ok {
		return domain.ErrCaseNotFound
	}
	return cf.Transition(domain.CaseUnderReview, s.now())
}

func (s *Service) CreateDocument(ctx context.Context, req CreateDocumentRequest) (*domain.Document, error) {
	cf, ok := s.store.GetCaseFile(req.CaseFileID)
	if !ok {
		return nil, domain.ErrCaseNotFound
	}
	if cf.Status != domain.CaseUnderReview {
		return nil, fmt.Errorf("%w: documents can only be created during review", domain.ErrInvalidTransition)
	}
	now := s.now()
	doc := &domain.Document{
		ID:         s.idGen(),
		CaseFileID: req.CaseFileID,
		Type:       req.Type,
		Title:      req.Title,
		Content:    req.Content,
		CreatedAt:  now,
		Status:     domain.DocDraft,
		Amount:     req.Amount,
		Deadline:   req.Deadline,
	}
	cf.AddDocument(doc.ID)
	cf.UpdatedAt = now
	s.store.SaveDocument(doc)
	return doc, nil
}

func (s *Service) SignDocument(ctx context.Context, docID, reviewerID, comment string) (*domain.Document, error) {
	doc, ok := s.store.GetDocument(docID)
	if !ok {
		return nil, domain.ErrDocumentNotFound
	}
	if err := doc.SignByReviewer(reviewerID, comment, s.now()); err != nil {
		return nil, err
	}
	return doc, nil
}

func (s *Service) IssueDocument(ctx context.Context, docID string) (*domain.Document, error) {
	doc, ok := s.store.GetDocument(docID)
	if !ok {
		return nil, domain.ErrDocumentNotFound
	}
	if err := doc.Issue(s.now()); err != nil {
		return nil, err
	}
	if cf, ok := s.store.GetCaseFile(doc.CaseFileID); ok {
		if cf.CanTransitionTo(domain.CaseDecided) {
			cf.Transition(domain.CaseDecided, s.now())
		}
	}
	return doc, nil
}

func (s *Service) ServeDocument(ctx context.Context, docID string) (*domain.Document, error) {
	doc, ok := s.store.GetDocument(docID)
	if !ok {
		return nil, domain.ErrDocumentNotFound
	}
	doc.Serve(s.now())
	if cf, ok := s.store.GetCaseFile(doc.CaseFileID); ok {
		if cf.CanTransitionTo(domain.CaseServed) {
			cf.Transition(domain.CaseServed, s.now())
		}
	}
	return doc, nil
}

func (s *Service) PartySignDocument(ctx context.Context, docID, partyName string) (*domain.Document, error) {
	doc, ok := s.store.GetDocument(docID)
	if !ok {
		return nil, domain.ErrDocumentNotFound
	}
	doc.PartySign(partyName, s.now())
	return doc, nil
}

func (s *Service) RecordCompliance(ctx context.Context, caseID string, req ComplianceRequest) error {
	cf, ok := s.store.GetCaseFile(caseID)
	if !ok {
		return domain.ErrCaseNotFound
	}
	for _, docID := range cf.DocumentIDs {
		doc, ok := s.store.GetDocument(docID)
		if !ok {
			continue
		}
		if doc.IsExpired(s.now()) {
			return domain.ErrRectificationOverdue
		}
	}
	return cf.Transition(domain.CaseComplying, s.now())
}

func (s *Service) VerifyAndClose(ctx context.Context, caseID, officerID, note string) error {
	cf, ok := s.store.GetCaseFile(caseID)
	if !ok {
		return domain.ErrCaseNotFound
	}
	if err := cf.Transition(domain.CaseVerified, s.now()); err != nil {
		return err
	}
	if err := cf.Transition(domain.CaseClosed, s.now()); err != nil {
		return err
	}
	now := s.now()
	cf.ClosedAt = &now
	cf.CloseReason = note
	return nil
}

func (s *Service) FlagCriminal(ctx context.Context, caseID string) error {
	cf, ok := s.store.GetCaseFile(caseID)
	if !ok {
		return domain.ErrCaseNotFound
	}
	cf.IsCriminal = true
	now := s.now()
	cf.CriminalFlaggedAt = &now
	cf.UpdatedAt = now
	return nil
}

func (s *Service) TransferCase(ctx context.Context, caseID, target string) error {
	cf, ok := s.store.GetCaseFile(caseID)
	if !ok {
		return domain.ErrCaseNotFound
	}
	if !cf.IsCriminal {
		return domain.ErrNotCriminalCase
	}
	if cf.Status == domain.CaseTransferred {
		return domain.ErrAlreadyTransferred
	}
	if err := cf.Transition(domain.CaseTransferred, s.now()); err != nil {
		return err
	}
	now := s.now()
	cf.TransferredAt = &now
	cf.TransferredTo = target
	cf.ReportedToBureau = true
	cf.UpdatedAt = now
	return nil
}

func (s *Service) GetCase(ctx context.Context, caseID string) (*CaseDetail, error) {
	cf, ok := s.store.GetCaseFile(caseID)
	if !ok {
		return nil, domain.ErrCaseNotFound
	}
	detail := &CaseDetail{
		CaseFile:    cf,
		Clues:       s.store.ListCluesByCase(caseID),
		Inspections: s.store.ListInspectionsByCase(caseID),
		Evidence:    s.store.ListEvidenceByCase(caseID),
		Documents:   s.store.ListDocumentsByCase(caseID),
	}
	return detail, nil
}

func (s *Service) ListCases(ctx context.Context) ([]*domain.CaseFile, error) {
	return s.store.ListCaseFiles(), nil
}
