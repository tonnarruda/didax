package mongo

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Fluência Leitora (SPEC-023 Fase 3). Os textos DIDAX são globais
// (tenant_id = "didax"), como as rubricas.

type readingTextDoc struct {
	ID          string     `bson:"_id"`
	TenantID    string     `bson:"tenant_id"`
	Title       string     `bson:"title"`
	Content     string     `bson:"content"`
	Author      string     `bson:"author"`
	Source      string     `bson:"source"`
	Genre       string     `bson:"genre"`
	Grade       string     `bson:"grade"`
	Difficulty  string     `bson:"difficulty"`
	SkillCodes  []string   `bson:"skill_codes"`
	WordCount   int        `bson:"word_count"`
	Provisional bool       `bson:"provisional,omitempty"`
	CreatedBy   string     `bson:"created_by"`
	CreatedAt   time.Time  `bson:"created_at"`
	ArchivedAt  *time.Time `bson:"archived_at,omitempty"`
}

func toReadingTextDoc(t *literacy.ReadingText) readingTextDoc {
	return readingTextDoc{ID: t.ID, TenantID: storedTenant(t.TenantID), Title: t.Title, Content: t.Content, Author: t.Author, Source: t.Source,
		Genre: string(t.Genre), Grade: string(t.Grade), Difficulty: t.Difficulty, SkillCodes: nonNil(t.SkillCodes), WordCount: t.WordCount,
		Provisional: t.Provisional, CreatedBy: t.CreatedBy, CreatedAt: t.CreatedAt, ArchivedAt: t.ArchivedAt}
}

func fromReadingTextDoc(d readingTextDoc) *literacy.ReadingText {
	return &literacy.ReadingText{ID: d.ID, TenantID: domainTenant(d.TenantID), Title: d.Title, Content: d.Content, Author: d.Author, Source: d.Source,
		Genre: literacy.Genre(d.Genre), Grade: literacy.Grade(d.Grade), Difficulty: d.Difficulty, SkillCodes: d.SkillCodes, WordCount: d.WordCount,
		Provisional: d.Provisional, CreatedBy: d.CreatedBy, CreatedAt: d.CreatedAt.UTC(), ArchivedAt: d.ArchivedAt}
}

func (r *Repo) InsertReadingText(ctx context.Context, t *literacy.ReadingText) error {
	if _, err := r.lit.rtexts.InsertOne(ctx, toReadingTextDoc(t)); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return lessonplan.Conflict("texto já existe")
		}
		return lessonplan.Internal("falha ao gravar texto", err)
	}
	return nil
}

func (r *Repo) FindReadingText(ctx context.Context, tenantID, id string) (*literacy.ReadingText, error) {
	var d readingTextDoc
	err := r.lit.rtexts.FindOne(ctx, bson.M{"_id": id, "tenant_id": visibleTenants(tenantID)}).Decode(&d)
	if err == mongo.ErrNoDocuments {
		return nil, lessonplan.NotFound("texto não encontrado")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar texto", err)
	}
	return fromReadingTextDoc(d), nil
}

func (r *Repo) ListReadingTexts(ctx context.Context, tenantID string, f ports.ReadingTextFilter) ([]*literacy.ReadingText, error) {
	filter := bson.M{"tenant_id": visibleTenants(tenantID), "archived_at": bson.M{"$exists": f.Archived}}
	if f.Grade != "" {
		filter["grade"] = string(f.Grade)
	}
	cur, err := r.lit.rtexts.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "grade", Value: 1}, {Key: "title", Value: 1}}).SetLimit(500))
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar textos", err)
	}
	var docs []readingTextDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, lessonplan.Internal("falha ao ler textos", err)
	}
	out := make([]*literacy.ReadingText, 0, len(docs))
	for _, d := range docs {
		t := fromReadingTextDoc(d)
		tp := literacy.Topic{Theme: t.Title, Context: t.Content}
		if tp.Matches(f.Query) {
			out = append(out, t)
		}
	}
	return out, nil
}

func (r *Repo) UpdateReadingText(ctx context.Context, t *literacy.ReadingText) error {
	if t.Global() {
		return lessonplan.Forbidden("os textos do DIDAX não podem ser alterados")
	}
	res, err := r.lit.rtexts.ReplaceOne(ctx, bson.M{"_id": t.ID, "tenant_id": t.TenantID}, toReadingTextDoc(t))
	if err != nil {
		return lessonplan.Internal("falha ao gravar texto", err)
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("texto não encontrado")
	}
	return nil
}

