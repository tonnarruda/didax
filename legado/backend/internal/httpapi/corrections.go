package httpapi

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/app/corrections"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

type answerRequest struct {
	ItemIndex int    `json:"item_index"`
	Text      string `json:"text"`
}
type submissionRequest struct {
	AssessmentID string          `json:"assessment_id"`
	ClassID      string          `json:"class_id"`
	StudentID    string          `json:"student_id"`
	StudentName  string          `json:"student_name"`
	Answers      []answerRequest `json:"answers"`
}
type gradeRequest struct {
	Score    float64 `json:"score"`
	Feedback string  `json:"feedback"`
	// OpenPoints presente (mesmo vazio, em prova só objetiva): correção
	// questão a questão, a nota é a soma e Score é ignorado. Ausente: nota
	// total digitada, sem divisão por questão (cliente antigo).
	OpenPoints *[]openPointRequest `json:"open_points"`
}
type openPointRequest struct {
	ItemIndex int     `json:"item_index"`
	Points    float64 `json:"points"`
}

func answers(values []answerRequest) []correction.Answer {
	out := make([]correction.Answer, 0, len(values))
	for _, v := range values {
		out = append(out, correction.Answer{ItemIndex: v.ItemIndex, Text: v.Text})
	}
	return out
}
func submissionResponse(v *correction.Submission) map[string]any {
	atts := make([]map[string]any, 0, len(v.Attachments))
	for i, a := range v.Attachments {
		atts = append(atts, map[string]any{
			"index": i, "name": a.Name, "content_type": a.ContentType,
		})
	}
	origin := v.Origin
	if origin == "" {
		origin = correction.OriginOnline
	}
	return map[string]any{
		"id": v.ID, "assessment_id": v.AssessmentID, "class_id": v.ClassID,
		"student_id": v.StudentID, "student_name": v.StudentName, "answers": v.Answers,
		"score": v.Score, "feedback": v.Feedback, "status": v.Status,
		"origin": origin, "attachments": atts,
		"created_at": v.CreatedAt.UTC().Format(timeRFC3339),
		"updated_at": v.UpdatedAt.UTC().Format(timeRFC3339),
	}
}

// submissionsResponse serializa submissões e, para quem corrige, anexa
// auto_grade_block: por que "Corrigir pelo gabarito" não se aplica ("" =
// pode). A regra fica no serviço; o frontend só exibe.
func (s *Server) submissionsResponse(r *http.Request, subs []*correction.Submission) []map[string]any {
	blocks := s.corrections.AutoGradeBlocks(r.Context(), actorFrom(r.Context()), subs)
	out := make([]map[string]any, 0, len(subs))
	for _, v := range subs {
		item := submissionResponse(v)
		if blocks != nil {
			item["auto_grade_block"] = blocks[v.ID]
		}
		out = append(out, item)
	}
	return out
}

// submissionWithBlock é a resposta de uma submissão aberta: além do bloqueio,
// traz item_scores, a nota de cada questão (só na submissão aberta, não na
// lista, porque a correção antiga precisa carregar a prova).
func (s *Server) submissionWithBlock(r *http.Request, v *correction.Submission) map[string]any {
	out := s.submissionsResponse(r, []*correction.Submission{v})[0]
	views := s.corrections.ItemScores(r.Context(), actorFrom(r.Context()), v)
	items := make([]map[string]any, 0, len(views))
	for _, it := range views {
		items = append(items, map[string]any{
			"item_index": it.ItemIndex, "points": it.Points, "max": it.Max,
			"comment": it.Comment, "source": it.Source, "reviewed": it.Reviewed, "cache": it.Cache,
		})
	}
	out["item_scores"] = items
	return out
}

