package httpapi

import (
	"net/http"
	"time"

	appinterventions "github.com/tonnarruda/didax/backend/internal/app/interventions"
	appinvestigations "github.com/tonnarruda/didax/backend/internal/app/investigations"
	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
	"github.com/tonnarruda/didax/backend/internal/domain/investigation"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

// Radar pedagógico: investigação adaptativa (R3), sugestão de plano (R4) e
// efeito das intervenções (F-06). As rotas antigas de diagnóstico e
// intervenção continuam onde estavam.

func (s *Server) registerRadarRoutes(mux *http.ServeMux) {
	s.route(mux, "GET /v1/radar/overview", ownRadar, s.radarOverview)
	s.route(mux, "GET /v1/radar/history", ownRadar, s.radarHistory)
	s.route(mux, "GET /v1/radar/effect", ownRadar, s.radarEffect)
	s.route(mux, "POST /v1/radar/interventions/suggestion", ownRadar, s.limitAI(usage.FeatureInterventionPlan, s.suggestIntervention))
	s.route(mux, "POST /v1/radar/suggestions/{id}/discard", ownRadar, s.discardSuggestion)

	s.route(mux, "GET /v1/radar/kits", ownRadar, s.radarHandler(s.listKits))
	s.route(mux, "POST /v1/radar/kits", ownRadar, s.radarHandler(s.createKit))
	s.route(mux, "GET /v1/radar/kits/{id}", ownRadar, s.radarHandler(s.getKit))
	s.route(mux, "PATCH /v1/radar/kits/{id}", ownRadar, s.radarHandler(s.updateKit))
	s.route(mux, "GET /v1/radar/kits/{id}/bank", ownRadar, s.radarHandler(s.kitBank))
	s.route(mux, "POST /v1/radar/kits/{id}/generate", ownRadar, s.radarHandler(s.limitAI(usage.FeatureInvestigation, s.generateKit)))
	s.route(mux, "POST /v1/radar/kits/{id}/release", ownRadar, s.radarHandler(s.releaseKit))
	s.route(mux, "POST /v1/radar/kits/{id}/reopen", ownRadar, s.radarHandler(s.reopenKit))

	s.route(mux, "GET /v1/radar/investigations", ownRadar, s.radarHandler(s.listInvestigations))
	s.route(mux, "POST /v1/radar/investigations", ownRadar, s.radarHandler(s.startInvestigations))
	s.route(mux, "GET /v1/radar/investigations/{id}", ownRadar, s.radarHandler(s.getInvestigation))
	s.route(mux, "POST /v1/radar/investigations/{id}/close", ownRadar, s.radarHandler(s.closeInvestigation))

	// Aluno: a resposta nunca traz gabarito, acerto, habilidade ou dificuldade.
	s.route(mux, "GET /v1/my-activities", ownRadar, s.radarHandler(s.listMyActivities))
	s.route(mux, "GET /v1/my-activities/{id}", ownRadar, s.radarHandler(s.getMyActivity))
	s.route(mux, "POST /v1/my-activities/{id}/answers", ownRadar, s.radarHandler(s.answerMyActivity))
}

func (s *Server) radarHandler(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.investigations == nil {
			s.writeError(w, r, lessonplan.Internal("investigações indisponíveis", nil))
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		h(w, r)
	}
}

// reply escreve o resultado ou o erro.
func reply[T any](s *Server, w http.ResponseWriter, r *http.Request, status int, v T, err error) {
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, status, v)
}

// radarOverview é a Visão geral numa resposta só.
func (s *Server) radarOverview(w http.ResponseWriter, r *http.Request) {
	if !s.requireInterventions(w, r) {
		return
	}
	q := r.URL.Query()
	res, err := s.interventions.Overview(r.Context(), actorFrom(r.Context()), appinterventions.OverviewFilter{Period: q.Get("period"), ClassID: q.Get("class_id"), Subject: q.Get("subject")})
	w.Header().Set("Cache-Control", "no-store")
	reply(s, w, r, http.StatusOK, res, err)
}

// radarHistory é a média das turmas, período a período.
func (s *Server) radarHistory(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	res, err := s.reports.Analytics().ClassHistory(r.Context(), actorFrom(r.Context()), q.Get("class_id"), q.Get("subject"))
	w.Header().Set("Cache-Control", "no-store")
	reply(s, w, r, http.StatusOK, res, err)
}