func (r *Repo) UsedReadingTexts(ctx context.Context, tenantID string) (map[string]bool, error) {
	ids, err := r.lit.ractivities.Distinct(ctx, "text_id", bson.M{"tenant_id": tenantID})
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar textos usados", err)
	}
	out := map[string]bool{}
	for _, id := range ids {
		if s, ok := id.(string); ok {
			out[s] = true
		}
	}
	return out, nil
}

func (r *Repo) SeedReadingTexts(ctx context.Context, ts []*literacy.ReadingText) error {
	for _, t := range ts {
		d := toReadingTextDoc(t)
		if _, err := r.lit.rtexts.UpdateOne(ctx, bson.M{"_id": d.ID, "tenant_id": globalTenant}, bson.M{"$setOnInsert": d},
			options.Update().SetUpsert(true)); err != nil && !mongo.IsDuplicateKeyError(err) {
			return lessonplan.Internal("falha ao semear textos", err)
		}
	}
	return nil
}

type readingQuestionDoc struct {
	ID      string   `bson:"id"`
	Kind    string   `bson:"kind"`
	Prompt  string   `bson:"prompt"`
	Choices []string `bson:"choices"`
	Answer  int      `bson:"answer"`
}

type readingActivityDoc struct {
	ID          string               `bson:"_id"`
	TenantID    string               `bson:"tenant_id"`
	AuthorID    string               `bson:"author_id"`
	TextID      string               `bson:"text_id"`
	Kind        string               `bson:"kind"`
	ClassIDs    []string             `bson:"class_ids"`
	DueAt       *time.Time           `bson:"due_at,omitempty"`
	Words       []string             `bson:"words"`
	Pseudowords []string             `bson:"pseudowords"`
	Questions   []readingQuestionDoc `bson:"questions"`
	Text        readingTextDoc       `bson:"text_snapshot"`
	Status      string               `bson:"status"`
	CreatedAt   time.Time            `bson:"created_at"`
	UpdatedAt   time.Time            `bson:"updated_at"`
	PublishedAt *time.Time           `bson:"published_at,omitempty"`
}

func toReadingActivityDoc(a *literacy.ReadingActivity) readingActivityDoc {
	d := readingActivityDoc{ID: a.ID, TenantID: a.TenantID, AuthorID: a.AuthorID, TextID: a.TextID, Kind: string(a.Kind), ClassIDs: nonNil(a.ClassIDs),
		DueAt: a.DueAt, Words: nonNil(a.Words), Pseudowords: nonNil(a.Pseudowords), Text: toReadingTextDoc(&a.Text), Status: string(a.Status),
		CreatedAt: a.CreatedAt, UpdatedAt: a.UpdatedAt, PublishedAt: a.PublishedAt, Questions: []readingQuestionDoc{}}
	for _, q := range a.Questions {
		d.Questions = append(d.Questions, readingQuestionDoc{ID: q.ID, Kind: q.Kind, Prompt: q.Prompt, Choices: nonNil(q.Choices), Answer: q.Answer})
	}
	return d
}

func fromReadingActivityDoc(d readingActivityDoc) *literacy.ReadingActivity {
	a := &literacy.ReadingActivity{ID: d.ID, TenantID: d.TenantID, AuthorID: d.AuthorID, Text: *fromReadingTextDoc(d.Text),
		Status: literacy.ActivityStatus(d.Status), CreatedAt: d.CreatedAt.UTC(), UpdatedAt: d.UpdatedAt.UTC(), PublishedAt: utcPtr(d.PublishedAt)}
	a.Text.TenantID = domainTenant(d.Text.TenantID)
	a.ReadingActivityInput = literacy.ReadingActivityInput{TextID: d.TextID, Kind: literacy.ReadingKind(d.Kind), ClassIDs: d.ClassIDs,
		DueAt: utcPtr(d.DueAt), Words: d.Words, Pseudowords: d.Pseudowords}
	for _, q := range d.Questions {
		a.Questions = append(a.Questions, literacy.ReadingQuestion{ID: q.ID, Kind: q.Kind, Prompt: q.Prompt, Choices: q.Choices, Answer: q.Answer})
	}
	return a
}

