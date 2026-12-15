package store

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/tonnarruda/didax/backend/services/curriculum/internal/domain"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/mongox"
	"github.com/tonnarruda/didax/backend/shared/mongox/mongotest"
)

var (
	t0 = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	t1 = t0.Add(time.Hour)
)

func newRepo(t *testing.T) (*Repo, *mongo.Database) {
	t.Helper()
	db := mongotest.Database(t)
	r := New(db)
	if err := r.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	return r, db
}

// fixture: séries EF2_06, EF2_07 (inativa depois se preciso), EI_INF5; disciplinas
// POR, MAT, ING; matriz e habilidades com IDs conhecidos.
type fixture struct {
	g6, g7, ei5, por, mat, ing string
}

func seedFixture(t *testing.T, r *Repo) fixture {
	t.Helper()
	ctx := context.Background()
	f := fixture{
		g6: bson.NewObjectID().Hex(), g7: bson.NewObjectID().Hex(), ei5: bson.NewObjectID().Hex(),
		por: bson.NewObjectID().Hex(), mat: bson.NewObjectID().Hex(), ing: bson.NewObjectID().Hex(),
	}
	grades := []domain.GradeLevel{
		{ID: f.g6, Code: "EF2_06", Name: "6º ano", EducationStage: domain.StageEF2, SortOrder: 11, IsActive: true, CreatedAt: t0, UpdatedAt: t0},
		{ID: f.g7, Code: "EF2_07", Name: "7º ano", EducationStage: domain.StageEF2, SortOrder: 12, IsActive: true, CreatedAt: t0, UpdatedAt: t0},
		{ID: f.ei5, Code: "EI_INF5", Name: "Infantil 5", EducationStage: domain.StageEI, AgeGroup: "03", SortOrder: 5, IsActive: true, CreatedAt: t0, UpdatedAt: t0},
	}
	subjects := []domain.Subject{
		{ID: f.por, Code: "POR", Name: "Língua Portuguesa", IsActive: true, CreatedAt: t0, UpdatedAt: t0},
		{ID: f.mat, Code: "MAT", Name: "Matemática", IsActive: true, CreatedAt: t0, UpdatedAt: t0},
		{ID: f.ing, Code: "ING", Name: "Inglês", IsActive: true, CreatedAt: t0, UpdatedAt: t0},
	}
	matrix := []domain.GradeSubject{
		{GradeLevelID: f.g6, SubjectID: f.por, IsMandatory: true, WeeklyLessonsDefault: 5, IsActive: true, CreatedAt: t0, UpdatedAt: t0},
		{GradeLevelID: f.g6, SubjectID: f.mat, IsMandatory: true, WeeklyLessonsDefault: 5, IsActive: true, CreatedAt: t0, UpdatedAt: t0},
		{GradeLevelID: f.g6, SubjectID: f.ing, IsMandatory: false, WeeklyLessonsDefault: 2, IsActive: true, CreatedAt: t0, UpdatedAt: t0},
	}
	skills := []domain.BnccSkill{
		// Armadilha do $elemMatch: (6º, POR) e (7º, MAT) não pode casar (6º, MAT).
		skill("EF67XX01", domain.Target{GradeLevelID: f.g6, SubjectID: f.por}, domain.Target{GradeLevelID: f.g7, SubjectID: f.mat}),
		skill("EF06LP01", domain.Target{GradeLevelID: f.g6, SubjectID: f.por}),
		skill("EF06MA01", domain.Target{GradeLevelID: f.g6, SubjectID: f.mat}),
		skill("EF07MA01", domain.Target{GradeLevelID: f.g7, SubjectID: f.mat}),
	}
	for _, n := range []struct {
		name string
		fn   func() (int, error)
		want int
	}{
		{"séries", func() (int, error) { return r.SeedGradeLevels(ctx, grades) }, 3},
		{"disciplinas", func() (int, error) { return r.SeedSubjects(ctx, subjects) }, 3},
		{"matriz", func() (int, error) { return r.SeedGradeSubjects(ctx, matrix) }, 3},
		{"habilidades", func() (int, error) { return r.SeedBnccSkills(ctx, skills) }, 4},
	} {
		got, err := n.fn()
		if err != nil || got != n.want {
			t.Fatalf("seed de %s: %d %v, quero %d", n.name, got, err, n.want)
		}
	}
	return f
}

