package httpapi

import (
	"net/http"
	"time"

	appliteracy "github.com/tonnarruda/didax/backend/internal/app/literacy"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

// Inteligência pedagógica (SPEC-023 Fase 4).

type criterionStatJSON struct {
	Key     string  `json:"key"`
	Name    string  `json:"name"`
	Count   int     `json:"count"`
	AvgRank float64 `json:"avg_rank"`
	Level   string  `json:"level"`
	Trend   float64 `json:"trend"`
}

type writingPointJSON struct {
	ResultID    string    `json:"result_id"`
	ActivityID  string    `json:"activity_id"`
	Title       string    `json:"title"`
	Score       float64   `json:"score"`
	Mastery     string    `json:"mastery"`
	PublishedAt time.Time `json:"published_at"`
}

type readingPointJSON struct {
	AttemptID   string    `json:"attempt_id"`
	Title       string    `json:"title"`
	WCPM        float64   `json:"wcpm"`
	Accuracy    float64   `json:"accuracy"`
	Prosody     string    `json:"prosody"`
	Profile     string    `json:"profile,omitempty"`
	PublishedAt time.Time `json:"published_at"`
}

type litInterventionEventJSON struct {
	At     time.Time `json:"at"`
	By     string    `json:"by"`
	Status string    `json:"status"`
	Note   string    `json:"note"`
}

type snapshotJSON struct {
	Label string    `json:"label"`
	Rank  float64   `json:"rank"`
	At    time.Time `json:"at"`
}

type ivStudentJSON struct {
	StudentID string        `json:"student_id"`
	Name      string        `json:"name"`
	Before    *snapshotJSON `json:"before"`
	After     *snapshotJSON `json:"after"`
	Outcome   string        `json:"outcome"` // aguardando, avancou, nao_avancou
	Concluded bool          `json:"concluded"`
}

type linkedActivityJSON struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Kind      string `json:"kind"`
	Published bool   `json:"published"`
}

func snapJSON(s *lit.Snapshot) *snapshotJSON {
	if s == nil {
		return nil
	}
	return &snapshotJSON{Label: s.Label, Rank: s.Rank, At: s.At}
}

type litInterventionJSON struct {
	ID             string                     `json:"id"`
	StudentIDs     []string                   `json:"student_ids"`
	StudentNames   []string                   `json:"student_names,omitempty"`
	ClassID        string                     `json:"class_id"`
	ClassName      string                     `json:"class_name,omitempty"`
	ClassGrade     string                     `json:"class_grade,omitempty"`
	Concluded      []string                   `json:"concluded"`
	Activities     []linkedActivityJSON       `json:"activities,omitempty"`
	Progress       []ivStudentJSON            `json:"progress,omitempty"`
	Recommendation recommendationJSON         `json:"recommendation"`
	Origin         string                     `json:"origin"`
	Status         string                     `json:"status"`
	History        []litInterventionEventJSON `json:"history"`
	CreatedAt      time.Time                  `json:"created_at"`
	UpdatedAt      time.Time                  `json:"updated_at"`
}

func toLitInterventionJSON(i *lit.Intervention) litInterventionJSON {
	out := litInterventionJSON{ID: i.ID, StudentIDs: i.StudentIDs, ClassID: i.ClassID, Recommendation: recommendationJSON(i.Recommendation),
		Origin: i.Origin, Status: string(i.Status), History: []litInterventionEventJSON{}, CreatedAt: i.CreatedAt, UpdatedAt: i.UpdatedAt,
		Concluded: nonNilStrings(i.Concluded)}
	for _, e := range i.History {
		out.History = append(out.History, litInterventionEventJSON{At: e.At, By: e.By, Status: string(e.Status), Note: e.Note})
	}
	return out
}

func criteriaJSON(list []lit.CriterionStat) []criterionStatJSON {
	out := make([]criterionStatJSON, 0, len(list))
	for _, c := range list {
		out = append(out, criterionStatJSON(c))
	}
	return out
}

