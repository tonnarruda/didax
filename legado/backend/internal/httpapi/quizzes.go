package httpapi

import (
	"context"
	"errors"
	"io"
	"net/http"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/quiz"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Rotas do quiz enquanto documento (SPEC-020 QZ-01 a QZ-05, QZ-10).

type quizQuestionDTO struct {
	ID     string            `json:"id"`
	Type   quiz.QuestionType `json:"type"`
	Prompt string            `json:"prompt"`
	// Choices são as alternativas, na ordem mostrada ao aluno.
	Choices []string `json:"choices"`
	// Correct é a posição da correta; null (ou -1) = nenhuma marcada.
	Correct    *int     `json:"correct"`
	TimeLimit  int      `json:"time_limit"`
	ImageID    string   `json:"image_id,omitempty"`
	SkillCodes []string `json:"skill_codes,omitempty"`
}

type quizCreateRequest struct {
	Title     string            `json:"title"`
	Subject   string            `json:"subject"`
	Grade     string            `json:"grade"`
	Questions []quizQuestionDTO `json:"questions"`
}

type quizPatchRequest struct {
	// ExpectedVersion é a versão que o editor leu (QZ-03); obrigatória.
	ExpectedVersion *int               `json:"expected_version"`
	Title           *string            `json:"title"`
	Subject         *string            `json:"subject"`
	Grade           *string            `json:"grade"`
	Questions       *[]quizQuestionDTO `json:"questions"`
}

type quizImportRequest struct {
	ExpectedVersion *int     `json:"expected_version"`
	QuestionIDs     []string `json:"question_ids"`
}

func (d quizQuestionDTO) toDomain() quiz.Question {
	correct := quiz.NoCorrect
	if d.Correct != nil {
		correct = *d.Correct
	}
	return quiz.Question{
		ID: d.ID, Type: d.Type, Prompt: d.Prompt, Choices: d.Choices, Correct: correct,
		TimeLimit: d.TimeLimit, ImageID: d.ImageID, SkillCodes: d.SkillCodes,
	}
}

func quizQuestionsFrom(in []quizQuestionDTO) []quiz.Question {
	out := make([]quiz.Question, len(in))
	for i, d := range in {
		out[i] = d.toDomain()
	}
	return out
}

func quizQuestionResponse(q quiz.Question) map[string]any {
	var correct any
	if q.Correct != quiz.NoCorrect {
		correct = q.Correct
	}
	return map[string]any{
		"id": q.ID, "type": q.Type, "prompt": q.Prompt, "choices": emptyStrings(q.Choices),
		"correct": correct, "time_limit": q.TimeLimit, "image_id": q.ImageID,
		"skill_codes": emptyStrings(q.SkillCodes),
	}
}

func quizResponse(q *quiz.Quiz) map[string]any {
	questions := make([]map[string]any, len(q.Questions))
	for i, item := range q.Questions {
		questions[i] = quizQuestionResponse(item)
	}
	problems := make([]map[string]any, 0)
	for _, p := range q.ReadyToPlay() {
		problems = append(problems, map[string]any{"question": p.Question, "field": p.Field, "reason": p.Reason})
	}
	out := quizSummary(q)
	out["questions"] = questions
	out["problems"] = problems
	return out
}

// quizSummary é a linha da lista (QZ-10): sem as perguntas.
func quizSummary(q *quiz.Quiz) map[string]any {
	out := map[string]any{
		"id": q.ID, "owner_id": q.OwnerID, "title": q.Title, "subject": q.Subject,
		"grade": q.Grade, "version": q.Version, "question_count": len(q.Questions),
		"ready": len(q.ReadyToPlay()) == 0, "trashed": q.Trashed(),
		"created_at": q.CreatedAt.UTC().Format(timeRFC3339),
		"updated_at": q.UpdatedAt.UTC().Format(timeRFC3339),
	}
	if q.DeletedAt != nil {
		out["deleted_at"] = q.DeletedAt.UTC().Format(timeRFC3339)
	}
	return out
}

func (s *Server) quizzesReady(w http.ResponseWriter, r *http.Request) bool {
	if s.quizzes == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de quiz indisponível", nil))
		return false
	}
	return true
}

func requireVersion(v *int) error {
	if v == nil {
		return lessonplan.Invalid("informe a versão que o editor leu",
			lessonplan.FieldError{Field: "expected_version", Reason: "required"})
	}
	return nil
}