func (r *Repo) InsertReadingActivity(ctx context.Context, a *literacy.ReadingActivity) error {
	if _, err := r.lit.ractivities.InsertOne(ctx, toReadingActivityDoc(a)); err != nil {
		return lessonplan.Internal("falha ao gravar avaliação de leitura", err)
	}
	return nil
}

func (r *Repo) UpdateReadingActivity(ctx context.Context, a *literacy.ReadingActivity) error {
	res, err := r.lit.ractivities.ReplaceOne(ctx, bson.M{"_id": a.ID, "tenant_id": a.TenantID}, toReadingActivityDoc(a))
	if err != nil {
		return lessonplan.Internal("falha ao gravar avaliação de leitura", err)
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("avaliação não encontrada")
	}
	return nil
}

func (r *Repo) FindReadingActivity(ctx context.Context, tenantID, id string) (*literacy.ReadingActivity, error) {
	var d readingActivityDoc
	err := r.lit.ractivities.FindOne(ctx, bson.M{"_id": id, "tenant_id": tenantID}).Decode(&d)
	if err == mongo.ErrNoDocuments {
		return nil, lessonplan.NotFound("avaliação não encontrada")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar avaliação de leitura", err)
	}
	return fromReadingActivityDoc(d), nil
}

func (r *Repo) ListReadingActivities(ctx context.Context, tenantID string, f ports.ActivityFilter) ([]*literacy.ReadingActivity, error) {
	filter := bson.M{"tenant_id": tenantID}
	if f.AuthorID != "" {
		filter["author_id"] = f.AuthorID
	}
	if f.Status != "" {
		filter["status"] = string(f.Status)
	}
	if len(f.AnyClassIDs) > 0 {
		filter["class_ids"] = bson.M{"$in": f.AnyClassIDs}
	}
	cur, err := r.lit.ractivities.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}}).SetLimit(500))
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar avaliações de leitura", err)
	}
	var docs []readingActivityDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, lessonplan.Internal("falha ao ler avaliações de leitura", err)
	}
	out := make([]*literacy.ReadingActivity, 0, len(docs))
	for _, d := range docs {
		out = append(out, fromReadingActivityDoc(d))
	}
	return out, nil
}

type recognizedWordDoc struct {
	Text       string  `bson:"text"`
	Start      float64 `bson:"start"`
	End        float64 `bson:"end"`
	Confidence float64 `bson:"confidence"`
}

type prosodyDoc struct {
	Score             float64 `bson:"score"`
	Label             string  `bson:"label"`
	PunctuationPauses float64 `bson:"punctuation_pauses"`
	LongMidPauses     int     `bson:"long_mid_pauses"`
	Adjusted          bool    `bson:"adjusted,omitempty"`
}

type readingConfidenceDoc struct {
	Score       int     `bson:"score"`
	Level       string  `bson:"level"`
	Recognition float64 `bson:"recognition"`
	Match       float64 `bson:"match"`
	Clarity     float64 `bson:"clarity"`
	ReviewBelow int     `bson:"review_below"`
	HighFrom    int     `bson:"high_from"`
}

func toReadingConfidenceDoc(c *literacy.ReadingConfidence) *readingConfidenceDoc {
	if c == nil {
		return nil
	}
	return &readingConfidenceDoc{Score: c.Score, Level: string(c.Level), Recognition: c.Recognition, Match: c.Match, Clarity: c.Clarity,
		ReviewBelow: c.ReviewBelow, HighFrom: c.HighFrom}
}

func fromReadingConfidenceDoc(d *readingConfidenceDoc) *literacy.ReadingConfidence {
	if d == nil {
		return nil
	}
	return &literacy.ReadingConfidence{Score: d.Score, Level: literacy.ConfidenceLevel(d.Level), Recognition: d.Recognition, Match: d.Match,
		Clarity: d.Clarity, ReviewBelow: d.ReviewBelow, HighFrom: d.HighFrom}
}

