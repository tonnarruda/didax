package mongo

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

const (
	CollMaterials   = "materials"
	CollSubmissions = "submissions"
)

type materialDoc struct {
	ID       string        `bson:"_id"`
	TenantID string        `bson:"tenant_id"`
	OwnerID  string        `bson:"owner_id"`
	Title    string        `bson:"title"`
	Type     material.Type `bson:"type"`
	Subject  string        `bson:"subject"`
	Grade    string        `bson:"grade"`
	ClassIDs []string      `bson:"class_ids"`
	// StudentIDs: material direcionado (F2-06); ausente é a turma inteira.
	StudentIDs     []string        `bson:"student_ids,omitempty"`
	Status         material.Status `bson:"status"`
	Origin         material.Origin `bson:"origin"`
	SourcePlanID   string          `bson:"source_plan_id,omitempty"`
	IdempotencyKey string          `bson:"idempotency_key,omitempty"`
	Outline        []string        `bson:"outline"`
	Body           string          `bson:"body"`
	Slides         []slideDoc      `bson:"slides,omitempty"`
	Theme          material.Theme  `bson:"theme,omitempty"`
	AITrack        *aiTrackDoc     `bson:"ai_track,omitempty"`
	CreatedAt      time.Time       `bson:"created_at"`
	UpdatedAt      time.Time       `bson:"updated_at"`
}
type slideDoc struct {
	Layout  material.Layout `bson:"layout,omitempty"`
	Kicker  string          `bson:"kicker,omitempty"`
	Title   string          `bson:"title"`
	Bullets []string        `bson:"bullets"`
	Items   []slideItemDoc  `bson:"items,omitempty"`
	Quote   string          `bson:"quote,omitempty"`
	Source  string          `bson:"source,omitempty"`
	Answer  int             `bson:"answer,omitempty"`
	Notes   string          `bson:"notes,omitempty"`
}
type slideItemDoc struct {
	Label string `bson:"label,omitempty"`
	Text  string `bson:"text,omitempty"`
}

func toSlideDoc(s material.Slide) slideDoc {
	d := slideDoc{Layout: s.Layout, Kicker: s.Kicker, Title: s.Title, Bullets: s.Bullets, Quote: s.Quote, Source: s.Source, Answer: s.Answer, Notes: s.Notes}
	for _, item := range s.Items {
		d.Items = append(d.Items, slideItemDoc{Label: item.Label, Text: item.Text})
	}
	return d
}

// fromSlideDoc lê slides gravados antes dos layouts com layout vazio, que o
// domínio trata como tópicos.
func fromSlideDoc(d slideDoc) material.Slide {
	s := material.Slide{Layout: d.Layout, Kicker: d.Kicker, Title: d.Title, Bullets: d.Bullets, Quote: d.Quote, Source: d.Source, Answer: d.Answer, Notes: d.Notes}
	if s.Layout == "" {
		s.Layout = material.LayoutBullets
	}
	for _, item := range d.Items {
		s.Items = append(s.Items, material.SlideItem{Label: item.Label, Text: item.Text})
	}
	return s
}

type submissionDoc struct {
	ID           string                  `bson:"_id"`
	TenantID     string                  `bson:"tenant_id"`
	OwnerID      string                  `bson:"owner_id"`
	AssessmentID string                  `bson:"assessment_id"`
	ClassID      string                  `bson:"class_id"`
	StudentID    string                  `bson:"student_id"`
	StudentName  string                  `bson:"student_name"`
	Answers      []correction.Answer     `bson:"answers"`
	Score        *float64                `bson:"score,omitempty"`
	Feedback     string                  `bson:"feedback"`
	Status       correction.Status       `bson:"status"`
	Origin       correction.Origin       `bson:"origin,omitempty"`
	Attachments  []correction.Attachment `bson:"attachments,omitempty"`
	ItemScores   []itemScoreDoc          `bson:"item_scores,omitempty"`
	// DetailVersion ausente (0) em correção anterior à cópia (F0-08).
	DetailVersion int       `bson:"detail_version,omitempty"`
	CreatedAt     time.Time `bson:"created_at"`
	UpdatedAt     time.Time `bson:"updated_at"`
}

// itemScoreDoc é a nota de uma questão. Submissão antiga não tem o campo.
type itemScoreDoc struct {
	ItemIndex int     `bson:"item_index"`
	Points    float64 `bson:"points"`
	Max       float64 `bson:"max"`
	Comment   string  `bson:"comment,omitempty"`
	Source    string  `bson:"source"`
	// Cópia da questão no momento da correção (F0-08). Ausente em correção
	// anterior a essa cópia.
	QuestionID string   `bson:"question_id,omitempty"`
	SkillCodes []string `bson:"skill_codes,omitempty"`
	// Cópia dos descritores do Saeb (SPEC-022 SA-03).
	SaebCodes []string `bson:"saeb_codes,omitempty"`
}

