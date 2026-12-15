// Package store é o repositório Mongo do catálogo curricular (SPEC-001 §5.1, T-10).
//
// Só toca as collections curr_* (AR-05) e não tem nenhum método de remoção (FR-05):
// inativar é isActive:false. Todo erro do driver passa por mongox.Translate (BR-02).
package store

import (
	"context"
	"sort"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/tonnarruda/didax/backend/services/curriculum/internal/domain"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/mongox"
)

// MaxBatchIDs limita as buscas por lote de IDs (§5.5).
const MaxBatchIDs = 500

// Repo é o repositório do catálogo.
type Repo struct {
	grades   *mongo.Collection
	subjects *mongo.Collection
	matrix   *mongo.Collection
	skills   *mongo.Collection
}

// New cria o repositório sobre o banco da aplicação (BR-14).
func New(db *mongo.Database) *Repo {
	return &Repo{
		grades:   db.Collection(CollGradeLevels),
		subjects: db.Collection(CollSubjects),
		matrix:   db.Collection(CollGradeSubjects),
		skills:   db.Collection(CollBnccSkills),
	}
}

func asc(keys ...string) bson.D {
	d := bson.D{}
	for _, k := range keys {
		d = append(d, bson.E{Key: k, Value: 1})
	}
	return d
}

func unique(keys ...string) mongo.IndexModel {
	return mongo.IndexModel{Keys: asc(keys...), Options: options.Index().SetUnique(true)}
}

func plain(keys ...string) mongo.IndexModel { return mongo.IndexModel{Keys: asc(keys...)} }

// EnsureIndexes cria os índices obrigatórios da §5.1 (BR-15).
func (r *Repo) EnsureIndexes(ctx context.Context) error {
	sets := []struct {
		coll   *mongo.Collection
		models []mongo.IndexModel
	}{
		{r.grades, []mongo.IndexModel{unique("code"), plain("isActive", "sortOrder")}},
		{r.subjects, []mongo.IndexModel{unique("code"), plain("isActive", "name")}},
		{r.matrix, []mongo.IndexModel{unique("gradeLevelId", "subjectId"), plain("gradeLevelId")}},
		{r.skills, []mongo.IndexModel{unique("code"), {Keys: BnccTargetsIndex}}},
	}
	for _, s := range sets {
		if err := mongox.EnsureIndexes(ctx, s.coll, s.models); err != nil {
			return err
		}
	}
	return nil
}

// --- backoffice: upsert por código (FR-06) ------------------------------------------

// UpsertGradeLevel cria ou atualiza a série pelo código. O código, o _id e o
// createdAt nunca mudam depois de criados; o ageGroup sai do código (FR-01).
// created diz se o registro foi criado agora.
func (r *Repo) UpsertGradeLevel(ctx context.Context, code string, in domain.GradeLevelInput, now time.Time) (domain.GradeLevel, bool, error) {
	set := bson.M{
		"name": in.Name, "educationStage": string(in.EducationStage), "sortOrder": in.SortOrder,
		"isActive": in.IsActive, "updatedAt": now,
	}
	unset := bson.M{}
	if g := domain.AgeGroupForGradeCode(code); g != "" {
		set["ageGroup"] = g
	} else {
		unset["ageGroup"] = ""
	}
	update := bson.M{"$set": set, "$setOnInsert": bson.M{"_id": bson.NewObjectID(), "code": code, "createdAt": now}}
	if len(unset) > 0 {
		update["$unset"] = unset
	}
	res, err := r.grades.UpdateOne(ctx, bson.M{"code": code}, update, options.UpdateOne().SetUpsert(true))
	if err != nil {
		return domain.GradeLevel{}, false, mongox.Translate(err)
	}
	g, err := r.GradeLevelByCode(ctx, code)
	return g, res.UpsertedCount == 1, err
}