type readingMetricsDoc struct {
	Repetitions     int                   `bson:"repetitions,omitempty"`
	SelfCorrections int                   `bson:"self_corrections,omitempty"`
	Confidence      *readingConfidenceDoc `bson:"confidence,omitempty"`
	TotalWords      int                   `bson:"total_words"`
	Correct         int                   `bson:"correct_words"`
	Omissions       int                   `bson:"omissions"`
	Substitutions   int                   `bson:"substitutions"`
	Insertions      int                   `bson:"insertions"`
	Unrecognized    int                   `bson:"unrecognized"`
	AccentDoubts    int                   `bson:"accent_doubts,omitempty"`
	DurationSeconds float64               `bson:"duration_seconds"`
	WCPM            float64               `bson:"words_per_minute"`
	Accuracy        float64               `bson:"accuracy"`
	Prosody         prosodyDoc            `bson:"prosody_result"`
	NeedsReview     bool                  `bson:"needs_review"`
	ReviewReasons   []string              `bson:"review_reasons"`
}

type readingAnalysisDoc struct {
	Model      string    `bson:"model"`
	Version    string    `bson:"version"`
	Transcript string    `bson:"transcript"`
	At         time.Time `bson:"at"`
}

// reviewedWordDoc é uma posição do alinhamento corrigido pelo professor.
type reviewedWordDoc struct {
	Op         string  `bson:"op"`
	Ref        string  `bson:"ref,omitempty"`
	Read       string  `bson:"read,omitempty"`
	Start      float64 `bson:"start"`
	End        float64 `bson:"end"`
	Confidence float64 `bson:"confidence"`
	LowRec     bool    `bson:"low_recognition,omitempty"`
	Accent     bool    `bson:"accent_doubt,omitempty"`
}

type readingPartDoc struct {
	Reviewed     []reviewedWordDoc   `bson:"reviewed_words,omitempty"`
	Part         string              `bson:"part"`
	AudioKey     string              `bson:"audio_key"`
	AudioType    string              `bson:"audio_type"`
	AudioSeconds float64             `bson:"audio_seconds"`
	Words        []recognizedWordDoc `bson:"words"`
	Metrics      *readingMetricsDoc  `bson:"metrics,omitempty"`
	Analysis     *readingAnalysisDoc `bson:"analysis,omitempty"`
	Adjusted     bool                `bson:"adjusted,omitempty"`
}

type readingAnswerDoc struct {
	QuestionID string `bson:"question_id"`
	Choice     *int   `bson:"choice,omitempty"`
	Text       string `bson:"text,omitempty"`
	Correct    *bool  `bson:"correct,omitempty"`
}

type adjustmentDoc struct {
	At     time.Time `bson:"at"`
	By     string    `bson:"by"`
	Field  string    `bson:"field"`
	Before string    `bson:"before"`
	After  string    `bson:"after"`
	Reason string    `bson:"reason"`
}

// readingVersionDoc é um estado anterior da leitura.
type readingVersionDoc struct {
	Number              int                  `bson:"number"`
	At                  time.Time            `bson:"at"`
	By                  string               `bson:"by"`
	Cause               string               `bson:"cause"`
	Reason              string               `bson:"reason,omitempty"`
	Parts               []readingPartDoc     `bson:"parts"`
	Answers             []readingAnswerDoc   `bson:"comprehension_answers"`
	Status              string               `bson:"processing_status"`
	ProfileSuggested    string               `bson:"profile_suggested,omitempty"`
	Profile             string               `bson:"profile,omitempty"`
	ProfileNeedsConfirm bool                 `bson:"profile_needs_confirm,omitempty"`
	ProfileScale        string               `bson:"profile_scale,omitempty"`
	Diagnosis           *readingDiagnosisDoc `bson:"diagnosis,omitempty"`
	NeedsReview         bool                 `bson:"needs_review"`
	SubmittedAt         *time.Time           `bson:"submitted_at,omitempty"`
	PublishedAt         *time.Time           `bson:"published_at,omitempty"`
}

