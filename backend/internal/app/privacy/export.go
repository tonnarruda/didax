package privacy

import (
	"context"
	"sort"
	"time"

	domain "github.com/tonnarruda/didax/backend/internal/domain/privacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Export são os dados de um aluno num formato estruturado e legível por
// máquina (LGPD art. 18, II acesso e V portabilidade), com o registro de
// finalidade e base legal de cada categoria.
type Export struct {
	GeneratedAt  time.Time           `json:"generated_at"`
	SchoolID     string              `json:"school_id"`
	Student      ExportStudent       `json:"student"`
	Account      *ExportAccount      `json:"account"`
	Answers      []ExportAnswer      `json:"submissions"`
	Attendance   []ExportPresence    `json:"attendance"`
	Fluency      []ExportReading     `json:"fluency"`
	ReportCards  []ExportResult      `json:"report_cards"`
	Observations []ExportObservation `json:"observations"`
	// Interventions: intervenções pedagógicas de que o aluno participa (F2-08).
	Interventions []ExportIntervention `json:"interventions"`
	// Writings: produções textuais do Letramento, com os feedbacks publicados (SPEC-023 OB-04).
	Writings []ExportWriting `json:"writings"`
	// Readings: leituras em voz alta da Fluência Leitora, com as versões anteriores.
	Readings []ExportLiteracyReading `json:"readings"`
	// LiteracyInterventions: intervenções do Letramento de que o aluno participa.
	LiteracyInterventions []ExportLiteracyIntervention `json:"literacy_interventions"`
	Catalog               *CatalogResult               `json:"catalog"`
	Notes                 []string                     `json:"notes"`
}

// ExportStudent é a identificação do aluno.
type ExportStudent struct {
	ID      string        `json:"id"`
	Name    string        `json:"name"`
	Email   string        `json:"email,omitempty"`
	Classes []ExportClass `json:"classes"`
}

// ExportClass é uma turma do aluno.
type ExportClass struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Grade string `json:"grade,omitempty"`
}

// ExportAccount é a conta de acesso (sem a senha, nem cifrada).
type ExportAccount struct {
	Email       string     `json:"email,omitempty"`
	Username    string     `json:"username,omitempty"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
}

// ExportAnswer é uma correção do aluno.
type ExportAnswer struct {
	AssessmentID    string            `json:"assessment_id"`
	AssessmentTitle string            `json:"assessment_title"`
	ClassID         string            `json:"class_id"`
	Status          string            `json:"status"`
	Score           *float64          `json:"score"`
	Answers         []ExportItem      `json:"answers"`
	Items           []ExportItemScore `json:"item_scores"`
	Feedback        string            `json:"feedback,omitempty"`
	Attachments     []string          `json:"attachments"`
	CreatedAt       time.Time         `json:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at"`
}

// ExportItem é a resposta de uma questão.
type ExportItem struct {
	Question int    `json:"question"`
	Text     string `json:"text"`
}

// ExportItemScore é a nota de uma questão.
type ExportItemScore struct {
	Question int      `json:"question"`
	Points   float64  `json:"points"`
	Max      float64  `json:"max"`
	Comment  string   `json:"comment,omitempty"`
	Skills   []string `json:"skills,omitempty"`
}

// ExportPresence é uma chamada.
type ExportPresence struct {
	Date    string `json:"date"`
	ClassID string `json:"class_id"`
	Subject string `json:"subject,omitempty"`
	Present bool   `json:"present"`
}

// ExportReading é uma leitura de fluência.
type ExportReading struct {
	TaskID     string    `json:"task_id"`
	ClassID    string    `json:"class_id"`
	Transcript string    `json:"transcript,omitempty"`
	Level      string    `json:"level,omitempty"`
	Score      *float64  `json:"score"`
	Feedback   string    `json:"feedback,omitempty"`
	HasAudio   bool      `json:"has_audio"`
	CreatedAt  time.Time `json:"created_at"`
}

