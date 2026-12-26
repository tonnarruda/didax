package httpapi

import (
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Fluência Leitora (SPEC-023 Fase 3).

type readingTextJSON struct {
	ID          string    `json:"id"`
	Global      bool      `json:"global"`
	Title       string    `json:"title"`
	Content     string    `json:"content"`
	Author      string    `json:"author"`
	Source      string    `json:"source"`
	Genre       string    `json:"genre"`
	Grade       string    `json:"grade"`
	Difficulty  string    `json:"difficulty"`
	WordCount   int       `json:"word_count"`
	Provisional bool      `json:"provisional"`
	CreatedAt   time.Time `json:"created_at"`
}

func toReadingTextJSON(t *lit.ReadingText) readingTextJSON {
	return readingTextJSON{ID: t.ID, Global: t.Global(), Title: t.Title, Content: t.Content, Author: t.Author, Source: t.Source, Genre: string(t.Genre),
		Grade: string(t.Grade), Difficulty: t.Difficulty, WordCount: t.WordCount, Provisional: t.Provisional, CreatedAt: t.CreatedAt}
}

type readingQuestionJSON struct {
	ID      string   `json:"id"`
	Kind    string   `json:"kind"`
	Prompt  string   `json:"prompt"`
	Choices []string `json:"choices"`
	Answer  *int     `json:"answer,omitempty"`
}

type readingActivityJSON struct {
	ID          string                `json:"id"`
	AuthorID    string                `json:"author_id"`
	Kind        string                `json:"kind"`
	Text        readingTextJSON       `json:"text"`
	ClassIDs    []string              `json:"class_ids"`
	DueAt       *time.Time            `json:"due_at"`
	Words       []string              `json:"words"`
	Pseudowords []string              `json:"pseudowords"`
	Questions   []readingQuestionJSON `json:"questions"`
	Parts       []string              `json:"parts"`
	Status      string                `json:"status"`
	CreatedAt   time.Time             `json:"created_at"`
	// MyAttempt é a situação da leitura do próprio aluno (só na lista do aluno).
	MyAttempt *myReadingJSON `json:"my_attempt,omitempty"`
}

type myReadingJSON struct {
	Rerecording bool       `json:"rerecording,omitempty"`
	ID          string     `json:"id"`
	Status      string     `json:"status"`
	SubmittedAt *time.Time `json:"submitted_at"`
	PublishedAt *time.Time `json:"published_at"`
}

// toReadingActivityJSON esconde a resposta certa da múltipla escolha do aluno.
func toReadingActivityJSON(a *lit.ReadingActivity, teacher bool) readingActivityJSON {
	out := readingActivityJSON{ID: a.ID, AuthorID: a.AuthorID, Kind: string(a.Kind), Text: toReadingTextJSON(&a.Text), ClassIDs: nonNilStrings(a.ClassIDs),
		DueAt: a.DueAt, Words: nonNilStrings(a.Words), Pseudowords: nonNilStrings(a.Pseudowords), Status: string(a.Status), CreatedAt: a.CreatedAt,
		Questions: []readingQuestionJSON{}, Parts: []string{}}
	for _, q := range a.Questions {
		qj := readingQuestionJSON{ID: q.ID, Kind: q.Kind, Prompt: q.Prompt, Choices: nonNilStrings(q.Choices)}
		if teacher {
			ans := q.Answer
			qj.Answer = &ans
		}
		out.Questions = append(out.Questions, qj)
	}
	for _, p := range a.Parts() {
		out.Parts = append(out.Parts, string(p))
	}
	return out
}

type alignedJSON struct {
	Op         string `json:"op"`
	Ref        string `json:"ref,omitempty"`
	Read       string `json:"read,omitempty"`
	Low        bool   `json:"low_recognition,omitempty"`
	Hesitation bool   `json:"hesitation,omitempty"`
	Accent     bool   `json:"accent_doubt,omitempty"`
	// Start e End (s) localizam a palavra na gravação. Só para a escola, e
	// ausentes na palavra pulada.
	Start *float64 `json:"start,omitempty"`
	End   *float64 `json:"end,omitempty"`
}

type readingConfidenceJSON struct {
	Score       int    `json:"score"`
	Level       string `json:"level"`
	ReviewBelow int    `json:"review_below"`
}

// readingAnalysisJSON só vai para a escola, nunca para o aluno.
type readingAnalysisJSON struct {
	Model      string    `json:"model"`
	Version    string    `json:"version"`
	Transcript string    `json:"transcript"`
	At         time.Time `json:"at"`
}

type readingPartJSON struct {
	Part            string                 `json:"part"`
	AudioSeconds    float64                `json:"audio_seconds"`
	Recorded        bool                   `json:"recorded"`
	Measured        bool                   `json:"measured"`
	Adjusted        bool                   `json:"adjusted,omitempty"`
	Correct         *int                   `json:"correct_words,omitempty"`
	Omissions       *int                   `json:"omissions,omitempty"`
	Substitutions   *int                   `json:"substitutions,omitempty"`
	Insertions      *int                   `json:"insertions,omitempty"`
	Unrecognized    *int                   `json:"unrecognized,omitempty"`
	WCPM            *float64               `json:"words_per_minute,omitempty"`
	Accuracy        *float64               `json:"accuracy,omitempty"`
	Duration        *float64               `json:"duration_seconds,omitempty"`
	Prosody         string                 `json:"prosody_label,omitempty"`
	ProsodyAdjusted bool                   `json:"prosody_adjusted,omitempty"`
	WordsReviewed   bool                   `json:"words_reviewed,omitempty"`
	ProsodyScore    *float64               `json:"prosody_score,omitempty"`
	ReviewReasons   []string               `json:"review_reasons,omitempty"`
	Alignment       []alignedJSON          `json:"alignment,omitempty"`
	AccentDoubts    *int                   `json:"accent_doubts,omitempty"`
	Repetitions     *int                   `json:"repetitions,omitempty"`
	SelfCorrections *int                   `json:"self_corrections,omitempty"`
	Hesitations     *int                   `json:"hesitations,omitempty"`
	Confidence      *readingConfidenceJSON `json:"confidence,omitempty"`
	Analysis        *readingAnalysisJSON   `json:"analysis,omitempty"`
}

// readingVersionJSON resume uma versão anterior; o conteúdo vem da rota dela.
type readingVersionJSON struct {
	Number   int       `json:"number"`
	At       time.Time `json:"at"`
	Cause    string    `json:"cause"`
	Reason   string    `json:"reason,omitempty"`
	Status   string    `json:"status"`
	Model    string    `json:"model,omitempty"`
	WCPM     *float64  `json:"words_per_minute,omitempty"`
	Accuracy *float64  `json:"accuracy,omitempty"`
}

func toReadingVersionsJSON(vs []lit.ReadingVersion) []readingVersionJSON {
	var out []readingVersionJSON
	for _, v := range vs {
		j := readingVersionJSON{Number: v.Number, At: v.At, Cause: string(v.Cause), Reason: v.Reason, Status: string(v.Status)}
		for _, p := range v.Parts {
			if p.Part == lit.PartText && p.Metrics != nil {
				w, acc := p.Metrics.WCPM, p.Metrics.Accuracy
				j.WCPM, j.Accuracy = &w, &acc
				if p.Analysis != nil {
					j.Model = p.Analysis.Model
				}
			}
		}
		out = append(out, j)
	}
	return out
}

type readingAttemptJSON struct {
	ID                  string               `json:"id"`
	ActivityID          string               `json:"activity_id"`
	StudentID           string               `json:"student_id"`
	StudentName         string               `json:"student_name"`
	ClassID             string               `json:"class_id"`
	Grade               string               `json:"grade"`
	Status              string               `json:"status"`
	Parts               []readingPartJSON    `json:"parts"`
	Answers             []map[string]any     `json:"answers"`
	Comprehension       *float64             `json:"comprehension_score,omitempty"`
	Profile             string               `json:"profile,omitempty"`
	ProfileLabel        string               `json:"profile_label,omitempty"`
	ProfileSuggested    string               `json:"profile_suggested,omitempty"`
	ProfileNeedsConfirm bool                 `json:"profile_needs_confirm,omitempty"`
	ProfileScale        string               `json:"profile_scale,omitempty"`
	Suggested           *recommendationJSON  `json:"suggested_intervention,omitempty"`
	NeedsReview         bool                 `json:"needs_review,omitempty"`
	Revision            int                  `json:"revision"`
	Adjustments         []map[string]any     `json:"adjustments,omitempty"`
	Versions            []readingVersionJSON `json:"versions,omitempty"`
	Reanalyzing         bool                 `json:"reanalyzing,omitempty"`
	Rerecording         bool                 `json:"rerecording,omitempty"` // também para o aluno
	SubmittedAt         *time.Time           `json:"submitted_at"`
	PublishedAt         *time.Time           `json:"published_at"`
}

// toReadingAttemptJSON: o aluno só vê indicadores e perfil depois da publicação.
func toReadingAttemptJSON(t *lit.ReadingAttempt, a *lit.ReadingActivity, teacher bool) readingAttemptJSON {
	show := teacher || t.Status == lit.ReadingPublished
	out := readingAttemptJSON{ID: t.ID, ActivityID: t.ActivityID, StudentID: t.StudentID, StudentName: t.StudentName, ClassID: t.ClassID, Grade: string(t.Grade),
		Status: string(t.Status), SubmittedAt: t.SubmittedAt, PublishedAt: t.PublishedAt, Rerecording: t.Rerecording(), Parts: []readingPartJSON{}, Answers: []map[string]any{}}
	for _, p := range a.Parts() {
		pj := readingPartJSON{Part: string(p)}
		if r, ok := t.PartResult(p); ok {
			pj.Recorded, pj.AudioSeconds, pj.Adjusted = true, r.AudioSeconds, r.Adjusted
			if m := r.Metrics; m != nil {
				pj.Measured = true
				if show {
					c, o, s, i, u, w, acc, d, ps := m.Correct, m.Omissions, m.Substitutions, m.Insertions, m.Unrecognized, m.WCPM, m.Accuracy, m.DurationSeconds, m.Prosody.Score
					pj.Correct, pj.Omissions, pj.Substitutions, pj.Insertions, pj.Unrecognized = &c, &o, &s, &i, &u
					pj.WCPM, pj.Accuracy, pj.Duration, pj.Prosody, pj.ProsodyScore = &w, &acc, &d, m.Prosody.Label, &ps
					pj.ProsodyAdjusted = m.Prosody.Adjusted
					words := r.Alignment(a)
					if teacher && p == lit.PartText {
						lit.MarkHesitations(words)
					}
					for _, al := range words {
						aj := alignedJSON{Op: string(al.Op), Ref: al.Ref, Read: al.Read, Low: al.LowRec, Accent: teacher && al.Accent, Hesitation: al.Hesitation}
						if teacher && al.End > al.Start {
							start, end := al.Start, al.End
							aj.Start, aj.End = &start, &end
						}
						pj.Alignment = append(pj.Alignment, aj)
					}
					if teacher {
						if tx, ok := t.PartResult(lit.PartText); ok && tx.Metrics != nil {
							if rec, ok := lit.SuggestFromReading(*tx.Metrics, a.Text.Title); ok {
								j := recommendationJSON(rec)
								out.Suggested = &j
							}
						}
						pj.ReviewReasons = m.ReviewReasons
						pj.WordsReviewed = len(r.Reviewed) > 0
						ad := m.AccentDoubts
						pj.AccentDoubts = &ad
						if c := m.Confidence; c != nil {
							rp, sc := m.Repetitions, m.SelfCorrections
							pj.Repetitions, pj.SelfCorrections = &rp, &sc
							if p == lit.PartText {
								h := m.Prosody.LongMidPauses
								pj.Hesitations = &h
							}
							pj.Confidence = &readingConfidenceJSON{Score: c.Score, Level: string(c.Level), ReviewBelow: c.ReviewBelow}
						}
						if an := r.Analysis; an != nil {
							pj.Analysis = &readingAnalysisJSON{Model: an.Model, Version: an.Version, Transcript: an.Transcript, At: an.At}
						}
					}
				}
			}
		}
		out.Parts = append(out.Parts, pj)
	}
	for _, an := range t.Answers {
		m := map[string]any{"question_id": an.QuestionID, "text": an.Text}
		if an.Choice != nil {
			m["choice"] = *an.Choice
		}
		if show && an.Correct != nil {
			m["correct"] = *an.Correct
		}
		out.Answers = append(out.Answers, m)
	}
	if show {
		out.Comprehension = t.ComprehensionScore()
		out.Profile, out.ProfileLabel, out.ProfileScale = string(t.Profile), lit.ProfileLabels[t.Profile], t.ProfileScale
	}
	if teacher {
		out.ProfileSuggested, out.ProfileNeedsConfirm, out.NeedsReview = string(t.ProfileSuggested), t.ProfileNeedsConfirm, t.NeedsReview
		out.Revision = t.Revision()
		out.Versions, out.Reanalyzing = toReadingVersionsJSON(t.Versions), t.Reanalyzing()
		for _, ad := range t.Adjustments {
			out.Adjustments = append(out.Adjustments, map[string]any{"at": ad.At, "by": ad.By, "field": ad.Field, "before": ad.Before, "after": ad.After, "reason": ad.Reason})
		}
	}
	return out
}

func (s *Server) listReadingTexts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	list, err := s.literacy.ListReadingTexts(r.Context(), actorFrom(r.Context()), ports.ReadingTextFilter{Grade: lit.Grade(q.Get("grade")), Query: q.Get("q")})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]readingTextJSON, 0, len(list))
	for _, t := range list {
		items = append(items, toReadingTextJSON(t))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) createReadingText(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title, Content, Author, Source, Difficulty, Genre, Grade string
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	t, err := s.literacy.CreateReadingText(r.Context(), actorFrom(r.Context()), lit.ReadingTextInput{Title: req.Title, Content: req.Content,
		Author: req.Author, Source: req.Source, Difficulty: req.Difficulty, Genre: lit.Genre(req.Genre), Grade: lit.Grade(req.Grade)})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toReadingTextJSON(t))
}

