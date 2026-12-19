package httpapi

import (
	"net/http"
	"time"

	appliteracy "github.com/tonnarruda/didax/backend/internal/app/literacy"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Redação ENEM (SPEC-023 Fase 2).

// enemDisclaimer vai em toda resposta com pontuação estimada (PRD §7.5, RN-013).
const enemDisclaimer = "Pontuação estimada pelo DIDAX. Não é a nota oficial do Inep e não prevê a nota no ENEM."

type topicJSON struct {
	ID              string           `json:"id"`
	Global          bool             `json:"global"`
	Theme           string           `json:"theme"`
	Context         string           `json:"context"`
	Area            string           `json:"area"`
	Grades          []string         `json:"grades"`
	MotivatingTexts []motivatingJSON `json:"motivating_texts"`
	Source          string           `json:"source"`
	Year            int              `json:"year"`
	Difficulty      string           `json:"difficulty"`
	Provisional     bool             `json:"provisional"`
}

func toTopicJSON(t *lit.Topic) topicJSON {
	out := topicJSON{ID: t.ID, Global: t.Global(), Theme: t.Theme, Context: t.Context, Area: t.Area, Source: t.Source, Year: t.Year,
		Difficulty: t.Difficulty, Provisional: t.Provisional, Grades: []string{}, MotivatingTexts: []motivatingJSON{}}
	for _, g := range t.Grades {
		out.Grades = append(out.Grades, string(g))
	}
	for _, m := range t.MotivatingTexts {
		out.MotivatingTexts = append(out.MotivatingTexts, motivatingJSON(m))
	}
	return out
}

func (s *Server) listEnemTopics(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	list, err := s.literacy.ListTopics(r.Context(), actorFrom(r.Context()), ports.TopicFilter{Grade: lit.Grade(q.Get("grade")), Area: q.Get("area"), Query: q.Get("q")})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]topicJSON, 0, len(list))
	for _, t := range list {
		items = append(items, toTopicJSON(t))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) getEnemTopic(w http.ResponseWriter, r *http.Request) {
	t, err := s.literacy.GetTopic(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toTopicJSON(t))
}