func (s *Server) radarEffect(w http.ResponseWriter, r *http.Request) {
	if !s.requireInterventions(w, r) {
		return
	}
	q := r.URL.Query()
	res, err := s.interventions.Effect(r.Context(), actorFrom(r.Context()), appinterventions.EffectFilter{Period: q.Get("period"), ClassID: q.Get("class_id"), Subject: q.Get("subject")})
	w.Header().Set("Cache-Control", "no-store")
	reply(s, w, r, http.StatusOK, res, err)
}

// ---- sugestão de plano ----

type suggestionRequest struct {
	ClassID    string   `json:"class_id"`
	Subject    string   `json:"subject"`
	Period     string   `json:"period"`
	SkillCodes []string `json:"skill_codes"`
	StudentIDs []string `json:"student_ids"`
}

type suggestionJSON struct {
	ID   string            `json:"id"`
	Plan intervention.Plan `json:"plan"`
}

func (s *Server) suggestIntervention(w http.ResponseWriter, r *http.Request) {
	if !s.requireInterventions(w, r) {
		return
	}
	var req suggestionRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	sug, err := s.interventions.Suggest(r.Context(), actorFrom(r.Context()), appinterventions.BaselineInput{
		ClassID: req.ClassID, Subject: req.Subject, Period: req.Period, SkillCodes: req.SkillCodes}, req.StudentIDs)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, suggestionJSON{ID: sug.ID, Plan: sug.Plan})
}

