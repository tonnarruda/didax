package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/app/quizzes"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

// Quiz com IA (SPEC-020 QZ-06, QZ-07). Cobrança em limitAI (quiz = 5 créditos,
// quiz_editar = 3); qualquer erro devolve o crédito (CR-07).

type generateQuizRequest struct {
	Theme      string              `json:"theme"`
	Subject    string              `json:"subject"`
	Grade      string              `json:"grade"`
	Difficulty question.Difficulty `json:"difficulty"`
	Count      int                 `json:"count"`
	Context    string              `json:"context"`
	Language   lessonplan.Language `json:"language"`
}

// readQuizMultipart lê o briefing (parte "payload") e o arquivo de apoio
// opcional (parte "reference_file", PDF ou imagem até 12 MB).
func readQuizMultipart(w http.ResponseWriter, r *http.Request, req *generateQuizRequest) (*lessonplan.BookFile, error) {
	r.Body = http.MaxBytesReader(w, r.Body, lessonplan.MaxBookFileBytes+maxBodyBytes+(64<<10))
	if err := r.ParseMultipartForm(4 << 20); err != nil {
		return nil, lessonplan.Invalid("envio inválido ou maior que 12 MB",
			lessonplan.FieldError{Field: "reference_file", Reason: "too_large"})
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	dec := json.NewDecoder(strings.NewReader(r.FormValue("payload")))
	dec.DisallowUnknownFields()
	if err := dec.Decode(req); err != nil {
		return nil, lessonplan.Invalid("payload inválido: " + err.Error())
	}
	refTypes := map[string]bool{"application/pdf": true, "image/png": true, "image/jpeg": true, "image/webp": true}
	ref, _, err := readPart(r, "reference_file", "o arquivo de apoio", refTypes)
	return ref, err
}

func (s *Server) generateQuiz(w http.ResponseWriter, r *http.Request) {
	if !s.quizzesReady(w, r) {
		return
	}
	var req generateQuizRequest
	var ref *lessonplan.BookFile
	var err error
	if isMultipart(r) {
		ref, err = readQuizMultipart(w, r, &req)
	} else {
		err = decodeJSON(r, &req)
	}
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	in := quizzes.GenerateInput{
		Theme: req.Theme, Subject: req.Subject, Grade: req.Grade, Difficulty: req.Difficulty,
		Count: req.Count, Context: req.Context, Language: req.Language, Reference: ref,
	}
	// O total do progresso é a quantidade já com o padrão (10).
	total := req.Count
	if norm, nerr := quizzes.NormalizeGeneration(in); nerr == nil {
		total = norm.Count
	}
	sse, r := itemStream(w, r, total)
	q, err := s.quizzes.Generate(r.Context(), actorFrom(r.Context()), in)
	var body map[string]any
	if err == nil {
		body = quizResponse(q)
	}
	if s.finishStream(sse, r, err, body) {
		return
	}
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, body)
}

type aiEditQuizRequest struct {
	Instruction string `json:"instruction"`
}

// aiEditQuiz devolve a proposta da IA sem gravar (QZ-07): o editor mostra o
// antes e o depois e grava com PATCH usando base_version.
func (s *Server) aiEditQuiz(w http.ResponseWriter, r *http.Request) {
	if !s.quizzesReady(w, r) {
		return
	}
	var req aiEditQuizRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	p, err := s.quizzes.AIEdit(r.Context(), actorFrom(r.Context()), r.PathValue("id"), req.Instruction)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"proposal": quizResponse(p.Quiz), "base_version": p.BaseVersion})
}