func (s *Server) createReadingActivity(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TextID      string                `json:"text_id"`
		Kind        string                `json:"kind"`
		ClassIDs    []string              `json:"class_ids"`
		DueAt       *time.Time            `json:"due_at"`
		Words       []string              `json:"words"`
		Pseudowords []string              `json:"pseudowords"`
		Questions   []readingQuestionJSON `json:"questions"`
		Publish     bool                  `json:"publish"`
		// InterventionID vincula a leitura a uma intervenção (D-23).
		InterventionID string `json:"intervention_id"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	in := lit.ReadingActivityInput{TextID: req.TextID, Kind: lit.ReadingKind(req.Kind), ClassIDs: req.ClassIDs, DueAt: req.DueAt, Words: req.Words,
		Pseudowords: req.Pseudowords, InterventionID: req.InterventionID}
	for _, q := range req.Questions {
		ans := 0
		if q.Answer != nil {
			ans = *q.Answer
		}
		in.Questions = append(in.Questions, lit.ReadingQuestion{ID: q.ID, Kind: q.Kind, Prompt: q.Prompt, Choices: q.Choices, Answer: ans})
	}
	a, err := s.literacy.CreateReadingActivity(r.Context(), actorFrom(r.Context()), in, req.Publish)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toReadingActivityJSON(a, true))
}

func (s *Server) listReadingActivities(w http.ResponseWriter, r *http.Request) {
	actor := actorFrom(r.Context())
	list, err := s.literacy.ListReadingActivities(r.Context(), actor)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	mine := map[string]*myReadingJSON{}
	if !isTeacherView(actor) {
		attempts, err := s.literacy.MyReadingAttempts(r.Context(), actor)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		for _, t := range attempts {
			mine[t.ActivityID] = &myReadingJSON{ID: t.ID, Rerecording: t.Rerecording(), Status: string(t.Status), SubmittedAt: t.SubmittedAt, PublishedAt: t.PublishedAt}
		}
	}
	items := make([]readingActivityJSON, 0, len(list))
	for _, a := range list {
		j := toReadingActivityJSON(a, isTeacherView(actor))
		j.MyAttempt = mine[a.ID]
		items = append(items, j)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) getReadingActivity(w http.ResponseWriter, r *http.Request) {
	actor := actorFrom(r.Context())
	a, err := s.literacy.GetReadingActivity(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toReadingActivityJSON(a, isTeacherView(actor)))
}

func (s *Server) listReadingAttempts(w http.ResponseWriter, r *http.Request) {
	actor := actorFrom(r.Context())
	a, err := s.literacy.GetReadingActivity(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	list, err := s.literacy.ListReadingAttempts(r.Context(), actor, a.ID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]readingAttemptJSON, 0, len(list))
	for _, t := range list {
		items = append(items, toReadingAttemptJSON(t, a, true))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) writeReadingAttempt(w http.ResponseWriter, r *http.Request, t *lit.ReadingAttempt, err error) {
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	actor := actorFrom(r.Context())
	a, err := s.literacy.GetReadingActivity(r.Context(), actor, t.ActivityID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"attempt": toReadingAttemptJSON(t, a, isTeacherView(actor)), "activity": toReadingActivityJSON(a, isTeacherView(actor))})
}

func (s *Server) openReadingAttempt(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ActivityID string `json:"activity_id"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	t, err := s.literacy.OpenReadingAttempt(r.Context(), actorFrom(r.Context()), req.ActivityID)
	s.writeReadingAttempt(w, r, t, err)
}

