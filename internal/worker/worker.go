package worker

import (
	"context"
	"log"
	"time"

	"hualong-pecms/internal/domain"
	"hualong-pecms/internal/store"
)

type Worker struct {
	store      *store.Store
	interval   time.Duration
	maxRetries int
}

func New(s *store.Store, interval time.Duration) *Worker {
	if interval <= 0 {
		interval = 5 * time.Second
	}
	return &Worker{
		store:      s,
		interval:   interval,
		maxRetries: 10,
	}
}

func (w *Worker) Run(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.SyncOfflineEvidence()
			w.CheckDeadlines()
		}
	}
}

func (w *Worker) SyncOfflineEvidence() int {
	pending := w.store.DequeueOfflineEvidence()
	synced := 0
	for _, e := range pending {
		e.UploadAttempts++
		if !w.store.IsUploadEnabled() {
			e.Status = domain.EvidenceUploadFailed
			if e.UploadAttempts < w.maxRetries {
				w.store.EnqueueOfflineEvidence(e)
			}
			continue
		}
		e.Status = domain.EvidenceUploaded
		now := w.store.Now()
		e.UploadedAt = &now
		w.store.SaveEvidence(e)
		synced++
	}
	return synced
}

func (w *Worker) CheckDeadlines() (overdueClues int, overdueTransfers int) {
	for _, c := range w.store.ListOverdueClues() {
		if c.Status != domain.ClueStatusOverdue {
			c.Status = domain.ClueStatusOverdue
			log.Printf("clue %s registration overdue (discovered %s)", c.ID, c.DiscoveredAt)
			overdueClues++
		}
	}
	for _, cf := range w.store.ListOverdueTransfers() {
		if cf.Status != domain.CaseTransferred {
			log.Printf("case %s criminal transfer overdue (flagged %s)", cf.ID, *cf.CriminalFlaggedAt)
			overdueTransfers++
		}
	}
	return
}