// UpsertSubject cria ou atualiza a disciplina pelo código (FR-06).
func (r *Repo) UpsertSubject(ctx context.Context, code string, in domain.SubjectInput, now time.Time) (domain.Subject, bool, error) {
	update := bson.M{
		"$set":         bson.M{"name": in.Name, "isActive": in.IsActive, "updatedAt": now},
		"$setOnInsert": bson.M{"_id": bson.NewObjectID(), "code": code, "createdAt": now},
	}
	res, err := r.subjects.UpdateOne(ctx, bson.M{"code": code}, update, options.UpdateOne().SetUpsert(true))
	if err != nil {
		return domain.Subject{}, false, mongox.Translate(err)
	}
	s, err := r.SubjectByCode(ctx, code)
	return s, res.UpsertedCount == 1, err
}

// MatrixEntry são os dados de uma entrada da matriz já com os IDs resolvidos.
type MatrixEntry struct {
	GradeLevelID         string
	SubjectID            string
	IsMandatory          bool
	WeeklyLessonsDefault int
	IsActive             bool
}

// UpsertGradeSubject cria ou atualiza a entrada da matriz pelo par (série, disciplina).
func (r *Repo) UpsertGradeSubject(ctx context.Context, e MatrixEntry, now time.Time) (domain.GradeSubject, bool, error) {
	gid, err := oid("gradeLevelId", e.GradeLevelID)
	if err != nil {
		return domain.GradeSubject{}, false, err
	}
	sid, err := oid("subjectId", e.SubjectID)
	if err != nil {
		return domain.GradeSubject{}, false, err
	}
	filter := bson.M{"gradeLevelId": gid, "subjectId": sid}
	update := bson.M{
		"$set": bson.M{
			"isMandatory": e.IsMandatory, "weeklyLessonsDefault": e.WeeklyLessonsDefault,
			"isActive": e.IsActive, "updatedAt": now,
		},
		"$setOnInsert": bson.M{"_id": bson.NewObjectID(), "createdAt": now},
	}
	res, err := r.matrix.UpdateOne(ctx, filter, update, options.UpdateOne().SetUpsert(true))
	if err != nil {
		return domain.GradeSubject{}, false, mongox.Translate(err)
	}
	var d gradeSubjectDoc
	if err := r.matrix.FindOne(ctx, filter).Decode(&d); err != nil {
		return domain.GradeSubject{}, false, mongox.Translate(err)
	}
	return d.toDomain(), res.UpsertedCount == 1, nil
}

// --- seed: só insere o que falta (BR-18) -------------------------------------------

// insertMissing grava os documentos com $setOnInsert e upsert pelo filtro: o que
// já existe não é alterado. Devolve quantos foram inseridos.
func insertMissing(ctx context.Context, coll *mongo.Collection, filters []bson.M, docs []any) (int, error) {
	if len(docs) == 0 {
		return 0, nil
	}
	models := make([]mongo.WriteModel, len(docs))
	for i := range docs {
		models[i] = mongo.NewUpdateOneModel().
			SetFilter(filters[i]).
			SetUpdate(bson.M{"$setOnInsert": docs[i]}).
			SetUpsert(true)
	}
	res, err := coll.BulkWrite(ctx, models, options.BulkWrite().SetOrdered(false))
	if err != nil {
		return 0, mongox.Translate(err)
	}
	return int(res.UpsertedCount), nil
}

// SeedGradeLevels insere as séries que faltam, identificadas pelo código.
func (r *Repo) SeedGradeLevels(ctx context.Context, items []domain.GradeLevel) (int, error) {
	filters, docs := make([]bson.M, len(items)), make([]any, len(items))
	for i, g := range items {
		id, err := oidOrNew("id", g.ID)
		if err != nil {
			return 0, err
		}
		filters[i] = bson.M{"code": g.Code}
		docs[i] = gradeLevelDoc{
			ID: id, Code: g.Code, Name: g.Name, EducationStage: string(g.EducationStage), AgeGroup: g.AgeGroup,
			SortOrder: g.SortOrder, IsActive: g.IsActive, CreatedAt: g.CreatedAt, UpdatedAt: g.UpdatedAt,
		}
	}
	return insertMissing(ctx, r.grades, filters, docs)
}

