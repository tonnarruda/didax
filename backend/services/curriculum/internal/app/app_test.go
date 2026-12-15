package app

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/tonnarruda/didax/backend/services/curriculum/api"
	"github.com/tonnarruda/didax/backend/services/curriculum/internal/domain"
	"github.com/tonnarruda/didax/backend/services/curriculum/internal/seed"
	"github.com/tonnarruda/didax/backend/services/curriculum/internal/store"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/mongox/mongotest"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

var t0 = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

func fields(t *testing.T, err error) string {
	t.Helper()
	e, ok := errs.As(err)
	if !ok || e.Kind != errs.Invalid {
		t.Fatalf("erro = %v, quero Invalid", err)
	}
	var out []string
	for _, d := range e.Details {
		out = append(out, d.Field+":"+d.Reason)
	}
	return strings.Join(out, ",")
}

// --- unidade -----------------------------------------------------------------------

func TestOrderForGrade(t *testing.T) {
	skills := []domain.BnccSkill{
		{Code: "EI01CG01", AgeGroup: "01"}, {Code: "EI02CG01", AgeGroup: "02"},
		{Code: "EI03CG01", AgeGroup: "03"}, {Code: "EI01EO01", AgeGroup: "01"}, {Code: "EI03EO01", AgeGroup: "03"},
	}
	codes := func(ss []domain.BnccSkill) string {
		var out []string
		for _, s := range ss {
			out = append(out, s.Code)
		}
		return strings.Join(out, ",")
	}
	if got := codes(OrderForGrade(append([]domain.BnccSkill(nil), skills...), "03")); got != "EI03CG01,EI03EO01,EI01CG01,EI02CG01,EI01EO01" {
		t.Fatalf("grupo 03 primeiro: %s", got)
	}
	if got := codes(OrderForGrade(append([]domain.BnccSkill(nil), skills...), "")); got != "EI01CG01,EI02CG01,EI03CG01,EI01EO01,EI03EO01" {
		t.Fatalf("sem grupo, ordem original: %s", got)
	}
}

// failingRepo devolve erro de infraestrutura em tudo: o serviço não pode engolir.
type failingRepo struct{ Repository }

var errInfra = errors.New("mongo fora")

func (failingRepo) GradeLevelByID(context.Context, string) (domain.GradeLevel, error) {
	return domain.GradeLevel{}, errInfra
}
func (failingRepo) GradeLevelByCode(context.Context, string) (domain.GradeLevel, error) {
	return domain.GradeLevel{}, errInfra
}

func TestInfraErrorsPropagate(t *testing.T) {
	svc := New(failingRepo{}, sys.NewFixedClock(t0))
	ctx := context.Background()
	id := bson.NewObjectID().Hex()
	if _, err := svc.ActiveGradeLevel(ctx, id); !errors.Is(err, errInfra) {
		t.Errorf("ActiveGradeLevel: %v", err)
	}
	if _, err := svc.Validate(ctx, id, nil); !errors.Is(err, errInfra) {
		t.Errorf("Validate: %v", err)
	}
	_, _, err := svc.UpsertMatrix(ctx, domain.MatrixInput{GradeLevelCode: "EF1_01", SubjectCode: "MAT", WeeklyLessonsDefault: 5})
	if !errors.Is(err, errInfra) {
		t.Errorf("UpsertMatrix: %v", err)
	}
}

func TestIDValidationBeforeRepo(t *testing.T) {
	svc := New(failingRepo{}, sys.NewFixedClock(t0))
	ctx := context.Background()
	if r := fields(t, func() error { _, err := svc.ActiveGradeLevel(ctx, ""); return err }()); r != "gradeLevelId:required" {
		t.Errorf("vazio: %s", r)
	}
	if r := fields(t, func() error { _, err := svc.ActiveGradeLevel(ctx, "6º-ano"); return err }()); r != "gradeLevelId:invalid" {
		t.Errorf("mal formado: %s", r)
	}
	if r := fields(t, func() error { _, err := svc.BnccSkills(ctx, bson.NewObjectID().Hex(), "x"); return err }()); r != "subjectId:invalid" {
		t.Errorf("disciplina mal formada: %s", r)
	}
	if r := fields(t, func() error { _, err := svc.Validate(ctx, "x", nil); return err }()); r != "gradeLevelId:invalid" {
		t.Errorf("Validate com série mal formada: %s", r)
	}
}

// --- integração (catálogo semeado) ---------------------------------------------------

type env struct {
	svc    *Service
	client *Client
	repo   *store.Repo
	grade  map[string]string // código → ID
	subj   map[string]string
}

