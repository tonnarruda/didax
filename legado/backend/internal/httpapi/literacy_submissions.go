package httpapi

import (
	"net/http"
	"time"

	appliteracy "github.com/tonnarruda/didax/backend/internal/app/literacy"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

// Produções, correções, revisão e reescrita (SPEC-023 Entregas E, G-J).

type litVersionJSON struct {
	ID        string    `json:"id"`
	Number    int       `json:"number"`
	Content   string    `json:"content"`
	WordCount int       `json:"word_count"`
	Source    string    `json:"source"`
	CreatedAt time.Time `json:"created_at"`
}

func toLitVersionJSON(v *lit.Version) litVersionJSON {
	return litVersionJSON{ID: v.ID, Number: v.Number, Content: v.Content, WordCount: v.WordCount, Source: string(v.Source), CreatedAt: v.CreatedAt}
}

type litSubmissionJSON struct {
	ID                      string     `json:"id"`
	ActivityID              string     `json:"activity_id"`
	StudentID               string     `json:"student_id"`
	StudentName             string     `json:"student_name"`
	ClassID                 string     `json:"class_id"`
	InputType               string     `json:"input_type"`
	Status                  string     `json:"status"`
	DraftContent            string     `json:"draft_content"`
	DraftVersion            int        `json:"draft_version"`
	Rewriting               bool       `json:"rewriting"`
	FileCount               int        `json:"file_count"`
	Transcription           string     `json:"transcription,omitempty"`
	TranscriptionConfidence *float64   `json:"transcription_confidence,omitempty"`
	NeedsReview             bool       `json:"needs_review,omitempty"`
	CurrentVersionID        string     `json:"current_version_id"`
	VersionCount            int        `json:"version_count"`
	RewriteCount            int        `json:"rewrite_count"`
	Late                    bool       `json:"late"`
	FailureReason           string     `json:"failure_reason,omitempty"`
	SubmittedAt             *time.Time `json:"submitted_at"`
	StartedAt               *time.Time `json:"started_at,omitempty"`
	UpdatedAt               time.Time  `json:"updated_at"`
	JobStatus               string     `json:"job_status,omitempty"`
	ResultID                string     `json:"result_id,omitempty"`
	ResultStatus            string     `json:"result_status,omitempty"`
	NeedsAttention          bool       `json:"needs_attention,omitempty"`
	LeftPage                bool       `json:"left_page,omitempty"`
	NoText                  bool       `json:"no_text,omitempty"`
}

func toLitSubmissionJSON(x *lit.Submission, teacher bool) litSubmissionJSON {
	out := litSubmissionJSON{ID: x.ID, ActivityID: x.ActivityID, StudentID: x.StudentID, StudentName: x.StudentName, ClassID: x.ClassID,
		InputType: string(x.InputType), Status: string(x.Status), DraftContent: x.DraftContent, DraftVersion: x.DraftVersion,
		Rewriting: x.Rewriting, FileCount: len(x.FileKeys), Transcription: x.Transcription, CurrentVersionID: x.CurrentVersionID,
		VersionCount: x.VersionCount, RewriteCount: x.RewriteCount, Late: x.Late, FailureReason: x.FailureReason, LeftPage: x.LeftPage, NoText: x.NoText,
		SubmittedAt: x.SubmittedAt, StartedAt: x.StartedAt, UpdatedAt: x.UpdatedAt}
	if teacher {
		c := x.TranscriptionConfidence
		out.TranscriptionConfidence, out.NeedsReview = &c, x.NeedsReview
	}
	return out
}

type litEvidenceJSON struct {
	Quote   string `json:"quote"`
	Comment string `json:"comment"`
}

type litCriterionResultJSON struct {
	Key           string            `json:"key"`
	Name          string            `json:"name"`
	LevelCode     string            `json:"level_code"`
	LevelLabel    string            `json:"level_label"`
	Points        *int              `json:"points,omitempty"`
	Evidence      []litEvidenceJSON `json:"evidence"`
	Justification string            `json:"justification,omitempty"`
	Feedback      string            `json:"feedback"`
	Confidence    *float64          `json:"confidence,omitempty"`
	Insufficient  bool              `json:"insufficient_information,omitempty"`
}

type litEvaluationJSON struct {
	Criteria        []litCriterionResultJSON `json:"criteria"`
	Strengths       []string                 `json:"strengths"`
	Difficulties    []string                 `json:"difficulties"`
	NextSteps       []string                 `json:"next_steps"`
	RewriteGuidance string                   `json:"rewrite_guidance"`
	OffTopic        bool                     `json:"off_topic,omitempty"`
	OffGenre        bool                     `json:"off_genre,omitempty"`
}

func toLitEvaluationJSON(e lit.Evaluation, teacher bool) litEvaluationJSON {
	return toLitEvaluationJSONPoints(e, teacher, teacher)
}

// toLitEvaluationJSONPoints corta os pontos por critério quando o aluno não
// pode ver a pontuação (9º ano na matriz ENEM, EN-09).
func toLitEvaluationJSONPoints(e lit.Evaluation, teacher, points bool) litEvaluationJSON {
	out := litEvaluationJSON{Strengths: nonNilStrings(e.Strengths), Difficulties: nonNilStrings(e.Difficulties), NextSteps: nonNilStrings(e.NextSteps),
		RewriteGuidance: e.RewriteGuidance, Criteria: []litCriterionResultJSON{}}
	if teacher {
		out.OffTopic, out.OffGenre = e.OffTopic, e.OffGenre
	}
	for _, c := range e.Criteria {
		cj := litCriterionResultJSON{Key: c.Key, Name: c.Name, LevelCode: c.LevelCode, LevelLabel: c.LevelLabel, Feedback: c.Feedback, Evidence: []litEvidenceJSON{}}
		for _, ev := range c.Evidence {
			cj.Evidence = append(cj.Evidence, litEvidenceJSON(ev))
		}
		if points {
			p := c.Points
			cj.Points = &p
		}
		if teacher {
			conf := c.Confidence
			cj.Justification, cj.Confidence, cj.Insufficient = c.Justification, &conf, c.Insufficient
		}
		out.Criteria = append(out.Criteria, cj)
	}
	return out
}

type litRevisionJSON struct {
	At              time.Time `json:"at"`
	Reason          string    `json:"reason"`
	ChangedCriteria []string  `json:"changed_criteria"`
	ScoreBefore     float64   `json:"score_before"`
	ScoreAfter      float64   `json:"score_after"`
}

type litResultJSON struct {
	ID               string             `json:"id"`
	ActivityID       string             `json:"activity_id"`
	SubmissionID     string             `json:"submission_id"`
	VersionID        string             `json:"version_id"`
	VersionNumber    int                `json:"version_number"`
	StudentID        string             `json:"student_id"`
	RubricID         string             `json:"rubric_id"`
	RubricVersion    int                `json:"rubric_version"`
	Final            litEvaluationJSON  `json:"final"`
	AI               *litEvaluationJSON `json:"ai_output,omitempty"`
	Score            *float64           `json:"score,omitempty"`
	EnemTotal        *int               `json:"enem_total,omitempty"`
	EnemMode         string             `json:"enem_mode,omitempty"`
	Mastery          string             `json:"mastery_level"`
	NeedsAttention   bool               `json:"needs_attention,omitempty"`
	AttentionReasons []string           `json:"attention_reasons,omitempty"`
	TeacherComment   string             `json:"teacher_comment"`
	ReviewStatus     string             `json:"review_status"`
	PublishedAt      *time.Time         `json:"published_at"`
	Revisions        []litRevisionJSON  `json:"revisions,omitempty"`
	Model            string             `json:"model,omitempty"`
	CreatedAt        time.Time          `json:"created_at"`
	ChangedFromAI    []string           `json:"changed_from_ai,omitempty"`
	Manual           bool               `json:"manual,omitempty"`
}

// toLitResultJSON corta o que o aluno não vê (RV-06): resposta original da IA,
// confiança, motivos de atenção, modelo e, do 1º ao 5º ano, a nota. Na matriz
// ENEM, o aluno do 9º ano não vê pontuação nenhuma (EN-09).
func toLitResultJSON(r *lit.AssessmentResult, teacher bool, grade lit.Grade) litResultJSON {
	enem := r.EnemTotal != nil
	showPoints := teacher || (enem && lit.ShowsEnemScore(grade)) || (!enem && grade.Stage() != lit.StageEFIniciais)
	out := litResultJSON{ID: r.ID, ActivityID: r.ActivityID, SubmissionID: r.SubmissionID, VersionID: r.VersionID, VersionNumber: r.VersionNumber,
		StudentID: r.StudentID, RubricID: r.RubricID, RubricVersion: r.RubricVersion, Final: toLitEvaluationJSONPoints(r.Final, teacher, showPoints),
		Mastery: r.Mastery, TeacherComment: r.TeacherComment, ReviewStatus: string(r.ReviewStatus), PublishedAt: r.PublishedAt, CreatedAt: r.CreatedAt,
		Manual: r.Manual}
	if enem {
		out.EnemMode = string(lit.EnemModeFor(grade))
	}
	score := r.Score
	switch {
	case teacher:
		out.Score, out.EnemTotal = &score, r.EnemTotal
	case enem && showPoints:
		out.EnemTotal = r.EnemTotal
	case !enem && showPoints:
		out.Score = &score
	}
	if teacher {
		ai := toLitEvaluationJSON(r.AI, true)
		out.AI, out.NeedsAttention, out.AttentionReasons, out.Model = &ai, r.NeedsAttention, r.AttentionReasons, r.Model.Model
		out.ChangedFromAI = r.ChangedFromAI()
		for _, rv := range r.Revisions {
			out.Revisions = append(out.Revisions, litRevisionJSON{At: rv.At, Reason: rv.Reason, ChangedCriteria: rv.ChangedCriteria, ScoreBefore: rv.ScoreBefore, ScoreAfter: rv.ScoreAfter})
		}
	}
	return out
}

func isTeacherView(a lessonplan.Actor) bool { return a.Role != lessonplan.RoleStudent }

func (s *Server) openWritingSubmission(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ActivityID string `json:"activity_id"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	sub, err := s.literacy.OpenSubmission(r.Context(), actorFrom(r.Context()), req.ActivityID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toLitSubmissionJSON(sub, false))
}

func (s *Server) listWritingSubmissions(w http.ResponseWriter, r *http.Request) {
	actor := actorFrom(r.Context())
	var list []*lit.Submission
	var err error
	if activityID := r.URL.Query().Get("activity_id"); activityID != "" && isTeacherView(actor) {
		list, err = s.literacy.ListActivitySubmissions(r.Context(), actor, activityID)
	} else {
		list, err = s.literacy.MySubmissions(r.Context(), actor)
	}
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]litSubmissionJSON, 0, len(list))
	for _, x := range list {
		j := toLitSubmissionJSON(x, isTeacherView(actor))
		if isTeacherView(actor) {
			if res, err := s.literacy.ResultForVersion(r.Context(), actor.TenantID, x.CurrentVersionID); err == nil {
				j.ResultID, j.ResultStatus, j.NeedsAttention = res.ID, string(res.ReviewStatus), res.NeedsAttention
			}
			j.JobStatus = s.literacy.LatestJobStatus(r.Context(), actor.TenantID, x.ID)
		} else if x.CurrentVersionID != "" {
			// O aluno só fica sabendo da correção publicada (a pendente é do professor).
			if res, err := s.literacy.ResultForVersion(r.Context(), actor.TenantID, x.CurrentVersionID); err == nil && res.ReviewStatus == lit.ReviewPublished {
				j.ResultStatus = string(res.ReviewStatus)
			}
		}
		items = append(items, j)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) getWritingSubmission(w http.ResponseWriter, r *http.Request) {
	actor := actorFrom(r.Context())
	view, err := s.literacy.GetSubmission(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	s.writeSubmissionView(w, r, actor, view)
}

func (s *Server) writeSubmissionView(w http.ResponseWriter, r *http.Request, actor lessonplan.Actor, view *appliteracy.SubmissionView) {
	teacher := isTeacherView(actor)
	act, err := s.literacy.GetActivity(r.Context(), actor, view.Submission.ActivityID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	sub := toLitSubmissionJSON(view.Submission, teacher)
	if view.Job != nil {
		sub.JobStatus = string(view.Job.Status)
	}
	versions := make([]litVersionJSON, 0, len(view.Versions))
	for _, v := range view.Versions {
		versions = append(versions, toLitVersionJSON(v))
	}
	results := make([]litResultJSON, 0, len(view.Results))
	for _, res := range view.Results {
		results = append(results, toLitResultJSON(res, teacher, act.Prompt.Grade))
	}
	writeJSON(w, http.StatusOK, map[string]any{"submission": sub, "versions": versions, "results": results, "activity": toLitActivityJSON(act)})
}

func (s *Server) saveWritingDraft(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Content         string `json:"content"`
		ExpectedVersion int    `json:"expected_version"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	sub, err := s.literacy.SaveDraft(r.Context(), actorFrom(r.Context()), r.PathValue("id"), req.Content, req.ExpectedVersion)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toLitSubmissionJSON(sub, false))
}

