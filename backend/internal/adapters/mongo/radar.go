package mongo

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
	"github.com/tonnarruda/didax/backend/internal/domain/investigation"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/domain/skilllink"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Coleções do Radar pedagógico.
const (
	// CollInvestigationKits: questões que o professor separou e revisou.
	CollInvestigationKits = "investigation_kits"
	// CollInvestigations: investigação de um aluno, com a cópia das questões.
	CollInvestigations = "investigations"
	// CollInterventionSuggestions: sugestões da IA e o que se fez com elas.
	CollInterventionSuggestions = "intervention_suggestions"
	// CollSkillLinks: ligações entre habilidades. Separada de bncc_skills, que
	// nunca é alterada.
	CollSkillLinks = "skill_prerequisites"
)

type invQuestionDoc struct {
	ID         string              `bson:"id"`
	SkillCode  string              `bson:"skill_code"`
	Difficulty question.Difficulty `bson:"difficulty"`
	Prompt     string              `bson:"prompt"`
	Choices    []string            `bson:"choices"`
	Answer     int                 `bson:"answer"`
}

type kitQuestionDoc struct {
	Question invQuestionDoc `bson:"question"`
	Reviewed bool           `bson:"reviewed"`
}

type kitDoc struct {
	ID            string                  `bson:"_id"`
	TenantID      string                  `bson:"tenant_id"`
	OwnerID       string                  `bson:"owner_id"`
	OwnerName     string                  `bson:"owner_name"`
	SkillCode     string                  `bson:"skill_code"`
	Subject       string                  `bson:"subject"`
	Grade         string                  `bson:"grade"`
	Prerequisites []string                `bson:"prerequisites"`
	Questions     []kitQuestionDoc        `bson:"questions"`
	Status        investigation.KitStatus `bson:"status"`
	ReleasedAt    *time.Time              `bson:"released_at,omitempty"`
	CreatedAt     time.Time               `bson:"created_at"`
	UpdatedAt     time.Time               `bson:"updated_at"`
}

type invAnswerDoc struct {
	QuestionID string    `bson:"question_id"`
	Choice     int       `bson:"choice"`
	Correct    bool      `bson:"correct"`
	At         time.Time `bson:"at"`
}

type investigationDoc struct {
	ID               string                  `bson:"_id"`
	TenantID         string                  `bson:"tenant_id"`
	ClassID          string                  `bson:"class_id"`
	StudentID        string                  `bson:"student_id"`
	Subject          string                  `bson:"subject"`
	SkillCode        string                  `bson:"skill_code"`
	KitID            string                  `bson:"kit_id"`
	InterventionID   string                  `bson:"intervention_id,omitempty"`
	Prerequisites    []string                `bson:"prerequisites"`
	Questions        []invQuestionDoc        `bson:"questions"`
	Answers          []invAnswerDoc          `bson:"answers"`
	Status           investigation.Status    `bson:"status"`
	EndReason        investigation.EndReason `bson:"end_reason,omitempty"`
	Conclusion       diagnosis.Conclusion    `bson:"conclusion,omitempty"`
	PrerequisiteCode string                  `bson:"prerequisite_code,omitempty"`
	RuleVersion      string                  `bson:"rule_version"`
	StartedBy        string                  `bson:"started_by"`
	StartedByName    string                  `bson:"started_by_name"`
	Version          int                     `bson:"version"`
	CreatedAt        time.Time               `bson:"created_at"`
	UpdatedAt        time.Time               `bson:"updated_at"`
	FinishedAt       *time.Time              `bson:"finished_at,omitempty"`
}

type suggestionDoc struct {
	ID             string                `bson:"_id"`
	TenantID       string                `bson:"tenant_id"`
	ClassID        string                `bson:"class_id"`
	Subject        string                `bson:"subject"`
	SkillCodes     []string              `bson:"skill_codes"`
	Plan           interventionPlanDoc   `bson:"plan"`
	Model          string                `bson:"model"`
	Prompt         string                `bson:"prompt"`
	RequestedBy    string                `bson:"requested_by"`
	CreatedAt      time.Time             `bson:"created_at"`
	Decision       intervention.Decision `bson:"decision"`
	DecidedBy      string                `bson:"decided_by,omitempty"`
	DecidedAt      *time.Time            `bson:"decided_at,omitempty"`
	InterventionID string                `bson:"intervention_id,omitempty"`
}