func (s *Server) getReadingAttempt(w http.ResponseWriter, r *http.Request) {
	t, _, err := s.literacy.GetReadingAttempt(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	s.writeReadingAttempt(w, r, t, err)
}

func (s *Server) uploadReadingAudio(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 13<<20)
	if err := r.ParseMultipartForm(13 << 20); err != nil {
		s.writeError(w, r, lessonplan.Invalid("gravação inválida ou grande demais", lessonplan.FieldError{Field: "audio", Reason: "invalid"}))
		return
	}
	f, h, err := r.FormFile("audio")
	if err != nil {
		s.writeError(w, r, lessonplan.Invalid("envie a gravação", lessonplan.FieldError{Field: "audio", Reason: "required"}))
		return
	}
	data, err := io.ReadAll(f)
	_ = f.Close()
	if err != nil {
		s.writeError(w, r, lessonplan.Invalid("gravação ilegível", lessonplan.FieldError{Field: "audio", Reason: "invalid"}))
		return
	}
	seconds, _ := strconv.ParseFloat(r.FormValue("duration"), 64)
	t, err := s.literacy.RecordReadingPart(r.Context(), actorFrom(r.Context()), r.PathValue("id"), lit.ReadingPart(r.FormValue("part")), data, h.Header.Get("Content-Type"), seconds)
	s.writeReadingAttempt(w, r, t, err)
}