// studentProgressJSON: o aluno vê a própria evolução sem recomendações,
// intervenções nem a lista de dificuldades (essas são do professor, RN-019);
// no 9º ano a pontuação ENEM fica escondida (EN-09).
func studentProgressJSON(p *lit.StudentProfile, actor lessonplan.Actor) map[string]any {
	teacher := isTeacherView(actor)
	writing := make([]writingPointJSON, 0, len(p.Writing))
	for _, w := range p.Writing {
		writing = append(writing, writingPointJSON(w))
	}
	reading := make([]readingPointJSON, 0, len(p.Reading))
	for _, r := range p.Reading {
		reading = append(reading, readingPointJSON{AttemptID: r.AttemptID, Title: r.Title, WCPM: r.WCPM, Accuracy: r.Accuracy,
			Prosody: r.Prosody, Profile: string(r.Profile), PublishedAt: r.PublishedAt})
	}
	show := teacher || lit.ShowsEnemScore(p.Grade)
	enem := make([]enemPointJSON, 0, len(p.Enem))
	for _, e := range p.Enem {
		pj := enemPointJSON{ResultID: e.ResultID, ActivityID: e.ActivityID, Title: e.Title, Levels: e.Levels, PublishedAt: e.PublishedAt}
		if show {
			total := e.Total
			pj.Total, pj.Competency = &total, e.Competency
		}
		enem = append(enem, pj)
	}
	out := map[string]any{"student_id": p.StudentID, "name": p.Name, "grade": string(p.Grade), "writing": writing,
		"criteria": criteriaJSON(p.Criteria), "writing_level": p.WritingLevel, "reading": reading, "enem": enem}
	if show && len(p.Enem) > 0 {
		out["enem_disclaimer"] = enemDisclaimer
	}
	if teacher {
		recs := make([]recommendationJSON, 0, len(p.Recommendations))
		for _, rc := range p.Recommendations {
			recs = append(recs, recommendationJSON(rc))
		}
		inter := make([]litInterventionJSON, 0, len(p.Interventions))
		for _, i := range p.Interventions {
			inter = append(inter, toLitInterventionJSON(i))
		}
		diff := p.Difficulties
		if diff == nil {
			diff = []string{}
		}
		out["recommendations"], out["interventions"], out["difficulties"] = recs, inter, diff
		out["needs_attention"] = nonNilStrings(p.NeedsAttention())
	}
	return out
}

func (s *Server) studentLiteracyProgress(w http.ResponseWriter, r *http.Request) {
	actor := actorFrom(r.Context())
	id := r.PathValue("id")
	if id == "me" {
		id = actor.UserID
	}
	p, err := s.literacy.StudentProfile(r.Context(), actor, id)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, studentProgressJSON(p, actor))
}