func (s *Server) createQuiz(w http.ResponseWriter, r *http.Request) {
	if !s.quizzesReady(w, r) {
		return
	}
	var req quizCreateRequest
	if err := decodeJSONIfPresent(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	q, err := s.quizzes.Create(r.Context(), actorFrom(r.Context()), quiz.Input{
		Title: req.Title, Subject: req.Subject, Grade: req.Grade, Questions: quizQuestionsFrom(req.Questions),
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, quizResponse(q))
}

func (s *Server) listQuizzes(w http.ResponseWriter, r *http.Request) {
	if !s.quizzesReady(w, r) {
		return
	}
	q := r.URL.Query()
	list, err := s.quizzes.List(r.Context(), actorFrom(r.Context()), ports.QuizFilter{
		Text: q.Get("q"), Trashed: q.Get("trashed") == "1" || q.Get("trashed") == "true",
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]map[string]any, 0, len(list))
	for _, item := range list {
		items = append(items, quizSummary(item))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) getQuiz(w http.ResponseWriter, r *http.Request) {
	if !s.quizzesReady(w, r) {
		return
	}
	q, err := s.quizzes.Get(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, quizResponse(q))
}

func (s *Server) updateQuiz(w http.ResponseWriter, r *http.Request) {
	if !s.quizzesReady(w, r) {
		return
	}
	var req quizPatchRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	if err := requireVersion(req.ExpectedVersion); err != nil {
		s.writeError(w, r, err)
		return
	}
	patch := quiz.Patch{Title: req.Title, Subject: req.Subject, Grade: req.Grade}
	if req.Questions != nil {
		list := quizQuestionsFrom(*req.Questions)
		patch.Questions = &list
	}
	q, err := s.quizzes.Update(r.Context(), actorFrom(r.Context()), r.PathValue("id"), *req.ExpectedVersion, patch)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, quizResponse(q))
}

func (s *Server) trashQuiz(w http.ResponseWriter, r *http.Request) {
	if s.quizzes == nil {
		s.quizzesReady(w, r)
		return
	}
	s.quizAction(w, r, s.quizzes.Trash)
}

func (s *Server) restoreQuiz(w http.ResponseWriter, r *http.Request) {
	if s.quizzes == nil {
		s.quizzesReady(w, r)
		return
	}
	s.quizAction(w, r, s.quizzes.Restore)
}

func (s *Server) duplicateQuiz(w http.ResponseWriter, r *http.Request) {
	if !s.quizzesReady(w, r) {
		return
	}
	q, err := s.quizzes.Duplicate(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, quizResponse(q))
}

// quizAction atende as rotas que só mudam o estado do quiz (lixeira).
func (s *Server) quizAction(w http.ResponseWriter, r *http.Request,
	do func(context.Context, lessonplan.Actor, string) (*quiz.Quiz, error)) {
	if !s.quizzesReady(w, r) {
		return
	}
	q, err := do(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, quizResponse(q))
}

func (s *Server) importQuizQuestions(w http.ResponseWriter, r *http.Request) {
	if !s.quizzesReady(w, r) {
		return
	}
	var req quizImportRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	if err := requireVersion(req.ExpectedVersion); err != nil {
		s.writeError(w, r, err)
		return
	}
	res, err := s.quizzes.ImportQuestions(r.Context(), actorFrom(r.Context()), r.PathValue("id"), *req.ExpectedVersion, req.QuestionIDs)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	skipped := make([]map[string]any, 0, len(res.Skipped))
	for _, sk := range res.Skipped {
		skipped = append(skipped, map[string]any{"question_id": sk.QuestionID, "reason": sk.Reason})
	}
	writeJSON(w, http.StatusOK, map[string]any{"quiz": quizResponse(res.Quiz), "skipped": skipped})
}

// uploadQuizImage recebe a imagem crua no corpo (JPEG, PNG ou WebP); o tipo é
// conferido pelos bytes, não pelo cabeçalho (QZ-04).
func (s *Server) uploadQuizImage(w http.ResponseWriter, r *http.Request) {
	if !s.quizzesReady(w, r) {
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, quiz.MaxImageBytes))
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			s.writeError(w, r, lessonplan.Invalid("a imagem passa de 1 MB",
				lessonplan.FieldError{Field: "image", Reason: "too_large"}))
			return
		}
		s.writeError(w, r, lessonplan.Invalid("não foi possível ler a imagem"))
		return
	}
	img, err := s.quizzes.UploadImage(r.Context(), actorFrom(r.Context()), data)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": img.ID, "content_type": img.ContentType})
}

func (s *Server) getQuizImage(w http.ResponseWriter, r *http.Request) {
	if !s.quizzesReady(w, r) {
		return
	}
	img, err := s.quizzes.Image(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	// A imagem nunca muda (troca = ID novo), mas é da escola: cache só no navegador.
	w.Header().Set("Content-Type", img.ContentType)
	w.Header().Set("Cache-Control", "private, max-age=86400, immutable")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(img.Data)
}

// exportQuizPDF baixa o quiz em PDF (QZ-09): download direto, como a prova.
func (s *Server) exportQuizPDF(w http.ResponseWriter, r *http.Request) {
	if !s.quizzesReady(w, r) {
		return
	}
	out, err := s.quizzes.ExportPDF(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", out.ContentType)
	w.Header().Set("Content-Disposition", attachmentDisposition(out.Filename))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(out.Body)
}
