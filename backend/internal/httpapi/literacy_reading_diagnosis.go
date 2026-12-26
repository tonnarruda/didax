package httpapi

import (
	"net/http"
	"time"

	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

// Diagnóstico da leitura. Só para a escola: o aluno recebe student_message.

type diagnosisPointJSON struct {
	Text  string   `json:"text"`
	Words []string `json:"words"`
}

type readingMarkJSON struct {
	WCPM     float64 `json:"words_per_minute"`
	Above    bool    `json:"above"`
	Accuracy float64 `json:"accuracy"`
	Source   string  `json:"source"`
}

type readingDiagnosisJSON struct {
	Status       string               `json:"status"`
	Level        string               `json:"level,omitempty"`
	LevelLabel   string               `json:"level_label,omitempty"`
	Verdict      bool                 `json:"verdict"` // há categoria do aluno
	Apt          bool                 `json:"apt"`
	SetByTeacher bool                 `json:"set_by_teacher,omitempty"`
	Mark         *readingMarkJSON     `json:"mark,omitempty"`
	SpeedMet     bool                 `json:"speed_met"`
	AccuracyMet  bool                 `json:"accuracy_met"`
	Summary      string               `json:"summary,omitempty"`
	Strengths    []string             `json:"strengths"`
	Difficulties []diagnosisPointJSON `json:"difficulties"`
	NextSteps    []string             `json:"next_steps"`
	Cautions     []string             `json:"cautions"`
	Model        string               `json:"model,omitempty"`
	At           time.Time            `json:"at"`
}

func toReadingDiagnosisJSON(d *lit.ReadingDiagnosis) *readingDiagnosisJSON {
	if d == nil {
		return nil
	}
	out := &readingDiagnosisJSON{Status: string(d.Status), Level: string(d.Level), LevelLabel: lit.ReadingLevelLabels[d.Level], Verdict: d.Verdict(), Apt: d.Apt(),
		SetByTeacher: d.SetBy != "", SpeedMet: d.SpeedMet, AccuracyMet: d.AccuracyMet, Summary: d.Summary, Strengths: nonNilStrings(d.Strengths),
		Difficulties: []diagnosisPointJSON{}, NextSteps: nonNilStrings(d.NextSteps), Cautions: nonNilStrings(d.Cautions), Model: d.Model, At: d.At}
	for _, p := range d.Difficulties {
		out.Difficulties = append(out.Difficulties, diagnosisPointJSON{Text: p.Text, Words: nonNilStrings(p.Words)})
	}
	if k := d.Mark; k != nil {
		out.Mark = &readingMarkJSON{WCPM: k.WCPM, Above: k.Above, Accuracy: k.Accuracy, Source: k.Source}
	}
	return out
}

func (s *Server) diagnoseReading(w http.ResponseWriter, r *http.Request) {
	t, err := s.literacy.DiagnoseReading(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	s.writeReadingAttempt(w, r, t, err)
}

func (s *Server) setReadingLevel(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Level  string `json:"level"`
		Reason string `json:"reason"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	t, err := s.literacy.SetReadingLevel(r.Context(), actorFrom(r.Context()), r.PathValue("id"), lit.ReadingLevel(req.Level), req.Reason)
	s.writeReadingAttempt(w, r, t, err)
}