// SeedSubjects insere as disciplinas que faltam, identificadas pelo código.
func (r *Repo) SeedSubjects(ctx context.Context, items []domain.Subject) (int, error) {
	filters, docs := make([]bson.M, len(items)), make([]any, len(items))
	for i, s := range items {
		id, err := oidOrNew("id", s.ID)
		if err != nil {
			return 0, err
		}
		filters[i] = bson.M{"code": s.Code}
		docs[i] = subjectDoc{ID: id, Code: s.Code, Name: s.Name, IsActive: s.IsActive, CreatedAt: s.CreatedAt, UpdatedAt: s.UpdatedAt}
	}
	return insertMissing(ctx, r.subjects, filters, docs)
}

// SeedGradeSubjects insere as entradas da matriz que faltam, identificadas pelo par.
func (r *Repo) SeedGradeSubjects(ctx context.Context, items []domain.GradeSubject) (int, error) {
	filters, docs := make([]bson.M, len(items)), make([]any, len(items))
	for i, e := range items {
		id, err := oidOrNew("id", e.ID)
		if err != nil {
			return 0, err
		}
		gid, err := oid("gradeLevelId", e.GradeLevelID)
		if err != nil {
			return 0, err
		}
		sid, err := oid("subjectId", e.SubjectID)
		if err != nil {
			return 0, err
		}
		filters[i] = bson.M{"gradeLevelId": gid, "subjectId": sid}
		docs[i] = gradeSubjectDoc{
			ID: id, GradeLevelID: gid, SubjectID: sid, IsMandatory: e.IsMandatory, WeeklyLessonsDefault: e.WeeklyLessonsDefault,
			IsActive: e.IsActive, CreatedAt: e.CreatedAt, UpdatedAt: e.UpdatedAt,
		}
	}
	return insertMissing(ctx, r.matrix, filters, docs)
}

// SeedBnccSkills insere as habilidades que faltam, identificadas pelo código.
func (r *Repo) SeedBnccSkills(ctx context.Context, items []domain.BnccSkill) (int, error) {
	filters, docs := make([]bson.M, len(items)), make([]any, len(items))
	for i, s := range items {
		id, err := oidOrNew("id", s.ID)
		if err != nil {
			return 0, err
		}
		targets := make([]targetDoc, len(s.Targets))
		for j, t := range s.Targets {
			gid, err := oid("targets.gradeLevelId", t.GradeLevelID)
			if err != nil {
				return 0, err
			}
			sid, err := oid("targets.subjectId", t.SubjectID)
			if err != nil {
				return 0, err
			}
			targets[j] = targetDoc{GradeLevelID: gid, SubjectID: sid}
		}
		filters[i] = bson.M{"code": s.Code}
		docs[i] = bnccSkillDoc{
			ID: id, Code: s.Code, Stage: s.Stage, BnccComponent: s.BnccComponent, AgeGroup: s.AgeGroup,
			Description: s.Description, Targets: targets, IsActive: s.IsActive, CreatedAt: s.CreatedAt, UpdatedAt: s.UpdatedAt,
		}
	}
	return insertMissing(ctx, r.skills, filters, docs)
}

// --- leitura -------------------------------------------------------------------------

func findAll[D any](ctx context.Context, coll *mongo.Collection, filter any, opts ...options.Lister[options.FindOptions]) ([]D, error) {
	cur, err := coll.Find(ctx, filter, opts...)
	if err != nil {
		return nil, mongox.Translate(err)
	}
	var out []D
	if err := cur.All(ctx, &out); err != nil {
		return nil, mongox.Translate(err)
	}
	return out, nil
}

// ListActiveGradeLevels devolve as séries ativas por sortOrder (§5.4).
func (r *Repo) ListActiveGradeLevels(ctx context.Context) ([]domain.GradeLevel, error) {
	docs, err := findAll[gradeLevelDoc](ctx, r.grades, bson.M{"isActive": true},
		options.Find().SetSort(bson.D{{Key: "sortOrder", Value: 1}, {Key: "code", Value: 1}}))
	if err != nil {
		return nil, err
	}
	out := make([]domain.GradeLevel, len(docs))
	for i, d := range docs {
		out[i] = d.toDomain()
	}
	return out, nil
}

// GradeLevelByID devolve a série, ativa ou não. Inexistente → errs.NotFound.
func (r *Repo) GradeLevelByID(ctx context.Context, id string) (domain.GradeLevel, error) {
	objID, err := oid("gradeLevelId", id)
	if err != nil {
		return domain.GradeLevel{}, err
	}
	return r.oneGrade(ctx, bson.M{"_id": objID})
}

