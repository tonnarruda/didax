package lessonplan

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func sampleAnnual() *Annual {
	return &Annual{
		PeriodKind:     PeriodBimester,
		LessonsPerWeek: 3,
		Periods: []AnnualPeriod{
			{Name: "1º bimestre", Start: "2026-02-02", End: "2026-04-17", Assessment: []string{"Prova"}, Units: []AnnualUnit{
				{Title: "Frações", Contents: []string{"Equivalência"}, Skills: []BNCCRef{{Code: "EF05MA03", Description: "Frações"}}, Lessons: 12},
			}},
			{Name: "2º bimestre", Units: []AnnualUnit{
				{Title: "Decimais", Skills: []BNCCRef{{Code: "EF05MA02"}, {Code: "ef05ma03"}}, Lessons: 10},
			}},
		},
	}
}

// completeAnnual é sampleAnnual com todo campo preenchido, como a saída da IA
// precisa vir (QA IA-PROFESSOR: a IA não devolve nada vazio).
func completeAnnual() *Annual {
	a := sampleAnnual()
	for i := range a.Periods {
		p := &a.Periods[i]
		if len(p.Assessment) == 0 {
			p.Assessment = []string{"Trabalho em grupo"}
		}
		for j := range p.Units {
			u := &p.Units[j]
			if len(u.Contents) == 0 {
				u.Contents = []string{"Conteúdo da unidade"}
			}
			u.Methodology = "Aulas dialogadas"
			for k := range u.Skills {
				if u.Skills[k].Description == "" {
					u.Skills[k].Description = "Habilidade"
				}
			}
		}
	}
	return a
}

// A IA não devolve nada vazio: cada campo do anual é exigido na geração.
func TestGeneratedAnnualRejectsEmptyFields(t *testing.T) {
	t.Parallel()
	cases := map[string]func(a *Annual){
		"metodologia da unidade": func(a *Annual) { a.Periods[0].Units[0].Methodology = " " },
		"conteúdos da unidade":   func(a *Annual) { a.Periods[0].Units[0].Contents = nil },
		"aulas previstas":        func(a *Annual) { a.Periods[0].Units[0].Lessons = 0 },
		"avaliação do período":   func(a *Annual) { a.Periods[0].Assessment = []string{"placeholder"} },
	}
	for name, mutate := range cases {
		a := completeAnnual()
		mutate(a)
		g := Generated{Title: "Anual", Content: Content{Objectives: []string{"o"}, Competencies: []BNCCRef{{Code: "CG1", Description: "c"}}, Annual: a, Notes: "Observação"}}
		if CodeOf(g.Validate()) != CodeValidation {
			t.Errorf("%s vazio passou", name)
		}
	}
}

func TestAnnualValidateAndHelpers(t *testing.T) {
	t.Parallel()
	c := Content{Objectives: []string{"Dominar frações"}, Annual: sampleAnnual()}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if got := c.Annual.TotalLessons(); got != 22 {
		t.Fatalf("aulas previstas = %d", got)
	}
	// Habilidades sem repetir código (EF05MA03 aparece em dois períodos, com caixa diferente).
	if got := c.Annual.Skills(); len(got) != 2 || got[0].Code != "EF05MA03" || got[1].Code != "EF05MA02" {
		t.Fatalf("habilidades = %+v", got)
	}

	bad := sampleAnnual()
	bad.PeriodKind = "quinzena"
	bad.Periods[0].Name = " "
	bad.Periods[0].Start, bad.Periods[0].End = "2026-05-01", "2026-04-01"
	bad.Periods[1].Units[0].Title = ""
	bad.Periods[1].Units[0].Lessons = -1
	err := Content{Annual: bad}.Validate()
	for _, want := range []string{"content.annual.period_kind", "content.annual.periods[0].name", "content.annual.periods[0].end",
		"content.annual.periods[1].units[0].title", "content.annual.periods[1].units[0].lessons"} {
		if !hasFieldError(err, want) {
			t.Errorf("faltou erro em %s: %v", want, err)
		}
	}
}