type readingAttemptDoc struct {
	Checks              []sampleCheckDoc     `bson:"sample_checks,omitempty"`
	Versions            []readingVersionDoc  `bson:"versions,omitempty"`
	ID                  string               `bson:"_id"`
	TenantID            string               `bson:"tenant_id"`
	ActivityID          string               `bson:"activity_id"`
	StudentID           string               `bson:"student_id"`
	StudentName         string               `bson:"student_name"`
	ClassID             string               `bson:"class_id"`
	Grade               string               `bson:"grade"`
	Parts               []readingPartDoc     `bson:"parts"`
	Answers             []readingAnswerDoc   `bson:"comprehension_answers"`
	Status              string               `bson:"processing_status"`
	ProfileSuggested    string               `bson:"profile_suggested,omitempty"`
	Profile             string               `bson:"profile,omitempty"`
	ProfileNeedsConfirm bool                 `bson:"profile_needs_confirm,omitempty"`
	ProfileScale        string               `bson:"profile_scale,omitempty"`
	Diagnosis           *readingDiagnosisDoc `bson:"diagnosis,omitempty"`
	NeedsReview         bool                 `bson:"needs_review"`
	Adjustments         []adjustmentDoc      `bson:"adjustments"`
	CreatedAt           time.Time            `bson:"created_at"`
	UpdatedAt           time.Time            `bson:"updated_at"`
	SubmittedAt         *time.Time           `bson:"submitted_at,omitempty"`
	PublishedAt         *time.Time           `bson:"published_at,omitempty"`
}

func toReadingPartDocs(parts []literacy.ReadingPartResult) []readingPartDoc {
	out := []readingPartDoc{}
	for _, p := range parts {
		pd := readingPartDoc{Part: string(p.Part), AudioKey: p.AudioKey, AudioType: p.AudioType, AudioSeconds: p.AudioSeconds, Adjusted: p.Adjusted, Words: []recognizedWordDoc{}}
		for _, w := range p.Words {
			pd.Words = append(pd.Words, recognizedWordDoc(w))
		}
		if m := p.Metrics; m != nil {
			pd.Metrics = &readingMetricsDoc{Repetitions: m.Repetitions, SelfCorrections: m.SelfCorrections, Confidence: toReadingConfidenceDoc(m.Confidence),
				TotalWords: m.TotalWords, Correct: m.Correct, Omissions: m.Omissions, Substitutions: m.Substitutions,
				Insertions: m.Insertions, Unrecognized: m.Unrecognized, AccentDoubts: m.AccentDoubts, DurationSeconds: m.DurationSeconds, WCPM: m.WCPM, Accuracy: m.Accuracy,
				Prosody: prosodyDoc(m.Prosody), NeedsReview: m.NeedsReview, ReviewReasons: nonNil(m.ReviewReasons)}
		}
		for _, w := range p.Reviewed {
			pd.Reviewed = append(pd.Reviewed, reviewedWordDoc{Op: string(w.Op), Ref: w.Ref, Read: w.Read, Start: w.Start, End: w.End,
				Confidence: w.Confidence, LowRec: w.LowRec, Accent: w.Accent})
		}
		if p.Analysis != nil {
			an := readingAnalysisDoc(*p.Analysis)
			pd.Analysis = &an
		}
		out = append(out, pd)
	}
	return out
}

func toReadingAnswerDocs(answers []literacy.ReadingAnswer) []readingAnswerDoc {
	out := []readingAnswerDoc{}
	for _, a := range answers {
		out = append(out, readingAnswerDoc(a))
	}
	return out
}

func toReadingAttemptDoc(t *literacy.ReadingAttempt) readingAttemptDoc {
	d := readingAttemptDoc{ID: t.ID, TenantID: t.TenantID, ActivityID: t.ActivityID, StudentID: t.StudentID, StudentName: t.StudentName,
		ClassID: t.ClassID, Grade: string(t.Grade), Status: string(t.Status), ProfileSuggested: string(t.ProfileSuggested), Profile: string(t.Profile),
		ProfileNeedsConfirm: t.ProfileNeedsConfirm, ProfileScale: t.ProfileScale, Diagnosis: toReadingDiagnosisDoc(t.Diagnosis), NeedsReview: t.NeedsReview, CreatedAt: t.CreatedAt,
		UpdatedAt: t.UpdatedAt, SubmittedAt: t.SubmittedAt, PublishedAt: t.PublishedAt,
		Adjustments: []adjustmentDoc{}}
	d.Parts, d.Answers = toReadingPartDocs(t.Parts), toReadingAnswerDocs(t.Answers)
	for _, c := range t.Checks {
		d.Checks = append(d.Checks, sampleCheckDoc(c))
	}
	for _, v := range t.Versions {
		d.Versions = append(d.Versions, readingVersionDoc{Number: v.Number, At: v.At, By: v.By, Cause: string(v.Cause), Reason: v.Reason,
			Parts: toReadingPartDocs(v.Parts), Answers: toReadingAnswerDocs(v.Answers), Status: string(v.Status), ProfileSuggested: string(v.ProfileSuggested),
			Profile: string(v.Profile), ProfileNeedsConfirm: v.ProfileNeedsConfirm, ProfileScale: v.ProfileScale, Diagnosis: toReadingDiagnosisDoc(v.Diagnosis), NeedsReview: v.NeedsReview,
			SubmittedAt: v.SubmittedAt, PublishedAt: v.PublishedAt})
	}
	for _, a := range t.Adjustments {
		d.Adjustments = append(d.Adjustments, adjustmentDoc(a))
	}
	return d
}