func seeded(t *testing.T) env {
	t.Helper()
	ctx := context.Background()
	repo := store.New(mongotest.Database(t))
	if err := repo.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := seed.Run(ctx, repo, sys.NewFixedClock(t0)); err != nil {
		t.Fatal(err)
	}
	svc := New(repo, sys.NewFixedClock(t0.Add(time.Hour)))
	e := env{svc: svc, client: NewClient(svc), repo: repo, grade: map[string]string{}, subj: map[string]string{}}
	gs, _ := repo.AllGradeLevels(ctx)
	for _, g := range gs {
		e.grade[g.Code] = g.ID
	}
	ss, _ := repo.AllSubjects(ctx)
	for _, s := range ss {
		e.subj[s.Code] = s.ID
	}
	return e
}

// AC-06: EF1_03 com [MAT, FIS, inexistente, ING inativa].
func TestIntegrationAC06Validate(t *testing.T) {
	e := seeded(t)
	ctx := context.Background()
	if _, _, err := e.svc.UpsertSubject(ctx, "ING", domain.SubjectInput{Name: "Inglês", IsActive: false}); err != nil {
		t.Fatal(err)
	}
	ghost := bson.NewObjectID().Hex()
	ids := []string{e.subj["MAT"], e.subj["FIS"], ghost, e.subj["ING"], e.subj["FIS"], "mal-formado"}

	v, err := e.client.ValidateGradeAndSubjects(ctx, e.grade["EF1_03"], ids)
	if err != nil {
		t.Fatal(err)
	}
	want := []api.InvalidSubject{
		{SubjectID: e.subj["FIS"], Reason: api.ReasonNotInMatrix},
		{SubjectID: ghost, Reason: api.ReasonNotFound},
		{SubjectID: e.subj["ING"], Reason: api.ReasonInactive}, // está na matriz do EF1, mas inativa
		{SubjectID: "mal-formado", Reason: api.ReasonNotFound},
	}
	if v.Valid || len(v.Invalid) != len(want) {
		t.Fatalf("validação = %+v", v)
	}
	for i := range want {
		if v.Invalid[i] != want[i] {
			t.Errorf("Invalid[%d] = %+v, quero %+v", i, v.Invalid[i], want[i])
		}
	}

	ok, err := e.client.ValidateGradeAndSubjects(ctx, e.grade["EF1_03"], []string{e.subj["MAT"], e.subj["POR"], e.subj["ER"]})
	if err != nil || !ok.Valid || len(ok.Invalid) != 0 {
		t.Fatalf("disciplinas válidas (ER é opcional, mas está na matriz): %+v %v", ok, err)
	}
	if empty, err := e.client.ValidateGradeAndSubjects(ctx, e.grade["EF1_03"], nil); err != nil || !empty.Valid {
		t.Fatalf("lista vazia: %+v %v", empty, err)
	}
}

// Entrada de matriz inativa conta como fora da matriz.
func TestIntegrationValidateInactiveMatrixEntry(t *testing.T) {
	e := seeded(t)
	ctx := context.Background()
	if _, _, err := e.svc.UpsertMatrix(ctx, domain.MatrixInput{GradeLevelCode: "EF1_03", SubjectCode: "ART", WeeklyLessonsDefault: 1, IsActive: false}); err != nil {
		t.Fatal(err)
	}
	v, _ := e.client.ValidateGradeAndSubjects(ctx, e.grade["EF1_03"], []string{e.subj["ART"]})
	if v.Valid || v.Invalid[0].Reason != api.ReasonNotInMatrix {
		t.Fatalf("validação = %+v", v)
	}
}

// DO-03: série inexistente ou inativa na validação é Invalid (o consumidor devolve 422).
func TestIntegrationValidateBadGrade(t *testing.T) {
	e := seeded(t)
	ctx := context.Background()
	_, err := e.client.ValidateGradeAndSubjects(ctx, bson.NewObjectID().Hex(), nil)
	if r := fields(t, err); r != "gradeLevelId:not_found" {
		t.Fatalf("inexistente: %s", r)
	}
	if _, _, err := e.svc.UpsertGradeLevel(ctx, "EM_03", domain.GradeLevelInput{Name: "3ª série", EducationStage: domain.StageEM, SortOrder: 17, IsActive: false}); err != nil {
		t.Fatal(err)
	}
	_, err = e.client.ValidateGradeAndSubjects(ctx, e.grade["EM_03"], []string{e.subj["MAT"]})
	if r := fields(t, err); r != "gradeLevelId:inactive" {
		t.Fatalf("inativa: %s", r)
	}
}