// ExportObservation é uma observação pedagógica (F2-05).
type ExportObservation struct {
	ClassID   string    `json:"class_id"`
	Author    string    `json:"author"`
	Text      string    `json:"text"`
	SkillCode string    `json:"skill_code,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ExportIntervention é uma intervenção do aluno, só com a parte dele: a
// situação dele no diagnóstico de origem. As anotações são do grupo (podem
// citar colegas) e não vão no arquivo.
type ExportIntervention struct {
	ID          string                 `json:"id"`
	ClassID     string                 `json:"class_id"`
	Title       string                 `json:"title"`
	SkillCodes  []string               `json:"skill_codes"`
	Status      string                 `json:"status"`
	Responsible string                 `json:"responsible"`
	Diagnosis   []ExportDiagnosisEntry `json:"diagnosis"`
	Activities  []string               `json:"activity_ids"`
	CreatedAt   time.Time              `json:"created_at"`
	ClosedAt    *time.Time             `json:"closed_at,omitempty"`
}

// ExportDiagnosisEntry é a situação do aluno numa habilidade, na foto.
type ExportDiagnosisEntry struct {
	SkillCode string  `json:"skill_code"`
	Status    string  `json:"status"`
	Percent   float64 `json:"percent"`
}

// ExportResult é uma foto do boletim.
type ExportResult struct {
	ClassID    string   `json:"class_id"`
	Subject    string   `json:"subject"`
	PeriodID   string   `json:"period_id"`
	Average    *float64 `json:"average"`
	Attendance *float64 `json:"attendance"`
	Version    int      `json:"version"`
}

func buildExport(f *ports.StudentFootprint, titles map[string]string, tenantID string, now time.Time) *Export {
	out := &Export{GeneratedAt: now.UTC(), SchoolID: tenantID, Catalog: catalog(),
		Student: ExportStudent{ID: f.StudentID, Name: f.Name, Email: f.Email, Classes: []ExportClass{}},
		Answers: []ExportAnswer{}, Attendance: []ExportPresence{}, Fluency: []ExportReading{}, ReportCards: []ExportResult{}, Observations: []ExportObservation{}, Interventions: []ExportIntervention{}, Writings: []ExportWriting{},
		Readings: []ExportLiteracyReading{}, LiteracyInterventions: []ExportLiteracyIntervention{},
		Notes: []string{
			"Arquivos de digitalização e de áudio não vão no arquivo: a lista indica quais existem, e a escola os entrega à parte se o titular pedir.",
			"O desempenho por habilidade é calculado das notas por questão (item_scores) e não é guardado à parte.",
			"Das intervenções pedagógicas vai só a parte do aluno; as anotações do professor são do grupo e não vão no arquivo.",
		}}
	if domain.IsAlias(f.Name) {
		out.Notes = append(out.Notes, "Este aluno foi anonimizado: os dados pessoais foram apagados e o registro escolar ficou sob o código.")
	}
	for _, c := range f.Classes {
		out.Student.Classes = append(out.Student.Classes, ExportClass{ID: c.ID, Name: c.Name, Grade: c.Grade})
	}
	if a := f.Account; a != nil {
		out.Account = &ExportAccount{Email: a.Email, Username: a.Username, Status: string(a.Status), CreatedAt: a.CreatedAt, LastLoginAt: a.LastLoginAt}
	}
	for _, s := range f.Submissions {
		e := ExportAnswer{AssessmentID: s.AssessmentID, AssessmentTitle: titles[s.AssessmentID], ClassID: s.ClassID, Status: string(s.Status),
			Score: s.Score, Feedback: s.Feedback, Answers: []ExportItem{}, Items: []ExportItemScore{}, Attachments: []string{},
			CreatedAt: s.CreatedAt, UpdatedAt: s.UpdatedAt}
		for _, a := range s.Answers {
			e.Answers = append(e.Answers, ExportItem{Question: a.ItemIndex + 1, Text: a.Text})
		}
		for _, it := range s.ItemScores {
			e.Items = append(e.Items, ExportItemScore{Question: it.ItemIndex + 1, Points: it.Points, Max: it.Max, Comment: it.Comment, Skills: it.SkillCodes})
		}
		for _, at := range s.Attachments {
			e.Attachments = append(e.Attachments, at.Name)
		}
		out.Answers = append(out.Answers, e)
	}
	for _, m := range f.Attendance {
		out.Attendance = append(out.Attendance, ExportPresence{Date: m.Date, ClassID: m.ClassID, Subject: m.Subject, Present: m.Present})
	}
	for _, a := range f.LegacyReadings {
		out.Fluency = append(out.Fluency, ExportReading{TaskID: a.TaskID, ClassID: a.ClassID, Transcript: a.Transcript, Level: a.LevelLabel,
			Score: a.Score, Feedback: a.Feedback, HasAudio: a.AudioKey != "", CreatedAt: a.CreatedAt})
	}
	sort.Slice(out.Fluency, func(i, j int) bool { return out.Fluency[i].CreatedAt.Before(out.Fluency[j].CreatedAt) })
	for _, r := range f.Results {
		out.ReportCards = append(out.ReportCards, ExportResult{ClassID: r.ClassID, Subject: r.Subject, PeriodID: r.PeriodID,
			Average: r.Average, Attendance: r.Attendance, Version: r.Version})
	}
	for _, it := range f.Interventions {
		e := ExportIntervention{ID: it.ID, ClassID: it.ClassID, Title: it.Title, SkillCodes: it.SkillCodes, Status: string(it.Status),
			Responsible: it.ResponsibleName, Diagnosis: []ExportDiagnosisEntry{}, Activities: append([]string{}, it.ActivityIDs...),
			CreatedAt: it.CreatedAt, ClosedAt: it.ClosedAt}
		if it.Baseline != nil {
			for _, st := range it.Baseline.Students {
				if st.StudentID == f.StudentID {
					e.Diagnosis = append(e.Diagnosis, ExportDiagnosisEntry{SkillCode: st.SkillCode, Status: string(st.Status), Percent: st.Percent})
				}
			}
		}
		out.Interventions = append(out.Interventions, e)
	}
	for _, o := range f.Observations {
		out.Observations = append(out.Observations, ExportObservation{ClassID: o.ClassID, Author: o.AuthorName, Text: o.Text,
			SkillCode: o.SkillCode, CreatedAt: o.CreatedAt, UpdatedAt: o.UpdatedAt})
	}
	sort.Slice(out.ReportCards, func(i, j int) bool {
		a, b := out.ReportCards[i], out.ReportCards[j]
		if a.PeriodID != b.PeriodID {
			return a.PeriodID < b.PeriodID
		}
		return a.Subject < b.Subject
	})
	return out
}

// ExportWriting é uma produção textual do Letramento (SPEC-023): as versões do
// texto e os feedbacks que o professor publicou. A resposta original da IA e
// as fotos do manuscrito não vão no arquivo.
type ExportWriting struct {
	ActivityID string               `json:"activity_id"`
	Title      string               `json:"title"`
	Versions   []ExportWritingDraft `json:"versions"`
	Feedbacks  []ExportWritingNote  `json:"feedbacks"`
	HasPhotos  bool                 `json:"has_photos"`
	// Draft é o texto em edição e Transcription, a leitura automática das fotos.
	Draft         string `json:"draft,omitempty"`
	Transcription string `json:"transcription,omitempty"`
}

// ExportWritingDraft é uma versão do texto.
type ExportWritingDraft struct {
	Number    int       `json:"number"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

// ExportWritingNote é um feedback publicado.
type ExportWritingNote struct {
	VersionNumber int        `json:"version_number"`
	Mastery       string     `json:"mastery_level"`
	Score         float64    `json:"score"`
	Strengths     []string   `json:"strengths"`
	NextSteps     []string   `json:"next_steps"`
	Comment       string     `json:"teacher_comment,omitempty"`
	PublishedAt   *time.Time `json:"published_at"`
}

// LiteracyExporter devolve as produções do aluno para a exportação.
type LiteracyExporter interface {
	StudentWritings(ctx context.Context, tenantID, studentID string) ([]ExportWriting, error)
	StudentReadings(ctx context.Context, tenantID, studentID string) ([]ExportLiteracyReading, error)
	StudentInterventions(ctx context.Context, tenantID, studentID string) ([]ExportLiteracyIntervention, error)
}

// ExportLiteracyReading é uma leitura da Fluência Leitora. Versions são os
// resultados anteriores, substituídos por nova análise ou nova gravação.
type ExportLiteracyReading struct {
	ActivityID  string                       `json:"activity_id"`
	Title       string                       `json:"title"`
	Status      string                       `json:"status"`
	Profile     string                       `json:"reader_profile,omitempty"`
	Diagnosis   *ExportReadingDiagnosis      `json:"diagnosis,omitempty"`
	Score       *float64                     `json:"comprehension_score,omitempty"`
	Parts       []ExportReadingPart          `json:"parts"`
	Versions    []ExportLiteracyReadingState `json:"versions"`
	CreatedAt   time.Time                    `json:"created_at"`
	PublishedAt *time.Time                   `json:"published_at,omitempty"`
}

// ExportLiteracyReadingState é uma versão anterior da leitura.
type ExportLiteracyReadingState struct {
	Number     int                     `json:"number"`
	Status     string                  `json:"status"`
	Diagnosis  *ExportReadingDiagnosis `json:"diagnosis,omitempty"`
	Parts      []ExportReadingPart     `json:"parts"`
	ReplacedAt time.Time               `json:"replaced_at"`
}

// ExportReadingDiagnosis é o diagnóstico da leitura, com o que a IA escreveu.
type ExportReadingDiagnosis struct {
	Level          string   `json:"level"`
	Summary        string   `json:"summary,omitempty"`
	Strengths      []string `json:"strengths,omitempty"`
	Difficulties   []string `json:"difficulties,omitempty"`
	NextSteps      []string `json:"next_steps,omitempty"`
	StudentMessage string   `json:"student_message,omitempty"`
}

// ExportReadingPart é uma parte gravada, com a transcrição e as medidas.
type ExportReadingPart struct {
	Part       string   `json:"part"`
	HasAudio   bool     `json:"has_audio"`
	Seconds    float64  `json:"audio_seconds"`
	Transcript string   `json:"transcript,omitempty"`
	WCPM       *float64 `json:"words_per_minute,omitempty"`
	Accuracy   *float64 `json:"accuracy,omitempty"`
	Prosody    string   `json:"expressiveness,omitempty"`
}

// ExportLiteracyIntervention é uma intervenção do Letramento. As anotações do
// grupo não vão; a evidência só vai quando a intervenção é só deste aluno.
type ExportLiteracyIntervention struct {
	ID        string    `json:"id"`
	ClassID   string    `json:"class_id"`
	Skill     string    `json:"skill"`
	Goal      string    `json:"goal"`
	Activity  string    `json:"activity"`
	Evidence  string    `json:"evidence,omitempty"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}
