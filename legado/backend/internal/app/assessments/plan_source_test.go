package assessments_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/bncc"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// planBook faz o papel do serviço de planos: devolve o plano que o professor
// vê e recusa o de outro professor que não foi compartilhado.
type planBook map[string]*lessonplan.Plan

func (b planBook) Get(_ context.Context, actor lessonplan.Actor, id string) (*lessonplan.Plan, error) {
	p, ok := b[id]
	if !ok {
		return nil, lessonplan.NotFound("plano não encontrado")
	}
	if p.OwnerID != actor.UserID {
		return nil, lessonplan.Forbidden("plano de outro professor")
	}
	return p, nil
}

func plan(id, owner, title string) *lessonplan.Plan {
	return &lessonplan.Plan{ID: id, OwnerID: owner, Info: lessonplan.Info{Title: title, Subject: "Matemática", Grade: "5º ano"},
		Content: lessonplan.Content{
			Objectives: []string{"Reconhecer frações equivalentes", "  ", "Comparar frações"},
			Syllabus:   strings.Repeat("conteúdo ", 300),
			Skills:     []lessonplan.BNCCRef{{Code: "EF05MA04"}},
			Stages: []lessonplan.Stage{
				{Name: "Abertura", Description: "Pizza dividida em partes", Skills: []string{"EF05MA03", "EF05MA04"}},
				{Name: "Prática"},
			},
		}}
}

// A prova pode partir de planos de aula: a IA recebe o resumo de cada um (o
// que foi ensinado), o assunto vira os títulos e plano que o professor não vê
// é recusado sem gerar nada.
func TestGenerateFromLessonPlans(t *testing.T) {
	book := planBook{
		"pln_1": plan("pln_1", "usr_ana", "Frações equivalentes"),
		"pln_2": plan("pln_2", "usr_ana", "Números decimais"),
		"pln_x": plan("pln_x", "usr_beto", "Plano do Beto"),
	}
	var got ports.QuestionGeneration
	repo := memrepo.New()
	svc := assessments.New(repo, pickingAI{&got}, &sys.FixedClock{T: time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)}, &sys.SeqIDGen{}, repo).WithPlans(book)
	actor := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	ctx := context.Background()

	created, err := svc.Generate(ctx, actor, assessments.GenerateInput{
		Subject: "Matemática", Grade: "5º ano", Count: 3, PlanIDs: []string{"pln_1", " pln_2 ", "pln_1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Plans) != 2 || got.Plans[0].Title != "Frações equivalentes" || got.Plans[1].Title != "Números decimais" {
		t.Fatalf("planos no pedido à IA: %+v", got.Plans)
	}
	p := got.Plans[0]
	if len(p.Objectives) != 2 || len([]rune(p.Syllabus)) > 1200 || !strings.HasSuffix(p.Syllabus, "…") {
		t.Fatalf("resumo do plano: objetivos %v, conteúdo de %d runas", p.Objectives, len([]rune(p.Syllabus)))
	}
	if strings.Join(p.Outline, "|") != "Abertura: Pizza dividida em partes|Prática" || strings.Join(p.SkillCodes, ",") != "EF05MA04,EF05MA03" {
		t.Fatalf("roteiro %v, habilidades %v", p.Outline, p.SkillCodes)
	}
	if got.Theme != "Frações equivalentes; Números decimais" || created.Title != "Frações equivalentes e mais 1 plano" {
		t.Fatalf("assunto %q, título %q: quer os títulos dos planos no assunto e o primeiro no título", got.Theme, created.Title)
	}

	// Assunto escrito pelo professor continua valendo.
	withTheme, err := svc.Generate(ctx, actor, assessments.GenerateInput{Theme: "Prova do bimestre", Subject: "Matemática", Grade: "5º ano", Count: 2, PlanIDs: []string{"pln_1"}})
	if err != nil || got.Theme != "Prova do bimestre" || withTheme.Title != "Prova do bimestre" {
		t.Fatalf("assunto do professor = %q, %v", got.Theme, err)
	}

	for name, in := range map[string]assessments.GenerateInput{
		"plano de outro professor": {Subject: "Matemática", Grade: "5º ano", Count: 2, PlanIDs: []string{"pln_1", "pln_x"}},
		"plano que não existe":     {Subject: "Matemática", Grade: "5º ano", Count: 2, PlanIDs: []string{"pln_404"}},
		"mais de 10 planos":        {Subject: "Matemática", Grade: "5º ano", Count: 2, PlanIDs: []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k"}},
		"sem assunto nem plano":    {Subject: "Matemática", Grade: "5º ano", Count: 2},
	} {
		got = ports.QuestionGeneration{}
		_, err := svc.Generate(ctx, actor, in)
		if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
			t.Errorf("%s: erro = %v, quer validação", name, err)
		}
		if got.Count != 0 {
			t.Errorf("%s: chamou a IA", name)
		}
	}
}

// QA IA-PROFESSOR A-21: a prova feita de planos associa a BNCC como as
// questões do banco: a habilidade do plano vai à IA no topo da lista, marcada
// como relacionada, e entra confirmada na questão (antes virava sugestão,
// porque o "assunto" era a junção dos títulos).
func TestGenerateFromLessonPlansConfirmsPlanSkills(t *testing.T) {
	cat, err := bncc.Load("../../../data/bncc.json")
	if err != nil {
		t.Fatal(err)
	}
	book := planBook{"pln_1": plan("pln_1", "usr_ana", "Frações equivalentes: dobrando tiras de papel")}
	var got ports.QuestionGeneration
	repo := memrepo.New()
	svc := assessments.New(repo, pickingAI{&got}, &sys.FixedClock{T: time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)}, &sys.SeqIDGen{}, repo).
		WithPlans(book).SetCatalog(cat)
	actor := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	created, err := svc.Generate(context.Background(), actor, assessments.GenerateInput{
		Subject: "Matemática", Grade: "5º ano", Count: 2, PlanIDs: []string{"pln_1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.AllowedSkills) == 0 || got.AllowedSkills[0].Code != "EF05MA04" || !got.AllowedSkills[0].Related {
		t.Fatalf("topo da lista = %+v, quer EF05MA04 relacionada", got.AllowedSkills[:min(2, len(got.AllowedSkills))])
	}
	for i, it := range created.Items {
		if strings.Join(it.SkillCodes, ",") != "EF05MA04" || len(it.SuggestedSkillCodes) != 0 {
			t.Errorf("questão %d: confirmadas %v, sugeridas %v; quer EF05MA04 confirmada", i+1, it.SkillCodes, it.SuggestedSkillCodes)
		}
	}
}
