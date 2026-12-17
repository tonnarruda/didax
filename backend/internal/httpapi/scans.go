package httpapi

import (
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/scans"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/scan"
)

// Folha de respostas com QR (SPEC-021).

func (s *Server) requireScans(w http.ResponseWriter, r *http.Request) bool {
	if s.scans == nil {
		s.writeError(w, r, lessonplan.Internal("folhas de resposta indisponíveis", nil))
		return false
	}
	return true
}

func (s *Server) answerSheetsPDF(w http.ResponseWriter, r *http.Request) {
	if !s.requireScans(w, r) {
		return
	}
	out, err := s.scans.SheetsPDF(r.Context(), actorFrom(r.Context()), r.PathValue("id"), r.URL.Query().Get("class_id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", out.ContentType)
	w.Header().Set("Content-Disposition", attachmentDisposition(out.Filename))
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(out.Body)
}

func (s *Server) createScanBatch(w http.ResponseWriter, r *http.Request) {
	if !s.requireScans(w, r) {
		return
	}
	v, err := s.scans.CreateBatch(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, batchResponse(v))
}

func (s *Server) listScanBatches(w http.ResponseWriter, r *http.Request) {
	if !s.requireScans(w, r) {
		return
	}
	list, err := s.scans.Batches(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]map[string]any, 0, len(list))
	for _, v := range list {
		b := batchResponse(v)
		delete(b, "pages")
		items = append(items, b)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// maxScanFileBytes é o maior arquivo aceito (PDF de 40 MB) mais o envelope.
const maxScanFileBytes = scans.MaxPDFBytes + (1 << 20)

func (s *Server) addScanFile(w http.ResponseWriter, r *http.Request) {
	if !s.requireScans(w, r) {
		return
	}
	// PDF de 40 MB no Wi-Fi da escola passa dos 30 s de ReadTimeout do servidor.
	_ = http.NewResponseController(w).SetReadDeadline(time.Now().Add(3 * time.Minute))
	r.Body = http.MaxBytesReader(w, r.Body, maxScanFileBytes)
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		s.writeError(w, r, lessonplan.Invalid("arquivo grande demais ou envio inválido (até 40 MB por arquivo)",
			lessonplan.FieldError{Field: "file", Reason: "invalid"}))
		return
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	files := r.MultipartForm.File["file"]
	if len(files) != 1 {
		s.writeError(w, r, lessonplan.Invalid("envie um arquivo por vez", lessonplan.FieldError{Field: "file", Reason: "required"}))
		return
	}
	f, err := files[0].Open()
	if err != nil {
		s.writeError(w, r, lessonplan.Invalid("falha ao ler arquivo", lessonplan.FieldError{Field: "file", Reason: "invalid"}))
		return
	}
	data, err := io.ReadAll(f)
	_ = f.Close()
	if err != nil {
		s.writeError(w, r, lessonplan.Invalid("falha ao ler arquivo", lessonplan.FieldError{Field: "file", Reason: "invalid"}))
		return
	}
	pages, err := s.scans.AddFile(r.Context(), actorFrom(r.Context()), r.PathValue("id"), scans.UploadFile{Name: files[0].Filename, Data: data})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]map[string]any, 0, len(pages))
	for _, p := range pages {
		items = append(items, pageResponse(p))
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"pages": items})
}

func (s *Server) getScanBatch(w http.ResponseWriter, r *http.Request) {
	if !s.requireScans(w, r) {
		return
	}
	v, err := s.scans.Batch(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, batchResponse(v))
}