func (s *Server) answerReading(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Answers []struct {
			QuestionID string `json:"question_id"`
			Choice     *int   `json:"choice"`
			Text       string `json:"text"`
		} `json:"answers"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	var answers []lit.ReadingAnswer
	for _, a := range req.Answers {
		answers = append(answers, lit.ReadingAnswer{QuestionID: a.QuestionID, Choice: a.Choice, Text: a.Text})
	}
	t, err := s.literacy.AnswerReading(r.Context(), actorFrom(r.Context()), r.PathValue("id"), answers)
	s.writeReadingAttempt(w, r, t, err)
}

func (s *Server) submitReading(w http.ResponseWriter, r *http.Request) {
	t, err := s.literacy.SubmitReading(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	s.writeReadingAttempt(w, r, t, err)
}

func (s *Server) adjustReading(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Part          string `json:"part"`
		Correct       int    `json:"correct_words"`
		Omissions     int    `json:"omissions"`
		Substitutions int    `json:"substitutions"`
		Insertions    int    `json:"insertions"`
		Reason        string `json:"reason"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	t, err := s.literacy.AdjustReadingCounts(r.Context(), actorFrom(r.Context()), r.PathValue("id"), lit.ReadingPart(req.Part),
		lit.CountsEdit{Correct: req.Correct, Omissions: req.Omissions, Substitutions: req.Substitutions, Insertions: req.Insertions}, req.Reason)
	s.writeReadingAttempt(w, r, t, err)
}