func TestAnnualCloneIsDeep(t *testing.T) {
	t.Parallel()
	a := sampleAnnual()
	b := a.Clone()
	b.Periods[0].Units[0].Contents[0] = "mudou"
	b.Periods[0].Units[0].Skills[0].Code = "X"
	if a.Periods[0].Units[0].Contents[0] != "Equivalência" || a.Periods[0].Units[0].Skills[0].Code != "EF05MA03" {
		t.Fatal("clone compartilha memória com o original")
	}
	var nilAnnual *Annual
	if nilAnnual.Clone() != nil {
		t.Fatal("clone de nil deve ser nil")
	}
}

func TestAnnualDiffAndSearch(t *testing.T) {
	t.Parallel()
	from := Snapshot{Content: Content{Annual: sampleAnnual()}}
	to := Snapshot{Content: Content{Annual: sampleAnnual()}}
	if d := DiffSnapshots(from, to); len(d) != 0 {
		t.Fatalf("iguais não devem gerar diff: %+v", d)
	}
	to.Content.Annual.Periods[1].Units[0].Lessons = 8
	to.Content.Annual.Periods[0].Name = "Bimestre 1"
	to.Content.Annual.LessonsPerWeek = 4
	got := map[string]bool{}
	for _, c := range DiffSnapshots(from, to) {
		got[c.Field] = true
	}
	for _, want := range []string{"content.annual.lessons_per_week", "content.annual.periods[0].name", "content.annual.periods[1].units"} {
		if !got[want] {
			t.Errorf("diff sem %s: %v", want, got)
		}
	}

	terms := SearchTerms(Info{Title: "Plano anual"}, Content{Annual: sampleAnnual()}, "")
	joined := " " + strings.Join(terms, " ") + " "
	for _, want := range []string{" frações ", " equivalência ", " decimais ", " EF05MA02 "} {
		if !strings.Contains(joined, want) {
			t.Errorf("busca sem %q: %v", want, terms)
		}
	}
}

func TestPlanKindAndAnnualPatch(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC)
	actor := Actor{TenantID: "sch", UserID: "u", Role: RoleProfessor}

	annual, err := NewPlan("p1", actor, OriginAI, Info{Title: "Anual"}, Content{Annual: sampleAnnual()}, now)
	if err != nil || annual.Kind != KindAnnual {
		t.Fatalf("plano anual = %v %v", annual, err)
	}
	upd := sampleAnnual()
	upd.Periods = upd.Periods[:1]
	versioned, err := annual.Apply(Patch{Content: &ContentPatch{Annual: upd}}, now)
	if err != nil || !versioned || len(annual.Content.Annual.Periods) != 1 {
		t.Fatalf("patch anual: versioned=%v err=%v", versioned, err)
	}
	if dup := annual.Duplicate("p2", actor, now); dup.Kind != KindAnnual || dup.Content.Annual == nil {
		t.Fatal("duplicar plano anual perdeu o tipo")
	}

	lesson, _ := NewPlan("p3", actor, OriginManual, Info{Title: "Aula"}, Content{}, now)
	if lesson.Kind != KindLesson {
		t.Fatalf("tipo = %q", lesson.Kind)
	}
	if _, err := lesson.Apply(Patch{Content: &ContentPatch{Annual: sampleAnnual()}}, now); !hasFieldError(err, "content.annual") {
		t.Fatalf("plano de aula aceitou divisão anual: %v", err)
	}
	// A IA não pode trocar o tipo do plano.
	if err := annual.ApplyContent(Content{Objectives: []string{"x"}}, now); !hasFieldError(err, "content.annual") {
		t.Fatalf("anual aceitou conteúdo de aula: %v", err)
	}
	if err := lesson.ApplyContent(Content{Annual: sampleAnnual()}, now); !hasFieldError(err, "content.annual") {
		t.Fatalf("aula aceitou conteúdo anual: %v", err)
	}
	if Kind("").OrLesson() != KindLesson {
		t.Fatal("tipo vazio deve valer como aula (planos antigos)")
	}
}

