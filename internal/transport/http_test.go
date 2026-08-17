package transport

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"hualong-pecms/internal/app"
	"hualong-pecms/internal/store"
)

var testClock = time.Date(2026, 8, 16, 10, 0, 0, 0, time.UTC)

func newTestHandler(t *testing.T) *Handler {
	t.Helper()
	st := store.New(func() time.Time { return testClock })
	idGen, _ := app.SequentialIDGenerator()
	return NewHandler(app.New(st, app.WithIDGenerator(idGen)))
}

func call(t *testing.T, h http.Handler, method, target string, body any) (int, []byte) {
	t.Helper()
	var reader io.Reader = http.NoBody
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal request body: %v", err)
		}
		reader = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, target, reader)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code, rec.Body.Bytes()
}

func registerCase(t *testing.T, h http.Handler, reporter, violation string, lat, lon float64) string {
	t.Helper()
	code, body := call(t, h, http.MethodPost, "/api/clues", map[string]any{
		"reporter_id":    reporter,
		"violation_type": violation,
		"description":    "巡护发现",
		"latitude":       lat,
		"longitude":      lon,
		"discovered_at":  testClock.Format(time.RFC3339),
	})
	if code != http.StatusCreated {
		t.Fatalf("register clue: expected 201, got %d body=%s", code, body)
	}
	var res struct {
		CaseFile struct {
			ID string `json:"id"`
		} `json:"case_file"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		t.Fatalf("decode register clue response: %v", err)
	}
	if res.CaseFile.ID == "" {
		t.Fatalf("empty case file id in response: %s", body)
	}
	return res.CaseFile.ID
}

func TestHandler_Health(t *testing.T) {
	h := newTestHandler(t)
	code, body := call(t, h, http.MethodGet, "/api/health", nil)
	if code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", code, body)
	}
}

func TestHandler_EvidenceUnknownInspectionReturnsNotFound(t *testing.T) {
	h := newTestHandler(t)
	caseID := registerCase(t, h, "officer-1", "poaching", 30.0, 100.0)

	code, body := call(t, h, http.MethodPost, "/api/cases/"+caseID+"/evidence", map[string]any{
		"inspection_id": "no-such-inspection",
		"type":          "photo",
		"description":   "伐桩照片",
		"captured_at":   testClock.Format(time.RFC3339),
	})
	if code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown inspection, got %d body=%s", code, body)
	}
}

func TestHandler_EvidenceFromAnotherCaseInspectionReturnsConflict(t *testing.T) {
	h := newTestHandler(t)
	caseA := registerCase(t, h, "officer-1", "poaching", 30.0, 100.0)
	caseB := registerCase(t, h, "officer-2", "illegal_felling", 40.0, 110.0)

	if code, body := call(t, h, http.MethodPost, "/api/cases/"+caseA+"/investigate", nil); code != http.StatusOK {
		t.Fatalf("start investigation: expected 200, got %d body=%s", code, body)
	}

	code, body := call(t, h, http.MethodPost, "/api/cases/"+caseA+"/inspections", map[string]any{
		"officer_id":  "officer-1",
		"location":    "核心区东部",
		"latitude":    30.0,
		"longitude":   100.0,
		"description": "现场勘验",
	})
	if code != http.StatusCreated {
		t.Fatalf("create inspection: expected 201, got %d body=%s", code, body)
	}
	var insp struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(body, &insp); err != nil {
		t.Fatalf("decode inspection response: %v", err)
	}

	code, body = call(t, h, http.MethodPost, "/api/cases/"+caseB+"/evidence", map[string]any{
		"inspection_id": insp.ID,
		"type":          "photo",
		"description":   "伐桩照片",
		"captured_at":   testClock.Format(time.RFC3339),
	})
	if code != http.StatusConflict {
		t.Fatalf("expected 409 when the inspection belongs to another case, got %d body=%s", code, body)
	}
}