func (s *Server) requireCorrections(w http.ResponseWriter, r *http.Request) bool {
	if s.corrections == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de correções indisponível", nil))
		return false
	}
	return true
}
func (s *Server) createCorrection(w http.ResponseWriter, r *http.Request) {
	if !s.requireCorrections(w, r) {
		return
	}
	var req submissionRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	v, err := s.corrections.Create(r.Context(), actorFrom(r.Context()), correction.Input{AssessmentID: req.AssessmentID, ClassID: req.ClassID, StudentID: req.StudentID, StudentName: req.StudentName, Answers: answers(req.Answers)})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, submissionResponse(v))
}
func (s *Server) listCorrections(w http.ResponseWriter, r *http.Request) {
	if !s.requireCorrections(w, r) {
		return
	}
	v, err := s.corrections.List(r.Context(), actorFrom(r.Context()), corrections.ListFilter{AssessmentID: r.URL.Query().Get("assessment_id"), ClassID: r.URL.Query().Get("class_id"), StudentID: r.URL.Query().Get("student_id"), Status: correction.Status(r.URL.Query().Get("status"))})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": s.submissionsResponse(r, v)})
}
func (s *Server) getCorrection(w http.ResponseWriter, r *http.Request) {
	if !s.requireCorrections(w, r) {
		return
	}
	v, err := s.corrections.Get(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, s.submissionWithBlock(r, v))
}

func (s *Server) getCorrectionExam(w http.ResponseWriter, r *http.Request) {
	if !s.requireCorrections(w, r) {
		return
	}
	v, err := s.corrections.GetExam(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newAssessmentResponse(v))
}

func (s *Server) gradeCorrection(w http.ResponseWriter, r *http.Request) {
	if !s.requireCorrections(w, r) {
		return
	}
	var req gradeRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	var v *correction.Submission
	var err error
	if req.OpenPoints != nil {
		open := make(map[int]float64, len(*req.OpenPoints))
		for _, p := range *req.OpenPoints {
			if _, dup := open[p.ItemIndex]; dup {
				s.writeError(w, r, lessonplan.Invalid("questão repetida em open_points", lessonplan.FieldError{Field: "open_points", Reason: "duplicate"}))
				return
			}
			open[p.ItemIndex] = p.Points
		}
		v, err = s.corrections.GradeItems(r.Context(), actorFrom(r.Context()), r.PathValue("id"), open, req.Feedback)
	} else {
		v, err = s.corrections.Grade(r.Context(), actorFrom(r.Context()), r.PathValue("id"), req.Score, req.Feedback)
	}
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, s.submissionWithBlock(r, v))
}

func (s *Server) autoGradeCorrection(w http.ResponseWriter, r *http.Request) {
	if !s.requireCorrections(w, r) {
		return
	}
	actor, id := actorFrom(r.Context()), r.PathValue("id")
	// Só objetivas, ou discursivas em branco: sem IA, sem cota e sem crédito.
	// Com discursiva respondida, a IA sugere os pontos e cobra uma vez
	// (correcao_aberta). Erro depois da cobrança devolve pelo writeError.
	needsAI, err := s.corrections.AutoGradeNeedsAI(r.Context(), actor, id)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	if needsAI {
		if !s.debitAI(w, r, actor, s.schoolLimiter) {
			return
		}
		r = withAIOrigin(r, actor, usage.FeatureOpenGrade)
		var ok bool
		if r, ok = s.chargeAI(w, r, actor, usage.FeatureOpenGrade, 1); !ok {
			return
		}
	}
	v, err := s.corrections.AutoGrade(r.Context(), actor, id)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, s.submissionWithBlock(r, v))
}
func (s *Server) suggestCorrectionFeedback(w http.ResponseWriter, r *http.Request) {
	if !s.requireCorrections(w, r) {
		return
	}
	feedback, err := s.corrections.SuggestFeedback(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"feedback": feedback})
}

// MaxScansPerImport é o teto de arquivos por requisição de importação. O
// frontend divide a turma em lotes deste tamanho.
const MaxScansPerImport = 10

