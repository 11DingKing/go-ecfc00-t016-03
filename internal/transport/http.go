package transport

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"hualong-pecms/internal/app"
	"hualong-pecms/internal/domain"
)

type Handler struct {
	svc *app.Service
	mux *http.ServeMux
}

func NewHandler(svc *app.Service) *Handler {
	h := &Handler{svc: svc, mux: http.NewServeMux()}
	h.registerRoutes()
	return h
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mux.ServeHTTP(w, r)
}

func (h *Handler) registerRoutes() {
	h.mux.HandleFunc("GET /api/health", h.health)
	h.mux.HandleFunc("POST /api/clues", h.registerClue)
	h.mux.HandleFunc("GET /api/cases", h.listCases)
	h.mux.HandleFunc("GET /api/cases/{id}", h.getCase)
	h.mux.HandleFunc("POST /api/cases/{id}/investigate", h.startInvestigation)
	h.mux.HandleFunc("POST /api/cases/{id}/inspections", h.createInspection)
	h.mux.HandleFunc("POST /api/cases/{id}/evidence", h.createEvidence)
	h.mux.HandleFunc("POST /api/cases/{id}/review", h.submitForReview)
	h.mux.HandleFunc("POST /api/cases/{id}/documents", h.createDocument)
	h.mux.HandleFunc("POST /api/documents/{id}/sign", h.signDocument)
	h.mux.HandleFunc("POST /api/documents/{id}/issue", h.issueDocument)
	h.mux.HandleFunc("POST /api/documents/{id}/serve", h.serveDocument)
	h.mux.HandleFunc("POST /api/documents/{id}/party-sign", h.partySignDocument)
	h.mux.HandleFunc("POST /api/cases/{id}/comply", h.recordCompliance)
	h.mux.HandleFunc("POST /api/cases/{id}/verify", h.verifyAndClose)
	h.mux.HandleFunc("POST /api/cases/{id}/flag-criminal", h.flagCriminal)
	h.mux.HandleFunc("POST /api/cases/{id}/transfer", h.transferCase)
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

type registerClueRequest struct {
	ReporterID    string  `json:"reporter_id"`
	ViolationType string  `json:"violation_type"`
	Description   string  `json:"description"`
	Latitude      float64 `json:"latitude"`
	Longitude     float64 `json:"longitude"`
	DiscoveredAt  string  `json:"discovered_at"`
}

func (h *Handler) registerClue(w http.ResponseWriter, r *http.Request) {
	var req registerClueRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if req.ReporterID == "" || req.ViolationType == "" {
		writeError(w, http.StatusBadRequest, errors.New("reporter_id and violation_type are required"))
		return
	}
	discovered, err := parseTime(req.DiscoveredAt)
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid discovered_at: %w", err))
		return
	}
	res, err := h.svc.RegisterClue(r.Context(), app.RegisterClueRequest{
		ReporterID:    req.ReporterID,
		ViolationType: domain.ViolationType(req.ViolationType),
		Description:   req.Description,
		Latitude:      req.Latitude,
		Longitude:     req.Longitude,
		DiscoveredAt:  discovered,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (h *Handler) listCases(w http.ResponseWriter, r *http.Request) {
	cases, err := h.svc.ListCases(r.Context())
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cases)
}

func (h *Handler) getCase(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	detail, err := h.svc.GetCase(r.Context(), id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (h *Handler) startInvestigation(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := h.svc.StartInvestigation(r.Context(), id); err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "investigating"})
}

type createInspectionRequest struct {
	OfficerID    string  `json:"officer_id"`
	Location     string  `json:"location"`
	Latitude     float64 `json:"latitude"`
	Longitude    float64 `json:"longitude"`
	Description  string  `json:"description"`
	PartyPresent bool    `json:"party_present"`
	PartyName    string  `json:"party_name"`
}

func (h *Handler) createInspection(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req createInspectionRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	insp, err := h.svc.CreateInspection(r.Context(), app.CreateInspectionRequest{
		CaseFileID:   id,
		OfficerID:    req.OfficerID,
		Location:     req.Location,
		Latitude:     req.Latitude,
		Longitude:    req.Longitude,
		Description:  req.Description,
		PartyPresent: req.PartyPresent,
		PartyName:    req.PartyName,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, insp)
}

type createEvidenceRequest struct {
	InspectionID string `json:"inspection_id"`
	Type         string `json:"type"`
	Description  string `json:"description"`
	Data         []byte `json:"data"`
	CapturedAt   string `json:"captured_at"`
	Offline      bool   `json:"offline"`
	PartySigned  bool   `json:"party_signed"`
}

func (h *Handler) createEvidence(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req createEvidenceRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	captured, err := parseTime(req.CapturedAt)
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid captured_at: %w", err))
		return
	}
	ev, err := h.svc.CreateEvidence(r.Context(), app.CreateEvidenceRequest{
		CaseFileID:   id,
		InspectionID: req.InspectionID,
		Type:         domain.EvidenceType(req.Type),
		Description:  req.Description,
		Data:         req.Data,
		CapturedAt:   captured,
		Offline:      req.Offline,
		PartySigned:  req.PartySigned,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, ev)
}

func (h *Handler) submitForReview(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := h.svc.SubmitForReview(r.Context(), id); err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "under_review"})
}

type createDocumentRequest struct {
	Type     string  `json:"type"`
	Title    string  `json:"title"`
	Content  string  `json:"content"`
	Amount   float64 `json:"amount"`
	Deadline string  `json:"deadline"`
}

func (h *Handler) createDocument(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req createDocumentRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var deadline *time.Time
	if req.Deadline != "" {
		t, err := parseTime(req.Deadline)
		if err != nil {
			writeError(w, http.StatusBadRequest, fmt.Errorf("invalid deadline: %w", err))
			return
		}
		deadline = &t
	}
	doc, err := h.svc.CreateDocument(r.Context(), app.CreateDocumentRequest{
		CaseFileID: id,
		Type:       domain.DocumentType(req.Type),
		Title:      req.Title,
		Content:    req.Content,
		Amount:     req.Amount,
		Deadline:   deadline,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, doc)
}

type signDocumentRequest struct {
	ReviewerID string `json:"reviewer_id"`
	Comment    string `json:"comment"`
}

func (h *Handler) signDocument(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req signDocumentRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	doc, err := h.svc.SignDocument(r.Context(), id, req.ReviewerID, req.Comment)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, doc)
}

func (h *Handler) issueDocument(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	doc, err := h.svc.IssueDocument(r.Context(), id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, doc)
}

func (h *Handler) serveDocument(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	doc, err := h.svc.ServeDocument(r.Context(), id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, doc)
}

type partySignRequest struct {
	PartyName string `json:"party_name"`
}

func (h *Handler) partySignDocument(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req partySignRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	doc, err := h.svc.PartySignDocument(r.Context(), id, req.PartyName)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, doc)
}