type skillLinkDoc struct {
	ID            string           `bson:"_id"`
	Skill         string           `bson:"skill"`
	Requires      string           `bson:"requires"`
	Type          skilllink.Type   `bson:"type"`
	Justification string           `bson:"justification"`
	Status        skilllink.Status `bson:"status"`
	Origin        skilllink.Origin `bson:"origin"`
	Version       int              `bson:"version"`
	ReviewedBy    string           `bson:"reviewed_by,omitempty"`
	ReviewedAt    *time.Time       `bson:"reviewed_at,omitempty"`
	CreatedAt     time.Time        `bson:"created_at"`
	UpdatedAt     time.Time        `bson:"updated_at"`
}

func (r *Repo) ensureRadarIndexes(ctx context.Context) error {
	if _, err := r.kits.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "skill_code", Value: 1}, {Key: "created_at", Value: -1}}}); err != nil {
		return err
	}
	if _, err := r.investigations.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "class_id", Value: 1}, {Key: "created_at", Value: -1}}},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "intervention_id", Value: 1}}},
		// Uma em andamento por aluno e habilidade.
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "student_id", Value: 1}, {Key: "skill_code", Value: 1}},
			Options: options.Index().SetUnique(true).SetName("uma_aberta_por_aluno").
				SetPartialFilterExpression(bson.M{"status": string(investigation.StatusOpen)})},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "student_id", Value: 1}, {Key: "created_at", Value: -1}}},
	}); err != nil {
		return err
	}
	_, err := r.skillLinks.Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "status", Value: 1}, {Key: "skill", Value: 1}}})
	return err
}

func toKitDoc(k *investigation.Kit) kitDoc {
	d := kitDoc{ID: k.ID, TenantID: k.TenantID, OwnerID: k.OwnerID, OwnerName: k.OwnerName, SkillCode: k.SkillCode, Subject: k.Subject, Grade: k.Grade,
		Prerequisites: nonNil(k.Prerequisites), Questions: []kitQuestionDoc{}, Status: k.Status, ReleasedAt: k.ReleasedAt, CreatedAt: k.CreatedAt, UpdatedAt: k.UpdatedAt}
	for _, q := range k.Questions {
		d.Questions = append(d.Questions, kitQuestionDoc{Question: invQuestionDoc(q.Question), Reviewed: q.Reviewed})
	}
	return d
}

func (d kitDoc) toDomain() *investigation.Kit {
	k := &investigation.Kit{ID: d.ID, TenantID: d.TenantID, OwnerID: d.OwnerID, OwnerName: d.OwnerName, SkillCode: d.SkillCode, Subject: d.Subject, Grade: d.Grade,
		Prerequisites: d.Prerequisites, Status: d.Status, ReleasedAt: utcPtr(d.ReleasedAt), CreatedAt: d.CreatedAt.UTC(), UpdatedAt: d.UpdatedAt.UTC()}
	for _, q := range d.Questions {
		k.Questions = append(k.Questions, investigation.KitQuestion{Question: investigation.Question(q.Question), Reviewed: q.Reviewed})
	}
	return k
}

func (r *Repo) SaveKit(ctx context.Context, k *investigation.Kit) error {
	if _, err := r.kits.ReplaceOne(ctx, bson.M{"_id": k.ID, "tenant_id": k.TenantID}, toKitDoc(k), options.Replace().SetUpsert(true)); err != nil {
		return lessonplan.Internal("falha ao gravar o conjunto de questões", err)
	}
	return nil
}

func (r *Repo) FindKit(ctx context.Context, tenantID, id string) (*investigation.Kit, error) {
	var d kitDoc
	if err := r.kits.FindOne(ctx, bson.M{"_id": id, "tenant_id": tenantID}).Decode(&d); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, lessonplan.NotFound("conjunto de questões não encontrado")
		}
		return nil, lessonplan.Internal("falha ao ler o conjunto de questões", err)
	}
	return d.toDomain(), nil
}

var newestFirst = options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}, {Key: "_id", Value: -1}})

func (r *Repo) ListKits(ctx context.Context, tenantID, skill string) ([]*investigation.Kit, error) {
	q := bson.M{"tenant_id": tenantID}
	if skill != "" {
		q["skill_code"] = skill
	}
	docs, err := findAll[kitDoc](ctx, r.kits, q, newestFirst)
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar os conjuntos de questões", err)
	}
	out := make([]*investigation.Kit, 0, len(docs))
	for _, d := range docs {
		out = append(out, d.toDomain())
	}
	return out, nil
}

func findAll[T any](ctx context.Context, c *mongo.Collection, filter any, opts ...*options.FindOptions) ([]T, error) {
	cur, err := c.Find(ctx, filter, opts...)
	if err != nil {
		return nil, err
	}
	var docs []T
	if err := cur.All(ctx, &docs); err != nil {
		return nil, err
	}
	return docs, nil
}

