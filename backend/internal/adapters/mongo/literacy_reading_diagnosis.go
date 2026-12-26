package mongo

import (
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

type diagnosisPointDoc struct {
	Text  string   `bson:"text"`
	Words []string `bson:"words"`
}

type readingMarkDoc struct {
	WCPM     float64 `bson:"words_per_minute"`
	Above    bool    `bson:"above,omitempty"`
	Accuracy float64 `bson:"accuracy"`
	Source   string  `bson:"source"`
}

type readingDiagnosisDoc struct {
	ID             string              `bson:"id"`
	Status         string              `bson:"status"`
	Level          string              `bson:"level,omitempty"`
	Summary        string              `bson:"summary,omitempty"`
	Strengths      []string            `bson:"strengths,omitempty"`
	Difficulties   []diagnosisPointDoc `bson:"difficulties,omitempty"`
	NextSteps      []string            `bson:"next_steps,omitempty"`
	StudentMessage string              `bson:"student_message,omitempty"`
	SetBy          string              `bson:"set_by,omitempty"`
	Mark           *readingMarkDoc     `bson:"mark,omitempty"`
	SpeedMet       bool                `bson:"speed_met"`
	AccuracyMet    bool                `bson:"accuracy_met"`
	Cautions       []string            `bson:"cautions,omitempty"`
	Model          string              `bson:"model,omitempty"`
	PromptName     string              `bson:"prompt_name,omitempty"`
	PromptHash     string              `bson:"prompt_hash,omitempty"`
	At             time.Time           `bson:"at"`
}

func toReadingDiagnosisDoc(d *literacy.ReadingDiagnosis) *readingDiagnosisDoc {
	if d == nil {
		return nil
	}
	out := &readingDiagnosisDoc{ID: d.ID, Status: string(d.Status), Level: string(d.Level), Summary: d.Summary, Strengths: d.Strengths, NextSteps: d.NextSteps,
		StudentMessage: d.StudentMessage, SetBy: d.SetBy, SpeedMet: d.SpeedMet, AccuracyMet: d.AccuracyMet, Cautions: d.Cautions, Model: d.Model,
		PromptName: d.PromptName, PromptHash: d.PromptHash, At: d.At}
	for _, p := range d.Difficulties {
		out.Difficulties = append(out.Difficulties, diagnosisPointDoc(p))
	}
	if d.Mark != nil {
		m := readingMarkDoc(*d.Mark)
		out.Mark = &m
	}
	return out
}

func fromReadingDiagnosisDoc(d *readingDiagnosisDoc) *literacy.ReadingDiagnosis {
	if d == nil {
		return nil
	}
	out := &literacy.ReadingDiagnosis{ID: d.ID, Status: literacy.DiagnosisStatus(d.Status), SetBy: d.SetBy, SpeedMet: d.SpeedMet, AccuracyMet: d.AccuracyMet,
		Cautions: d.Cautions, Model: d.Model, PromptName: d.PromptName, PromptHash: d.PromptHash, At: d.At.UTC(),
		DiagnosisText: literacy.DiagnosisText{Level: literacy.ReadingLevel(d.Level), Summary: d.Summary, Strengths: d.Strengths, NextSteps: d.NextSteps,
			StudentMessage: d.StudentMessage}}
	for _, p := range d.Difficulties {
		out.Difficulties = append(out.Difficulties, literacy.DiagnosisPoint(p))
	}
	if d.Mark != nil {
		m := literacy.ReadingMark(*d.Mark)
		out.Mark = &m
	}
	return out
}

// bareDiagnosis fica só com a categoria e a referência: a análise cita as
// palavras que o aluno leu.
func bareDiagnosis(d *readingDiagnosisDoc) *readingDiagnosisDoc {
	if d == nil {
		return nil
	}
	return &readingDiagnosisDoc{ID: d.ID, Status: d.Status, Level: d.Level, SetBy: d.SetBy, Mark: d.Mark, SpeedMet: d.SpeedMet, AccuracyMet: d.AccuracyMet, At: d.At}
}
