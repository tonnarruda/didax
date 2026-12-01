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

func bimesterCalendar() *term.Term {
	return &term.Term{Year: 2026, Periods: []term.Period{
		{Name: "Etapa 1", Start: "2026-02-02", End: "2026-04-30"},
		{Name: "Etapa 2", Start: "2026-05-04", End: "2026-07-10"},
		{Name: "Etapa 3", Start: "2026-08-03", End: "2026-10-09"},
		{Name: "Etapa 4", Start: "2026-10-13", End: "2026-12-11"},
	}}
}

// Plano do ano sem divisão escolhida: segue o calendário da escola (3
// períodos = trimestre); sem calendário conhecido, bimestre.
func TestGenerateYearPlanFollowsCalendarDivision(t *testing.T) {
	h := newHarness(t)
	h.svc.SetTerms(fakeTerms{t: &term.Term{Year: 2026, Periods: []term.Period{
		{Name: "T1", Start: "2026-02-02", End: "2026-05-15"},
		{Name: "T2", Start: "2026-05-18", End: "2026-08-31"},
		{Name: "T3", Start: "2026-09-01", End: "2026-12-11"},
	}}})
	p, err := h.svc.Generate(h.ctx(), h.ana, annualWizard(""))
	if err != nil {
		t.Fatal(err)
	}
	a := p.Content.Annual
	if a.PeriodKind != lessonplan.PeriodTrimester || a.PeriodNumber != 0 || len(a.Periods) != 3 || a.Periods[2].Name != "T3" {
		t.Fatalf("ano por trimestre = %+v", a)
	}
	if p.WizardInput.PeriodKind != lessonplan.PeriodTrimester {
		t.Fatalf("wizard salvo sem a divisão resolvida: %+v", p.WizardInput)
	}

	// Calendário com 5 períodos não é divisão conhecida: bimestre, sem datas.
	odd := bimesterCalendar()
	odd.Periods = append(odd.Periods, term.Period{Name: "Etapa 5", Start: "2026-12-12", End: "2026-12-20"})
	h.svc.SetTerms(fakeTerms{t: odd})
	p, err = h.svc.Generate(h.ctx(), h.ana, annualWizard(""))
	if err != nil {
		t.Fatal(err)
	}
	if a := p.Content.Annual; a.PeriodKind != lessonplan.PeriodBimester || len(a.Periods) != 4 || a.Periods[0].Start != "" {
		t.Fatalf("ano sem divisão conhecida = %+v", a)
	}
}

// Plano de um período só: o n-ésimo, com nome e datas do calendário.
func TestGenerateSinglePeriodPlan(t *testing.T) {
	h := newHarness(t)
	h.svc.SetTerms(fakeTerms{t: bimesterCalendar()})
	in := annualWizard(lessonplan.PeriodBimester)
	in.PeriodNumber = 3
	p, err := h.svc.Generate(h.ctx(), h.ana, in)
	if err != nil {
		t.Fatal(err)
	}
	a := p.Content.Annual
	if !a.IsSinglePeriod() || a.PeriodNumber != 3 || len(a.Periods) != 1 ||
		a.Periods[0].Name != "Etapa 3" || a.Periods[0].Start != "2026-08-03" || a.Periods[0].End != "2026-10-09" {
		t.Fatalf("plano do 3º bimestre = %+v", a)
	}
	if p.Info.Title != "Plano do 3º bimestre · História · 7º ano" || p.WizardInput.PeriodNumber != 3 {
		t.Fatalf("título/wizard = %q %+v", p.Info.Title, p.WizardInput)
	}

	// O editor não muda o alcance, mesmo mandando o plano sem o campo.
	edited := a.Clone()
	edited.PeriodNumber = 0
	saved, err := h.svc.Update(h.ctx(), h.ana, p.ID, plans.UpdateInput{ExpectedVersion: p.Version,
		Patch: lessonplan.Patch{Content: &lessonplan.ContentPatch{Annual: edited}}})
	if err != nil {
		t.Fatal(err)
	}
	if saved.Content.Annual.PeriodNumber != 3 {
		t.Fatalf("editor apagou o alcance: %+v", saved.Content.Annual)
	}

	// Número fora da divisão é recusado antes da IA.
	in.PeriodNumber = 5
	_, err = h.svc.Generate(h.ctx(), h.ana, in)
	wantCode(t, err, lessonplan.CodeValidation)
}

// Semestre sai do calendário: 4 bimestres viram 2+2 pelas bordas da escola;
// 3 trimestres partem o ano letivo ao meio pelas datas.
func TestGenerateSemesterDerivesDatesFromCalendar(t *testing.T) {
	h := newHarness(t)
	h.svc.SetTerms(fakeTerms{t: bimesterCalendar()})
	p, err := h.svc.Generate(h.ctx(), h.ana, annualWizard(lessonplan.PeriodSemester))
	if err != nil {
		t.Fatal(err)
	}
	got := p.Content.Annual.Periods
	if len(got) != 2 || got[0].Name != "1º semestre" || got[0].Start != "2026-02-02" || got[0].End != "2026-07-10" ||
		got[1].Start != "2026-08-03" || got[1].End != "2026-12-11" {
		t.Fatalf("semestres de bimestres = %+v", got)
	}

	h.svc.SetTerms(fakeTerms{t: &term.Term{Year: 2026, Periods: []term.Period{
		{Name: "T1", Start: "2026-02-01", End: "2026-05-15"},
		{Name: "T2", Start: "2026-05-16", End: "2026-08-31"},
		{Name: "T3", Start: "2026-09-01", End: "2026-12-20"},
	}}})
	in := annualWizard(lessonplan.PeriodSemester)
	in.PeriodNumber = 2
	p, err = h.svc.Generate(h.ctx(), h.ana, in)
	if err != nil {
		t.Fatal(err)
	}
	// 01/02 a 20/12 são 322 dias: o 1º semestre vai até 12/07 (01/02 + 161).
	if got := p.Content.Annual.Periods; len(got) != 1 || got[0].Name != "2º semestre" || got[0].Start != "2026-07-13" || got[0].End != "2026-12-20" {
		t.Fatalf("2º semestre de trimestres = %+v", got)
	}

	// Sem calendário: nomes padrão, sem datas.
	h.svc.SetTerms(fakeTerms{err: errors.New("fora do ar")})
	p, err = h.svc.Generate(h.ctx(), h.ana, annualWizard(lessonplan.PeriodSemester))
	if err != nil {
		t.Fatal(err)
	}
	if got := p.Content.Annual.Periods; len(got) != 2 || got[1].Name != "2º semestre" || got[1].Start != "" {
		t.Fatalf("semestre sem calendário = %+v", got)
	}
}
