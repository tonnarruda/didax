// Package fluency contém as regras de tarefas de fluência de leitura.
package fluency

import (
	"strings"
	"time"
	"unicode"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Modality identifica o tipo de tarefa.
type Modality string

const (
	// ModalityDictation é uma lista de palavras soltas.
	ModalityDictation Modality = "dictation"
	// ModalityPassage é um texto curto para leitura.
	ModalityPassage Modality = "passage"
)

// Status identifica o estado da tarefa.
type Status string

const (
	StatusDraft     Status = "draft"
	StatusPublished Status = "published"
)

// Level é a escala ordinal de fluência (1=não fluente … 4=fluente).
type Level int

const (
	LevelNonFluent    Level = 1
	LevelLittleFluent Level = 2
	LevelDeveloping   Level = 3
	LevelFluent       Level = 4
)

// LevelLabel devolve o rótulo pedagógico do nível.
func LevelLabel(l Level) string {
	switch l {
	case LevelNonFluent:
		return "Não fluente"
	case LevelLittleFluent:
		return "Pouco fluente"
	case LevelDeveloping:
		return "Em desenvolvimento"
	case LevelFluent:
		return "Fluente"
	default:
		return "Indefinido"
	}
}

// Valid verifica se o nível está na escala.
func (l Level) Valid() bool {
	return l >= LevelNonFluent && l <= LevelFluent
}

// Task é uma tarefa de fluência criada pelo professor.
type Task struct {
	ID, TenantID, OwnerID string
	Title, Subject, Grade string
	ClassIDs              []string
	Modality              Modality
	// Words é usado em ditado; Passage em texto.
	Words                []string
	Passage              string
	Status               Status
	MaxSeconds           int
	CreatedAt, UpdatedAt time.Time
}

// Input contém os dados para criar/editar uma tarefa.
type Input struct {
	Title, Subject, Grade string
	ClassIDs              []string
	Modality              Modality
	Words                 []string
	Passage               string
	MaxSeconds            int
}

// New cria uma tarefa validada em rascunho.
func New(id, tenantID, ownerID string, in Input, now time.Time) (*Task, error) {
	in = normalizeInput(in)
	if err := validateInput(in); err != nil {
		return nil, err
	}
	maxSec := in.MaxSeconds
	if maxSec <= 0 {
		maxSec = 90
	}
	return &Task{
		ID: id, TenantID: tenantID, OwnerID: ownerID,
		Title: in.Title, Subject: in.Subject, Grade: in.Grade,
		ClassIDs: in.ClassIDs, Modality: in.Modality,
		Words: in.Words, Passage: in.Passage,
		Status: StatusDraft, MaxSeconds: maxSec,
		CreatedAt: now, UpdatedAt: now,
	}, nil
}

// Publish publica a tarefa.
func (t *Task) Publish(now time.Time) error {
	if t.Status != StatusDraft {
		return lessonplan.Conflict("apenas rascunhos podem ser publicados")
	}
	if err := validateInput(Input{
		Title: t.Title, Subject: t.Subject, Grade: t.Grade,
		ClassIDs: t.ClassIDs, Modality: t.Modality, Words: t.Words, Passage: t.Passage,
		MaxSeconds: t.MaxSeconds,
	}); err != nil {
		return err
	}
	t.Status, t.UpdatedAt = StatusPublished, now
	return nil
}

// ReferenceText devolve o texto de referência para STT/score.
func (t *Task) ReferenceText() string {
	if t.Modality == ModalityDictation {
		return strings.Join(t.Words, " ")
	}
	return t.Passage
}

func normalizeInput(in Input) Input {
	in.Title = strings.TrimSpace(in.Title)
	in.Subject = strings.TrimSpace(in.Subject)
	in.Grade = strings.TrimSpace(in.Grade)
	in.Passage = strings.TrimSpace(in.Passage)
	in.Modality = Modality(strings.TrimSpace(string(in.Modality)))
	clean := make([]string, 0, len(in.Words))
	for _, w := range in.Words {
		w = strings.TrimSpace(w)
		if w != "" {
			clean = append(clean, w)
		}
	}
	in.Words = clean
	ids := make([]string, 0, len(in.ClassIDs))
	for _, id := range in.ClassIDs {
		id = strings.TrimSpace(id)
		if id != "" {
			ids = append(ids, id)
		}
	}
	in.ClassIDs = ids
	return in
}

func validateInput(in Input) error {
	var fields []lessonplan.FieldError
	if in.Title == "" {
		fields = append(fields, lessonplan.FieldError{Field: "title", Reason: "required"})
	}
	if in.Modality != ModalityDictation && in.Modality != ModalityPassage {
		fields = append(fields, lessonplan.FieldError{Field: "modality", Reason: "invalid"})
	}
	if in.Modality == ModalityDictation && len(in.Words) < 3 {
		fields = append(fields, lessonplan.FieldError{Field: "words", Reason: "min_3"})
	}
	if in.Modality == ModalityPassage {
		words := strings.Fields(in.Passage)
		if len(words) < 10 {
			fields = append(fields, lessonplan.FieldError{Field: "passage", Reason: "min_10_words"})
		}
	}
	if len(fields) > 0 {
		return lessonplan.Invalid("tarefa de fluência inválida", fields...)
	}
	return nil
}

// AttemptStatus identifica o estado da tentativa do aluno.
type AttemptStatus string

const (
	AttemptPending AttemptStatus = "pending"
	AttemptScored  AttemptStatus = "scored"
)

// Attempt é o envio do aluno (áudio + laudo).
type Attempt struct {
	ID, TenantID, TaskID, ClassID string
	StudentID, StudentName        string
	OwnerID                       string // professor dono da tarefa
	AudioKey                      string
	Transcript                    string
	Level                         Level
	LevelLabel                    string
	Score                         *float64
	Accuracy                      float64
	Feedback                      string
	Errors                        []string
	Status                        AttemptStatus
	CreatedAt, UpdatedAt          time.Time
}

// ScoreResult é o laudo da IA/rubrica.
type ScoreResult struct {
	Level    Level
	Score    float64
	Accuracy float64
	Feedback string
	Errors   []string
}

// ApplyScore registra o laudo na tentativa.
func (a *Attempt) ApplyScore(r ScoreResult, now time.Time) error {
	if !r.Level.Valid() {
		return lessonplan.Invalid("nível inválido", lessonplan.FieldError{Field: "level", Reason: "invalid"})
	}
	if r.Score < 0 || r.Score > 10 {
		return lessonplan.Invalid("nota inválida", lessonplan.FieldError{Field: "score", Reason: "between_0_and_10"})
	}
	score := r.Score
	a.Level = r.Level
	a.LevelLabel = LevelLabel(r.Level)
	a.Score = &score
	a.Accuracy = r.Accuracy
	a.Feedback = strings.TrimSpace(r.Feedback)
	a.Errors = append([]string(nil), r.Errors...)
	a.Status = AttemptScored
	a.UpdatedAt = now
	return nil
}

// ScoreFromAccuracy mapeia precisão lexical (0–1) para nível e nota 0–10.
func ScoreFromAccuracy(accuracy float64, modality Modality) ScoreResult {
	if accuracy < 0 {
		accuracy = 0
	}
	if accuracy > 1 {
		accuracy = 1
	}
	var level Level
	var score float64
	switch {
	case accuracy < 0.40:
		level, score = LevelNonFluent, accuracy*10 // 0–3.9
		if score > 3.9 {
			score = 3.9
		}
	case accuracy < 0.60:
		level = LevelLittleFluent
		score = 4 + (accuracy-0.40)/0.20*1.9 // 4–5.9
	case accuracy < 0.80:
		level = LevelDeveloping
		score = 6 + (accuracy-0.60)/0.20*1.9 // 6–7.9
	default:
		level = LevelFluent
		score = 8 + (accuracy-0.80)/0.20*2 // 8–10
		if score > 10 {
			score = 10
		}
	}
	score = float64(int(score*10+0.5)) / 10
	feedback := "Correção automática de fluência (" + LevelLabel(level) + ")."
	if modality == ModalityDictation {
		feedback += " Foco em precisão no reconhecimento das palavras."
	} else {
		feedback += " Foco em precisão, ritmo e prosódia do texto."
	}
	return ScoreResult{
		Level: level, Score: score, Accuracy: accuracy, Feedback: feedback,
	}
}

// LexicalAccuracy compara referência e transcrição (tokens normalizados).
func LexicalAccuracy(reference, transcript string) (accuracy float64, missing []string) {
	ref := tokenize(reference)
	got := tokenize(transcript)
	if len(ref) == 0 {
		return 0, nil
	}
	gotSet := make(map[string]int, len(got))
	for _, w := range got {
		gotSet[w]++
	}
	matched := 0
	for _, w := range ref {
		if gotSet[w] > 0 {
			gotSet[w]--
			matched++
		} else {
			missing = append(missing, w)
		}
	}
	return float64(matched) / float64(len(ref)), missing
}

func tokenize(s string) []string {
	fields := strings.FieldsFunc(strings.ToLower(strings.TrimSpace(s)), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		if f != "" {
			out = append(out, f)
		}
	}
	return out
}
