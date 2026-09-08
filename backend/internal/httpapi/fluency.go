package httpapi

import (
	"io"
	"net/http"
	"strings"

	appfluency "github.com/tonnarruda/didax/backend/internal/app/fluency"
	"github.com/tonnarruda/didax/backend/internal/domain/fluency"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

type fluencyTaskRequest struct {
	Title      string           `json:"title"`
	Subject    string           `json:"subject"`
	Grade      string           `json:"grade"`
	ClassIDs   []string         `json:"class_ids"`
	Modality   fluency.Modality `json:"modality"`
	Words      []string         `json:"words"`
	Passage    string           `json:"passage"`
	MaxSeconds int              `json:"max_seconds"`
}

func fluencyTaskResponse(t *fluency.Task) map[string]any {
	return map[string]any{
		"id": t.ID, "title": t.Title, "subject": t.Subject, "grade": t.Grade,
		"class_ids": emptyStrings(t.ClassIDs), "modality": t.Modality,
		"words": emptyStrings(t.Words), "passage": t.Passage,
		"status": t.Status, "max_seconds": t.MaxSeconds,
		"created_at": t.CreatedAt.UTC().Format(timeRFC3339),
		"updated_at": t.UpdatedAt.UTC().Format(timeRFC3339),
	}
}

func fluencyAttemptResponse(a *fluency.Attempt) map[string]any {
	return map[string]any{
		"id": a.ID, "task_id": a.TaskID, "class_id": a.ClassID,
		"student_id": a.StudentID, "student_name": a.StudentName,
		"transcript": a.Transcript, "level": int(a.Level), "level_label": a.LevelLabel,
		"score": a.Score, "accuracy": a.Accuracy, "feedback": a.Feedback,
		"errors": emptyStrings(a.Errors), "status": a.Status,
		"has_audio":  a.AudioKey != "",
		"created_at": a.CreatedAt.UTC().Format(timeRFC3339),
		"updated_at": a.UpdatedAt.UTC().Format(timeRFC3339),
	}
}

func (s *Server) createFluencyTask(w http.ResponseWriter, r *http.Request) {
	if s.fluency == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de fluência indisponível", nil))
		return
	}
	var req fluencyTaskRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	task, err := s.fluency.Create(r.Context(), actorFrom(r.Context()), appfluency.CreateInput{
		Title: req.Title, Subject: req.Subject, Grade: req.Grade, ClassIDs: req.ClassIDs,
		Modality: req.Modality, Words: req.Words, Passage: req.Passage, MaxSeconds: req.MaxSeconds,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, fluencyTaskResponse(task))
}

func (s *Server) listFluencyTasks(w http.ResponseWriter, r *http.Request) {
	if s.fluency == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de fluência indisponível", nil))
		return
	}
	items, err := s.fluency.List(r.Context(), actorFrom(r.Context()), ports.FluencyTaskFilter{
		Status:   fluency.Status(r.URL.Query().Get("status")),
		ClassID:  r.URL.Query().Get("class_id"),
		Modality: fluency.Modality(r.URL.Query().Get("modality")),
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, t := range items {
		out = append(out, fluencyTaskResponse(t))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) getFluencyTask(w http.ResponseWriter, r *http.Request) {
	if s.fluency == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de fluência indisponível", nil))
		return
	}
	task, err := s.fluency.Get(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, fluencyTaskResponse(task))
}

func (s *Server) publishFluencyTask(w http.ResponseWriter, r *http.Request) {
	if s.fluency == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de fluência indisponível", nil))
		return
	}
	task, err := s.fluency.Publish(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, fluencyTaskResponse(task))
}

func (s *Server) submitFluencyAttempt(w http.ResponseWriter, r *http.Request) {
	if s.fluency == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de fluência indisponível", nil))
		return
	}
	in := appfluency.SubmitInput{TaskID: r.PathValue("id")}
	ct := r.Header.Get("Content-Type")
	if !strings.HasPrefix(ct, "multipart/form-data") {
		s.writeError(w, r, lessonplan.Invalid("envie áudio em multipart", lessonplan.FieldError{Field: "audio", Reason: "required"}))
		return
	}
	if err := r.ParseMultipartForm(12 << 20); err != nil {
		s.writeError(w, r, lessonplan.Invalid("multipart inválido", lessonplan.FieldError{Field: "audio", Reason: "invalid"}))
		return
	}
	in.ClassID = r.FormValue("class_id")
	file, header, err := r.FormFile("audio")
	if err != nil {
		s.writeError(w, r, lessonplan.Invalid("áudio obrigatório", lessonplan.FieldError{Field: "audio", Reason: "required"}))
		return
	}
	defer file.Close()
	data, readErr := io.ReadAll(io.LimitReader(file, 12<<20))
	if readErr != nil {
		s.writeError(w, r, lessonplan.Internal("falha ao ler áudio", readErr))
		return
	}
	if len(data) == 0 {
		s.writeError(w, r, lessonplan.Invalid("áudio obrigatório", lessonplan.FieldError{Field: "audio", Reason: "required"}))
		return
	}
	in.Audio = data
	in.ContentType = header.Header.Get("Content-Type")
	if in.ContentType == "" {
		in.ContentType = "application/octet-stream"
	}
	attempt, err := s.fluency.Submit(r.Context(), actorFrom(r.Context()), in)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, fluencyAttemptResponse(attempt))
}

func (s *Server) listFluencyAttempts(w http.ResponseWriter, r *http.Request) {
	if s.fluency == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de fluência indisponível", nil))
		return
	}
	items, err := s.fluency.ListAttempts(r.Context(), actorFrom(r.Context()), ports.FluencyAttemptFilter{
		TaskID:    r.URL.Query().Get("task_id"),
		StudentID: r.URL.Query().Get("student_id"),
		Status:    fluency.AttemptStatus(r.URL.Query().Get("status")),
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, a := range items {
		out = append(out, fluencyAttemptResponse(a))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) getFluencyAttempt(w http.ResponseWriter, r *http.Request) {
	if s.fluency == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de fluência indisponível", nil))
		return
	}
	a, err := s.fluency.GetAttempt(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, fluencyAttemptResponse(a))
}

func (s *Server) getFluencyAttemptAudio(w http.ResponseWriter, r *http.Request) {
	if s.fluency == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de fluência indisponível", nil))
		return
	}
	data, contentType, err := s.fluency.GetAudio(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Disposition", attachmentDisposition("audio"))
	w.Header().Set("Cache-Control", "private, max-age=60")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}