func fromReadingPartDocs(docs []readingPartDoc) []literacy.ReadingPartResult {
	var out []literacy.ReadingPartResult
	for _, p := range docs {
		pr := literacy.ReadingPartResult{Part: literacy.ReadingPart(p.Part), AudioKey: p.AudioKey, AudioType: p.AudioType, AudioSeconds: p.AudioSeconds, Adjusted: p.Adjusted}
		for _, w := range p.Words {
			pr.Words = append(pr.Words, literacy.RecognizedWord(w))
		}
		if m := p.Metrics; m != nil {
			pr.Metrics = &literacy.ReadingMetrics{Repetitions: m.Repetitions, SelfCorrections: m.SelfCorrections, Confidence: fromReadingConfidenceDoc(m.Confidence),
				TotalWords: m.TotalWords, Correct: m.Correct, Omissions: m.Omissions, Substitutions: m.Substitutions,
				Insertions: m.Insertions, Unrecognized: m.Unrecognized, AccentDoubts: m.AccentDoubts, DurationSeconds: m.DurationSeconds, WCPM: m.WCPM, Accuracy: m.Accuracy,
				Prosody: literacy.ProsodyEstimate(m.Prosody), NeedsReview: m.NeedsReview, ReviewReasons: m.ReviewReasons}
		}
		for _, w := range p.Reviewed {
			pr.Reviewed = append(pr.Reviewed, literacy.AlignedWord{Op: literacy.AlignOp(w.Op), Ref: w.Ref, Read: w.Read, Start: w.Start, End: w.End,
				Confidence: w.Confidence, LowRec: w.LowRec, Accent: w.Accent})
		}
		if p.Analysis != nil {
			an := literacy.ReadingAnalysis(*p.Analysis)
			an.At = an.At.UTC()
			pr.Analysis = &an
		}
		out = append(out, pr)
	}
	return out
}

func fromReadingAnswerDocs(docs []readingAnswerDoc) []literacy.ReadingAnswer {
	var out []literacy.ReadingAnswer
	for _, a := range docs {
		out = append(out, literacy.ReadingAnswer(a))
	}
	return out
}

func fromReadingAttemptDoc(d readingAttemptDoc) *literacy.ReadingAttempt {
	t := &literacy.ReadingAttempt{ID: d.ID, TenantID: d.TenantID, ActivityID: d.ActivityID, StudentID: d.StudentID, StudentName: d.StudentName,
		ClassID: d.ClassID, Grade: literacy.Grade(d.Grade), Status: literacy.ReadingAttemptStatus(d.Status), ProfileSuggested: literacy.ReaderProfile(d.ProfileSuggested),
		Profile: literacy.ReaderProfile(d.Profile), ProfileNeedsConfirm: d.ProfileNeedsConfirm, ProfileScale: d.ProfileScale, Diagnosis: fromReadingDiagnosisDoc(d.Diagnosis), NeedsReview: d.NeedsReview,
		CreatedAt: d.CreatedAt.UTC(), UpdatedAt: d.UpdatedAt.UTC(), SubmittedAt: utcPtr(d.SubmittedAt), PublishedAt: utcPtr(d.PublishedAt)}
	t.Parts, t.Answers = fromReadingPartDocs(d.Parts), fromReadingAnswerDocs(d.Answers)
	for _, c := range d.Checks {
		c.At = c.At.UTC()
		t.Checks = append(t.Checks, literacy.SampleCheck(c))
	}
	for _, v := range d.Versions {
		t.Versions = append(t.Versions, literacy.ReadingVersion{Number: v.Number, At: v.At.UTC(), By: v.By, Cause: literacy.VersionCause(v.Cause), Reason: v.Reason,
			Parts: fromReadingPartDocs(v.Parts), Answers: fromReadingAnswerDocs(v.Answers), Status: literacy.ReadingAttemptStatus(v.Status),
			ProfileSuggested: literacy.ReaderProfile(v.ProfileSuggested), Profile: literacy.ReaderProfile(v.Profile), ProfileNeedsConfirm: v.ProfileNeedsConfirm,
			ProfileScale: v.ProfileScale, Diagnosis: fromReadingDiagnosisDoc(v.Diagnosis), NeedsReview: v.NeedsReview, SubmittedAt: utcPtr(v.SubmittedAt), PublishedAt: utcPtr(v.PublishedAt)})
	}
	for _, a := range d.Adjustments {
		t.Adjustments = append(t.Adjustments, literacy.Adjustment{At: a.At.UTC(), By: a.By, Field: a.Field, Before: a.Before, After: a.After, Reason: a.Reason})
	}
	return t
}

