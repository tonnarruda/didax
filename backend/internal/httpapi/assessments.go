package httpapi

import (
	"encoding/json"
	"github.com/tonnarruda/didax/backend/internal/domain/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"net/http"
	"strconv"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	apprecovery "github.com/tonnarruda/didax/backend/internal/app/recovery"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

type assessmentItemRequest struct {
	QuestionID string              `json:"question_id"`
	Prompt     string              `json:"prompt"`
	Type       question.Type       `json:"type"`
	Choices    []string            `json:"choices"`
	Answer     string              `json:"answer"`
	Points     float64             `json:"points"`
	Difficulty question.Difficulty `json:"difficulty"`
	SkillCodes []string            `json:"skill_codes"`
	// Sugestões da IA ainda não aceitas (F1-17).
	SuggestedSkillCodes []string `json:"suggested_skill_codes"`
}

type assessmentRequest struct {
	Title    string   `json:"title"`
	Subject  string   `json:"subject"`
	Grade    string   `json:"grade"`
	ClassIDs []string `json:"class_ids"`
	// StudentIDs direciona a avaliação a alguns alunos (F2-06).
	StudentIDs []string                `json:"student_ids"`
	Rubric     string                  `json:"rubric"`
	Items      []assessmentItemRequest `json:"items"`
	Kind       assessment.Kind         `json:"kind"`
	// CountsForGrade ausente segue o padrão do tipo (simulado não conta).
	CountsForGrade *bool `json:"counts_for_grade"`
	// PeriodID ausente: período da data de hoje.
	PeriodID string `json:"period_id"`
	// ShuffleItems embaralha a ordem das questões por aluno (17/12/2026).
	ShuffleItems bool `json:"shuffle_items"`
}

type assessmentPatchRequest struct {
	Title      *string                  `json:"title"`
	Subject    *string                  `json:"subject"`
	Grade      *string                  `json:"grade"`
	ClassIDs   *[]string                `json:"class_ids"`
	StudentIDs *[]string                `json:"student_ids"`
	Status     *assessment.Status       `json:"status"`
	Rubric     *string                  `json:"rubric"`
	Items      *[]assessmentItemRequest `json:"items"`
	Kind       *assessment.Kind         `json:"kind"`
	// CountsForGrade: true/false fixa a escolha; null volta ao padrão do tipo;
	// ausente não mexe.
	CountsForGrade optionalBool `json:"counts_for_grade"`
	PeriodID       *string      `json:"period_id"`
	// ShuffleItems liga ou desliga o embaralhamento; ausente não mexe.
	ShuffleItems *bool `json:"shuffle_items"`
}

// optionalBool distingue campo ausente de null no PATCH.
type optionalBool struct {
	Set   bool
	Value *bool
}

func (o *optionalBool) UnmarshalJSON(b []byte) error {
	o.Set = true
	if string(b) == "null" {
		o.Value = nil
		return nil
	}
	var v bool
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	o.Value = &v
	return nil
}

type generateAssessmentRequest struct {
	Theme        string                `json:"theme"`
	Subject      string                `json:"subject"`
	Grade        string                `json:"grade"`
	Count        int                   `json:"count"`
	SkillCodes   []string              `json:"skill_codes"`
	ClassIDs     []string              `json:"class_ids"`
	Rubric       string                `json:"rubric"`
	Difficulty   question.Difficulty   `json:"difficulty"`
	Difficulties []question.Difficulty `json:"difficulties"`
	// PlanIDs: planos de aula que servem de base à prova (até 10).
	PlanIDs []string `json:"plan_ids"`
	Types   []struct {
		Type  question.Type `json:"type"`
		Count int           `json:"count"`
	} `json:"types"`
}

type handoffAssessmentRequest struct {
	SourcePlanID   string   `json:"source_plan_id"`
	Title          string   `json:"title"`
	Subject        string   `json:"subject"`
	Grade          string   `json:"grade"`
	Objectives     []string `json:"objectives"`
	Skills         []string `json:"skills"`
	Outline        []string `json:"outline"`
	IdempotencyKey string   `json:"idempotency_key"`
}

type assessmentItemResponse struct {
	QuestionID string              `json:"question_id,omitempty"`
	Prompt     string              `json:"prompt"`
	Type       question.Type       `json:"type"`
	Choices    []string            `json:"choices"`
	Answer     string              `json:"answer"`
	Points     float64             `json:"points"`
	Difficulty question.Difficulty `json:"difficulty,omitempty"`
	SkillCodes []string            `json:"skill_codes"`
	// SuggestedSkillCodes: sugestões da IA ainda não aceitas (F1-17).
	SuggestedSkillCodes []string `json:"suggested_skill_codes"`
}

type assessmentResponse struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Subject  string   `json:"subject"`
	Grade    string   `json:"grade"`
	ClassIDs []string `json:"class_ids"`
	// StudentIDs: vazio é a turma inteira; o aluno recebe sempre vazio.
	StudentIDs   []string                 `json:"student_ids"`
	Status       assessment.Status        `json:"status"`
	Origin       assessment.Origin        `json:"origin"`
	SourcePlanID string                   `json:"source_plan_id,omitempty"`
	Rubric       string                   `json:"rubric"`
	Items        []assessmentItemResponse `json:"items"`
	Kind         assessment.Kind          `json:"kind"`
	// CountsForGrade é o efeito final (escolha do professor ou padrão do tipo).
	CountsForGrade bool `json:"counts_for_grade"`
	// CountsForGradeDefault indica que segue o padrão do tipo, sem escolha explícita.
	CountsForGradeDefault bool   `json:"counts_for_grade_default"`
	PeriodID              string `json:"period_id"`
	// SubmissionCount é quantos envios a avaliação recebeu (só para quem a
	// edita). Com envio, o que muda a correção fica travado na tela.
	SubmissionCount *int `json:"submission_count,omitempty"`
	// Recovery é a foto do diagnóstico da recuperação (F2-07); o aluno não recebe.
	Recovery *assessment.Recovery `json:"recovery,omitempty"`
	// InterventionID: intervenção pedagógica da atividade (F2-08).
	InterventionID string `json:"intervention_id,omitempty"`
	// ShuffleItems: a ordem das questões é embaralhada por aluno (17/12/2026).
	ShuffleItems bool `json:"shuffle_items"`
	// ItemOrder é a ordem das questões do aluno que lê a prova (só para o
	// aluno, com o embaralhamento ligado): ItemOrder[posição] é o índice em
	// Items, que continua na ordem original. As respostas seguem indexadas
	// pelo índice original.
	ItemOrder []int  `json:"item_order,omitempty"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

func toAssessmentItems(values []assessmentItemRequest) []assessment.AssessmentItem {
	out := make([]assessment.AssessmentItem, 0, len(values))
	for _, value := range values {
		out = append(out, assessment.AssessmentItem{
			QuestionID: value.QuestionID, Prompt: value.Prompt, Type: value.Type,
			Choices: value.Choices, Answer: value.Answer, Points: value.Points,
			Difficulty: value.Difficulty, SkillCodes: value.SkillCodes,
			SuggestedSkillCodes: value.SuggestedSkillCodes,
		})
	}
	return out
}

func newAssessmentResponse(value *assessment.Assessment) assessmentResponse {
	items := make([]assessmentItemResponse, 0, len(value.Items))
	for _, item := range value.Items {
		items = append(items, assessmentItemResponse{
			QuestionID: item.QuestionID, Prompt: item.Prompt, Type: item.Type,
			Choices: emptyStrings(item.Choices), Answer: item.Answer, Points: item.Points,
			Difficulty: item.Difficulty, SkillCodes: emptyStrings(item.SkillCodes),
			SuggestedSkillCodes: emptyStrings(item.SuggestedSkillCodes),
		})
	}
	return assessmentResponse{
		ID: value.ID, Title: value.Title, Subject: value.Subject, Grade: value.Grade,
		ClassIDs: emptyStrings(value.ClassIDs), StudentIDs: emptyStrings(value.StudentIDs), Status: value.Status, Origin: value.Origin,
		SourcePlanID: value.SourcePlanID, Rubric: value.Rubric, Items: items,
		Kind: value.Kind.Effective(), CountsForGrade: value.CountsTowardGrade(),
		CountsForGradeDefault: value.CountsForGrade == nil, PeriodID: value.PeriodID, Recovery: value.Recovery, InterventionID: value.InterventionID,
		ShuffleItems: value.ShuffleItems,
		CreatedAt:    value.CreatedAt.UTC().Format(timeRFC3339), UpdatedAt: value.UpdatedAt.UTC().Format(timeRFC3339),
	}
}

func (s *Server) createAssessment(w http.ResponseWriter, r *http.Request) {
	if s.assessments == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de avaliações indisponível", nil))
		return
	}
	var req assessmentRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	value, err := s.assessments.Create(r.Context(), actorFrom(r.Context()), assessments.CreateInput{
		Title: req.Title, Subject: req.Subject, Grade: req.Grade, ClassIDs: req.ClassIDs, StudentIDs: req.StudentIDs,
		Rubric: req.Rubric, Items: toAssessmentItems(req.Items),
		Kind: req.Kind, CountsForGrade: req.CountsForGrade, PeriodID: req.PeriodID, ShuffleItems: req.ShuffleItems,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, newAssessmentResponse(value))
}

func (s *Server) listAssessments(w http.ResponseWriter, r *http.Request) {
	if s.assessments == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de avaliações indisponível", nil))
		return
	}
	values, err := s.assessments.List(r.Context(), actorFrom(r.Context()), assessments.ListFilter{
		Text: r.URL.Query().Get("q"), Subject: r.URL.Query().Get("subject"),
		Grade: r.URL.Query().Get("grade"), Status: assessment.Status(r.URL.Query().Get("status")),
		ClassID: r.URL.Query().Get("class_id"),
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]assessmentResponse, 0, len(values))
	for _, value := range values {
		items = append(items, newAssessmentResponse(value))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) getAssessment(w http.ResponseWriter, r *http.Request) {
	if s.assessments == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de avaliações indisponível", nil))
		return
	}
	actor := actorFrom(r.Context())
	value, err := s.assessments.Get(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	out := newAssessmentResponse(value)
	// Prova embaralhada (17/12/2026): o aluno recebe a ordem dele, estável
	// por (avaliação, aluno). O professor vê a ordem original.
	if lessonplan.IsStudent(actor) && value.ShuffleItems {
		out.ItemOrder = value.ItemOrder(actor.UserID)
	}
	if !lessonplan.IsStudent(actor) {
		n, err := s.assessments.SubmissionCount(r.Context(), value)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		out.SubmissionCount = &n
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) updateAssessment(w http.ResponseWriter, r *http.Request) {
	if s.assessments == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de avaliações indisponível", nil))
		return
	}
	var req assessmentPatchRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	var items *[]assessment.AssessmentItem
	if req.Items != nil {
		converted := toAssessmentItems(*req.Items)
		items = &converted
	}
	value, err := s.assessments.Update(r.Context(), actorFrom(r.Context()), r.PathValue("id"), assessments.UpdateInput{
		Title: req.Title, Subject: req.Subject, Grade: req.Grade, ClassIDs: req.ClassIDs, StudentIDs: req.StudentIDs,
		Status: req.Status, Rubric: req.Rubric, Items: items, Kind: req.Kind,
		CountsForGrade:      req.CountsForGrade.Value,
		ResetCountsForGrade: req.CountsForGrade.Set && req.CountsForGrade.Value == nil,
		PeriodID:            req.PeriodID,
		ShuffleItems:        req.ShuffleItems,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newAssessmentResponse(value))
}

func (s *Server) deleteAssessment(w http.ResponseWriter, r *http.Request) {
	if s.assessments == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de avaliações indisponível", nil))
		return
	}
	if err := s.assessments.Delete(r.Context(), actorFrom(r.Context()), r.PathValue("id")); err != nil {
		s.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) generateAssessment(w http.ResponseWriter, r *http.Request) {
	if s.assessments == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de avaliações indisponível", nil))
		return
	}
	var req generateAssessmentRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	// Cobra por lote de até 10 questões (revisão de dez/2026): a quantidade
	// vem do pedido, antes de chamar a IA.
	r, ok := s.chargeAI(w, r, actorFrom(r.Context()), usage.FeatureAssessment, credits.QuestionBatches(req.Count))
	if !ok {
		return
	}
	sse, r := itemStream(w, r, req.Count)
	value, err := s.assessments.Generate(r.Context(), actorFrom(r.Context()), assessments.GenerateInput{
		Theme: req.Theme, Subject: req.Subject, Grade: req.Grade, Count: req.Count,
		SkillCodes: req.SkillCodes, ClassIDs: req.ClassIDs, Rubric: req.Rubric, PlanIDs: req.PlanIDs,
		Difficulty: req.Difficulty, Difficulties: req.Difficulties, Types: mapQuestionTypes(req.Types),
	})
	var body any
	if err == nil {
		body = newAssessmentResponse(value)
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

func (s *Server) createAssessmentFromHandoff(w http.ResponseWriter, r *http.Request) {
	if s.assessments == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de avaliações indisponível", nil))
		return
	}
	var req handoffAssessmentRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	value, err := s.assessments.CreateFromHandoff(r.Context(), actorFrom(r.Context()), assessments.HandoffSeed{
		SourcePlanID: req.SourcePlanID, Title: req.Title, Subject: req.Subject, Grade: req.Grade,
		Objectives: req.Objectives, Skills: req.Skills, Outline: req.Outline,
		IdempotencyKey: req.IdempotencyKey,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, newAssessmentResponse(value))
}

func (s *Server) publishAssessment(w http.ResponseWriter, r *http.Request) {
	if s.assessments == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de avaliações indisponível", nil))
		return
	}
	value, err := s.assessments.Publish(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newAssessmentResponse(value))
}

func (s *Server) exportAssessment(w http.ResponseWriter, r *http.Request) {
	if s.assessments == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de avaliações indisponível", nil))
		return
	}
	q := r.URL.Query()
	opts := assessments.ExportOptions{
		Format:           assessments.ExportFormat(q.Get("format")),
		IncludeHeader:    queryBoolDefault(q, "include_header", true),
		HeaderVariant:    queryIntDefault(q, "header_variant", 0),
		Layout:           assessments.Layout(q.Get("layout")),
		IncludePoints:    queryBoolDefault(q, "include_points", true),
		IncludeSource:    queryBoolDefault(q, "include_source", true),
		IncludeAnswerKey: queryBoolDefault(q, "include_answer_key", false),
	}
	if opts.Format == "" {
		opts.Format = assessments.ExportHTML
	}
	withSheets := opts.Format == assessments.ExportPDF && queryBoolDefault(q, "with_sheets", false)
	if withSheets && !s.requireScans(w, r) {
		return
	}
	out, err := s.assessments.Export(r.Context(), actorFrom(r.Context()), r.PathValue("id"), opts)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	if withSheets {
		// Prova impressa com a folha de respostas de cada aluno na frente
		// (PRD correcao-impressa-sem-ia, P1). A folha exige turma e o dono da
		// avaliação, como Folhas de resposta (SC-01).
		combined, err := s.scans.SheetsWithExam(r.Context(), actorFrom(r.Context()), r.PathValue("id"), q.Get("class_id"), opts)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		w.Header().Set("Content-Type", combined.ContentType)
		w.Header().Set("Content-Disposition", attachmentDisposition(combined.Filename))
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(combined.Body)
		return
	}
	w.Header().Set("Content-Type", out.ContentType)
	w.Header().Set("Content-Disposition", `attachment; filename="`+out.Filename+`"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(out.Body)
}