// GradeLevelByCode devolve a série pelo código, ativa ou não.
func (r *Repo) GradeLevelByCode(ctx context.Context, code string) (domain.GradeLevel, error) {
	return r.oneGrade(ctx, bson.M{"code": code})
}

func (r *Repo) oneGrade(ctx context.Context, filter bson.M) (domain.GradeLevel, error) {
	var d gradeLevelDoc
	if err := r.grades.FindOne(ctx, filter).Decode(&d); err != nil {
		return domain.GradeLevel{}, notFound(err, "série não encontrada")
	}
	return d.toDomain(), nil
}

// SubjectByCode devolve a disciplina pelo código, ativa ou não.
func (r *Repo) SubjectByCode(ctx context.Context, code string) (domain.Subject, error) {
	var d subjectDoc
	if err := r.subjects.FindOne(ctx, bson.M{"code": code}).Decode(&d); err != nil {
		return domain.Subject{}, notFound(err, "disciplina não encontrada")
	}
	return d.toDomain(), nil
}

// GradeLevelsByIDs devolve as séries encontradas, ativas ou não (§5.5).
func (r *Repo) GradeLevelsByIDs(ctx context.Context, ids []string) (map[string]domain.GradeLevel, error) {
	if len(ids) > MaxBatchIDs {
		return nil, errs.NewInvalid("ids", errs.ReasonOutOfRange)
	}
	docs, err := findAll[gradeLevelDoc](ctx, r.grades, bson.M{"_id": bson.M{"$in": oids(ids)}})
	if err != nil {
		return nil, err
	}
	out := make(map[string]domain.GradeLevel, len(docs))
	for _, d := range docs {
		out[d.ID.Hex()] = d.toDomain()
	}
	return out, nil
}

// SubjectsByIDs devolve as disciplinas encontradas, ativas ou não (§5.5).
func (r *Repo) SubjectsByIDs(ctx context.Context, ids []string) (map[string]domain.Subject, error) {
	if len(ids) > MaxBatchIDs {
		return nil, errs.NewInvalid("ids", errs.ReasonOutOfRange)
	}
	docs, err := findAll[subjectDoc](ctx, r.subjects, bson.M{"_id": bson.M{"$in": oids(ids)}})
	if err != nil {
		return nil, err
	}
	out := make(map[string]domain.Subject, len(docs))
	for _, d := range docs {
		out[d.ID.Hex()] = d.toDomain()
	}
	return out, nil
}

// AllGradeLevels e AllSubjects devolvem os catálogos inteiros, ativos ou não
// (resolução de códigos no seed e no backoffice).
func (r *Repo) AllGradeLevels(ctx context.Context) ([]domain.GradeLevel, error) {
	docs, err := findAll[gradeLevelDoc](ctx, r.grades, bson.M{})
	if err != nil {
		return nil, err
	}
	out := make([]domain.GradeLevel, len(docs))
	for i, d := range docs {
		out[i] = d.toDomain()
	}
	return out, nil
}

// AllSubjects: ver AllGradeLevels.
func (r *Repo) AllSubjects(ctx context.Context) ([]domain.Subject, error) {
	docs, err := findAll[subjectDoc](ctx, r.subjects, bson.M{})
	if err != nil {
		return nil, err
	}
	out := make([]domain.Subject, len(docs))
	for i, d := range docs {
		out[i] = d.toDomain()
	}
	return out, nil
}

// MatrixForGrade devolve todas as entradas da matriz da série, ativas ou não
// (a validação distingue NOT_IN_MATRIX de INACTIVE).
func (r *Repo) MatrixForGrade(ctx context.Context, gradeLevelID string) ([]domain.GradeSubject, error) {
	gid, err := oid("gradeLevelId", gradeLevelID)
	if err != nil {
		return nil, err
	}
	docs, err := findAll[gradeSubjectDoc](ctx, r.matrix, bson.M{"gradeLevelId": gid})
	if err != nil {
		return nil, err
	}
	out := make([]domain.GradeSubject, len(docs))
	for i, d := range docs {
		out[i] = d.toDomain()
	}
	return out, nil
}

