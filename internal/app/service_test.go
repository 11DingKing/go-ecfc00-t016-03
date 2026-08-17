package app

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"hualong-pecms/internal/domain"
	"hualong-pecms/internal/store"
)

func newTestService(t *testing.T) (*Service, *store.Store, *time.Time) {
	t.Helper()
	clock := time.Date(2026, 8, 16, 10, 0, 0, 0, time.UTC)
	st := store.New(func() time.Time { return clock })
	idGen, _ := SequentialIDGenerator()
	svc := New(st, WithIDGenerator(idGen))
	return svc, st, &clock
}

func TestService_RegisterClue_Dedup(t *testing.T) {
	svc, st, _ := newTestService(t)
	ctx := context.Background()
	discovered := time.Date(2026, 8, 16, 9, 0, 0, 0, time.UTC)

	req1 := RegisterClueRequest{
		ReporterID:    "officer-A",
		ViolationType: domain.ViolationPoaching,
		Latitude:      30.0,
		Longitude:     100.0,
		DiscoveredAt:  discovered,
	}
	req2 := req1
	req2.ReporterID = "officer-B"

	res1, err := svc.RegisterClue(ctx, req1)
	if err != nil {
		t.Fatalf("register clue 1 failed: %v", err)
	}
	if !res1.IsPrimary {
		t.Fatal("first registrant should be primary")
	}

	res2, err := svc.RegisterClue(ctx, req2)
	if err != nil {
		t.Fatalf("register clue 2 failed: %v", err)
	}
	if res2.IsPrimary {
		t.Fatal("second registrant should be co-investigator")
	}
	if res2.CaseFile.ID != res1.CaseFile.ID {
		t.Fatal("both clues should link to same case")
	}

	cf, _ := st.GetCaseFile(res1.CaseFile.ID)
	if len(cf.CoClueIDs) != 1 {
		t.Fatalf("expected 1 co-clue, got %d", len(cf.CoClueIDs))
	}
}

func TestService_ConcurrentClueRegistration(t *testing.T) {
	svc, st, _ := newTestService(t)
	ctx := context.Background()
	discovered := time.Date(2026, 8, 16, 9, 0, 0, 0, time.UTC)

	var wg sync.WaitGroup
	var primaryCount atomic.Int32
	var coCount atomic.Int32
	const n = 5

	for i := range n {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			req := RegisterClueRequest{
				ReporterID:    fmt.Sprintf("officer-%d", idx),
				ViolationType: domain.ViolationPoaching,
				Latitude:      30.0,
				Longitude:     100.0,
				DiscoveredAt:  discovered,
			}
			res, err := svc.RegisterClue(ctx, req)
			if err != nil {
				t.Errorf("register clue failed: %v", err)
				return
			}
			if res.IsPrimary {
				primaryCount.Add(1)
			} else {
				coCount.Add(1)
			}
		}(i)
	}
	wg.Wait()

	if primaryCount.Load() != 1 {
		t.Fatalf("expected exactly 1 primary, got %d", primaryCount.Load())
	}
	if coCount.Load() != int32(n-1) {
		t.Fatalf("expected %d co-investigators, got %d", n-1, coCount.Load())
	}

	cases := st.ListCaseFiles()
	if len(cases) != 1 {
		t.Fatalf("expected 1 case file, got %d", len(cases))
	}
	if len(cases[0].CoClueIDs) != n-1 {
		t.Fatalf("expected %d co-clue IDs, got %d", n-1, len(cases[0].CoClueIDs))
	}
}

func TestService_FullWorkflow(t *testing.T) {
	svc, st, clock := newTestService(t)
	ctx := context.Background()

	res, err := svc.RegisterClue(ctx, RegisterClueRequest{
		ReporterID:    "officer-1",
		ViolationType: domain.ViolationIllegalFelling,
		Latitude:      30.0,
		Longitude:     100.0,
		DiscoveredAt:  *clock,
	})
	if err != nil {
		t.Fatalf("register clue: %v", err)
	}
	caseID := res.CaseFile.ID

	if err := svc.StartInvestigation(ctx, caseID); err != nil {
		t.Fatalf("start investigation: %v", err)
	}

	insp, err := svc.CreateInspection(ctx, CreateInspectionRequest{
		CaseFileID:   caseID,
		OfficerID:    "officer-1",
		Location:     "核心区东部",
		Latitude:     30.0,
		Longitude:    100.0,
		Description:  "发现盗伐痕迹",
		PartyPresent: true,
		PartyName:    "张三",
	})
	if err != nil {
		t.Fatalf("create inspection: %v", err)
	}

	ev, err := svc.CreateEvidence(ctx, CreateEvidenceRequest{
		CaseFileID:   caseID,
		InspectionID: insp.ID,
		Type:         domain.EvidencePhoto,
		Description:  "伐桩照片",
		Data:         []byte("fake-image-data"),
		CapturedAt:   *clock,
		PartySigned:  true,
	})
	if err != nil {
		t.Fatalf("create evidence: %v", err)
	}
	if !ev.PartySigned {
		t.Fatal("evidence should be party signed")
	}

	if err := svc.SubmitForReview(ctx, caseID); err != nil {
		t.Fatalf("submit for review: %v", err)
	}

	doc, err := svc.CreateDocument(ctx, CreateDocumentRequest{
		CaseFileID: caseID,
		Type:       domain.DocPunishmentDecision,
		Title:      "行政处罚决定书",
		Content:    "罚款5000元",
		Amount:     5000,
	})
	if err != nil {
		t.Fatalf("create document: %v", err)
	}

	if _, err := svc.SignDocument(ctx, doc.ID, "reviewer-1", "同意"); err != nil {
		t.Fatalf("first sign: %v", err)
	}
	if _, err := svc.SignDocument(ctx, doc.ID, "reviewer-2", "同意"); err != nil {
		t.Fatalf("second sign: %v", err)
	}

	if _, err := svc.IssueDocument(ctx, doc.ID); err != nil {
		t.Fatalf("issue document: %v", err)
	}
	cf, _ := st.GetCaseFile(caseID)
	if cf.Status != domain.CaseDecided {
		t.Fatalf("expected CaseDecided, got %s", cf.Status)
	}

	if _, err := svc.ServeDocument(ctx, doc.ID); err != nil {
		t.Fatalf("serve document: %v", err)
	}

	if _, err := svc.PartySignDocument(ctx, doc.ID, "张三"); err != nil {
		t.Fatalf("party sign: %v", err)
	}

	if err := svc.RecordCompliance(ctx, caseID, ComplianceRequest{
		Type: "fine_payment",
		Note: "已缴纳罚款5000元",
	}); err != nil {
		t.Fatalf("record compliance: %v", err)
	}

	if err := svc.VerifyAndClose(ctx, caseID, "officer-1", "回访核实，罚款已缴纳"); err != nil {
		t.Fatalf("verify and close: %v", err)
	}

	cf, _ = st.GetCaseFile(caseID)
	if cf.Status != domain.CaseClosed {
		t.Fatalf("expected CaseClosed, got %s", cf.Status)
	}
	if cf.ClosedAt == nil {
		t.Fatal("expected ClosedAt to be set")
	}
}