func (s *Server) confirmReadingProfile(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Profile string `json:"profile"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	t, err := s.literacy.ConfirmReadingProfile(r.Context(), actorFrom(r.Context()), r.PathValue("id"), lit.ReaderProfile(req.Profile))
	s.writeReadingAttempt(w, r, t, err)
}

func (s *Server) reviewReadingWords(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Part     string `json:"part"`
		Revision int    `json:"revision"`
		Reason   string `json:"reason"`
		Words    []struct {
			Index int    `json:"index"`
			Op    string `json:"op"`
			Read  string `json:"read"`
		} `json:"words"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	edits := make([]lit.WordEdit, 0, len(req.Words))
	for _, e := range req.Words {
		edits = append(edits, lit.WordEdit{Index: e.Index, Op: lit.AlignOp(e.Op), Read: e.Read})
	}
	t, err := s.literacy.ReviewReadingWords(r.Context(), actorFrom(r.Context()), r.PathValue("id"), lit.ReadingPart(req.Part), edits, req.Revision, req.Reason)
	s.writeReadingAttempt(w, r, t, err)
}

func (s *Server) adjustReadingProsody(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Label  string `json:"prosody_label"`
		Reason string `json:"reason"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	t, err := s.literacy.AdjustReadingProsody(r.Context(), actorFrom(r.Context()), r.PathValue("id"), req.Label, req.Reason)
	s.writeReadingAttempt(w, r, t, err)
}

func (s *Server) rejectReading(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Reason string `json:"reason"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	t, err := s.literacy.RejectReading(r.Context(), actorFrom(r.Context()), r.PathValue("id"), req.Reason)
	s.writeReadingAttempt(w, r, t, err)
}