func TestIntegrationGradeQueries(t *testing.T) {
	e := seeded(t)
	ctx := context.Background()

	grades, err := e.svc.ListGradeLevels(ctx)
	if err != nil || len(grades) != 17 || grades[0].Code != "EI_BER" || grades[16].Code != "EM_03" {
		t.Fatalf("séries = %d %v", len(grades), err)
	}

	g, err := e.client.GetActiveGradeLevelByID(ctx, e.grade["EI_INF5"])
	if err != nil || g.Code != "EI_INF5" || g.AgeGroup != "03" || g.EducationStage != "EI" || g.Name != "Infantil 5" {
		t.Fatalf("série = %+v %v", g, err)
	}
	if _, err := e.client.GetActiveGradeLevelByID(ctx, bson.NewObjectID().Hex()); !errs.Is(err, errs.NotFound) {
		t.Fatalf("inexistente: %v", err)
	}
	if _, _, err := e.svc.UpsertGradeLevel(ctx, "EF1_01", domain.GradeLevelInput{Name: "1º ano", EducationStage: domain.StageEF1, SortOrder: 6, IsActive: false}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.client.GetActiveGradeLevelByID(ctx, e.grade["EF1_01"]); !errs.Is(err, errs.NotFound) {
		t.Fatalf("inativa deveria ser NotFound: %v", err)
	}
	if _, err := e.client.ListSubjectsByGradeLevel(ctx, e.grade["EF1_01"]); !errs.Is(err, errs.NotFound) {
		t.Fatalf("disciplinas de série inativa: %v", err)
	}

	subs, err := e.client.ListSubjectsByGradeLevel(ctx, e.grade["EF2_07"])
	if err != nil || len(subs) != 9 {
		t.Fatalf("disciplinas do 7º ano = %d %v", len(subs), err)
	}
	var er api.GradeSubject
	for _, s := range subs {
		if s.Code == "ER" {
			er = s
		}
	}
	if er.Name != "Ensino Religioso" || er.IsMandatory || er.WeeklyLessonsDefault != 1 {
		t.Fatalf("ER no 7º ano = %+v", er)
	}
}

// AC-18 (pelo caso de uso): EI_INF5 com EI → 93, os 32 do grupo 03 primeiro, por código.
func TestIntegrationAC18EIOrdering(t *testing.T) {
	e := seeded(t)
	skills, err := e.client.ListBnccSkills(context.Background(), e.grade["EI_INF5"], e.subj["EI"])
	if err != nil {
		t.Fatal(err)
	}
	if len(skills) != 93 {
		t.Fatalf("%d habilidades, quero 93", len(skills))
	}
	for i, s := range skills {
		if (i < 32) != (s.AgeGroup == "03") {
			t.Fatalf("posição %d: %s (grupo %s)", i, s.Code, s.AgeGroup)
		}
		if i > 0 && i != 32 && skills[i-1].Code > s.Code {
			t.Fatalf("fora de ordem de código dentro da parte: %s antes de %s", skills[i-1].Code, s.Code)
		}
	}
	// No Berçário, o grupo 01 (29 objetivos) vem primeiro.
	ber, _ := e.client.ListBnccSkills(context.Background(), e.grade["EI_BER"], e.subj["EI"])
	if len(ber) != 93 || ber[0].AgeGroup != "01" || ber[28].AgeGroup != "01" || ber[29].AgeGroup == "01" {
		t.Fatalf("Berçário: %d, início %s, 29º %s, 30º %s", len(ber), ber[0].Code, ber[28].Code, ber[29].Code)
	}
}

// AC-19 (pelo caso de uso) e EF sem reordenação.
func TestIntegrationAC19AndEFOrder(t *testing.T) {
	e := seeded(t)
	ctx := context.Background()
	er, err := e.client.ListBnccSkills(ctx, e.grade["EF2_07"], e.subj["ER"])
	if err != nil || len(er) != 8 || er[0].Code != "EF07ER01" {
		t.Fatalf("ER no 7º ano = %d %v", len(er), err)
	}
	all, err := e.client.ListBnccSkills(ctx, e.grade["EF2_07"], "")
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i < len(all); i++ {
		if all[i-1].Code > all[i].Code {
			t.Fatalf("EF fora de ordem: %s antes de %s", all[i-1].Code, all[i].Code)
		}
	}
	if _, err := e.client.ListBnccSkills(ctx, bson.NewObjectID().Hex(), ""); !errs.Is(err, errs.NotFound) {
		t.Fatalf("série inexistente: %v", err)
	}
	if got, err := e.client.ListBnccSkills(ctx, e.grade["EF2_07"], bson.NewObjectID().Hex()); err != nil || len(got) != 0 {
		t.Fatalf("disciplina inexistente: %d %v", len(got), err)
	}
}

func TestIntegrationBatches(t *testing.T) {
	e := seeded(t)
	ctx := context.Background()
	subs, err := e.client.GetSubjectsByIDs(ctx, []string{e.subj["POR"], e.subj["POR"], e.subj["EI"], "x"})
	if err != nil || len(subs) != 2 || subs[e.subj["POR"]].Name != "Língua Portuguesa" {
		t.Fatalf("GetSubjectsByIDs = %v %v", subs, err)
	}
	grades, err := e.client.GetGradeLevelsByIDs(ctx, []string{e.grade["EM_01"], e.grade["EI_MAT1"]})
	if err != nil || len(grades) != 2 || grades[e.grade["EI_MAT1"]].AgeGroup != "02" {
		t.Fatalf("GetGradeLevelsByIDs = %v %v", grades, err)
	}
	// Até 500 IDs distintos; repetidos não contam para o limite.
	many := make([]string, 0, 600)
	for range 501 {
		many = append(many, bson.NewObjectID().Hex())
	}
	if _, err := e.client.GetSubjectsByIDs(ctx, many); !errs.Is(err, errs.Invalid) {
		t.Fatalf("501 IDs: %v", err)
	}
	repeated := make([]string, 600)
	for i := range repeated {
		repeated[i] = e.subj["MAT"]
	}
	if got, err := e.client.GetSubjectsByIDs(ctx, repeated); err != nil || len(got) != 1 {
		t.Fatalf("600 IDs repetidos: %v %v", got, err)
	}
}

func TestIntegrationBackoffice(t *testing.T) {
	e := seeded(t)
	ctx := context.Background()

	g, created, err := e.svc.UpsertGradeLevel(ctx, "EF2_06", domain.GradeLevelInput{Name: "  6º ano  ", EducationStage: domain.StageEF2, SortOrder: 11, IsActive: true})
	if err != nil || created || g.Name != "6º ano" || !g.UpdatedAt.Equal(t0.Add(time.Hour)) || !g.CreatedAt.Equal(t0) {
		t.Fatalf("série = %+v created=%v %v", g, created, err)
	}
	if _, _, err := e.svc.UpsertGradeLevel(ctx, "EF2_06", domain.GradeLevelInput{Name: "x", EducationStage: domain.StageEF1}); fields(t, err) != "educationStage:invalid" {
		t.Fatalf("etapa incoerente: %v", err)
	}
	if _, _, err := e.svc.UpsertSubject(ctx, "XYZ", domain.SubjectInput{Name: "x"}); fields(t, err) != "code:not_allowed" {
		t.Fatalf("código fora da lista: %v", err)
	}

	m, created, err := e.svc.UpsertMatrix(ctx, domain.MatrixInput{GradeLevelCode: "EF1_01", SubjectCode: "ING", IsMandatory: true, WeeklyLessonsDefault: 2, IsActive: true})
	if err != nil || created || !m.IsMandatory || m.WeeklyLessonsDefault != 2 {
		t.Fatalf("matriz existente: %+v %v %v", m, created, err)
	}
	m, created, err = e.svc.UpsertMatrix(ctx, domain.MatrixInput{GradeLevelCode: "EF1_01", SubjectCode: "FIL", WeeklyLessonsDefault: 1, IsActive: true})
	if err != nil || !created {
		t.Fatalf("matriz nova: %+v %v %v", m, created, err)
	}
	if _, _, err := e.svc.UpsertMatrix(ctx, domain.MatrixInput{GradeLevelCode: "EF1_01", SubjectCode: "MAT", WeeklyLessonsDefault: 30}); fields(t, err) != "weeklyLessonsDefault:out_of_range" {
		t.Fatalf("carga fora do limite: %v", err)
	}
}

// Série e disciplina com código válido, mas ausentes do banco → 422 nomeando os campos.
func TestIntegrationMatrixUnknownInDatabase(t *testing.T) {
	ctx := context.Background()
	repo := store.New(mongotest.Database(t))
	if err := repo.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	svc := New(repo, sys.NewFixedClock(t0))
	_, _, err := svc.UpsertMatrix(ctx, domain.MatrixInput{GradeLevelCode: "EF1_01", SubjectCode: "MAT", WeeklyLessonsDefault: 5})
	if r := fields(t, err); r != "gradeLevelCode:not_found,subjectCode:not_found" {
		t.Fatalf("erros = %s", r)
	}
}