func (s *Server) classLiteracyProgress(w http.ResponseWriter, r *http.Request) {
	ind, err := s.literacy.ClassIndicators(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	profiles := map[string]int{}
	for k, v := range ind.ProfileDistribution {
		profiles[string(k)] = v
	}
	monthly := make([]map[string]any, 0, len(ind.Monthly))
	for _, m := range ind.Monthly {
		monthly = append(monthly, map[string]any{"month": m.Month, "avg_score": m.AvgScore, "avg_wcpm": m.AvgWCPM,
			"productions": m.Productions, "readings": m.Readings})
	}
	attention := make([]map[string]any, 0, len(ind.NeedsAttention))
	for _, a := range ind.NeedsAttention {
		attention = append(attention, map[string]any{"student_id": a.StudentID, "name": a.Name, "reasons": nonNilStrings(a.Reasons)})
	}
	writeJSON(w, http.StatusOK, map[string]any{"class_id": ind.ClassID, "students": ind.Students, "participating": ind.Participating,
		"level_distribution": ind.LevelDistribution, "criteria": criteriaJSON(ind.Criteria), "reading_avg_wcpm": ind.ReadingAvgWCPM,
		"reading_avg_accuracy": ind.ReadingAvgAccuracy, "profile_distribution": profiles, "enem_avg": ind.EnemAvg,
		"monthly": monthly, "needs_attention": attention})
}

func (s *Server) literacyOverview(w http.ResponseWriter, r *http.Request) {
	list, err := s.literacy.SchoolOverview(r.Context(), actorFrom(r.Context()))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]map[string]any, 0, len(list))
	for _, c := range list {
		g, _ := lit.ParseGrade(c.Grade)
		items = append(items, map[string]any{"class_id": c.ClassID, "name": c.Name, "grade": c.Grade, "enem_mode": string(lit.EnemModeFor(g)), "students": c.Students,
			"participating": c.Participating, "needs_attention": c.NeedsAttention, "avg_wcpm": c.AvgWCPM, "weakest": c.Weakest})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) classLiteracyInterventions(w http.ResponseWriter, r *http.Request) {
	list, names, err := s.literacy.ClassInterventions(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]litInterventionJSON, 0, len(list))
	for _, i := range list {
		j := toLitInterventionJSON(i)
		for _, id := range i.StudentIDs {
			j.StudentNames = append(j.StudentNames, names[id])
		}
		items = append(items, j)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// literacyInterventions lista as intervenções do Letramento que a pessoa
// acompanha (a lista geral de Intervenções junta estas às do Diagnóstico).
func (s *Server) literacyInterventions(w http.ResponseWriter, r *http.Request) {
	list, err := s.literacy.Interventions(r.Context(), actorFrom(r.Context()), lit.InterventionStatus(r.URL.Query().Get("status")))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]litInterventionJSON, 0, len(list))
	for _, v := range list {
		j := toLitInterventionJSON(v.Intervention)
		j.StudentNames, j.ClassName = v.StudentNames, v.ClassName
		items = append(items, j)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) getLiteracyIntervention(w http.ResponseWriter, r *http.Request) {
	v, err := s.literacy.GetIntervention(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	j := toLitInterventionJSON(v.Intervention)
	j.StudentNames, j.ClassName, j.ClassGrade = v.StudentNames, v.ClassName, string(v.ClassGrade)
	for _, a := range v.Activities {
		j.Activities = append(j.Activities, linkedActivityJSON{ID: a.ID, Title: a.Title, Kind: a.Kind, Published: a.Published})
	}
	for _, p := range v.Progress {
		j.Progress = append(j.Progress, ivStudentJSON{StudentID: p.StudentID, Name: p.Name, Before: snapJSON(p.Before), After: snapJSON(p.After),
			Outcome: p.Outcome, Concluded: p.Concluded})
	}
	writeJSON(w, http.StatusOK, j)
}

// concludeLiteracyIntervention conclui para os alunos escolhidos (D-23).
func (s *Server) concludeLiteracyIntervention(w http.ResponseWriter, r *http.Request) {
	var req struct {
		StudentIDs []string `json:"student_ids"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	i, err := s.literacy.ConcludeIntervention(r.Context(), actorFrom(r.Context()), r.PathValue("id"), req.StudentIDs)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toLitInterventionJSON(i))
}

func (s *Server) createLiteracyIntervention(w http.ResponseWriter, r *http.Request) {
	var req struct {
		StudentIDs     []string           `json:"student_ids"`
		StudentID      string             `json:"student_id"` // um aluno só (clientes antigos)
		Origin         string             `json:"origin"`
		Recommendation recommendationJSON `json:"recommendation"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	if req.StudentID != "" {
		req.StudentIDs = append(req.StudentIDs, req.StudentID)
	}
	i, err := s.literacy.CreateIntervention(r.Context(), actorFrom(r.Context()), req.StudentIDs, req.Origin, lit.Recommendation(req.Recommendation))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toLitInterventionJSON(i))
}

func (s *Server) updateLiteracyIntervention(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Status string `json:"status"`
		Note   string `json:"note"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	i, err := s.literacy.UpdateIntervention(r.Context(), actorFrom(r.Context()), r.PathValue("id"), lit.InterventionStatus(req.Status), req.Note)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toLitInterventionJSON(i))
}

// literacyManagement: painel da coordenação e da direção (PRD §3.3, §12.3).
func (s *Server) literacyManagement(w http.ResponseWriter, r *http.Request) {
	m, err := s.literacy.ManagementOverview(r.Context(), actorFrom(r.Context()))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	flagged := make([]map[string]any, 0, len(m.Flagged))
	for _, f := range m.Flagged {
		flagged = append(flagged, map[string]any{"student_id": f.StudentID, "name": f.Name, "class_id": f.ClassID, "class_name": f.ClassName, "reasons": nonNilStrings(f.Reasons)})
	}
	stalled := make([]map[string]any, 0, len(m.Stalled))
	for _, st := range m.Stalled {
		stalled = append(stalled, map[string]any{"activity_id": st.ActivityID, "title": st.Title, "class_names": nonNilStrings(st.ClassNames), "count": st.Count,
			"oldest_days": st.OldestDays, "enem": st.ENEM})
	}
	interv := make([]map[string]any, 0, len(m.Interventions))
	for _, iv := range m.Interventions {
		interv = append(interv, map[string]any{"id": iv.ID, "student_name": iv.StudentName, "class_name": iv.ClassName, "skill": iv.Skill, "status": string(iv.Status), "days": iv.Days})
	}
	idle := make([]map[string]any, 0, len(m.Idle))
	for _, ic := range m.Idle {
		idle = append(idle, map[string]any{"class_id": ic.ClassID, "name": ic.Name, "grade": ic.Grade, "last_activity_at": ic.LastActivity})
	}
	classes := make([]map[string]any, 0, len(m.Classes))
	for _, c := range m.Classes {
		classes = append(classes, map[string]any{"class_id": c.ClassID, "name": c.Name, "grade": c.Grade, "stage": string(c.Stage), "students": c.Students,
			"participating": c.Participating, "needs_attention": c.NeedsAttention, "writing_level": c.WritingLevel, "levels": c.Levels, "enem_students": c.EnemCount, "readers": c.Readers, "reading": readingMonthsJSON(c.Reading), "avg_wcpm": c.AvgWCPM,
			"enem_avg": c.EnemAvg, "weakest": c.Weakest})
	}
	diffs := make([]map[string]any, 0, len(m.Difficulties))
	for _, d := range m.Difficulties {
		diffs = append(diffs, map[string]any{"grade": string(d.Grade), "classes": d.Classes, "writing": nonNilStrings(d.Writing), "enem_weakest": d.EnemWeakest,
			"enem_averages": d.EnemAverages, "enem_students": d.EnemStudents})
	}
	writeJSON(w, http.StatusOK, map[string]any{"flagged": flagged, "stalled": stalled, "interventions": interv, "idle_classes": idle,
		"classes": classes, "difficulties": diffs, "thresholds": map[string]int{"stalled_days": int(appliteracy.StalledAfter.Hours() / 24),
			"intervention_days": int(appliteracy.StaleInterventionAfter.Hours() / 24), "idle_days": int(appliteracy.IdleClassAfter.Hours() / 24)}})
}

func readingMonthsJSON(ms []lit.MonthPoint) []map[string]any {
	out := make([]map[string]any, 0, len(ms))
	for _, m := range ms {
		out = append(out, map[string]any{"month": m.Month, "avg_wcpm": m.AvgWCPM, "readings": m.Readings})
	}
	return out
}