func (s *Server) createEnemTopic(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Theme           string           `json:"theme"`
		Context         string           `json:"context"`
		Area            string           `json:"area"`
		Grades          []string         `json:"grades"`
		MotivatingTexts []motivatingJSON `json:"motivating_texts"`
		Source          string           `json:"source"`
		Difficulty      string           `json:"difficulty"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	in := lit.TopicInput{Theme: req.Theme, Context: req.Context, Area: req.Area, Source: req.Source, Difficulty: req.Difficulty}
	for _, g := range req.Grades {
		in.Grades = append(in.Grades, lit.Grade(g))
	}
	for _, m := range req.MotivatingTexts {
		in.MotivatingTexts = append(in.MotivatingTexts, lit.MotivatingText(m))
	}
	t, err := s.literacy.CreateTopic(r.Context(), actorFrom(r.Context()), in)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toTopicJSON(t))
}

// generateEnemTopic devolve o rascunho de um tema gerado por IA, sem salvar:
// o professor revisa no formulário e salva com createEnemTopic.
func (s *Server) generateEnemTopic(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Grades     []string `json:"grades"`
		Idea       string   `json:"idea"`
		Area       string   `json:"area"`
		Difficulty string   `json:"difficulty"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	in := appliteracy.GenerateTopicInput{Idea: req.Idea, Area: req.Area, Difficulty: req.Difficulty}
	for _, g := range req.Grades {
		in.Grades = append(in.Grades, lit.Grade(g))
	}
	d, err := s.literacy.GenerateTopic(r.Context(), actorFrom(r.Context()), in)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	out := toTopicJSON(&lit.Topic{Theme: d.Theme, Context: d.Context, Area: d.Area, Grades: d.Grades, Difficulty: d.Difficulty,
		MotivatingTexts: d.MotivatingTexts, Source: d.Source})
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) useEnemTopic(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Grade string `json:"grade"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	p, err := s.literacy.UseTopic(r.Context(), actorFrom(r.Context()), r.PathValue("id"), lit.Grade(req.Grade))
	s.writePrompt(w, r, http.StatusCreated, p, err)
}

type enemPointJSON struct {
	ResultID    string            `json:"result_id"`
	ActivityID  string            `json:"activity_id"`
	Title       string            `json:"title"`
	Total       *int              `json:"total,omitempty"`
	Competency  map[string]int    `json:"competency,omitempty"`
	Levels      map[string]string `json:"levels"`
	PublishedAt time.Time         `json:"published_at"`
}

type recommendationJSON struct {
	Competency    string `json:"competency"`
	Skill         string `json:"skill"`
	Evidence      string `json:"evidence"`
	Justification string `json:"justification"`
	Activity      string `json:"activity"`
	Goal          string `json:"goal"`
}

func (s *Server) studentEnemProgress(w http.ResponseWriter, r *http.Request) {
	actor := actorFrom(r.Context())
	id := r.PathValue("id")
	if id == "me" {
		id = actor.UserID
	}
	pr, err := s.literacy.StudentEnemProgress(r.Context(), actor, id)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, enemProgressJSON(pr, actor))
}

// enemProgressJSON corta a pontuação para o aluno do 9º ano (EN-09).
func enemProgressJSON(pr *appliteracy.EnemProgress, actor lessonplan.Actor) map[string]any {
	show := isTeacherView(actor) || lit.ShowsEnemScore(pr.Grade)
	points := make([]enemPointJSON, 0, len(pr.Points))
	for _, p := range pr.Points {
		pj := enemPointJSON{ResultID: p.ResultID, ActivityID: p.ActivityID, Title: p.Title, Levels: p.Levels, PublishedAt: p.PublishedAt}
		if show {
			total := p.Total
			pj.Total, pj.Competency = &total, p.Competency
		}
		points = append(points, pj)
	}
	recs := make([]recommendationJSON, 0, len(pr.Recommendations))
	for _, rc := range pr.Recommendations {
		rj := recommendationJSON(rc)
		if !show {
			rj.Evidence = "Competência com o desempenho mais baixo nas últimas redações corrigidas."
		}
		recs = append(recs, rj)
	}
	out := map[string]any{"student_id": pr.StudentID, "grade": string(pr.Grade), "mode": string(lit.EnemModeFor(pr.Grade)),
		"points": points, "recommendations": recs, "focus": lit.EnemFocus[pr.Grade]}
	if show {
		out["disclaimer"] = enemDisclaimer
	}
	return out
}

func (s *Server) enemTrack(w http.ResponseWriter, r *http.Request) {
	tracks := []map[string]any{}
	for _, g := range []lit.Grade{"EF9", "EM1", "EM2", "EM3"} {
		tracks = append(tracks, map[string]any{"grade": string(g), "mode": string(lit.EnemModeFor(g)), "focus": lit.EnemFocus[g], "shows_score": lit.ShowsEnemScore(g)})
	}
	writeJSON(w, http.StatusOK, map[string]any{"tracks": tracks, "disclaimer": enemDisclaimer})
}

type classEnemStudentJSON struct {
	StudentID string         `json:"student_id"`
	Name      string         `json:"name"`
	Essays    int            `json:"essays"`
	Last      *enemPointJSON `json:"last"`
	Previous  *enemPointJSON `json:"previous"`
	Weakest   []string       `json:"weakest"`
}

func classEnemPoint(p *lit.EnemPoint) *enemPointJSON {
	if p == nil {
		return nil
	}
	total := p.Total
	return &enemPointJSON{ResultID: p.ResultID, ActivityID: p.ActivityID, Title: p.Title, Total: &total, Competency: p.Competency,
		Levels: p.Levels, PublishedAt: p.PublishedAt}
}

// classEnemProgress: visão ENEM da turma (professor da turma e gestão; o aluno não chega aqui).
func (s *Server) classEnemProgress(w http.ResponseWriter, r *http.Request) {
	ce, err := s.literacy.ClassEnemProgress(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	students := make([]classEnemStudentJSON, 0, len(ce.Students))
	for _, st := range ce.Students {
		students = append(students, classEnemStudentJSON{StudentID: st.StudentID, Name: st.Name, Essays: st.Essays,
			Last: classEnemPoint(st.Last), Previous: classEnemPoint(st.Previous), Weakest: st.Weakest})
	}
	writeJSON(w, http.StatusOK, map[string]any{"class_id": ce.ClassID, "name": ce.Name, "grade": string(ce.Grade),
		"mode": string(lit.EnemModeFor(ce.Grade)), "focus": lit.EnemFocus[ce.Grade], "students": students, "avg": ce.Avg,
		"essays": ce.Essays, "disclaimer": enemDisclaimer})
}