func (r *Repo) InsertReadingAttempt(ctx context.Context, t *literacy.ReadingAttempt) error {
	if _, err := r.lit.rattempts.InsertOne(ctx, toReadingAttemptDoc(t)); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return lessonplan.Conflict("o aluno já tem leitura nesta avaliação")
		}
		return lessonplan.Internal("falha ao gravar leitura", err)
	}
	return nil
}

func (r *Repo) UpdateReadingAttempt(ctx context.Context, t *literacy.ReadingAttempt) error {
	res, err := r.lit.rattempts.ReplaceOne(ctx, bson.M{"_id": t.ID, "tenant_id": t.TenantID}, toReadingAttemptDoc(t))
	if err != nil {
		return lessonplan.Internal("falha ao gravar leitura", err)
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("leitura não encontrada")
	}
	return nil
}

func (r *Repo) findReadingAttempt(ctx context.Context, filter bson.M) (*literacy.ReadingAttempt, error) {
	var d readingAttemptDoc
	err := r.lit.rattempts.FindOne(ctx, filter).Decode(&d)
	if err == mongo.ErrNoDocuments {
		return nil, lessonplan.NotFound("leitura não encontrada")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar leitura", err)
	}
	return fromReadingAttemptDoc(d), nil
}

func (r *Repo) FindReadingAttempt(ctx context.Context, tenantID, id string) (*literacy.ReadingAttempt, error) {
	return r.findReadingAttempt(ctx, bson.M{"_id": id, "tenant_id": tenantID})
}

func (r *Repo) FindStudentReadingAttempt(ctx context.Context, tenantID, activityID, studentID string) (*literacy.ReadingAttempt, error) {
	return r.findReadingAttempt(ctx, bson.M{"tenant_id": tenantID, "activity_id": activityID, "student_id": studentID})
}

func (r *Repo) ListReadingAttempts(ctx context.Context, tenantID string, f ports.ReadingAttemptFilter) ([]*literacy.ReadingAttempt, error) {
	filter := bson.M{"tenant_id": tenantID}
	if f.ActivityID != "" {
		filter["activity_id"] = f.ActivityID
	}
	if f.StudentID != "" {
		filter["student_id"] = f.StudentID
	}
	if f.ActivityIDs != nil {
		filter["activity_id"] = bson.M{"$in": f.ActivityIDs}
	}
	if f.IDs != nil {
		filter["_id"] = bson.M{"$in": f.IDs}
	}
	sort := bson.D{{Key: "student_name", Value: 1}, {Key: "created_at", Value: 1}}
	if f.Status != "" { // fila: se passar do limite, ficam as mais antigas
		filter["processing_status"] = string(f.Status)
		sort = bson.D{{Key: "submitted_at", Value: 1}, {Key: "_id", Value: 1}}
	}
	cur, err := r.lit.rattempts.Find(ctx, filter, options.Find().SetSort(sort).SetLimit(2000))
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar leituras", err)
	}
	var docs []readingAttemptDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, lessonplan.Internal("falha ao ler leituras", err)
	}
	out := make([]*literacy.ReadingAttempt, 0, len(docs))
	for _, d := range docs {
		out = append(out, fromReadingAttemptDoc(d))
	}
	return out, nil
}