type complyRequest struct {
	Type string `json:"type"`
	Note string `json:"note"`
}

func (h *Handler) recordCompliance(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req complyRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := h.svc.RecordCompliance(r.Context(), id, app.ComplianceRequest{
		Type: req.Type,
		Note: req.Note,
	}); err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "complying"})
}

type verifyRequest struct {
	OfficerID string `json:"officer_id"`
	Note      string `json:"note"`
}

func (h *Handler) verifyAndClose(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req verifyRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := h.svc.VerifyAndClose(r.Context(), id, req.OfficerID, req.Note); err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "closed"})
}

func (h *Handler) flagCriminal(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := h.svc.FlagCriminal(r.Context(), id); err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "flagged_criminal"})
}

type transferRequest struct {
	Target string `json:"target"`
}

func (h *Handler) transferCase(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req transferRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := h.svc.TransferCase(r.Context(), id, req.Target); err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "transferred"})
}

func decodeJSON(r *http.Request, v interface{}) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write json error: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func writeDomainError(w http.ResponseWriter, err error) {
	writeJSON(w, errorStatus(err), map[string]string{"error": err.Error()})
}

func errorStatus(err error) int {
	switch {
	case errors.Is(err, domain.ErrCaseNotFound),
		errors.Is(err, domain.ErrClueNotFound),
		errors.Is(err, domain.ErrDocumentNotFound),
		errors.Is(err, domain.ErrEvidenceNotFound),
		errors.Is(err, domain.ErrInspectionNotFound):
		return http.StatusNotFound
	case errors.Is(err, domain.ErrInvalidTransition),
		errors.Is(err, domain.ErrAlreadyTransferred),
		errors.Is(err, domain.ErrNotCriminalCase),
		errors.Is(err, domain.ErrDuplicateReviewer),
		errors.Is(err, domain.ErrDualSignRequired),
		errors.Is(err, domain.ErrDocumentNotApproved),
		errors.Is(err, domain.ErrEvidenceNotLinked),
		errors.Is(err, domain.ErrPartySignatureRequired):
		return http.StatusConflict
	case errors.Is(err, domain.ErrClueOverdue),
		errors.Is(err, domain.ErrRectificationOverdue),
		errors.Is(err, domain.ErrTransferOverdue):
		return http.StatusUnprocessableEntity
	default:
		return http.StatusInternalServerError
	}
}

func parseTime(s string) (time.Time, error) {
	if s == "" {
		return time.Now(), nil
	}
	return time.Parse(time.RFC3339, s)
}