func (s *Server) importCorrections(w http.ResponseWriter, r *http.Request) {
	if !s.requireCorrections(w, r) {
		return
	}
	if err := r.ParseMultipartForm(12 << 20); err != nil {
		s.writeError(w, r, lessonplan.Invalid("multipart inválido", lessonplan.FieldError{Field: "body", Reason: "invalid"}))
		return
	}
	assessmentID := strings.TrimSpace(r.FormValue("assessment_id"))
	classID := strings.TrimSpace(r.FormValue("class_id"))
	studentIDs := r.Form["student_ids"]
	studentNames := r.Form["student_names"]
	files := r.MultipartForm.File["files"]
	if len(files) == 0 {
		s.writeError(w, r, lessonplan.Invalid("nenhum arquivo enviado", lessonplan.FieldError{Field: "files", Reason: "required"}))
		return
	}
	// A correção é síncrona, uma chamada de IA por arquivo. Um lote grande
	// passava do timeout do servidor: o professor via "falha de rede" com as
	// submissões já criadas, e a nova tentativa dava "já existe" (M10).
	if len(files) > MaxScansPerImport {
		s.writeError(w, r, lessonplan.Invalid(
			fmt.Sprintf("envie no máximo %d arquivos por vez", MaxScansPerImport),
			lessonplan.FieldError{Field: "files", Reason: "too_many"}))
		return
	}
	// limitAI debitou uma chamada; cada arquivo a mais é outra chamada de IA.
	actor := actorFrom(r.Context())
	for i := 1; i < len(files); i++ {
		if s.schoolLimiter != nil && !s.schoolLimiter.Allow(actor.TenantID) {
			s.writeError(w, r, errRateLimited())
			return
		}
	}
	// Um peso de créditos por arquivo; arquivo que falha devolve o seu (CR-06, CR-07).
	r, ok := s.chargeAI(w, r, actor, usage.FeatureScanGrade, len(files))
	if !ok {
		return
	}
	scans := make([]corrections.ScanFile, 0, len(files))
	for i, header := range files {
		f, err := header.Open()
		if err != nil {
			s.writeError(w, r, lessonplan.Invalid("falha ao ler arquivo", lessonplan.FieldError{Field: "files", Reason: "invalid"}))
			return
		}
		data, err := io.ReadAll(io.LimitReader(f, (12<<20)+1))
		_ = f.Close()
		if err != nil {
			s.writeError(w, r, lessonplan.Invalid("falha ao ler arquivo", lessonplan.FieldError{Field: "files", Reason: "invalid"}))
			return
		}
		sid, sname := "", ""
		if i < len(studentIDs) {
			sid = studentIDs[i]
		}
		if i < len(studentNames) {
			sname = studentNames[i]
		}
		ct := header.Header.Get("Content-Type")
		if ct == "" {
			ct = "application/octet-stream"
		}
		scans = append(scans, corrections.ScanFile{
			StudentID: sid, StudentName: sname, Filename: header.Filename,
			ContentType: ct, Bytes: data,
		})
	}
	result, err := s.corrections.ImportScans(r.Context(), actorFrom(r.Context()), corrections.ImportInput{
		AssessmentID: assessmentID, ClassID: classID, Files: scans,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := s.submissionsResponse(r, result.Items)
	errs := make([]map[string]any, 0, len(result.Errors))
	for _, e := range result.Errors {
		errs = append(errs, map[string]any{"index": e.Index, "filename": e.Filename, "message": e.Message})
		s.refundUnits(r, 1, strconv.Itoa(e.Index))
	}
	status := http.StatusCreated
	if len(items) == 0 && len(errs) > 0 {
		status = http.StatusUnprocessableEntity
	}
	writeJSON(w, status, map[string]any{"items": items, "errors": errs})
}

func (s *Server) getCorrectionAttachment(w http.ResponseWriter, r *http.Request) {
	if !s.requireCorrections(w, r) {
		return
	}
	idx, err := strconv.Atoi(r.PathValue("idx"))
	if err != nil {
		s.writeError(w, r, lessonplan.Invalid("índice inválido", lessonplan.FieldError{Field: "idx", Reason: "invalid"}))
		return
	}
	data, ct, err := s.corrections.GetAttachment(r.Context(), actorFrom(r.Context()), r.PathValue("id"), idx)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Disposition", attachmentDisposition("scan"))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}