func skill(code string, targets ...domain.Target) domain.BnccSkill {
	return domain.BnccSkill{Code: code, Stage: "EF", BnccComponent: "LP", Description: "d " + code, Targets: targets, IsActive: true, CreatedAt: t0, UpdatedAt: t0}
}

func skillCodes(ss []domain.BnccSkill) string {
	var out []string
	for _, s := range ss {
		out = append(out, s.Code)
	}
	return strings.Join(out, ",")
}

// --- índices (§5.1, BR-15) ---------------------------------------------------------

func TestIntegrationIndexes(t *testing.T) {
	r, db := newRepo(t)
	if err := r.EnsureIndexes(context.Background()); err != nil {
		t.Fatalf("2ª execução: %v", err)
	}
	want := map[string][]string{
		CollGradeLevels:   {"code_1 unique", "isActive_1_sortOrder_1"},
		CollSubjects:      {"code_1 unique", "isActive_1_name_1"},
		CollGradeSubjects: {"gradeLevelId_1_subjectId_1 unique", "gradeLevelId_1"},
		CollBnccSkills:    {"code_1 unique", "targets.gradeLevelId_1_targets.subjectId_1"},
	}
	for coll, idx := range want {
		cur, err := db.Collection(coll).Indexes().List(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		var specs []bson.M
		if err := cur.All(context.Background(), &specs); err != nil {
			t.Fatal(err)
		}
		got := map[string]bool{}
		for _, s := range specs {
			name := s["name"].(string)
			if u, _ := s["unique"].(bool); u {
				name += " unique"
			}
			got[name] = true
		}
		for _, w := range idx {
			if !got[w] {
				t.Errorf("%s: índice %q ausente (tem %v)", coll, w, got)
			}
		}
	}
}

// --- backoffice ------------------------------------------------------------------------

func TestIntegrationUpsertGradeLevel(t *testing.T) {
	r, _ := newRepo(t)
	ctx := context.Background()
	in := domain.GradeLevelInput{Name: "Infantil 5", EducationStage: domain.StageEI, SortOrder: 5, IsActive: true}

	g, created, err := r.UpsertGradeLevel(ctx, "EI_INF5", in, t0)
	if err != nil || !created {
		t.Fatalf("criar: created=%v err=%v", created, err)
	}
	if g.Code != "EI_INF5" || g.AgeGroup != "03" || !g.CreatedAt.Equal(t0) || !g.UpdatedAt.Equal(t0) || g.ID == "" {
		t.Fatalf("criada = %+v", g)
	}

	in.Name, in.IsActive = "Pré II", false
	g2, created, err := r.UpsertGradeLevel(ctx, "EI_INF5", in, t1)
	if err != nil || created {
		t.Fatalf("atualizar: created=%v err=%v", created, err)
	}
	if g2.ID != g.ID || g2.Code != "EI_INF5" || g2.Name != "Pré II" || g2.IsActive || !g2.CreatedAt.Equal(t0) || !g2.UpdatedAt.Equal(t1) {
		t.Fatalf("atualizada = %+v", g2)
	}

	ef, _, err := r.UpsertGradeLevel(ctx, "EF2_06", domain.GradeLevelInput{Name: "6º ano", EducationStage: domain.StageEF2, SortOrder: 11, IsActive: true}, t0)
	if err != nil || ef.AgeGroup != "" {
		t.Fatalf("série de EF com ageGroup %q (%v)", ef.AgeGroup, err)
	}
}

func TestIntegrationUpsertSubject(t *testing.T) {
	r, _ := newRepo(t)
	ctx := context.Background()
	s, created, err := r.UpsertSubject(ctx, "POR", domain.SubjectInput{Name: "Língua Portuguesa", IsActive: true}, t0)
	if err != nil || !created || s.Name != "Língua Portuguesa" {
		t.Fatalf("criar: %+v %v %v", s, created, err)
	}
	s2, created, err := r.UpsertSubject(ctx, "POR", domain.SubjectInput{Name: "Português", IsActive: false}, t1)
	if err != nil || created || s2.ID != s.ID || s2.Name != "Português" || s2.IsActive || !s2.CreatedAt.Equal(t0) {
		t.Fatalf("atualizar: %+v %v %v", s2, created, err)
	}
}

func TestIntegrationUpsertGradeSubject(t *testing.T) {
	r, _ := newRepo(t)
	f := seedFixture(t, r)
	ctx := context.Background()

	e, created, err := r.UpsertGradeSubject(ctx, MatrixEntry{GradeLevelID: f.g7, SubjectID: f.por, IsMandatory: true, WeeklyLessonsDefault: 4, IsActive: true}, t1)
	if err != nil || !created || e.WeeklyLessonsDefault != 4 {
		t.Fatalf("criar: %+v %v %v", e, created, err)
	}
	e2, created, err := r.UpsertGradeSubject(ctx, MatrixEntry{GradeLevelID: f.g7, SubjectID: f.por, IsMandatory: false, WeeklyLessonsDefault: 3, IsActive: false}, t1.Add(time.Hour))
	if err != nil || created || e2.ID != e.ID || e2.IsMandatory || e2.WeeklyLessonsDefault != 3 || e2.IsActive || !e2.CreatedAt.Equal(t1) {
		t.Fatalf("atualizar: %+v %v %v", e2, created, err)
	}
	for _, bad := range []MatrixEntry{{GradeLevelID: "x", SubjectID: f.por}, {GradeLevelID: f.g7, SubjectID: "x"}} {
		if _, _, err := r.UpsertGradeSubject(ctx, bad, t1); !errs.Is(err, errs.Invalid) {
			t.Errorf("%+v: erro = %v, quero Invalid", bad, err)
		}
	}
}

// --- seed (BR-18) ------------------------------------------------------------------

func TestIntegrationSeedOnlyInsertsMissing(t *testing.T) {
	r, _ := newRepo(t)
	f := seedFixture(t, r)
	ctx := context.Background()

	// Backoffice inativa ING e renomeia o 6º ano.
	if _, _, err := r.UpsertSubject(ctx, "ING", domain.SubjectInput{Name: "Inglês", IsActive: false}, t1); err != nil {
		t.Fatal(err)
	}
	if _, _, err := r.UpsertGradeLevel(ctx, "EF2_06", domain.GradeLevelInput{Name: "6º ano (renomeado)", EducationStage: domain.StageEF2, SortOrder: 11, IsActive: true}, t1); err != nil {
		t.Fatal(err)
	}
	before, _ := r.Counts(ctx)

	// Seed de novo, com os dados originais e um item novo.
	n, err := r.SeedSubjects(ctx, []domain.Subject{
		{Code: "ING", Name: "Inglês", IsActive: true, CreatedAt: t0, UpdatedAt: t0},
		{Code: "ART", Name: "Arte", IsActive: true, CreatedAt: t0, UpdatedAt: t0},
	})
	if err != nil || n != 1 {
		t.Fatalf("seed: inseridos=%d err=%v, quero 1 (só ART)", n, err)
	}
	if n, err := r.SeedGradeLevels(ctx, []domain.GradeLevel{{Code: "EF2_06", Name: "6º ano", EducationStage: domain.StageEF2, SortOrder: 11, IsActive: true}}); err != nil || n != 0 {
		t.Fatalf("seed de série existente: %d %v", n, err)
	}

	ing, _ := r.SubjectByCode(ctx, "ING")
	if ing.IsActive {
		t.Fatal("seed reativou ING inativada no backoffice (AC-02)")
	}
	g6, _ := r.GradeLevelByID(ctx, f.g6)
	if g6.Name != "6º ano (renomeado)" {
		t.Fatalf("seed sobrescreveu o nome: %q", g6.Name)
	}
	after, _ := r.Counts(ctx)
	if after[CollSubjects] != before[CollSubjects]+1 || after[CollGradeLevels] != before[CollGradeLevels] {
		t.Fatalf("contagens antes=%v depois=%v", before, after)
	}
}

func TestIntegrationSeedRejectsBadIDs(t *testing.T) {
	r, _ := newRepo(t)
	ctx := context.Background()
	if _, err := r.SeedGradeSubjects(ctx, []domain.GradeSubject{{GradeLevelID: "x", SubjectID: bson.NewObjectID().Hex()}}); !errs.Is(err, errs.Invalid) {
		t.Errorf("matriz com série inválida: %v", err)
	}
	if _, err := r.SeedBnccSkills(ctx, []domain.BnccSkill{skill("EF06LP01", domain.Target{GradeLevelID: "x", SubjectID: "y"})}); !errs.Is(err, errs.Invalid) {
		t.Errorf("habilidade com alvo inválido: %v", err)
	}
	if n, err := r.SeedBnccSkills(ctx, nil); err != nil || n != 0 {
		t.Errorf("lista vazia: %d %v", n, err)
	}
}

// --- unicidade (AC-09) ----------------------------------------------------------------

// Nenhum método do repositório insere sem upsert; o que garante a unicidade é o
// índice. Um documento duplicado gravado direto na collection é recusado e vira Conflict.
func TestIntegrationAC09UniqueIndexIsConflict(t *testing.T) {
	r, db := newRepo(t)
	seedFixture(t, r)
	ctx := context.Background()
	for coll, doc := range map[string]bson.M{
		CollGradeLevels: {"code": "EF2_06"},
		CollSubjects:    {"code": "POR"},
		CollBnccSkills:  {"code": "EF06LP01"},
	} {
		_, err := db.Collection(coll).InsertOne(ctx, doc)
		if got := mongox.Translate(err); !errs.Is(got, errs.Conflict) {
			t.Errorf("%s duplicado: %v, quero Conflict", coll, got)
		}
	}
}

func TestIntegrationConcurrentUpsertsSameCode(t *testing.T) {
	r, db := newRepo(t)
	ctx := context.Background()
	var wg sync.WaitGroup
	errsCh := make(chan error, 20)
	for i := range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _, err := r.UpsertSubject(ctx, "MAT", domain.SubjectInput{Name: fmt.Sprintf("Matemática %d", i), IsActive: true}, t0)
			errsCh <- err
		}()
	}
	wg.Wait()
	close(errsCh)
	for err := range errsCh {
		if err != nil && !errs.Is(err, errs.Conflict) {
			t.Errorf("erro inesperado: %v", err)
		}
	}
	n, _ := db.Collection(CollSubjects).CountDocuments(ctx, bson.M{"code": "MAT"})
	if n != 1 {
		t.Fatalf("%d documentos com código MAT, quero 1", n)
	}
}