func queryBoolDefault(q map[string][]string, key string, fallback bool) bool {
	values, ok := q[key]
	if !ok || len(values) == 0 || values[0] == "" {
		return fallback
	}
	switch strings.ToLower(values[0]) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return fallback
	}
}

func queryIntDefault(q map[string][]string, key string, fallback int) int {
	values, ok := q[key]
	if !ok || len(values) == 0 || values[0] == "" {
		return fallback
	}
	n, err := strconv.Atoi(values[0])
	if err != nil {
		return fallback
	}
	return n
}

type recoveryRequest struct {
	InterventionID string                `json:"intervention_id"`
	ClassID        string                `json:"class_id"`
	Subject        string                `json:"subject"`
	Period         string                `json:"period"`
	SkillCodes     []string              `json:"skill_codes"`
	StudentIDs     []string              `json:"student_ids"`
	Count          int                   `json:"count"`
	Difficulties   []question.Difficulty `json:"difficulties"`
}

// generateRecovery gera a atividade de recuperação a partir do diagnóstico
// (F2-07): rascunho, direcionado aos alunos sinalizados.
func (s *Server) generateRecovery(w http.ResponseWriter, r *http.Request) {
	if s.recovery == nil {
		s.writeError(w, r, lessonplan.Internal("recuperação indisponível", nil))
		return
	}
	var req recoveryRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	// Cobra por lote de até 10 questões (revisão de dez/2026): a quantidade
	// vem do pedido, antes de chamar a IA.
	r, ok := s.chargeAI(w, r, actorFrom(r.Context()), usage.FeatureRecovery, credits.QuestionBatches(recoveryCount(req.Count)))
	if !ok {
		return
	}
	value, err := s.recovery.Generate(r.Context(), actorFrom(r.Context()), apprecovery.Input{
		InterventionID: req.InterventionID,
		ClassID:        req.ClassID, Subject: req.Subject, Period: req.Period, SkillCodes: req.SkillCodes,
		StudentIDs: req.StudentIDs, Count: req.Count, Difficulties: req.Difficulties,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, newAssessmentResponse(value))
}

// recoveryCount é a quantidade de questões da recuperação, com o padrão do
// serviço quando o pedido não diz: é ela que define os lotes cobrados.
func recoveryCount(n int) int {
	if n == 0 {
		return apprecovery.DefaultCount
	}
	return n
}