func (s *Server) discardSuggestion(w http.ResponseWriter, r *http.Request) {
	if !s.requireInterventions(w, r) {
		return
	}
	if err := s.interventions.Discard(r.Context(), actorFrom(r.Context()), r.PathValue("id")); err != nil {
		s.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- conjunto de questões ----

type kitQuestionJSON struct {
	ID         string              `json:"id"`
	SkillCode  string              `json:"skill_code"`
	Difficulty question.Difficulty `json:"difficulty"`
	Prompt     string              `json:"prompt"`
	Choices    []string            `json:"choices"`
	Answer     int                 `json:"answer"`
	Reviewed   bool                `json:"reviewed"`
}

type kitPrerequisiteJSON struct {
	SkillCode   string `json:"skill_code"`
	Description string `json:"description"`
}

type kitJSON struct {
	ID            string                  `json:"id"`
	SkillCode     string                  `json:"skill_code"`
	Description   string                  `json:"description"`
	Subject       string                  `json:"subject"`
	Grade         string                  `json:"grade"`
	OwnerName     string                  `json:"owner_name"`
	Status        investigation.KitStatus `json:"status"`
	Prerequisites []kitPrerequisiteJSON   `json:"prerequisites"`
	Slots         []investigation.Slot    `json:"slots"`
	Questions     []kitQuestionJSON       `json:"questions"`
	Missing       int                     `json:"missing"`
	Unreviewed    int                     `json:"unreviewed"`
	CanEdit       bool                    `json:"can_edit"`
	UpdatedAt     time.Time               `json:"updated_at"`
}

func toKitQuestion(q investigation.Question, reviewed bool) kitQuestionJSON {
	return kitQuestionJSON{ID: q.ID, SkillCode: q.SkillCode, Difficulty: q.Difficulty, Prompt: q.Prompt, Choices: emptyStrings(q.Choices), Answer: q.Answer, Reviewed: reviewed}
}

func toKitJSON(d *appinvestigations.KitDetail) kitJSON {
	k := d.Kit
	out := kitJSON{ID: k.ID, SkillCode: k.SkillCode, Description: d.Description, Subject: k.Subject, Grade: k.Grade, OwnerName: k.OwnerName,
		Status: k.Status, Prerequisites: []kitPrerequisiteJSON{}, Slots: k.Slots(), Questions: []kitQuestionJSON{}, CanEdit: d.CanEdit, UpdatedAt: k.UpdatedAt}
	for _, p := range k.Prerequisites {
		out.Prerequisites = append(out.Prerequisites, kitPrerequisiteJSON{SkillCode: p, Description: d.PrerequisiteTexts[p]})
	}
	for _, sl := range out.Slots {
		out.Missing += sl.Missing()
	}
	for _, q := range k.Questions {
		out.Questions = append(out.Questions, toKitQuestion(q.Question, q.Reviewed))
		if !q.Reviewed {
			out.Unreviewed++
		}
	}
	return out
}

func (s *Server) replyKit(w http.ResponseWriter, r *http.Request, status int, d *appinvestigations.KitDetail, err error) {
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, status, toKitJSON(d))
}

func (s *Server) listKits(w http.ResponseWriter, r *http.Request) {
	list, err := s.investigations.Kits(r.Context(), actorFrom(r.Context()), r.URL.Query().Get("skill"))
	out := make([]kitJSON, 0, len(list))
	for _, d := range list {
		out = append(out, toKitJSON(d))
	}
	reply(s, w, r, http.StatusOK, map[string]any{"items": out}, err)
}

func (s *Server) createKit(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SkillCode string `json:"skill_code"`
		Subject   string `json:"subject"`
		Grade     string `json:"grade"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	d, err := s.investigations.CreateKit(r.Context(), actorFrom(r.Context()), appinvestigations.KitInput{SkillCode: req.SkillCode, Subject: req.Subject, Grade: req.Grade})
	s.replyKit(w, r, http.StatusCreated, d, err)
}

func (s *Server) getKit(w http.ResponseWriter, r *http.Request) {
	d, err := s.investigations.Kit(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	s.replyKit(w, r, http.StatusOK, d, err)
}

func (s *Server) updateKit(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Add        []string `json:"add"`
		Remove     []string `json:"remove"`
		Reviewed   []string `json:"reviewed"`
		Unreviewed []string `json:"unreviewed"`
		Edit       *struct {
			ID         string              `json:"id"`
			Difficulty question.Difficulty `json:"difficulty"`
			Prompt     string              `json:"prompt"`
			Choices    []string            `json:"choices"`
			Answer     int                 `json:"answer"`
		} `json:"edit"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	p := appinvestigations.KitPatch{Add: req.Add, Remove: req.Remove, Reviewed: req.Reviewed, Unreviewed: req.Unreviewed}
	if e := req.Edit; e != nil {
		p.Edit = &investigation.Question{ID: e.ID, Difficulty: e.Difficulty, Prompt: e.Prompt, Choices: e.Choices, Answer: e.Answer}
	}
	d, err := s.investigations.UpdateKit(r.Context(), actorFrom(r.Context()), r.PathValue("id"), p)
	s.replyKit(w, r, http.StatusOK, d, err)
}

func (s *Server) kitBank(w http.ResponseWriter, r *http.Request) {
	list, err := s.investigations.Bank(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	out := make([]kitQuestionJSON, 0, len(list))
	for _, q := range list {
		out = append(out, toKitQuestion(q, false))
	}
	reply(s, w, r, http.StatusOK, map[string]any{"items": out}, err)
}

func (s *Server) generateKit(w http.ResponseWriter, r *http.Request) {
	d, err := s.investigations.GenerateMissing(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	s.replyKit(w, r, http.StatusOK, d, err)
}

func (s *Server) releaseKit(w http.ResponseWriter, r *http.Request) {
	d, err := s.investigations.Release(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	s.replyKit(w, r, http.StatusOK, d, err)
}

func (s *Server) reopenKit(w http.ResponseWriter, r *http.Request) {
	d, err := s.investigations.Reopen(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	s.replyKit(w, r, http.StatusOK, d, err)
}

// ---- investigações, para a escola ----

type investigationAnswerJSON struct {
	SkillCode  string              `json:"skill_code"`
	Difficulty question.Difficulty `json:"difficulty"`
	Prompt     string              `json:"prompt"`
	Choices    []string            `json:"choices"`
	Answer     int                 `json:"answer"`
	Choice     int                 `json:"choice"`
	Correct    bool                `json:"correct"`
	At         time.Time           `json:"at"`
}

type investigationJSON struct {
	ID              string                  `json:"id"`
	ClassID         string                  `json:"class_id"`
	ClassName       string                  `json:"class_name"`
	StudentID       string                  `json:"student_id"`
	StudentName     string                  `json:"student_name"`
	Subject         string                  `json:"subject"`
	SkillCode       string                  `json:"skill_code"`
	Description     string                  `json:"description"`
	InterventionID  string                  `json:"intervention_id,omitempty"`
	Status          investigation.Status    `json:"status"`
	EndReason       investigation.EndReason `json:"end_reason,omitempty"`
	Conclusion      diagnosis.Conclusion    `json:"conclusion,omitempty"`
	Prerequisite    string                  `json:"prerequisite_code,omitempty"`
	PrerequisiteTxt string                  `json:"prerequisite_description,omitempty"`
	Answered        int                     `json:"answered"`
	Max             int                     `json:"max"`
	RuleVersion     string                  `json:"rule_version"`
	StartedBy       string                  `json:"started_by_name"`
	CreatedAt       time.Time               `json:"created_at"`
	UpdatedAt       time.Time               `json:"updated_at"`
	FinishedAt      *time.Time              `json:"finished_at,omitempty"`
	CanClose        bool                    `json:"can_close"`
	// Answers só vem no detalhe.
	Answers []investigationAnswerJSON `json:"answers,omitempty"`
}

func toInvestigationJSON(d *appinvestigations.Detail, answers bool) investigationJSON {
	x := d.Investigation
	out := investigationJSON{ID: x.ID, ClassID: x.ClassID, ClassName: d.ClassName, StudentID: x.StudentID, StudentName: d.StudentName, Subject: x.Subject,
		SkillCode: x.SkillCode, Description: d.Description, InterventionID: x.InterventionID, Status: x.Status, EndReason: x.EndReason,
		Conclusion: x.Conclusion, Prerequisite: x.PrerequisiteCode, PrerequisiteTxt: d.PrerequisiteDescription, Answered: len(x.Answers),
		Max: investigation.MaxQuestions, RuleVersion: x.RuleVersion, StartedBy: x.StartedByName, CreatedAt: x.CreatedAt, UpdatedAt: x.UpdatedAt,
		FinishedAt: x.FinishedAt, CanClose: d.CanClose}
	if !answers {
		return out
	}
	byID := map[string]investigation.Question{}
	for _, q := range x.Questions {
		byID[q.ID] = q
	}
	out.Answers = []investigationAnswerJSON{}
	for _, a := range x.Answers {
		q := byID[a.QuestionID]
		out.Answers = append(out.Answers, investigationAnswerJSON{SkillCode: q.SkillCode, Difficulty: q.Difficulty, Prompt: q.Prompt,
			Choices: emptyStrings(q.Choices), Answer: q.Answer, Choice: a.Choice, Correct: a.Correct, At: a.At})
	}
	return out
}

func (s *Server) replyInvestigation(w http.ResponseWriter, r *http.Request, d *appinvestigations.Detail, err error) {
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toInvestigationJSON(d, true))
}

func toInvestigationList(list []*appinvestigations.Detail) []investigationJSON {
	out := make([]investigationJSON, 0, len(list))
	for _, d := range list {
		out = append(out, toInvestigationJSON(d, false))
	}
	return out
}

func (s *Server) listInvestigations(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	list, err := s.investigations.List(r.Context(), actorFrom(r.Context()), appinvestigations.Filter{ClassID: q.Get("class_id"), StudentID: q.Get("student_id"),
		SkillCode: q.Get("skill"), InterventionID: q.Get("intervention_id"), Status: investigation.Status(q.Get("status"))})
	reply(s, w, r, http.StatusOK, map[string]any{"items": toInvestigationList(list)}, err)
}

func (s *Server) startInvestigations(w http.ResponseWriter, r *http.Request) {
	var req struct {
		KitID          string   `json:"kit_id"`
		ClassID        string   `json:"class_id"`
		StudentIDs     []string `json:"student_ids"`
		InterventionID string   `json:"intervention_id"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	list, skipped, err := s.investigations.Start(r.Context(), actorFrom(r.Context()), appinvestigations.StartInput{KitID: req.KitID, ClassID: req.ClassID,
		StudentIDs: req.StudentIDs, InterventionID: req.InterventionID})
	reply(s, w, r, http.StatusCreated, map[string]any{"items": toInvestigationList(list), "skipped": skipped}, err)
}

func (s *Server) getInvestigation(w http.ResponseWriter, r *http.Request) {
	d, err := s.investigations.Get(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	s.replyInvestigation(w, r, d, err)
}

func (s *Server) closeInvestigation(w http.ResponseWriter, r *http.Request) {
	d, err := s.investigations.Close(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	s.replyInvestigation(w, r, d, err)
}

// ---- aluno ----

func (s *Server) listMyActivities(w http.ResponseWriter, r *http.Request) {
	list, err := s.investigations.MyActivities(r.Context(), actorFrom(r.Context()))
	reply(s, w, r, http.StatusOK, map[string]any{"items": list}, err)
}

func (s *Server) getMyActivity(w http.ResponseWriter, r *http.Request) {
	a, err := s.investigations.MyActivity(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	reply(s, w, r, http.StatusOK, a, err)
}

func (s *Server) answerMyActivity(w http.ResponseWriter, r *http.Request) {
	var req struct {
		QuestionID string `json:"question_id"`
		Choice     *int   `json:"choice"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	if req.Choice == nil {
		s.writeError(w, r, lessonplan.Invalid("escolha uma alternativa", lessonplan.FieldError{Field: "choice", Reason: "required"}))
		return
	}
	a, err := s.investigations.Respond(r.Context(), actorFrom(r.Context()), r.PathValue("id"), req.QuestionID, *req.Choice)
	reply(s, w, r, http.StatusOK, a, err)
}