// --- leitura ---------------------------------------------------------------------------

func TestIntegrationGradeLevelReads(t *testing.T) {
	r, _ := newRepo(t)
	f := seedFixture(t, r)
	ctx := context.Background()
	if _, _, err := r.UpsertGradeLevel(ctx, "EF2_07", domain.GradeLevelInput{Name: "7º ano", EducationStage: domain.StageEF2, SortOrder: 12, IsActive: false}, t1); err != nil {
		t.Fatal(err)
	}

	active, err := r.ListActiveGradeLevels(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var codes []string
	for _, g := range active {
		codes = append(codes, g.Code)
	}
	if strings.Join(codes, ",") != "EI_INF5,EF2_06" {
		t.Fatalf("ativas = %v, quero EI_INF5,EF2_06 (sortOrder, sem a inativa)", codes)
	}

	if g, err := r.GradeLevelByID(ctx, f.g7); err != nil || g.IsActive {
		t.Fatalf("por ID inclui inativa: %+v %v", g, err)
	}
	_, err = r.GradeLevelByID(ctx, bson.NewObjectID().Hex())
	if e, ok := errs.As(err); !ok || e.Kind != errs.NotFound || e.Message != "série não encontrada" {
		t.Fatalf("inexistente: %v", err)
	}
	if _, err := r.GradeLevelByID(ctx, "abc"); !errs.Is(err, errs.Invalid) {
		t.Fatalf("ID mal formado: %v", err)
	}
	if _, err := r.SubjectByCode(ctx, "XYZ"); !errs.Is(err, errs.NotFound) {
		t.Fatalf("disciplina inexistente: %v", err)
	}

	all, _ := r.AllGradeLevels(ctx)
	subs, _ := r.AllSubjects(ctx)
	if len(all) != 3 || len(subs) != 3 {
		t.Fatalf("All*: %d séries, %d disciplinas", len(all), len(subs))
	}
}

func TestIntegrationByIDs(t *testing.T) {
	r, _ := newRepo(t)
	f := seedFixture(t, r)
	ctx := context.Background()
	if _, _, err := r.UpsertSubject(ctx, "ING", domain.SubjectInput{Name: "Inglês", IsActive: false}, t1); err != nil {
		t.Fatal(err)
	}

	subs, err := r.SubjectsByIDs(ctx, []string{f.por, f.ing, f.por, "mal-formado", bson.NewObjectID().Hex()})
	if err != nil {
		t.Fatal(err)
	}
	if len(subs) != 2 || subs[f.por].Code != "POR" || subs[f.ing].IsActive {
		t.Fatalf("SubjectsByIDs = %v (inclui inativa, ignora inválido, duplicado e inexistente)", subs)
	}
	grades, err := r.GradeLevelsByIDs(ctx, []string{f.g6, f.ei5})
	if err != nil || len(grades) != 2 || grades[f.ei5].AgeGroup != "03" {
		t.Fatalf("GradeLevelsByIDs = %v %v", grades, err)
	}

	tooMany := make([]string, MaxBatchIDs+1)
	for i := range tooMany {
		tooMany[i] = bson.NewObjectID().Hex()
	}
	if _, err := r.SubjectsByIDs(ctx, tooMany); !errs.Is(err, errs.Invalid) {
		t.Errorf("SubjectsByIDs com %d: %v", len(tooMany), err)
	}
	if _, err := r.GradeLevelsByIDs(ctx, tooMany); !errs.Is(err, errs.Invalid) {
		t.Errorf("GradeLevelsByIDs com %d: %v", len(tooMany), err)
	}
	if got, err := r.SubjectsByIDs(ctx, tooMany[:MaxBatchIDs]); err != nil || len(got) != 0 {
		t.Errorf("no limite: %v %v", got, err)
	}
}

func TestIntegrationSubjectsForGrade(t *testing.T) {
	r, _ := newRepo(t)
	f := seedFixture(t, r)
	ctx := context.Background()

	got, err := r.ActiveSubjectsForGrade(ctx, f.g6)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, s := range got {
		names = append(names, fmt.Sprintf("%s:%v:%d", s.Code, s.IsMandatory, s.WeeklyLessonsDefault))
	}
	// Ordem por nome: Inglês, Língua Portuguesa, Matemática.
	if strings.Join(names, " ") != "ING:false:2 POR:true:5 MAT:true:5" {
		t.Fatalf("disciplinas = %v", names)
	}

	// Disciplina inativa e entrada de matriz inativa saem da lista.
	if _, _, err := r.UpsertSubject(ctx, "ING", domain.SubjectInput{Name: "Inglês", IsActive: false}, t1); err != nil {
		t.Fatal(err)
	}
	if _, _, err := r.UpsertGradeSubject(ctx, MatrixEntry{GradeLevelID: f.g6, SubjectID: f.mat, IsMandatory: true, WeeklyLessonsDefault: 5, IsActive: false}, t1); err != nil {
		t.Fatal(err)
	}
	got, _ = r.ActiveSubjectsForGrade(ctx, f.g6)
	if len(got) != 1 || got[0].Code != "POR" {
		t.Fatalf("depois de inativar: %+v", got)
	}
	// MatrixForGrade traz todas, inclusive inativas.
	m, err := r.MatrixForGrade(ctx, f.g6)
	if err != nil || len(m) != 3 {
		t.Fatalf("MatrixForGrade = %d %v", len(m), err)
	}
	if got, err := r.ActiveSubjectsForGrade(ctx, f.g7); err != nil || len(got) != 0 {
		t.Fatalf("série sem matriz: %v %v", got, err)
	}
	if _, err := r.ActiveSubjectsForGrade(ctx, "x"); !errs.Is(err, errs.Invalid) {
		t.Fatalf("ID mal formado: %v", err)
	}
	if _, err := r.MatrixForGrade(ctx, "x"); !errs.Is(err, errs.Invalid) {
		t.Fatalf("ID mal formado: %v", err)
	}
}

func TestIntegrationListBnccSkills(t *testing.T) {
	r, db := newRepo(t)
	f := seedFixture(t, r)
	ctx := context.Background()

	cases := []struct {
		grade, subject, want string
	}{
		{f.g6, f.por, "EF06LP01,EF67XX01"},
		{f.g6, f.mat, "EF06MA01"}, // EF67XX01 tem (6º,POR) e (7º,MAT): não casa (6º,MAT)
		{f.g7, f.mat, "EF07MA01,EF67XX01"},
		{f.g6, "", "EF06LP01,EF06MA01,EF67XX01"},
		{f.ei5, "", ""},
	}
	for _, c := range cases {
		got, err := r.ListBnccSkills(ctx, c.grade, c.subject)
		if err != nil {
			t.Fatal(err)
		}
		if skillCodes(got) != c.want {
			t.Errorf("(%s,%s) = %q, quero %q", c.grade, c.subject, skillCodes(got), c.want)
		}
	}

	// Inativa sai da consulta.
	if _, err := db.Collection(CollBnccSkills).UpdateOne(ctx, bson.M{"code": "EF06LP01"}, bson.M{"$set": bson.M{"isActive": false}}); err != nil {
		t.Fatal(err)
	}
	if got, _ := r.ListBnccSkills(ctx, f.g6, f.por); skillCodes(got) != "EF67XX01" {
		t.Fatalf("com inativa: %q", skillCodes(got))
	}

	// Ida e volta preserva os campos.
	got, _ := r.ListBnccSkills(ctx, f.g7, f.mat)
	s := got[1]
	if s.Code != "EF67XX01" || len(s.Targets) != 2 || s.Targets[1] != (domain.Target{GradeLevelID: f.g7, SubjectID: f.mat}) || s.Description != "d EF67XX01" || !s.CreatedAt.Equal(t0) {
		t.Fatalf("habilidade = %+v", s)
	}

	for _, bad := range [][2]string{{"x", ""}, {f.g6, "y"}} {
		if _, err := r.ListBnccSkills(ctx, bad[0], bad[1]); !errs.Is(err, errs.Invalid) {
			t.Errorf("%v: %v", bad, err)
		}
	}
}

// NF-03: a consulta BNCC usa o índice dos alvos, sem COLLSCAN.
func TestIntegrationNF03BnccQueryUsesTargetsIndex(t *testing.T) {
	r, db := newRepo(t)
	f := seedFixture(t, r)
	gid, _ := bson.ObjectIDFromHex(f.g6)
	for _, subject := range []string{f.por, ""} {
		filter, err := bnccFilter(gid, subject)
		if err != nil {
			t.Fatal(err)
		}
		cmd := bson.D{
			{Key: "explain", Value: bson.D{
				{Key: "find", Value: CollBnccSkills},
				{Key: "filter", Value: filter},
				{Key: "sort", Value: bson.D{{Key: "code", Value: 1}}},
				{Key: "hint", Value: BnccTargetsIndex},
			}},
			{Key: "verbosity", Value: "queryPlanner"},
		}
		var res bson.M
		if err := db.RunCommand(context.Background(), cmd).Decode(&res); err != nil {
			t.Fatal(err)
		}
		plan, err := bson.MarshalExtJSON(res["queryPlanner"], false, false)
		if err != nil {
			t.Fatal(err)
		}
		p := string(plan)
		if !strings.Contains(p, "winningPlan") {
			t.Fatalf("explain sem winningPlan: %s", p)
		}
		if !strings.Contains(p, "IXSCAN") || !strings.Contains(p, "targets.gradeLevelId_1_targets.subjectId_1") || strings.Contains(p, "COLLSCAN") {
			t.Errorf("disciplina=%q: plano sem o índice dos alvos: %s", subject, p)
		}
	}
	// A consulta real (ListBnccSkills) usa o mesmo hint e a mesma ordenação do explain.
	var o options.FindOptions
	for _, set := range bnccFindOptions().List() {
		if err := set(&o); err != nil {
			t.Fatal(err)
		}
	}
	if !reflect.DeepEqual(o.Hint, BnccTargetsIndex) || !reflect.DeepEqual(o.Sort, bson.D{{Key: "code", Value: 1}}) {
		t.Fatalf("opções da consulta: hint=%v sort=%v", o.Hint, o.Sort)
	}
}

func TestIntegrationCounts(t *testing.T) {
	r, _ := newRepo(t)
	seedFixture(t, r)
	got, err := r.Counts(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int64{CollGradeLevels: 3, CollSubjects: 3, CollGradeSubjects: 3, CollBnccSkills: 4}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Counts = %v, quero %v", got, want)
	}
}

// --- FR-05: nenhum método de remoção ------------------------------------------------

func TestFR05RepoHasNoDeleteMethods(t *testing.T) {
	typ := reflect.TypeOf(&Repo{})
	for i := range typ.NumMethod() {
		name := strings.ToLower(typ.Method(i).Name)
		for _, bad := range []string{"delete", "remove", "drop", "purge", "clear"} {
			if strings.Contains(name, bad) {
				t.Errorf("Repo.%s parece remover dados (FR-05)", typ.Method(i).Name)
			}
		}
	}
	if typ.NumMethod() < 10 {
		t.Fatalf("só %d métodos: a reflexão não viu o repositório", typ.NumMethod())
	}
}
