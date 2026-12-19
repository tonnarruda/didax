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

type motivatingDoc struct {
	Title  string `bson:"title"`
	Body   string `bson:"body"`
	Source string `bson:"source"`
}

type promptDoc struct {
	ID                  string          `bson:"_id"`
	TenantID            string          `bson:"tenant_id"`
	AuthorID            string          `bson:"author_id"`
	Title               string          `bson:"title"`
	Theme               string          `bson:"theme"`
	Description         string          `bson:"description"`
	Stage               string          `bson:"stage"`
	Grade               string          `bson:"grade"`
	Genre               string          `bson:"genre"`
	Goal                string          `bson:"goal"`
	Instructions        string          `bson:"instructions"`
	MinWords            int             `bson:"min_words"`
	MaxWords            int             `bson:"max_words"`
	SkillCodes          []string        `bson:"skill_codes"`
	SuggestedSkillCodes []string        `bson:"suggested_skill_codes"`
	RubricID            string          `bson:"rubric_id"`
	MotivatingTexts     []motivatingDoc `bson:"motivating_texts"`
	Shared              bool            `bson:"shared"`
	Status              string          `bson:"status"`
	Origin              string          `bson:"origin"`
	CopiedFrom          string          `bson:"copied_from,omitempty"`
	Version             int             `bson:"version"`
	CreatedAt           time.Time       `bson:"created_at"`
	UpdatedAt           time.Time       `bson:"updated_at"`
}

func toPromptDoc(p *literacy.WritingPrompt) promptDoc {
	d := promptDoc{ID: p.ID, TenantID: p.TenantID, AuthorID: p.AuthorID, Title: p.Title, Theme: p.Theme, Description: p.Description,
		Stage: string(p.Stage), Grade: string(p.Grade), Genre: string(p.Genre), Goal: p.Goal, Instructions: p.Instructions,
		MinWords: p.MinWords, MaxWords: p.MaxWords, SkillCodes: nonNil(p.SkillCodes), SuggestedSkillCodes: nonNil(p.SuggestedSkillCodes),
		RubricID: p.RubricID, Shared: p.Shared, Status: string(p.Status), Origin: string(p.Origin), CopiedFrom: p.CopiedFrom,
		Version: p.Version, CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt, MotivatingTexts: []motivatingDoc{}}
	for _, t := range p.MotivatingTexts {
		d.MotivatingTexts = append(d.MotivatingTexts, motivatingDoc(t))
	}
	return d
}

func fromPromptDoc(d promptDoc) *literacy.WritingPrompt {
	p := &literacy.WritingPrompt{ID: d.ID, TenantID: d.TenantID, AuthorID: d.AuthorID, Stage: literacy.Stage(d.Stage),
		Status: literacy.PromptStatus(d.Status), Origin: literacy.PromptOrigin(d.Origin), CopiedFrom: d.CopiedFrom,
		Version: d.Version, CreatedAt: d.CreatedAt.UTC(), UpdatedAt: d.UpdatedAt.UTC()}
	p.PromptInput = literacy.PromptInput{Title: d.Title, Theme: d.Theme, Description: d.Description, Grade: literacy.Grade(d.Grade),
		Genre: literacy.Genre(d.Genre), Goal: d.Goal, Instructions: d.Instructions, MinWords: d.MinWords, MaxWords: d.MaxWords,
		SkillCodes: d.SkillCodes, SuggestedSkillCodes: d.SuggestedSkillCodes, RubricID: d.RubricID, Shared: d.Shared}
	for _, t := range d.MotivatingTexts {
		p.MotivatingTexts = append(p.MotivatingTexts, literacy.MotivatingText(t))
	}
	return p
}

// InsertPrompt grava uma proposta.
func (r *Repo) InsertPrompt(ctx context.Context, p *literacy.WritingPrompt) error {
	if _, err := r.lit.prompts.InsertOne(ctx, toPromptDoc(p)); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return lessonplan.Conflict("proposta já existe")
		}
		return lessonplan.Internal("falha ao gravar proposta", err)
	}
	return nil
}

// UpdatePrompt grava se a versão no banco for prevVersion.
func (r *Repo) UpdatePrompt(ctx context.Context, p *literacy.WritingPrompt, prevVersion int) error {
	res, err := r.lit.prompts.ReplaceOne(ctx, bson.M{"_id": p.ID, "tenant_id": p.TenantID, "version": prevVersion}, toPromptDoc(p))
	if err != nil {
		return lessonplan.Internal("falha ao gravar proposta", err)
	}
	if res.MatchedCount == 0 {
		cur, err := r.FindPrompt(ctx, p.TenantID, p.ID)
		if err != nil {
			return err
		}
		return lessonplan.VersionConflict(prevVersion, cur.Version)
	}
	return nil
}

// FindPrompt busca uma proposta da escola.
func (r *Repo) FindPrompt(ctx context.Context, tenantID, id string) (*literacy.WritingPrompt, error) {
	var d promptDoc
	err := r.lit.prompts.FindOne(ctx, bson.M{"_id": id, "tenant_id": tenantID}).Decode(&d)
	if err == mongo.ErrNoDocuments {
		return nil, lessonplan.NotFound("proposta não encontrada")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar proposta", err)
	}
	return fromPromptDoc(d), nil
}

// ListPrompts lista a biblioteca, mais recentes primeiro. Filtros simples vão
// para o banco; a busca livre (sem acento) é feita aqui.
func (r *Repo) ListPrompts(ctx context.Context, tenantID string, f ports.PromptFilter) ([]*literacy.WritingPrompt, error) {
	filter := bson.M{"tenant_id": tenantID}
	if f.Status != "" {
		filter["status"] = string(f.Status)
	} else {
		filter["status"] = bson.M{"$ne": string(literacy.PromptArchived)}
	}
	if f.AuthorID != "" {
		if f.IncludeShared {
			filter["$or"] = []bson.M{{"author_id": f.AuthorID}, {"shared": true, "status": string(literacy.PromptApproved)}}
		} else {
			filter["author_id"] = f.AuthorID
		}
	}
	if f.Grade != "" {
		filter["grade"] = string(f.Grade)
	}
	if f.Genre != "" {
		filter["genre"] = string(f.Genre)
	}
	if f.Origin != "" {
		filter["origin"] = string(f.Origin)
	}
	if f.SkillCode != "" {
		filter["skill_codes"] = f.SkillCode
	}
	cur, err := r.lit.prompts.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "updated_at", Value: -1}}).SetLimit(500))
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar propostas", err)
	}
	var docs []promptDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, lessonplan.Internal("falha ao ler propostas", err)
	}
	out := make([]*literacy.WritingPrompt, 0, len(docs))
	for _, d := range docs {
		if p := fromPromptDoc(d); p.Matches(f.Query) {
			out = append(out, p)
		}
	}
	return out, nil
}