func toInvestigationDoc(x *investigation.Investigation) investigationDoc {
	d := investigationDoc{ID: x.ID, TenantID: x.TenantID, ClassID: x.ClassID, StudentID: x.StudentID, Subject: x.Subject, SkillCode: x.SkillCode,
		KitID: x.KitID, InterventionID: x.InterventionID, Prerequisites: nonNil(x.Prerequisites), Questions: []invQuestionDoc{}, Answers: []invAnswerDoc{},
		Status: x.Status, EndReason: x.EndReason, Conclusion: x.Conclusion, PrerequisiteCode: x.PrerequisiteCode, RuleVersion: x.RuleVersion,
		StartedBy: x.StartedBy, StartedByName: x.StartedByName, Version: x.Version, CreatedAt: x.CreatedAt, UpdatedAt: x.UpdatedAt, FinishedAt: x.FinishedAt}
	for _, q := range x.Questions {
		d.Questions = append(d.Questions, invQuestionDoc(q))
	}
	for _, a := range x.Answers {
		d.Answers = append(d.Answers, invAnswerDoc(a))
	}
	return d
}

func (d investigationDoc) toDomain() *investigation.Investigation {
	x := &investigation.Investigation{ID: d.ID, TenantID: d.TenantID, ClassID: d.ClassID, StudentID: d.StudentID, Subject: d.Subject, SkillCode: d.SkillCode,
		KitID: d.KitID, InterventionID: d.InterventionID, Prerequisites: d.Prerequisites, Status: d.Status, EndReason: d.EndReason, Conclusion: d.Conclusion,
		PrerequisiteCode: d.PrerequisiteCode, RuleVersion: d.RuleVersion, StartedBy: d.StartedBy, StartedByName: d.StartedByName, Version: d.Version,
		CreatedAt: d.CreatedAt.UTC(), UpdatedAt: d.UpdatedAt.UTC(), FinishedAt: utcPtr(d.FinishedAt), Answers: []investigation.Answer{}}
	for _, q := range d.Questions {
		x.Questions = append(x.Questions, investigation.Question(q))
	}
	for _, a := range d.Answers {
		a.At = a.At.UTC()
		x.Answers = append(x.Answers, investigation.Answer(a))
	}
	return x
}

func (r *Repo) InsertInvestigation(ctx context.Context, x *investigation.Investigation) error {
	if _, err := r.investigations.InsertOne(ctx, toInvestigationDoc(x)); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return lessonplan.Conflict("o aluno já tem uma investigação em andamento nesta habilidade")
		}
		return lessonplan.Internal("falha ao iniciar a investigação", err)
	}
	return nil
}

func (r *Repo) UpdateInvestigation(ctx context.Context, x *investigation.Investigation) error {
	next := *x
	next.Version++
	res, err := r.investigations.ReplaceOne(ctx, bson.M{"_id": x.ID, "tenant_id": x.TenantID, "version": x.Version}, toInvestigationDoc(&next))
	if err != nil {
		return lessonplan.Internal("falha ao gravar a investigação", err)
	}
	if res.MatchedCount == 0 {
		return lessonplan.Conflict("a investigação mudou; tente de novo")
	}
	x.Version = next.Version
	return nil
}

func (r *Repo) FindInvestigation(ctx context.Context, tenantID, id string) (*investigation.Investigation, error) {
	var d investigationDoc
	if err := r.investigations.FindOne(ctx, bson.M{"_id": id, "tenant_id": tenantID}).Decode(&d); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, lessonplan.NotFound("investigação não encontrada")
		}
		return nil, lessonplan.Internal("falha ao ler a investigação", err)
	}
	return d.toDomain(), nil
}

func (r *Repo) ListInvestigations(ctx context.Context, tenantID string, f ports.InvestigationFilter) ([]*investigation.Investigation, error) {
	q := bson.M{"tenant_id": tenantID}
	if f.ClassIDs != nil {
		q["class_id"] = bson.M{"$in": f.ClassIDs}
	}
	for k, v := range map[string]string{"student_id": f.StudentID, "skill_code": f.SkillCode, "intervention_id": f.InterventionID, "status": string(f.Status)} {
		if v != "" {
			q[k] = v
		}
	}
	docs, err := findAll[investigationDoc](ctx, r.investigations, q, newestFirst)
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar as investigações", err)
	}
	out := make([]*investigation.Investigation, 0, len(docs))
	for _, d := range docs {
		out = append(out, d.toDomain())
	}
	return out, nil
}