func TestWizardKindsAndBookBase(t *testing.T) {
	t.Parallel()
	base := WizardInput{Subject: "Matemática", Grade: "5º ano"}

	// Plano de aula do zero: assunto continua obrigatório (fluxo atual).
	if err := base.Normalize().Validate(); !hasFieldError(err, "theme") {
		t.Fatalf("aula sem assunto passou: %v", err)
	}

	// Anual: sem assunto, com padrão de aulas por semana. A divisão fica
	// vazia: o serviço usa a do calendário da escola.
	an := WizardInput{Subject: "Matemática", Grade: "5º ano", Kind: KindAnnual, DurationMinutes: 50}.Normalize()
	if err := an.Validate(); err != nil {
		t.Fatal(err)
	}
	if an.PeriodKind != "" || an.LessonsPerWeek != 2 || an.DurationMinutes != 0 {
		t.Fatalf("padrões do anual = %+v", an)
	}
	if an.SuggestedTitle() != "Plano anual · Matemática · 5º ano" {
		t.Fatalf("título = %q", an.SuggestedTitle())
	}
	bad := an
	bad.LessonsPerWeek = 41
	if err := bad.Validate(); !hasFieldError(err, "lessons_per_week") {
		t.Fatalf("aulas por semana = 41 passou: %v", err)
	}

	// Livro: precisa de resumo ou PDF; assunto opcional.
	book := WizardInput{Subject: "Português", Grade: "6º ano", Base: BaseBook, BookTitle: "Dom Casmurro"}.Normalize()
	if err := book.Validate(); !hasFieldError(err, "book_summary") {
		t.Fatalf("livro sem resumo passou: %v", err)
	}
	book.BookSummary = "Bentinho e Capitu..."
	if err := book.Validate(); err != nil || book.SuggestedTitle() != "Dom Casmurro" {
		t.Fatalf("livro com resumo: %v título %q", err, book.SuggestedTitle())
	}
	pdfOnly := WizardInput{Subject: "Português", Grade: "6º ano", Base: BaseBook,
		BookFile: &BookFile{ContentType: "application/pdf", Data: []byte("%PDF-1.4")}}.Normalize()
	if err := pdfOnly.Validate(); err != nil {
		t.Fatalf("só PDF deveria valer: %v", err)
	}
	notPDF := pdfOnly
	notPDF.BookFile = &BookFile{ContentType: "image/png", Data: []byte{1}}
	if err := notPDF.Validate(); !hasFieldError(err, "book_file") {
		t.Fatalf("arquivo não-PDF passou: %v", err)
	}
	// Resumo sem base livro é rejeitado (não some em silêncio).
	stray := WizardInput{Subject: "M", Grade: "5", Theme: "T", BookSummary: "x"}.Normalize()
	if err := stray.Validate(); !hasFieldError(err, "book_summary") {
		t.Fatalf("resumo sem base livro passou: %v", err)
	}
}

func TestGeneratedAnnualContract(t *testing.T) {
	t.Parallel()
	ok := Generated{Title: "Anual", Content: Content{
		Objectives: []string{"o"}, Competencies: []BNCCRef{{Code: "CG1", Description: "Competência"}}, Annual: completeAnnual(), Notes: "Observação",
	}}
	if err := ok.Validate(); err != nil {
		t.Fatalf("anual válido rejeitado: %v", err)
	}
	empty := ok
	empty.Content.Annual = &Annual{PeriodKind: PeriodBimester, Periods: []AnnualPeriod{{Name: "1º bimestre"}}}
	if err := empty.Validate(); !hasFieldError(err, "annual.periods[0].units") || !hasFieldError(err, "skills") {
		t.Fatalf("período sem unidade passou: %v", err)
	}
}

func hasFieldError(err error, field string) bool {
	if err == nil {
		return false
	}
	var e *Error
	if !errors.As(err, &e) {
		return false
	}
	for _, fe := range e.Fields {
		if fe.Field == field {
			return true
		}
	}
	return false
}

// FR-43: gerar prova ou material a partir do plano anual usa o ano inteiro.
func TestAnnualHandoffSeed(t *testing.T) {
	t.Parallel()
	p := &Plan{ID: "p", Kind: KindAnnual, Info: Info{Title: "Anual", Subject: "Matemática", Grade: "5º ano"},
		Content: Content{Objectives: []string{"o"}, Annual: sampleAnnual()}}
	h, err := p.BuildHandoff(ActionGenerateAssessment)
	if err != nil {
		t.Fatal(err)
	}
	if len(h.Seed.Skills) != 2 || h.Seed.Outline[0] != "1º bimestre · Frações" || h.Seed.Outline[1] != "2º bimestre · Decimais" ||
		h.Seed.Syllabus != "Equivalência" {
		t.Fatalf("semente = %+v", h.Seed)
	}
}