// ActiveSubjectsForGrade devolve as disciplinas ativas com entrada de matriz ativa
// na série, por nome (§5.4). Duas consultas no próprio serviço.
func (r *Repo) ActiveSubjectsForGrade(ctx context.Context, gradeLevelID string) ([]domain.SubjectInGrade, error) {
	gid, err := oid("gradeLevelId", gradeLevelID)
	if err != nil {
		return nil, err
	}
	entries, err := findAll[gradeSubjectDoc](ctx, r.matrix, bson.M{"gradeLevelId": gid, "isActive": true})
	if err != nil || len(entries) == 0 {
		return nil, err
	}
	bySubject := make(map[bson.ObjectID]gradeSubjectDoc, len(entries))
	ids := make([]bson.ObjectID, 0, len(entries))
	for _, e := range entries {
		bySubject[e.SubjectID] = e
		ids = append(ids, e.SubjectID)
	}
	subjects, err := findAll[subjectDoc](ctx, r.subjects, bson.M{"_id": bson.M{"$in": ids}, "isActive": true})
	if err != nil {
		return nil, err
	}
	out := make([]domain.SubjectInGrade, 0, len(subjects))
	for _, s := range subjects {
		e := bySubject[s.ID]
		out = append(out, domain.SubjectInGrade{Subject: s.toDomain(), IsMandatory: e.IsMandatory, WeeklyLessonsDefault: e.WeeklyLessonsDefault})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].Code < out[j].Code
	})
	return out, nil
}

// bnccFilter monta o filtro da consulta BNCC: com disciplina, o mesmo alvo precisa
// casar série e disciplina ($elemMatch); sem disciplina, basta a série.
func bnccFilter(gid bson.ObjectID, subjectID string) (bson.M, error) {
	filter := bson.M{"isActive": true}
	if subjectID == "" {
		filter["targets.gradeLevelId"] = gid
		return filter, nil
	}
	sid, err := oid("subjectId", subjectID)
	if err != nil {
		return nil, err
	}
	filter["targets"] = bson.M{"$elemMatch": bson.M{"gradeLevelId": gid, "subjectId": sid}}
	return filter, nil
}

// BnccTargetsIndex é o índice da consulta BNCC (NF-03).
var BnccTargetsIndex = asc("targets.gradeLevelId", "targets.subjectId")

// bnccFindOptions fixa o índice dos alvos: sem o hint, o planejador pode preferir
// code_1 para evitar a ordenação e percorrer o índice inteiro (NF-03).
func bnccFindOptions() *options.FindOptionsBuilder {
	return options.Find().SetSort(bson.D{{Key: "code", Value: 1}}).SetHint(BnccTargetsIndex)
}

// ListBnccSkills devolve as habilidades ativas da série (e da disciplina, se
// informada), por código (§5.4). A ordem por grupo etário da EI é do caso de uso.
func (r *Repo) ListBnccSkills(ctx context.Context, gradeLevelID, subjectID string) ([]domain.BnccSkill, error) {
	gid, err := oid("gradeLevelId", gradeLevelID)
	if err != nil {
		return nil, err
	}
	filter, err := bnccFilter(gid, subjectID)
	if err != nil {
		return nil, err
	}
	docs, err := findAll[bnccSkillDoc](ctx, r.skills, filter, bnccFindOptions())
	if err != nil {
		return nil, err
	}
	out := make([]domain.BnccSkill, len(docs))
	for i, d := range docs {
		out[i] = d.toDomain()
	}
	return out, nil
}

// Counts devolve quantos documentos há em cada collection (log do seed, testes).
func (r *Repo) Counts(ctx context.Context) (map[string]int64, error) {
	out := map[string]int64{}
	for _, c := range []*mongo.Collection{r.grades, r.subjects, r.matrix, r.skills} {
		n, err := c.CountDocuments(ctx, bson.M{})
		if err != nil {
			return nil, mongox.Translate(err)
		}
		out[c.Name()] = n
	}
	return out, nil
}

func notFound(err error, message string) error {
	err = mongox.Translate(err)
	if e, ok := errs.As(err); ok && e.Kind == errs.NotFound && e.Message == "" {
		return errs.Wrap(errs.NotFound, message, e.Cause)
	}
	return err
}