func (r *Repo) SaveSuggestion(ctx context.Context, s *intervention.Suggestion) error {
	d := suggestionDoc{ID: s.ID, TenantID: s.TenantID, ClassID: s.ClassID, Subject: s.Subject, SkillCodes: nonNil(s.SkillCodes), Plan: interventionPlanDoc(s.Plan),
		Model: s.Model, Prompt: s.Prompt, RequestedBy: s.RequestedBy, CreatedAt: s.CreatedAt, Decision: s.Decision, DecidedBy: s.DecidedBy, DecidedAt: s.DecidedAt,
		InterventionID: s.InterventionID}
	if _, err := r.suggestions.ReplaceOne(ctx, bson.M{"_id": s.ID, "tenant_id": s.TenantID}, d, options.Replace().SetUpsert(true)); err != nil {
		return lessonplan.Internal("falha ao gravar a sugestão", err)
	}
	return nil
}

func (r *Repo) FindSuggestion(ctx context.Context, tenantID, id string) (*intervention.Suggestion, error) {
	var d suggestionDoc
	if err := r.suggestions.FindOne(ctx, bson.M{"_id": id, "tenant_id": tenantID}).Decode(&d); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, lessonplan.NotFound("sugestão não encontrada")
		}
		return nil, lessonplan.Internal("falha ao ler a sugestão", err)
	}
	return &intervention.Suggestion{ID: d.ID, TenantID: d.TenantID, ClassID: d.ClassID, Subject: d.Subject, SkillCodes: d.SkillCodes, Plan: intervention.Plan(d.Plan),
		Model: d.Model, Prompt: d.Prompt, RequestedBy: d.RequestedBy, CreatedAt: d.CreatedAt.UTC(), Decision: d.Decision, DecidedBy: d.DecidedBy,
		DecidedAt: utcPtr(d.DecidedAt), InterventionID: d.InterventionID}, nil
}

func (d skillLinkDoc) toDomain() *skilllink.Link {
	l := skilllink.Link(d)
	l.ReviewedAt, l.CreatedAt, l.UpdatedAt = utcPtr(d.ReviewedAt), d.CreatedAt.UTC(), d.UpdatedAt.UTC()
	return &l
}

func (r *Repo) SaveSkillLink(ctx context.Context, l *skilllink.Link) error {
	if _, err := r.skillLinks.ReplaceOne(ctx, bson.M{"_id": l.ID}, skillLinkDoc(*l), options.Replace().SetUpsert(true)); err != nil {
		return lessonplan.Internal("falha ao gravar a ligação", err)
	}
	return nil
}

func (r *Repo) AddSkillLinks(ctx context.Context, links []*skilllink.Link) (int, error) {
	if len(links) == 0 {
		return 0, nil
	}
	models := make([]mongo.WriteModel, 0, len(links))
	for _, l := range links {
		models = append(models, mongo.NewUpdateOneModel().SetFilter(bson.M{"_id": l.ID}).SetUpdate(bson.M{"$setOnInsert": skillLinkDoc(*l)}).SetUpsert(true))
	}
	res, err := r.skillLinks.BulkWrite(ctx, models)
	if err != nil {
		return 0, lessonplan.Internal("falha ao gravar as ligações", err)
	}
	return int(res.UpsertedCount), nil
}

func (r *Repo) FindSkillLink(ctx context.Context, id string) (*skilllink.Link, error) {
	var d skillLinkDoc
	if err := r.skillLinks.FindOne(ctx, bson.M{"_id": id}).Decode(&d); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, lessonplan.NotFound("ligação não encontrada")
		}
		return nil, lessonplan.Internal("falha ao ler a ligação", err)
	}
	return d.toDomain(), nil
}

func (r *Repo) ListSkillLinks(ctx context.Context, status skilllink.Status) ([]*skilllink.Link, error) {
	q := bson.M{}
	if status != "" {
		q["status"] = status
	}
	docs, err := findAll[skillLinkDoc](ctx, r.skillLinks, q, options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}))
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar as ligações", err)
	}
	out := make([]*skilllink.Link, 0, len(docs))
	for _, d := range docs {
		out = append(out, d.toDomain())
	}
	return out, nil
}

// eraseInvestigations encerra as investigações em andamento de um aluno
// anonimizado: a conta dele deixa de existir e ninguém responderia. O que já foi
// respondido fica, sob o código, como as notas por questão.
func (r *Repo) eraseInvestigations(ctx context.Context, tenantID, studentID string, now time.Time) (int, error) {
	list, err := r.ListInvestigations(ctx, tenantID, ports.InvestigationFilter{StudentID: studentID})
	if err != nil {
		return 0, err
	}
	for _, x := range list {
		if x.Status != investigation.StatusOpen {
			continue
		}
		if err := x.Close(now); err != nil {
			return 0, err
		}
		if err := r.UpdateInvestigation(ctx, x); err != nil {
			return 0, err
		}
	}
	return len(list), nil
}
