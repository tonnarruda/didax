package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/app/corrections"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/scan"
)

func (s *Server) routeCorrections() {
	if s.corrections == nil {
		return
	}
	s.mux.HandleFunc("GET /v1/corrections/queue", s.correctionQueue)
	s.mux.HandleFunc("GET /v1/corrections/by-question", s.correctionsByQuestion)
	s.mux.HandleFunc("GET /v1/corrections", s.listCorrections)
	s.mux.HandleFunc("GET /v1/corrections/{id}", s.getCorrection)
	s.mux.HandleFunc("POST /v1/corrections/{id}/grade", s.gradeCorrection)
	s.mux.HandleFunc("POST /v1/corrections/{id}/feedback", s.suggestCorrectionFeedback)
	s.mux.HandleFunc("GET /v1/grades", s.studentGrades)
	s.mux.HandleFunc("POST /v1/assessments/{id}/scan-batches", s.createScanBatch)
	s.mux.HandleFunc("GET /v1/assessments/{id}/scan-batches", s.listScanBatches)
	s.mux.HandleFunc("GET /v1/scan-batches/{id}", s.getScanBatch)
	s.mux.HandleFunc("POST /v1/scan-batches/{id}/files", s.addScanFile)
	s.mux.HandleFunc("POST /v1/scan-pages/{id}/review", s.reviewScanPage)
	s.mux.HandleFunc("POST /v1/scan-pages/{id}/reprocess", s.reprocessScanPage)
	s.mux.HandleFunc("POST /v1/scan-pages/{id}/discard", s.discardScanPage)
}

