package domain

import (
	"reflect"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
)

var pdf = []byte("%PDF-1.7 conteúdo")

func lesson() Briefing {
	return Briefing{ClassGroupID: "c1", SubjectID: "s1", Theme: " Frações "}
}

// FR-63: padrões da main.
func TestBriefingNormalize(t *testing.T) {
	b := Briefing{ClassGroupID: "c1", SubjectID: "s1", Theme: " Frações ", PreferredSkills: []string{" ef05ma03 ", "EF05MA03", "", "EF05MA04"},
		Clarifications: []Clarification{{Question: " Q? ", Answer: " A "}}}.Normalize()
	if b.Kind != KindLesson || b.Base != BaseScratch || b.Language != LanguagePTBR || b.DurationMinutes != 50 || b.Theme != "Frações" ||
		!reflect.DeepEqual(b.PreferredSkills, []string{"EF05MA03", "EF05MA04"}) || b.Clarifications[0] != (Clarification{"Q?", "A"}) {
		t.Fatalf("= %+v", b)
	}
	a := Briefing{Kind: KindAnnual, DurationMinutes: 50, PeriodKind: " bimestre "}.Normalize()
	if a.DurationMinutes != 0 || a.LessonsPerWeek != 2 || a.PeriodKind != PeriodBimester {
		t.Fatalf("anual = %+v", a)
	}
	if err := lesson().Normalize().Validate(); err != nil {
		t.Fatal(err)
	}
}

func briefErr(t *testing.T, b Briefing) []string {
	t.Helper()
	return fields(t, b.Normalize().Validate())
}