func (s *Server) reopenReading(w http.ResponseWriter, r *http.Request) {
	t, err := s.literacy.ReopenReading(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	s.writeReadingAttempt(w, r, t, err)
}

func (s *Server) reanalyzeReading(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Reason string `json:"reason"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	t, err := s.literacy.ReanalyzeReading(r.Context(), actorFrom(r.Context()), r.PathValue("id"), req.Reason)
	s.writeReadingAttempt(w, r, t, err)
}

func (s *Server) requestReadingRecording(w http.ResponseWriter, r *http.Request) {
	t, err := s.literacy.RequestReadingRecording(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	s.writeReadingAttempt(w, r, t, err)
}

func (s *Server) readingVersion(w http.ResponseWriter, r *http.Request) {
	n, _ := strconv.Atoi(r.PathValue("number")) // inválido vira 0: versão não encontrada
	t, err := s.literacy.ReadingAtVersion(r.Context(), actorFrom(r.Context()), r.PathValue("id"), n)
	s.writeReadingAttempt(w, r, t, err)
}

func (s *Server) publishReading(w http.ResponseWriter, r *http.Request) {
	t, err := s.literacy.PublishReading(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	s.writeReadingAttempt(w, r, t, err)
}

func (s *Server) readingAudio(w http.ResponseWriter, r *http.Request) {
	version := 0
	if q := r.URL.Query().Get("version"); q != "" {
		n, err := strconv.Atoi(q)
		if err != nil || n < 1 {
			s.writeError(w, r, lessonplan.NotFound("versão não encontrada"))
			return
		}
		version = n
	}
	data, ct, err := s.literacy.ReadingAudio(r.Context(), actorFrom(r.Context()), r.PathValue("id"), lit.ReadingPart(r.PathValue("part")), version)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-store")
	_, _ = w.Write(data)
}

func (s *Server) studentReadingHistory(w http.ResponseWriter, r *http.Request) {
	actor := actorFrom(r.Context())
	id := r.PathValue("id")
	if id == "me" {
		id = actor.UserID
	}
	list, err := s.literacy.StudentReadingHistory(r.Context(), actor, id)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := []map[string]any{}
	for _, t := range list {
		a, err := s.literacy.GetReadingActivity(r.Context(), actor, t.ActivityID)
		if err != nil {
			continue
		}
		items = append(items, map[string]any{"attempt": toReadingAttemptJSON(t, a, isTeacherView(actor)), "title": a.Text.Title, "kind": string(a.Kind)})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}
