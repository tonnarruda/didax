package httpapi

import (
	"net/http"
	"time"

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

type litInterventionJSON struct {
	ID             string                     `json:"id"`
	StudentID      string                     `json:"student_id"`
	StudentName    string                     `json:"student_name,omitempty"`
	ClassID        string                     `json:"class_id"`
	Recommendation recommendationJSON         `json:"recommendation"`
	Origin         string                     `json:"origin"`
	Status         string                     `json:"status"`
	History        []litInterventionEventJSON `json:"history"`
	CreatedAt      time.Time                  `json:"created_at"`
	UpdatedAt      time.Time                  `json:"updated_at"`
}

func toLitInterventionJSON(i *lit.Intervention) litInterventionJSON {
	out := litInterventionJSON{ID: i.ID, StudentID: i.StudentID, ClassID: i.ClassID, Recommendation: recommendationJSON(i.Recommendation),
		Origin: i.Origin, Status: string(i.Status), History: []litInterventionEventJSON{}, CreatedAt: i.CreatedAt, UpdatedAt: i.UpdatedAt}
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
		j.StudentName = names[i.StudentID]
		items = append(items, j)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) createLiteracyIntervention(w http.ResponseWriter, r *http.Request) {
	var req struct {
		StudentID      string             `json:"student_id"`
		Origin         string             `json:"origin"`
		Recommendation recommendationJSON `json:"recommendation"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	i, err := s.literacy.CreateIntervention(r.Context(), actorFrom(r.Context()), req.StudentID, req.Origin, lit.Recommendation(req.Recommendation))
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