func (s *Server) getScanPageImage(w http.ResponseWriter, r *http.Request) {
	if !s.requireScans(w, r) {
		return
	}
	data, ct, err := s.scans.PageImage(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

type reviewRequest struct {
	Answers []struct {
		ItemIndex int      `json:"item_index"`
		Choice    *int     `json:"choice"`
		Points    *float64 `json:"points"`
		// Text: resposta escrita digitada pelo professor (quadro ilegível).
		Text *string `json:"text"`
	} `json:"answers"`
}

func (s *Server) reviewScanPage(w http.ResponseWriter, r *http.Request) {
	if !s.requireScans(w, r) {
		return
	}
	var req reviewRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	decisions := make(map[int]scan.Decision, len(req.Answers))
	for _, a := range req.Answers {
		decisions[a.ItemIndex] = scan.Decision{Choice: a.Choice, Points: a.Points, Text: a.Text}
	}
	p, err := s.scans.Review(r.Context(), actorFrom(r.Context()), r.PathValue("id"), decisions)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, pageResponse(p))
}

func (s *Server) reprocessScanPage(w http.ResponseWriter, r *http.Request) {
	if !s.requireScans(w, r) {
		return
	}
	p, err := s.scans.Reprocess(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, pageResponse(p))
}

func (s *Server) discardScanPage(w http.ResponseWriter, r *http.Request) {
	if !s.requireScans(w, r) {
		return
	}
	p, err := s.scans.Discard(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, pageResponse(p))
}

func batchResponse(v *scans.BatchView) map[string]any {
	counts := map[string]int{}
	for _, st := range []scan.Status{scan.StatusQueued, scan.StatusProcessing, scan.StatusNeedsReview, scan.StatusCommitted,
		scan.StatusDuplicate, scan.StatusFailed, scan.StatusDiscarded} {
		counts[string(st)] = v.Counts[st]
	}
	pages := make([]map[string]any, 0, len(v.Pages))
	for _, p := range v.Pages {
		pages = append(pages, pageResponse(p))
	}
	return map[string]any{
		"id": v.Batch.ID, "assessment_id": v.Batch.AssessmentID, "created_at": v.Batch.CreatedAt.UTC().Format(timeRFC3339),
		"total": len(v.Pages), "counts": counts, "pages": pages,
	}
}

func pageResponse(p *scan.Page) map[string]any {
	answers := make([]map[string]any, 0, len(p.Answers))
	for _, a := range p.Answers {
		var choice any
		if a.Choice >= 0 {
			choice = a.Choice
		}
		fills := a.Fills
		if fills == nil {
			fills = []float64{}
		}
		ans := map[string]any{
			"item_index": a.ItemIndex, "type": a.Type, "state": a.State, "choice": choice,
			"fills": fills, "confidence": a.Confidence, "reviewed": a.Reviewed, "resolved": a.Resolved(),
			// number: o número que o aluno viu na folha (prova embaralhada);
			// item_index continua o índice original na prova.
			"number": a.ShownNumber(),
		}
		if a.Written {
			// Resposta escrita na página de discursivas, transcrita pela IA.
			ans["written"], ans["text"] = true, a.Text
		}
		if a.GradeRow() {
			// Linha de nota do professor: a nota máxima, a "+½" e a nota lida
			// ou revisada (null enquanto pendente).
			var pts any
			if a.Resolved() {
				pts = a.Points
			}
			ans["grade_row"], ans["max"], ans["half"], ans["points"] = true, a.Max, a.Half, pts
		}
		answers = append(answers, ans)
	}
	out := map[string]any{
		"id": p.ID, "batch_id": p.BatchID, "assessment_id": p.AssessmentID, "file_name": p.FileName,
		"page_number": p.PageNumber, "status": p.Status, "reason": p.Reason, "message": strings.TrimSpace(p.LastError),
		"student_id": p.StudentID, "student_name": p.StudentName, "class_id": p.ClassID,
		"has_image": p.ImageKey != "", "normalized": p.Normalized, "answers": answers, "pending": p.Pending(),
		"sharpness": p.Sharpness, "attempts": p.Attempts, "submission_id": p.SubmissionID, "disc_page": p.DiscPage,
		"created_at": p.CreatedAt.UTC().Format(timeRFC3339), "updated_at": p.UpdatedAt.UTC().Format(timeRFC3339),
	}
	if p.ReviewedAt != nil {
		out["reviewed_at"] = p.ReviewedAt.UTC().Format(timeRFC3339)
	}
	return out
}