func (s *Server) submissionAction(fn func(*Server, *http.Request) (*lit.Submission, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sub, err := fn(s, r)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, toLitSubmissionJSON(sub, isTeacherView(actorFrom(r.Context()))))
	}
}

func (s *Server) pendingLiteracyReviews(w http.ResponseWriter, r *http.Request) {
	items, err := s.literacy.PendingReviews(r.Context(), actorFrom(r.Context()))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, it := range items {
		grade := lit.Grade("")
		title := ""
		if it.Activity != nil {
			grade, title = it.Activity.Prompt.Grade, it.Activity.Prompt.Title
		}
		out = append(out, map[string]any{"result": toLitResultJSON(it.Result, true, grade), "submission": toLitSubmissionJSON(it.Submission, true), "activity_title": title})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) writeResultView(w http.ResponseWriter, r *http.Request, v *appliteracy.ResultView, err error) {
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	actor := actorFrom(r.Context())
	teacher := isTeacherView(actor)
	body := map[string]any{
		"result":     toLitResultJSON(v.Result, teacher, v.Activity.Prompt.Grade),
		"submission": toLitSubmissionJSON(v.Submission, teacher),
		"version":    toLitVersionJSON(v.Version),
		"rubric":     toRubricJSON(v.Rubric),
		"activity":   toLitActivityJSON(v.Activity),
	}
	// Atalho para o professor: a intervenção proposta pela própria correção.
	if teacher && v.Rubric != nil {
		if rec, ok := lit.SuggestFromResult(v.Rubric, v.Result.Final); ok {
			body["suggested_intervention"] = recommendationJSON(rec)
		}
	}
	writeJSON(w, http.StatusOK, body)
}

func (s *Server) getLiteracyResult(w http.ResponseWriter, r *http.Request) {
	v, err := s.literacy.GetResult(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	s.writeResultView(w, r, v, err)
}

type litCriterionEditJSON struct {
	Key           string  `json:"key"`
	LevelCode     string  `json:"level_code"`
	Feedback      *string `json:"feedback"`
	Justification *string `json:"justification"`
	KeepEvidence  []int   `json:"keep_evidence"`
}

type litReviewRequest struct {
	Criteria        []litCriterionEditJSON `json:"criteria"`
	Strengths       []string               `json:"strengths"`
	Difficulties    []string               `json:"difficulties"`
	NextSteps       []string               `json:"next_steps"`
	RewriteGuidance *string                `json:"rewrite_guidance"`
	TeacherComment  *string                `json:"teacher_comment"`
	Reason          string                 `json:"reason"`
}

func (req litReviewRequest) input() lit.ReviewInput {
	in := lit.ReviewInput{Strengths: req.Strengths, Difficulties: req.Difficulties, NextSteps: req.NextSteps,
		RewriteGuidance: req.RewriteGuidance, TeacherComment: req.TeacherComment}
	for _, c := range req.Criteria {
		in.Criteria = append(in.Criteria, lit.CriterionEdit{Key: c.Key, LevelCode: c.LevelCode, Feedback: c.Feedback,
			Justification: c.Justification, KeepEvidence: c.KeepEvidence})
	}
	return in
}

func (s *Server) reviewLiteracyResult(w http.ResponseWriter, r *http.Request) {
	var req litReviewRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	v, err := s.literacy.ReviewResult(r.Context(), actorFrom(r.Context()), r.PathValue("id"), req.input())
	s.writeResultView(w, r, v, err)
}

func (s *Server) publishLiteracyResult(w http.ResponseWriter, r *http.Request) {
	v, err := s.literacy.PublishResult(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	s.writeResultView(w, r, v, err)
}

func (s *Server) reviseLiteracyResult(w http.ResponseWriter, r *http.Request) {
	var req litReviewRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	v, err := s.literacy.ReviseResult(r.Context(), actorFrom(r.Context()), r.PathValue("id"), req.input(), req.Reason)
	s.writeResultView(w, r, v, err)
}

func (s *Server) publishLiteracyBatch(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDs []string `json:"ids"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	published, skipped, err := s.literacy.PublishBatch(r.Context(), actorFrom(r.Context()), req.IDs)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"published": nonNilStrings(published), "skipped": nonNilStrings(skipped)})
}

// leaveWritingSubmission entrega a redação digitada porque o aluno saiu da
// página (D-17). O corpo traz o texto ainda não salvo; pode chegar por
// fetch keepalive na saída da página.
func (s *Server) leaveWritingSubmission(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Content         *string `json:"content"`
		ExpectedVersion int     `json:"expected_version"`
	}
	if r.ContentLength != 0 {
		if err := decodeJSON(r, &req); err != nil {
			s.writeError(w, r, err)
			return
		}
	}
	sub, err := s.literacy.LeaveSubmission(r.Context(), actorFrom(r.Context()), r.PathValue("id"), req.Content, req.ExpectedVersion)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toLitSubmissionJSON(sub, false))
}

// touchWritingSubmission: "a página continua aberta" (D-17).
func (s *Server) touchWritingSubmission(w http.ResponseWriter, r *http.Request) {
	if err := s.literacy.TouchSubmission(r.Context(), actorFrom(r.Context()), r.PathValue("id")); err != nil {
		s.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// correctWithAI: o professor pede a correção por IA das produções entregues (D-18).
func (s *Server) correctWithAI(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDs []string `json:"ids"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	res, err := s.literacy.CorrectWithAI(r.Context(), actorFrom(r.Context()), req.IDs)
	if err != nil && res == nil {
		s.writeError(w, r, err)
		return
	}
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	queued := res.Queued
	if queued == nil {
		queued = []string{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"queued": queued, "skipped": res.Skipped})
}

// waitingForTeacher: "Esperando você" nas correções pendentes (D-18).
func (s *Server) waitingForTeacher(w http.ResponseWriter, r *http.Request) {
	items, err := s.literacy.WaitingForTeacher(r.Context(), actorFrom(r.Context()))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, it := range items {
		j := toLitSubmissionJSON(it.Submission, true)
		j.JobStatus = it.JobStatus
		out = append(out, map[string]any{"submission": j, "activity_id": it.Activity.ID, "activity_title": it.Activity.Prompt.Title,
			"grade": string(it.Activity.Prompt.Grade), "action": it.Action, "enem": it.ENEM})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

// getManualForm: a tela de correção pelo professor, sem IA (D-19).
func (s *Server) getManualForm(w http.ResponseWriter, r *http.Request) {
	f, err := s.literacy.GetManualForm(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"submission": toLitSubmissionJSON(f.Submission, true), "activity": toLitActivityJSON(f.Activity),
		"text": f.Text, "rubric": toRubricJSON(f.Rubric)})
}

// saveManualAssessment grava (e publica, se pedido) a correção feita pelo professor (D-19).
func (s *Server) saveManualAssessment(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Criteria []struct {
			Key       string `json:"key"`
			LevelCode string `json:"level_code"`
			Feedback  string `json:"feedback"`
		} `json:"criteria"`
		Strengths       []string `json:"strengths"`
		Difficulties    []string `json:"difficulties"`
		NextSteps       []string `json:"next_steps"`
		RewriteGuidance string   `json:"rewrite_guidance"`
		TeacherComment  string   `json:"teacher_comment"`
		Publish         bool     `json:"publish"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	in := appliteracy.ManualInput{Strengths: req.Strengths, Difficulties: req.Difficulties, NextSteps: req.NextSteps,
		RewriteGuidance: req.RewriteGuidance, TeacherComment: req.TeacherComment, Publish: req.Publish}
	for _, c := range req.Criteria {
		in.Criteria = append(in.Criteria, lit.CriterionResult{Key: c.Key, LevelCode: c.LevelCode, Feedback: c.Feedback})
	}
	res, err := s.literacy.SaveManualAssessment(r.Context(), actorFrom(r.Context()), r.PathValue("id"), in)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"result_id": res.ID, "review_status": string(res.ReviewStatus)})
}