func TestService_CriminalTransfer(t *testing.T) {
	svc, st, clock := newTestService(t)
	ctx := context.Background()

	res, err := svc.RegisterClue(ctx, RegisterClueRequest{
		ReporterID:    "officer-1",
		ViolationType: domain.ViolationPoaching,
		DiscoveredAt:  *clock,
		Latitude:      30.0,
		Longitude:     100.0,
	})
	if err != nil {
		t.Fatalf("register clue: %v", err)
	}
	caseID := res.CaseFile.ID

	if err := svc.FlagCriminal(ctx, caseID); err != nil {
		t.Fatalf("flag criminal: %v", err)
	}

	if err := svc.TransferCase(ctx, caseID, "华隆森林公安局"); err != nil {
		t.Fatalf("transfer case: %v", err)
	}

	cf, _ := st.GetCaseFile(caseID)
	if cf.Status != domain.CaseTransferred {
		t.Fatalf("expected CaseTransferred, got %s", cf.Status)
	}
	if cf.TransferredTo != "华隆森林公安局" {
		t.Fatalf("unexpected transfer target: %s", cf.TransferredTo)
	}
	if !cf.ReportedToBureau {
		t.Fatal("expected case to be reported to forestry bureau")
	}
}

func TestService_TransferNonCriminalFails(t *testing.T) {
	svc, _, clock := newTestService(t)
	ctx := context.Background()

	res, err := svc.RegisterClue(ctx, RegisterClueRequest{
		ReporterID:    "officer-1",
		ViolationType: domain.ViolationPoaching,
		DiscoveredAt:  *clock,
		Latitude:      30.0,
		Longitude:     100.0,
	})
	if err != nil {
		t.Fatalf("register clue: %v", err)
	}

	err = svc.TransferCase(ctx, res.CaseFile.ID, "公安局")
	if !errors.Is(err, domain.ErrNotCriminalCase) {
		t.Fatalf("expected ErrNotCriminalCase, got %v", err)
	}
}

func TestService_OfflineEvidenceEnqueue(t *testing.T) {
	svc, st, clock := newTestService(t)
	ctx := context.Background()

	res, err := svc.RegisterClue(ctx, RegisterClueRequest{
		ReporterID:    "officer-1",
		ViolationType: domain.ViolationCoreAreaEntry,
		DiscoveredAt:  *clock,
		Latitude:      30.0,
		Longitude:     100.0,
	})
	if err != nil {
		t.Fatalf("register clue: %v", err)
	}
	if err := svc.StartInvestigation(ctx, res.CaseFile.ID); err != nil {
		t.Fatalf("start investigation: %v", err)
	}
	insp, err := svc.CreateInspection(ctx, CreateInspectionRequest{
		CaseFileID: res.CaseFile.ID,
		OfficerID:  "officer-1",
	})
	if err != nil {
		t.Fatalf("create inspection: %v", err)
	}

	ev, err := svc.CreateEvidence(ctx, CreateEvidenceRequest{
		CaseFileID:   res.CaseFile.ID,
		InspectionID: insp.ID,
		Type:         domain.EvidencePhoto,
		CapturedAt:   *clock,
		Offline:      true,
	})
	if err != nil {
		t.Fatalf("create evidence: %v", err)
	}
	if ev.Status != domain.EvidenceLocalPending {
		t.Fatalf("expected EvidenceLocalPending, got %s", ev.Status)
	}
	if st.OfflineQueueLen() != 1 {
		t.Fatalf("expected 1 item in offline queue, got %d", st.OfflineQueueLen())
	}
	if st.ListEvidenceByCase(res.CaseFile.ID) != nil {
		t.Fatal("offline evidence should not be in main store yet")
	}
}
