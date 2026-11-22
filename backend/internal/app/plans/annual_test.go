package plans_test

import (
	"context"
	"errors"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/term"
)

type fakeTerms struct {
	t   *term.Term
	err error
}

func (f fakeTerms) ForTenant(context.Context, string, int) (*term.Term, error) { return f.t, f.err }

func annualWizard(kind lessonplan.PeriodKind) lessonplan.WizardInput {
	return lessonplan.WizardInput{Subject: "História", Grade: "7º ano", Kind: lessonplan.KindAnnual, PeriodKind: kind, LessonsPerWeek: 3}
}

// FR-40/FR-44: o plano anual usa os nomes e datas do calendário escolar quando
// a divisão bate; quando não bate, ou sem calendário, nomes padrão e sem datas.
func TestGenerateAnnualUsesSchoolCalendar(t *testing.T) {
	h := newHarness(t)
	custom := &term.Term{Year: 2026, Periods: []term.Period{
		{Name: "Etapa 1", Start: "2026-02-02", End: "2026-04-30"},
		{Name: "Etapa 2", Start: "2026-05-04", End: "2026-07-10"},
		{Name: "Etapa 3", Start: "2026-08-03", End: "2026-10-09"},
		{Name: "Etapa 4", Start: "2026-10-13", End: "2026-12-11"},
	}}
	h.svc.SetTerms(fakeTerms{t: custom})

	p, err := h.svc.Generate(h.ctx(), h.ana, annualWizard(lessonplan.PeriodBimester))
	if err != nil {
		t.Fatal(err)
	}
	a := p.Content.Annual
	if p.Kind != lessonplan.KindAnnual || a == nil || len(a.Periods) != 4 || a.LessonsPerWeek != 3 {
		t.Fatalf("plano = %+v", p)
	}
	if a.Periods[0].Name != "Etapa 1" || a.Periods[0].Start != "2026-02-02" || a.Periods[3].End != "2026-12-11" {
		t.Fatalf("períodos não vieram do calendário: %+v", a.Periods)
	}
	if p.Info.Title != "Plano anual · História · 7º ano" || p.Info.DurationMinutes != 0 {
		t.Fatalf("info = %+v", p.Info)
	}

	// Trimestre com calendário de 4 bimestres: nomes padrão, sem datas.
	p, err = h.svc.Generate(h.ctx(), h.ana, annualWizard(lessonplan.PeriodTrimester))
	if err != nil {
		t.Fatal(err)
	}
	if got := p.Content.Annual.Periods; len(got) != 3 || got[0].Name != "1º trimestre" || got[0].Start != "" {
		t.Fatalf("trimestre = %+v", got)
	}

	// Calendário indisponível não derruba a geração.
	h.svc.SetTerms(fakeTerms{err: errors.New("fora do ar")})
	if _, err := h.svc.Generate(h.ctx(), h.ana, annualWizard(lessonplan.PeriodBimester)); err != nil {
		t.Fatalf("sem calendário: %v", err)
	}
}

// FR-45: o PDF do livro vai à IA e não fica no plano salvo.
func TestGenerateFromBookDropsPDF(t *testing.T) {
	h := newHarness(t)
	in := lessonplan.WizardInput{Subject: "Português", Grade: "6º ano", Base: lessonplan.BaseBook, BookTitle: "Dom Casmurro",
		BookFile: &lessonplan.BookFile{ContentType: "application/pdf", Data: []byte("%PDF-1.4")}, BookFileName: "dom.pdf"}
	p, err := h.svc.Generate(h.ctx(), h.ana, in)
	if err != nil {
		t.Fatal(err)
	}
	if p.WizardInput.BookFile != nil || p.WizardInput.BookFileName != "dom.pdf" {
		t.Fatalf("wizard salvo = %+v", p.WizardInput)
	}
	stored, _ := h.repo.FindByID(h.ctx(), p.TenantID, p.ID)
	if stored.WizardInput.BookFile != nil {
		t.Fatal("PDF ficou no repositório")
	}
	if p.Info.Title != "Dom Casmurro" || p.Kind != lessonplan.KindLesson {
		t.Fatalf("plano do livro = %+v", p.Info)
	}
}

// FR-47: revisão com IA no plano anual — ações de reescrita/adaptação valem,
// ações de aula são recusadas; a estrutura do ano não muda.
func TestApplyAIOnAnnualPlan(t *testing.T) {
	h := newHarness(t)
	p, err := h.svc.Generate(h.ctx(), h.ana, annualWizard(lessonplan.PeriodBimester))
	if err != nil {
		t.Fatal(err)
	}
	res, err := h.svc.ApplyAI(h.ctx(), h.ana, p.ID, plans.AIInput{Action: lessonplan.ActionSimplify, ExpectedVersion: p.Version})
	if err != nil {
		t.Fatal(err)
	}
	got := res.Plan.Content.Annual
	if got == nil || len(got.Periods) != 4 || got.Periods[0].Units[0].Title[:10] != "[simplify]" || res.Plan.Version != p.Version+1 {
		t.Fatalf("revisão do anual = %+v", res.Plan)
	}
	_, err = h.svc.ApplyAI(h.ctx(), h.ana, p.ID, plans.AIInput{Action: lessonplan.ActionGenerateHomework, ExpectedVersion: res.Plan.Version})
	wantCode(t, err, lessonplan.CodeValidation)

	// Gerar prova a partir do anual (handoff) continua valendo.
	if _, err := h.svc.ApplyAI(h.ctx(), h.ana, p.ID, plans.AIInput{Action: lessonplan.ActionGenerateAssessment}); err != nil {
		t.Fatalf("handoff do anual: %v", err)
	}
}