func (r *Repo) InsertMaterial(ctx context.Context, v *material.Material) error {
	_, err := r.materials.InsertOne(ctx, toMaterialDoc(v))
	if mongo.IsDuplicateKeyError(err) {
		return lessonplan.Conflict("material já existe")
	}
	if err != nil {
		return lessonplan.Internal("falha ao gravar material", err)
	}
	return nil
}
func (r *Repo) UpdateMaterial(ctx context.Context, v *material.Material) error {
	res, err := r.materials.ReplaceOne(ctx, bson.M{"_id": v.ID, "tenant_id": v.TenantID}, toMaterialDoc(v))
	if err != nil {
		return lessonplan.Internal("falha ao atualizar material", err)
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("material não encontrado")
	}
	return nil
}
func (r *Repo) FindMaterialByID(ctx context.Context, tenantID, id string) (*material.Material, error) {
	var d materialDoc
	err := r.materials.FindOne(ctx, bson.M{"_id": id, "tenant_id": tenantID}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("material não encontrado")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar material", err)
	}
	return fromMaterialDoc(d), nil
}

func (r *Repo) FindMaterialByIdempotencyKey(ctx context.Context, tenantID, ownerID, key string) (*material.Material, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return nil, lessonplan.NotFound("material não encontrado")
	}
	var d materialDoc
	err := r.materials.FindOne(ctx, bson.M{
		"tenant_id": tenantID, "owner_id": ownerID, "idempotency_key": key,
	}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("material não encontrado")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar material", err)
	}
	return fromMaterialDoc(d), nil
}
func (r *Repo) DeleteMaterial(ctx context.Context, tenantID, id string) error {
	res, err := r.materials.DeleteOne(ctx, bson.M{"_id": id, "tenant_id": tenantID})
	if err != nil {
		return lessonplan.Internal("falha ao remover material", err)
	}
	if res.DeletedCount == 0 {
		return lessonplan.NotFound("material não encontrado")
	}
	return nil
}
func (r *Repo) ListMaterials(ctx context.Context, tenantID, ownerID string, f ports.MaterialFilter) ([]*material.Material, error) {
	q := bson.M{"tenant_id": tenantID}
	if ownerID != "" {
		q["owner_id"] = ownerID
	}
	if f.Text != "" {
		q["title"] = bson.M{"$regex": regexQuote(f.Text), "$options": "i"}
	}
	if f.Subject != "" {
		q["subject"] = caseInsensitive(f.Subject)
	}
	if f.Grade != "" {
		q["grade"] = caseInsensitive(f.Grade)
	}
	if f.ClassID != "" {
		q["class_ids"] = f.ClassID
	}
	if f.SourcePlanID != "" {
		q["source_plan_id"] = f.SourcePlanID
	}
	if f.Type != "" {
		q["type"] = f.Type
	}
	if f.Status != "" {
		q["status"] = f.Status
	}
	cur, err := r.materials.Find(ctx, q, options.Find().SetSort(bson.D{{Key: "updated_at", Value: -1}}))
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar materiais", err)
	}
	defer cur.Close(ctx)
	out := make([]*material.Material, 0)
	for cur.Next(ctx) {
		var d materialDoc
		if err := cur.Decode(&d); err != nil {
			return nil, lessonplan.Internal("falha ao decodificar material", err)
		}
		out = append(out, fromMaterialDoc(d))
	}
	return out, cur.Err()
}

func (r *Repo) InsertSubmission(ctx context.Context, v *correction.Submission) error {
	_, err := r.submissions.InsertOne(ctx, toSubmissionDoc(v))
	if mongo.IsDuplicateKeyError(err) {
		return lessonplan.Conflict("submissão já existe")
	}
	if err != nil {
		return lessonplan.Internal("falha ao gravar submissão", err)
	}
	return nil
}
func (r *Repo) UpdateSubmission(ctx context.Context, v *correction.Submission) error {
	res, err := r.submissions.ReplaceOne(ctx, bson.M{"_id": v.ID, "tenant_id": v.TenantID}, toSubmissionDoc(v))
	if err != nil {
		return lessonplan.Internal("falha ao atualizar submissão", err)
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("submissão não encontrada")
	}
	return nil
}
func (r *Repo) FindSubmissionByID(ctx context.Context, tenantID, id string) (*correction.Submission, error) {
	var d submissionDoc
	err := r.submissions.FindOne(ctx, bson.M{"_id": id, "tenant_id": tenantID}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("submissão não encontrada")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar submissão", err)
	}
	return fromSubmissionDoc(d), nil
}
func (r *Repo) ListSubmissions(ctx context.Context, tenantID, ownerID string, f ports.CorrectionFilter) ([]*correction.Submission, error) {
	q := bson.M{"tenant_id": tenantID}
	if ownerID != "" {
		q["owner_id"] = ownerID
	}
	if f.AssessmentID != "" {
		q["assessment_id"] = f.AssessmentID
	}
	if f.ClassID != "" {
		q["class_id"] = f.ClassID
	}
	if f.StudentID != "" {
		q["student_id"] = f.StudentID
	}
	if f.Status != "" {
		q["status"] = f.Status
	}
	cur, err := r.submissions.Find(ctx, q, options.Find().SetSort(bson.D{{Key: "updated_at", Value: -1}}))
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar submissões", err)
	}
	defer cur.Close(ctx)
	out := make([]*correction.Submission, 0)
	for cur.Next(ctx) {
		var d submissionDoc
		if err := cur.Decode(&d); err != nil {
			return nil, lessonplan.Internal("falha ao decodificar submissão", err)
		}
		out = append(out, fromSubmissionDoc(d))
	}
	return out, cur.Err()
}

