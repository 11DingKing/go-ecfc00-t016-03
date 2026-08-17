package store

import (
	"fmt"
	"sync"
	"time"

	"hualong-pecms/internal/domain"
)

type Store struct {
	mu            sync.RWMutex
	clues         map[string]*domain.Clue
	caseFiles     map[string]*domain.CaseFile
	evidence      map[string]*domain.Evidence
	inspections   map[string]*domain.Inspection
	documents     map[string]*domain.Document
	caseNumberSeq int
	offlineQueue  []*domain.Evidence
	uploadEnabled bool
	now           func() time.Time
}

func New(now func() time.Time) *Store {
	if now == nil {
		now = time.Now
	}
	return &Store{
		clues:         make(map[string]*domain.Clue),
		caseFiles:     make(map[string]*domain.CaseFile),
		evidence:      make(map[string]*domain.Evidence),
		inspections:   make(map[string]*domain.Inspection),
		documents:     make(map[string]*domain.Document),
		uploadEnabled: true,
		now:           now,
	}
}

func (s *Store) Now() time.Time {
	return s.now()
}

func (s *Store) SetUploadEnabled(enabled bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.uploadEnabled = enabled
}

func (s *Store) IsUploadEnabled() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.uploadEnabled
}

func (s *Store) NextCaseNumber() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.caseNumberSeq++
	return fmt.Sprintf("HL-%d-%06d", s.now().Year(), s.caseNumberSeq)
}

func (s *Store) SaveCaseFile(cf *domain.CaseFile) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.caseFiles[cf.ID] = cf
}

func (s *Store) GetCaseFile(id string) (*domain.CaseFile, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	cf, ok := s.caseFiles[id]
	return cf, ok
}

func (s *Store) ListCaseFiles() []*domain.CaseFile {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]*domain.CaseFile, 0, len(s.caseFiles))
	for _, cf := range s.caseFiles {
		result = append(result, cf)
	}
	return result
}

func (s *Store) SaveClue(c *domain.Clue) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.clues[c.ID] = c
}

func (s *Store) GetClue(id string) (*domain.Clue, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.clues[id]
	return c, ok
}

func (s *Store) ListClues() []*domain.Clue {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]*domain.Clue, 0, len(s.clues))
	for _, c := range s.clues {
		result = append(result, c)
	}
	return result
}

func (s *Store) ListCluesByCase(caseID string) []*domain.Clue {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var result []*domain.Clue
	for _, c := range s.clues {
		if c.CaseFileID == caseID {
			result = append(result, c)
		}
	}
	return result
}

func (s *Store) findMatchingClueLocked(c *domain.Clue, cfg domain.DedupConfig) *domain.Clue {
	for _, existing := range s.clues {
		if existing.Role == domain.ClueRolePrimary && c.Match(existing, cfg) {
			return existing
		}
	}
	return nil
}

func (s *Store) CreateClueAndCase(clue *domain.Clue, cfg domain.DedupConfig) (isPrimary bool, caseFile *domain.CaseFile) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if match := s.findMatchingClueLocked(clue, cfg); match != nil {
		clue.Role = domain.ClueRoleCoInvestigator
		clue.CaseFileID = match.CaseFileID
		cf := s.caseFiles[match.CaseFileID]
		cf.AddCoClue(clue.ID)
		cf.UpdatedAt = s.now()
		s.clues[clue.ID] = clue
		return false, cf
	}

	clue.Role = domain.ClueRolePrimary
	s.caseNumberSeq++
	caseNumber := fmt.Sprintf("HL-%d-%06d", s.now().Year(), s.caseNumberSeq)
	now := s.now()
	cf := &domain.CaseFile{
		ID:            "case-" + clue.ID,
		CaseNumber:    caseNumber,
		PrimaryClueID: clue.ID,
		Status:        domain.CaseRegistered,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	clue.CaseFileID = cf.ID
	s.caseFiles[cf.ID] = cf
	s.clues[clue.ID] = clue
	return true, cf
}

func (s *Store) SaveInspection(i *domain.Inspection) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.inspections[i.ID] = i
}

func (s *Store) GetInspection(id string) (*domain.Inspection, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	i, ok := s.inspections[id]
	return i, ok
}

func (s *Store) ListInspectionsByCase(caseID string) []*domain.Inspection {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var result []*domain.Inspection
	for _, i := range s.inspections {
		if i.CaseFileID == caseID {
			result = append(result, i)
		}
	}
	return result
}

func (s *Store) SaveEvidence(e *domain.Evidence) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.evidence[e.ID] = e
}

func (s *Store) GetEvidence(id string) (*domain.Evidence, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.evidence[id]
	return e, ok
}

func (s *Store) ListEvidenceByCase(caseID string) []*domain.Evidence {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var result []*domain.Evidence
	for _, e := range s.evidence {
		if e.CaseFileID == caseID {
			result = append(result, e)
		}
	}
	return result
}

func (s *Store) SaveDocument(d *domain.Document) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.documents[d.ID] = d
}

func (s *Store) GetDocument(id string) (*domain.Document, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	d, ok := s.documents[id]
	return d, ok
}

func (s *Store) ListDocumentsByCase(caseID string) []*domain.Document {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var result []*domain.Document
	for _, d := range s.documents {
		if d.CaseFileID == caseID {
			result = append(result, d)
		}
	}
	return result
}

func (s *Store) EnqueueOfflineEvidence(e *domain.Evidence) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.offlineQueue = append(s.offlineQueue, e)
}

func (s *Store) DequeueOfflineEvidence() []*domain.Evidence {
	s.mu.Lock()
	defer s.mu.Unlock()
	pending := s.offlineQueue
	s.offlineQueue = nil
	return pending
}

func (s *Store) OfflineQueueLen() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.offlineQueue)
}

func (s *Store) ListOverdueClues() []*domain.Clue {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var result []*domain.Clue
	for _, c := range s.clues {
		if c.RegistrationOverdue(s.now()) {
			result = append(result, c)
		}
	}
	return result
}

func (s *Store) ListOverdueTransfers() []*domain.CaseFile {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var result []*domain.CaseFile
	for _, cf := range s.caseFiles {
		if cf.TransferOverdue(s.now()) {
			result = append(result, cf)
		}
	}
	return result
}