func (s *Server) correctionQueue(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	items, err := s.corrections.Queue(r.Context(), actor)
	if err != nil {
		writeCorrectionError(w, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		out = append(out, map[string]any{
			"assessment_id": item.AssessmentID, "title": item.Title, "class_id": item.ClassID,
			"class_name": item.ClassName, "pending": item.Pending,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) listCorrections(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	items, err := s.corrections.List(r.Context(), actor, r.URL.Query().Get("assessment_id"))
	if err != nil {
		writeCorrectionError(w, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		out = append(out, correctionBody(item))
	}
	writeJSON(w, http.StatusOK, map[string]any{"corrections": out})
}

func (s *Server) getCorrection(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	item, err := s.corrections.Get(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writeCorrectionError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, correctionBody(item))
}

func (s *Server) gradeCorrection(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		Feedback string `json:"feedback"`
		Items    []struct {
			Index    int     `json:"index"`
			Score    float64 `json:"score"`
			Feedback string  `json:"feedback"`
		} `json:"items"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	grades := make([]correction.ItemGrade, 0, len(req.Items))
	for _, item := range req.Items {
		grades = append(grades, correction.ItemGrade{Index: item.Index, Score: item.Score, Feedback: item.Feedback})
	}
	item, err := s.corrections.Grade(r.Context(), actor, r.PathValue("id"), corrections.GradeInput{Items: grades, Feedback: req.Feedback})
	if err != nil {
		writeCorrectionError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, correctionBody(item))
}

func (s *Server) suggestCorrectionFeedback(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	item, err := s.corrections.SuggestFeedback(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writeCorrectionError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, correctionBody(item))
}

func (s *Server) correctionsByQuestion(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	index, _ := strconv.Atoi(r.URL.Query().Get("item_index"))
	items, err := s.corrections.ByQuestion(r.Context(), actor, r.URL.Query().Get("assessment_id"), index)
	if err != nil {
		writeCorrectionError(w, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		out = append(out, map[string]any{
			"correction_id": item.CorrectionID, "student_id": item.StudentID, "student_name": item.StudentName,
			"answer": item.Answer, "score": item.Score, "status": item.Status,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) studentGrades(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	items, err := s.corrections.StudentGrades(r.Context(), actor)
	if err != nil {
		writeCorrectionError(w, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		out = append(out, map[string]any{
			"assessment_id": item.AssessmentID, "title": item.Title, "score": item.Score, "feedback": item.Feedback,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"grades": out})
}

func (s *Server) createScanBatch(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	batch, err := s.corrections.CreateBatch(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writeCorrectionError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, batchBody(batch, nil))
}

func (s *Server) listScanBatches(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	items, err := s.corrections.ListBatches(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writeCorrectionError(w, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		out = append(out, batchBody(item, nil))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) getScanBatch(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	batch, pages, err := s.corrections.GetBatch(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writeCorrectionError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, batchBody(batch, pages))
}

func (s *Server) addScanFile(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	in, err := readScanFile(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o arquivo.")
		return
	}
	page, err := s.corrections.AddFile(r.Context(), actor, r.PathValue("id"), in)
	if err != nil {
		writeCorrectionError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, pageBody(page))
}

func (s *Server) reviewScanPage(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		StudentID string `json:"student_id"`
		Answers   []struct {
			ItemIndex int    `json:"item_index"`
			Text      string `json:"text"`
		} `json:"answers"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	page, err := s.corrections.ReviewPage(r.Context(), actor, r.PathValue("id"), corrections.ReviewInput{
		StudentID: req.StudentID, Answers: scanAnswers(req.Answers),
	})
	if err != nil {
		writeCorrectionError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, pageBody(page))
}

func (s *Server) reprocessScanPage(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	page, err := s.corrections.ReprocessPage(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writeCorrectionError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, pageBody(page))
}

func (s *Server) discardScanPage(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	if err := s.corrections.DiscardPage(r.Context(), actor, r.PathValue("id")); err != nil {
		writeCorrectionError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func readScanFile(r *http.Request) (corrections.FileInput, error) {
	contentType := r.Header.Get("Content-Type")
	if strings.HasPrefix(contentType, "multipart/form-data") {
		if err := r.ParseMultipartForm(8 << 20); err != nil {
			return corrections.FileInput{}, err
		}
		file, header, err := r.FormFile("file")
		if err != nil {
			return corrections.FileInput{}, err
		}
		defer file.Close()
		_, _ = io.Copy(io.Discard, file)
		filename := header.Filename
		qr := r.FormValue("qr_text")
		readable := r.FormValue("readable") != "false" && !strings.Contains(strings.ToLower(filename), "ilegivel")
		return corrections.FileInput{Filename: filename, QRText: qr, Readable: readable}, nil
	}
	var req struct {
		Filename string `json:"filename"`
		QRText   string `json:"qr_text"`
		Readable bool   `json:"readable"`
		Answers  []struct {
			ItemIndex int    `json:"item_index"`
			Text      string `json:"text"`
		} `json:"answers"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return corrections.FileInput{}, err
	}
	return corrections.FileInput{Filename: req.Filename, QRText: req.QRText, Readable: req.Readable, Answers: scanAnswers(req.Answers)}, nil
}

func scanAnswers(in []struct {
	ItemIndex int    `json:"item_index"`
	Text      string `json:"text"`
}) []assessment.Answer {
	out := make([]assessment.Answer, 0, len(in))
	for _, item := range in {
		out = append(out, assessment.Answer{ItemIndex: item.ItemIndex, Text: item.Text})
	}
	return out
}

func correctionBody(item correction.Correction) map[string]any {
	items := make([]map[string]any, 0, len(item.Items))
	for _, questionItem := range item.Items {
		items = append(items, map[string]any{
			"prompt": questionItem.Prompt, "type": questionItem.Type, "answer": questionItem.Answer,
			"points": questionItem.Points, "student_answer": questionItem.StudentAnswer,
			"score": questionItem.Score, "feedback": questionItem.Feedback, "status": questionItem.Status,
		})
	}
	return map[string]any{
		"id": item.ID, "assessment_id": item.AssessmentID, "student_id": item.StudentID, "class_id": item.ClassID,
		"student_name": item.StudentName, "items": items, "status": item.Status, "score": item.Score,
		"feedback": item.Feedback, "suggested_feedback": item.SuggestedFeedback,
	}
}

func batchBody(batch scan.Batch, pages []scan.Page) map[string]any {
	body := map[string]any{"id": batch.ID, "assessment_id": batch.AssessmentID}
	if pages != nil {
		out := make([]map[string]any, 0, len(pages))
		for _, page := range pages {
			out = append(out, pageBody(page))
		}
		body["pages"] = out
	}
	return body
}

func pageBody(page scan.Page) map[string]any {
	return map[string]any{
		"id": page.ID, "batch_id": page.BatchID, "filename": page.Filename, "qr_text": page.QRText,
		"readable": page.Readable, "student_id": page.StudentID, "status": page.Status, "reason": page.Reason,
	}
}

func writeCorrectionError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, corrections.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden", "Sem permissão.")
	case errors.Is(err, corrections.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Não encontrado.")
	case errors.Is(err, corrections.ErrValidation):
		writeError(w, http.StatusUnprocessableEntity, "validation_failed", "Revise os dados da correção.")
	case errors.Is(err, corrections.ErrConflict):
		writeError(w, http.StatusConflict, "conflict", "Esta correção não aceita essa ação.")
	default:
		writeError(w, http.StatusInternalServerError, "internal", "Não foi possível concluir.")
	}
}