func toMaterialDoc(v *material.Material) materialDoc {
	var slides []slideDoc
	for _, s := range v.Slides {
		slides = append(slides, toSlideDoc(s))
	}
	return materialDoc{
		ID: v.ID, TenantID: v.TenantID, OwnerID: v.OwnerID, Title: v.Title, Type: v.Type,
		Subject: v.Subject, Grade: v.Grade, ClassIDs: v.ClassIDs, StudentIDs: v.StudentIDs, Status: v.Status, Origin: v.Origin,
		SourcePlanID: v.SourcePlanID, IdempotencyKey: v.IdempotencyKey, Outline: v.Outline, Body: v.Body,
		Slides: slides, Theme: v.Theme, AITrack: toAITrackDoc(v.AITrack), CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt,
	}
}
func fromMaterialDoc(d materialDoc) *material.Material {
	var slides []material.Slide
	for _, s := range d.Slides {
		slides = append(slides, fromSlideDoc(s))
	}
	return &material.Material{
		ID: d.ID, TenantID: d.TenantID, OwnerID: d.OwnerID, Title: d.Title, Type: d.Type,
		Subject: d.Subject, Grade: d.Grade, ClassIDs: d.ClassIDs, StudentIDs: d.StudentIDs, Status: d.Status, Origin: d.Origin,
		SourcePlanID: d.SourcePlanID, IdempotencyKey: d.IdempotencyKey, Outline: d.Outline, Body: d.Body,
		Slides: slides, Theme: d.Theme, AITrack: fromAITrackDoc(d.AITrack), CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt,
	}
}
func toSubmissionDoc(v *correction.Submission) submissionDoc {
	origin := v.Origin
	if origin == "" {
		origin = correction.OriginOnline
	}
	var items []itemScoreDoc
	for _, it := range v.ItemScores {
		items = append(items, itemScoreDoc{it.ItemIndex, it.Points, it.Max, it.Comment, string(it.Source),
			it.QuestionID, append([]string(nil), it.SkillCodes...), append([]string(nil), it.SaebCodes...)})
	}
	return submissionDoc{
		v.ID, v.TenantID, v.OwnerID, v.AssessmentID, v.ClassID, v.StudentID, v.StudentName,
		v.Answers, v.Score, v.Feedback, v.Status, origin, append([]correction.Attachment(nil), v.Attachments...),
		items, v.DetailVersion, v.CreatedAt, v.UpdatedAt,
	}
}
func fromSubmissionDoc(d submissionDoc) *correction.Submission {
	origin := d.Origin
	if origin == "" {
		origin = correction.OriginOnline
	}
	atts := d.Attachments
	if atts == nil {
		atts = []correction.Attachment{}
	}
	return &correction.Submission{
		ID: d.ID, TenantID: d.TenantID, OwnerID: d.OwnerID, AssessmentID: d.AssessmentID,
		ClassID: d.ClassID, StudentID: d.StudentID, StudentName: d.StudentName, Answers: d.Answers,
		Score: d.Score, Feedback: d.Feedback, Status: d.Status, Origin: origin, Attachments: atts,
		ItemScores: fromItemScoreDocs(d.ItemScores), DetailVersion: d.DetailVersion,
		CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt,
	}
}

func fromItemScoreDocs(docs []itemScoreDoc) []correction.ItemScore {
	if len(docs) == 0 {
		return nil
	}
	out := make([]correction.ItemScore, 0, len(docs))
	for _, d := range docs {
		var codes []string
		if len(d.SkillCodes) > 0 {
			codes = append([]string(nil), d.SkillCodes...)
		}
		var saeb []string
		if len(d.SaebCodes) > 0 {
			saeb = append([]string(nil), d.SaebCodes...)
		}
		out = append(out, correction.ItemScore{ItemIndex: d.ItemIndex, Points: d.Points, Max: d.Max, Comment: d.Comment,
			Source: correction.ScoreSource(d.Source), QuestionID: d.QuestionID, SkillCodes: codes, SaebCodes: saeb})
	}
	return out
}

// RelinkSubmissionsStudent troca oldID por newID nas submissões da turma.
func (r *Repo) RelinkSubmissionsStudent(ctx context.Context, tenantID, classID, oldID, newID string) error {
	_, err := r.submissions.UpdateMany(ctx,
		bson.M{"tenant_id": tenantID, "class_id": classID, "student_id": oldID},
		bson.M{"$set": bson.M{"student_id": newID}})
	if err != nil {
		return lessonplan.Internal("falha ao vincular submissões do aluno", err)
	}
	return nil
}