// FR-63, FR-64: regras do assistente da main.
func TestBriefingValidate(t *testing.T) {
	got := briefErr(t, Briefing{Kind: "X", Base: "Y", Methodology: "zen", Language: "fr", DurationMinutes: MaxDurationMinutes + 1})
	for _, w := range []string{"classGroupId:required", "subjectId:required", "kind:not_allowed", "base:not_allowed", "theme:required", "methodology:not_allowed", "language:not_allowed"} {
		if !contains(got, w) {
			t.Errorf("falta %s em %v", w, got)
		}
	}
	// Tema opcional no anual e no livro.
	an := Briefing{ClassGroupID: "c", SubjectID: "s", Kind: KindAnnual, PeriodKind: PeriodTrimester}
	if err := an.Normalize().Validate(); err != nil {
		t.Fatalf("anual sem tema: %v", err)
	}
	bk := Briefing{ClassGroupID: "c", SubjectID: "s", Base: BaseBook, BookSummary: "resumo"}
	if err := bk.Normalize().Validate(); err != nil {
		t.Fatalf("livro sem tema: %v", err)
	}
	cases := []struct {
		name string
		edit func(*Briefing)
		want string
	}{
		{"tema longo", func(b *Briefing) { b.Theme = strings.Repeat("é", MaxTitleLen+1) }, "theme:too_long"},
		{"objetos longos", func(b *Briefing) { b.KnowledgeObjects = strings.Repeat("a", MaxTextLen+1) }, "knowledgeObjects:too_long"},
		{"objetivos longos", func(b *Briefing) { b.LearningObjectives = strings.Repeat("a", MaxTextLen+1) }, "learningObjectives:too_long"},
		{"51 habilidades", func(b *Briefing) {
			for i := 0; i <= MaxBNCCRefs; i++ {
				b.PreferredSkills = append(b.PreferredSkills, "EF"+strings.Repeat("X", i%5)+string(rune('A'+i%26))+string(rune('A'+i/26)))
			}
		}, "preferredSkills:too_many"},
		{"código longo", func(b *Briefing) { b.PreferredSkills = []string{strings.Repeat("X", MaxBNCCCodeLen+1)} }, "preferredSkills[0]:too_long"},
		{"4 esclarecimentos", func(b *Briefing) { b.Clarifications = make([]Clarification, 4) }, "clarifications:too_many"},
		{"resposta vazia", func(b *Briefing) { b.Clarifications = []Clarification{{Question: "Q"}} }, "clarifications[0].answer:invalid"},
		{"resumo sem livro", func(b *Briefing) { b.BookSummary = "x" }, "bookSummary:requires_book_base"},
		{"livro sem resumo nem arquivo", func(b *Briefing) { b.Base = BaseBook }, "bookSummary:required"},
		{"resumo longo", func(b *Briefing) { b.Base = BaseBook; b.BookSummary = strings.Repeat("a", MaxBookSummaryLen+1) }, "bookSummary:too_long"},
		{"duração 0 explícita vira 50, mas -1 não", func(b *Briefing) { b.DurationMinutes = -1 }, "durationMinutes:out_of_range"},
		{"período em aula", func(b *Briefing) { b.PeriodKind = PeriodBimester }, "periodKind:only_for_annual"},
		{"arquivo de livro que não é PDF", func(b *Briefing) {
			b.Base = BaseBook
			b.BookFile = &File{Data: []byte("\x89PNG\r\n\x1a\n...")}
		}, "bookFile:unsupported_type"},
		{"exe renomeado (AC-72)", func(b *Briefing) {
			b.Base = BaseBook
			b.BookFile = &File{Name: "livro.pdf", Data: []byte("MZ\x90\x00")}
		}, "bookFile:unsupported_type"},
		{"livro de 13 MB (AC-72)", func(b *Briefing) {
			b.Base = BaseBook
			b.BookFile = &File{Data: append(append([]byte{}, pdf...), make([]byte, MaxFileBytes)...)}
		}, "bookFile:too_large"},
		{"livro vazio", func(b *Briefing) { b.Base = BaseBook; b.BookFile = &File{} }, "bookFile:empty"},
		{"referência texto", func(b *Briefing) { b.ReferenceFile = &File{Data: []byte("texto")} }, "referenceFile:unsupported_type"},
	}
	for _, c := range cases {
		b := lesson()
		c.edit(&b)
		if got := briefErr(t, b); !contains(got, c.want) {
			t.Errorf("%s: %v (quero %s)", c.name, got, c.want)
		}
	}
	// Anual: divisão obrigatória, número do período até o total, aulas por semana.
	for _, c := range []struct {
		b    Briefing
		want string
	}{
		{Briefing{PeriodKind: ""}, "periodKind:required"},
		{Briefing{PeriodKind: PeriodSemester, PeriodNumber: 3}, "periodNumber:out_of_range"},
		{Briefing{PeriodKind: PeriodBimester, PeriodNumber: -1}, "periodNumber:out_of_range"},
		{Briefing{PeriodKind: PeriodBimester, LessonsPerWeek: MaxLessonsPerWeek + 1}, "lessonsPerWeek:out_of_range"},
		{Briefing{PeriodKind: PeriodBimester, ReferenceFile: &File{Data: pdf}}, "referenceFile:only_for_lesson"},
	} {
		b := c.b
		b.ClassGroupID, b.SubjectID, b.Kind = "c", "s", KindAnnual
		if got := briefErr(t, b); !contains(got, c.want) {
			t.Errorf("anual %+v: %v", c.b, got)
		}
	}
	// Arquivos válidos: PDF de livro; PNG, JPEG e WEBP de referência.
	for _, data := range [][]byte{pdf, []byte("\x89PNG\r\n\x1a\nxx"), []byte("\xff\xd8\xff\xe0xx"), []byte("RIFF\x00\x00\x00\x00WEBPVP8 ")} {
		b := lesson()
		b.ReferenceFile = &File{Data: data}
		if err := b.Normalize().Validate(); err != nil {
			t.Errorf("referência %q: %v", data[:4], err)
		}
	}
	b := lesson()
	b.Base, b.BookFile = BaseBook, &File{Name: "livro.pdf", Data: pdf}
	nb := b.Normalize()
	if err := nb.Validate(); err != nil || nb.BookFile.ContentType != "application/pdf" {
		t.Fatalf("livro PDF: %v", err)
	}
	// FR-64: o briefing gravado não leva os bytes.
	if s := nb.Stored(); s.BookFile.Data != nil || s.BookFile.Name != "livro.pdf" || s.BookFile.ContentType != "application/pdf" || nb.BookFile.Data == nil {
		t.Fatalf("stored = %+v", s.BookFile)
	}
	if s := lesson().Stored(); s.BookFile != nil || s.ReferenceFile != nil {
		t.Fatal("stored sem arquivos")
	}
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func TestEnumsAndLabels(t *testing.T) {
	if !Methodology("").Valid() || MethodologyFiveE.Label() != "modelo 5E" || !strings.Contains(MethodologyFiveE.Guidance(), "Engajar") || MethodologyLecture.Guidance() == "" {
		t.Fatal("metodologia")
	}
	if len(methodologies) != 11 {
		t.Fatalf("%d metodologias (10 da main + vazia)", len(methodologies))
	}
	if LanguageES.Label() != "Español" || Language("fr").Valid() {
		t.Fatal("idioma")
	}
	for k, n := range map[PeriodKind]int{PeriodBimester: 4, PeriodTrimester: 3, PeriodSemester: 2} {
		if k.Count() != n || !k.Valid() {
			t.Errorf("%s", k)
		}
	}
	if DefaultPeriodName(PeriodTrimester, 2) != "2º trimestre" || PeriodKind("ANO").Valid() {
		t.Fatal("nome do período")
	}
	if DetectContentType([]byte("RIFF1234WAVE")) != "" || DetectContentType(nil) != "" {
		t.Fatal("detecção")
	}
}

func goodLesson() Generated {
	return Generated{
		Title: "Frações",
		Content: Content{
			Objectives:   []string{"Comparar frações"},
			Competencies: []BNCCRef{{Code: "CG2", Description: "pensamento"}},
			Skills:       []BNCCRef{{Code: "ef05ma03", Description: "da IA"}, {Code: "EF99XX99", Description: "inventada"}},
			Stages: []Stage{
				{Name: "Abertura", DurationMinutes: 10, Description: "x", Skills: []string{"EF05MA03", "EF01LP01"}},
				{Name: "Prática", DurationMinutes: 30, TeacherScript: "y"},
			},
		},
	}
}

var cand = Candidates{"EF05MA03": "Oficial MA03", "EF05MA04": "Oficial MA04"}

// BR-50, AC-80: limpeza da BNCC pelas candidatas, descrição oficial, etapas ajustadas.
func TestPostProcessLesson(t *testing.T) {
	g := goodLesson()
	b := lesson().Normalize() // 50 min
	removed, err := PostProcess(&g, b, cand)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(removed, []string{"EF99XX99", "EF01LP01"}) {
		t.Fatalf("removidos = %v", removed)
	}
	if !reflect.DeepEqual(g.Content.Skills, []BNCCRef{{Code: "EF05MA03", Description: "Oficial MA03"}}) || !reflect.DeepEqual(g.Content.Stages[0].Skills, []string{"EF05MA03"}) {
		t.Fatalf("limpeza = %+v", g.Content)
	}
	if g.Content.Stages[0].DurationMinutes+g.Content.Stages[1].DurationMinutes != 50 {
		t.Fatalf("etapas = %+v", g.Content.Stages)
	}
	if g.Content.Competencies[0].Code != "CG2" {
		t.Fatal("competência não passa pelo catálogo")
	}
	// AC-80: só códigos inventados → sem habilidades → 502.
	g = goodLesson()
	g.Content.Skills = []BNCCRef{{Code: "EF99XX99"}}
	g.Content.Stages[0].Skills = []string{"EM13LGG101"}
	removed, err = PostProcess(&g, b, cand)
	kindOf(t, err, errs.BadGateway, MsgInvalidOutput)
	if len(removed) != 2 {
		t.Fatalf("removidos = %v", removed)
	}
	if e, _ := errs.As(err); !contains(detailStrings(e), "content.skills:required_by_bncc") {
		t.Fatalf("details = %v", e.Details)
	}
	// Tipo trocado.
	g = goodLesson()
	g.Annual = &Annual{}
	_, err = PostProcess(&g, b, cand)
	kindOf(t, err, errs.BadGateway, "")
}

func detailStrings(e *errs.Error) []string {
	var out []string
	for _, d := range e.Details {
		out = append(out, d.Field+":"+d.Reason)
	}
	return out
}

// Generated.Validate: regras da main sobre a saída da IA.
func TestGeneratedValidate(t *testing.T) {
	cases := []struct {
		name string
		edit func(*Generated)
		want string
	}{
		{"sem competências", func(g *Generated) { g.Content.Competencies = nil }, "content.competencies:required_by_bncc"},
		{"sem objetivos", func(g *Generated) { g.Content.Objectives = nil }, "content.objectives:required"},
		{"sem etapas", func(g *Generated) { g.Content.Stages = nil }, "content.stages:required"},
		{"etapa só com nome", func(g *Generated) { g.Content.Stages[1] = Stage{Name: "Fim"} }, "content.stages[1]:empty"},
		{"etapa sem nome de verdade", func(g *Generated) { g.Content.Stages[0].Name = "x" }, "content.stages[0].name:required"},
		{"objetivo em branco", func(g *Generated) { g.Content.Objectives = []string{" "} }, "content.objectives[0]:blank"},
		{"etapa negativa", func(g *Generated) { g.Content.Stages[0].DurationMinutes = -1 }, "content.stages[0].durationMinutes:out_of_range"},
		{"atividade sem título", func(g *Generated) { g.Content.Activities = []Activity{{Description: "x"}} }, "content.activities[0].title:required"},
		{"resumo longo", func(g *Generated) { g.Content.Summary = strings.Repeat("a", MaxTextLen+1) }, "content.summary:too_long"},
		{"notas longas", func(g *Generated) { g.Content.Notes = strings.Repeat("a", MaxTextLen+1) }, "content.notes:too_long"},
		{"roteiro longo", func(g *Generated) { g.Content.Stages[0].TeacherScript = strings.Repeat("a", MaxTextLen+1) }, "content.stages[0].teacherScript:too_long"},
		{"51 etapas", func(g *Generated) {
			g.Content.Stages = make([]Stage, MaxStages+1)
			for i := range g.Content.Stages {
				g.Content.Stages[i] = Stage{Name: "Etapa", Description: "x"}
			}
		}, "content.stages:too_many"},
	}
	for _, c := range cases {
		g := goodLesson()
		CleanBNCC(&g.Content, nil, cand)
		c.edit(&g)
		if got := fields(t, g.Validate()); !contains(got, c.want) {
			t.Errorf("%s: %v", c.name, got)
		}
	}
}

func annualOut(periods int) Generated {
	g := Generated{Content: Content{Objectives: []string{"o"}, Competencies: []BNCCRef{{Code: "CG1"}}}, Annual: &Annual{PeriodKind: PeriodSemester, PeriodNumber: 9, LessonsPerWeek: 99}}
	for i := 0; i < periods; i++ {
		g.Annual.Periods = append(g.Annual.Periods, AnnualPeriod{Name: "qualquer", Units: []AnnualUnit{{Title: "U", Skills: []BNCCRef{{Code: "EF05MA04"}}, Lessons: 8}}})
	}
	return g
}

// AC-71: anual em bimestres; a estrutura do ano vem do briefing, não da IA.
func TestPostProcessAnnual(t *testing.T) {
	b := Briefing{ClassGroupID: "c", SubjectID: "s", Kind: KindAnnual, PeriodKind: PeriodBimester}.Normalize()
	g := annualOut(6)
	if _, err := PostProcess(&g, b, cand); err != nil {
		t.Fatal(err)
	}
	a := g.Annual
	if a.PeriodKind != PeriodBimester || a.PeriodNumber != 0 || a.LessonsPerWeek != 2 || len(a.Periods) != 4 ||
		a.Periods[0].Name != "1º bimestre" || a.Periods[3].Name != "4º bimestre" || a.Periods[0].Units[0].Skills[0].Description != "Oficial MA04" {
		t.Fatalf("anual = %+v", a)
	}
	// Um período só: 2º trimestre.
	b2 := Briefing{ClassGroupID: "c", SubjectID: "s", Kind: KindAnnual, PeriodKind: PeriodTrimester, PeriodNumber: 2}.Normalize()
	g = annualOut(3)
	if _, err := PostProcess(&g, b2, cand); err != nil || len(g.Annual.Periods) != 1 || g.Annual.Periods[0].Name != "2º trimestre" {
		t.Fatalf("um período: %v %+v", err, g.Annual)
	}
	// Anual pedido, aula devolvida; período sem unidade.
	g = annualOut(1)
	g.Annual = nil
	_, err := PostProcess(&g, b, cand)
	kindOf(t, err, errs.BadGateway, "")
	g = annualOut(2)
	g.Annual.Periods[1].Units = nil
	_, err = PostProcess(&g, b, cand)
	if e, _ := errs.As(err); e == nil || !contains(detailStrings(e), "annual.periods[1].units:required") {
		t.Fatalf("período sem unidade: %v", err)
	}
	// Limites do anual.
	g = annualOut(1)
	AlignAnnual(g.Annual, b)
	g.Annual.Periods[0].Units[0].Lessons = MaxLessonsPerUnit + 1
	g.Annual.Periods[0].Units[0].Contents = []string{" "}
	got := fields(t, g.Validate())
	for _, w := range []string{"annual.periods[0].units[0].lessons:out_of_range", "annual.periods[0].units[0].contents[0]:blank"} {
		if !contains(got, w) {
			t.Errorf("falta %s em %v", w, got)
		}
	}
}

// main: FitStageDurations mantém a proporção e põe o arredondamento na maior etapa.
func TestFitStageDurations(t *testing.T) {
	st := []Stage{{DurationMinutes: 10}, {DurationMinutes: 20}, {DurationMinutes: 10}}
	if !FitStageDurations(st, 50) || st[0].DurationMinutes+st[1].DurationMinutes+st[2].DurationMinutes != 50 || st[1].DurationMinutes != 24 || st[0].DurationMinutes != 13 {
		t.Fatalf("= %+v", st)
	}
	same := []Stage{{DurationMinutes: 25}, {DurationMinutes: 25}}
	if FitStageDurations(same, 50) {
		t.Fatal("já somava 50")
	}
	if FitStageDurations([]Stage{{}, {}}, 50) || FitStageDurations(nil, 50) || FitStageDurations(st, 0) {
		t.Fatal("casos sem ajuste")
	}
	tiny := []Stage{{DurationMinutes: 1}, {DurationMinutes: 1000}}
	FitStageDurations(tiny, 50)
	if tiny[0].DurationMinutes != 1 || tiny[0].DurationMinutes+tiny[1].DurationMinutes != 50 {
		t.Fatalf("etapa mínima: %+v", tiny)
	}
}

// FR-74, FR-76: plano à mão e edição com versão.
func TestManualAndEdit(t *testing.T) {
	known := map[string]string{"EF05MA03": "x"}
	c := Content{Skills: []BNCCRef{{Code: "EF05MA03"}}, Stages: []Stage{{Name: "Rascunho"}}}
	if err := CheckManual(KindLesson, "Meu plano", 50, c, nil, known); err != nil {
		t.Fatalf("rascunho com etapa vazia deve passar: %v", err)
	}
	bad := Content{Skills: []BNCCRef{{Code: "EF09HI01"}}}
	got := fields(t, CheckManual(KindLesson, strings.Repeat("t", MaxTitleLen+1), -1, bad, &Annual{}, known))
	for _, w := range []string{"title:too_long", "durationMinutes:out_of_range", "annual:only_for_annual", "bnccSkills.EF09HI01:NOT_IN_GRADE_SUBJECT"} {
		if !contains(got, w) {
			t.Errorf("falta %s em %v", w, got)
		}
	}
	if err := CheckManual("X", "", 0, Content{}, nil, known); !contains(fields(t, err), "kind:not_allowed") {
		t.Fatal("tipo")
	}
	if err := CheckManual(KindAnnual, "", 0, Content{}, &Annual{PeriodKind: "X"}, known); !contains(fields(t, err), "annual.periodKind:not_allowed") {
		t.Fatal("anual inválido")
	}

	p := Plan{Kind: KindLesson, Title: "A", DurationMinutes: 50, Version: 3, CreatedAt: t0}
	title, dur := "  ", 45
	if err := p.Apply(Edit{Title: &title, DurationMinutes: &dur, Content: &c}, 3, known, t0); err != nil {
		t.Fatal(err)
	}
	if p.Title != DefaultManualTitle || p.DurationMinutes != 45 || p.Version != 4 || len(p.Content.Skills) != 1 || !p.UpdatedAt.Equal(t0) {
		t.Fatalf("= %+v", p)
	}
	kindOf(t, p.Apply(Edit{Title: &title}, 3, known, t0), errs.Conflict, MsgVersionConflict)
	kindOf(t, p.Apply(Edit{}, 4, known, t0), errs.Invalid, "")
	if err := p.Apply(Edit{Content: &bad}, 4, known, t0); err == nil || p.Version != 4 || len(p.Content.Skills) != 1 {
		t.Fatalf("edição inválida mudou o plano: %v %+v", err, p)
	}
	an := Plan{Kind: KindAnnual, Version: 1}
	annual := &Annual{PeriodKind: PeriodBimester, Periods: []AnnualPeriod{{Name: "1º bimestre", Units: []AnnualUnit{{Title: "U", Skills: []BNCCRef{{Code: "EF05MA03"}}}}}}}
	if err := an.Apply(Edit{Annual: annual}, 1, known, t0); err != nil || an.Version != 2 || !reflect.DeepEqual(an.SkillCodes(), []string{"EF05MA03"}) {
		t.Fatalf("anual: %v %+v", err, an)
	}
}

func TestSkillCodes(t *testing.T) {
	p := Plan{Content: Content{Skills: []BNCCRef{{Code: "A"}, {Code: "B"}}, Stages: []Stage{{Skills: []string{"B", "C", ""}}}},
		Annual: &Annual{Periods: []AnnualPeriod{{Units: []AnnualUnit{{Skills: []BNCCRef{{Code: "D"}, {Code: "A"}}}}}}}}
	if got := p.SkillCodes(); !reflect.DeepEqual(got, []string{"A", "B", "C", "D"}) {
		t.Fatalf("= %v", got)
	}
}

// §6.6, AC-76.
func TestAccess(t *testing.T) {
	A, C, T := reqctx.RoleSchoolAdmin, reqctx.RoleCoordinator, reqctx.RoleTeacher
	mine := Plan{AuthorUserID: "u1"}
	for _, r := range []reqctx.Role{A, C, T} {
		if !CanUseAI(r) {
			t.Errorf("%s não usa IA", r)
		}
	}
	if CanUseAI(reqctx.RolePlatformAdmin) || CanUseAI("") {
		t.Fatal("papel fora da escola usa IA")
	}
	if !CanSee(A, "x", mine) || !CanSee(C, "x", mine) || !CanSee(T, "u1", mine) || CanSee(T, "u2", mine) || CanSee(T, "", Plan{}) {
		t.Fatal("ver plano")
	}
	if err := CheckAuthor(T, "u1", mine); err != nil {
		t.Fatal(err)
	}
	kindOf(t, CheckAuthor(T, "u2", mine), errs.NotFound, MsgPlanNotFound)
	kindOf(t, CheckAuthor(C, "u2", mine), errs.Forbidden, MsgOnlyAuthor)
	kindOf(t, CheckAuthor(A, "u2", mine), errs.Forbidden, MsgOnlyAuthor)
	if err := CheckDelete(A, "u2", mine); err != nil {
		t.Fatal("admin apaga qualquer plano")
	}
	kindOf(t, CheckDelete(C, "u2", mine), errs.Forbidden, "")
	if !SeesFullWallet(A) || !SeesFullWallet(C) || SeesFullWallet(T) {
		t.Fatal("carteira")
	}
}
