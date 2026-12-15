package domain

import (
	"reflect"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/shared/errs"
)

// FR-71: as 15 ações da main; FR-72: só reescrita no anual.
func TestActionsCatalog(t *testing.T) {
	all := append(append([]AIAction{}, rewriteActions...), insertActions...)
	if len(all) != 15 {
		t.Fatalf("%d ações", len(all))
	}
	for _, a := range all {
		if !a.Valid() || len(a.TargetSections()) != 1 {
			t.Errorf("%s", a)
		}
	}
	for _, a := range []AIAction{"generate_slides", "generate_assessment", ""} {
		if a.Valid() || a.TargetSections() != nil {
			t.Errorf("%q não é ação desta spec", a)
		}
	}
	for a, want := range map[AIAction]Section{AIGenerateExercises: SectionActivities, AIGenerateRubric: SectionAssessment,
		AIGenerateMaterialsList: SectionResources, AIGenerateHomework: SectionHomework, AIInsertDynamic: SectionStages, AISimplify: SectionStages} {
		if a.TargetSections()[0] != want {
			t.Errorf("%s → %v", a, a.TargetSections())
		}
	}
	if !AIShorten.AllowedForAnnual() || !AIAdaptASD.AllowedForAnnual() || AIInsertDynamic.AllowedForAnnual() || AIGenerateHomework.AllowedForAnnual() {
		t.Fatal("anual")
	}
	if AdaptationLabel(AIAdaptASD) != "TEA" || AdaptationLabel(AIAdaptADHD) != "TDAH" || AdaptationLabel(AIAdaptLowLiteracy) != "baixa alfabetização" || AdaptationLabel("x") != "x" {
		t.Fatal("rótulos da main")
	}
	if !AIShorten.ResizesDuration() || AIRewrite.ResizesDuration() || !AIAdaptADHD.IsAdaptation() || AIRewrite.IsAdaptation() {
		t.Fatal("classificação")
	}
	if Section("x").Valid() {
		t.Fatal("seção")
	}
}

func basePlan() Plan {
	return Plan{Kind: KindLesson, DurationMinutes: 50, Content: Content{
		Objectives:   []string{"Comparar frações"},
		Competencies: []BNCCRef{{Code: "CG2"}},
		Skills:       []BNCCRef{{Code: "EF05MA03", Description: "Oficial MA03"}},
		Syllabus:     "Frações",
		Methodology:  "Expositiva",
		Stages:       []Stage{{Name: "Abertura", DurationMinutes: 20, Description: "a"}, {Name: "Prática", DurationMinutes: 30, Description: "b"}},
		Resources:    []string{"Quadro"},
		Assessment:   []string{"Observação"},
		Notes:        "Notas do professor",
	}}
}

// FR-71, FR-72.
func TestNewTransformRequest(t *testing.T) {
	src := basePlan()
	r, err := NewTransformRequest(src, AISimplify, "", "  mais curto  ")
	if err != nil || r.Section != SectionAll || r.Instruction != "mais curto" || r.DurationMinutes != 50 {
		t.Fatalf("= %+v %v", r, err)
	}
	// O pedido é uma cópia: as guardas mexem nele sem tocar o plano gravado.
	r.Content.Objectives[0] = "mudou"
	r.Content.Stages[0].Skills = append(r.Content.Stages[0].Skills, "X")
	if src.Content.Objectives[0] != "Comparar frações" || len(src.Content.Stages[0].Skills) != 0 {
		t.Fatal("pedido não copiou o conteúdo")
	}
	_, err = NewTransformRequest(basePlan(), "generate_slides", "aba", strings.Repeat("a", MaxListItemLen+1))
	if got := fields(t, err); !reflect.DeepEqual(got, []string{"action:not_allowed", "section:not_allowed", "instruction:too_long"}) {
		t.Fatalf("= %v", got)
	}
	an := Plan{Kind: KindAnnual, Annual: &Annual{PeriodKind: PeriodBimester}}
	if r, err := NewTransformRequest(an, AIRewrite, SectionStages, ""); err != nil || r.Section != SectionAll {
		t.Fatalf("anual força all: %+v %v", r, err)
	}
	_, err = NewTransformRequest(an, AIInsertDynamic, "", "")
	if got := fields(t, err); !reflect.DeepEqual(got, []string{"action:not_for_annual"}) {
		t.Fatalf("inserção no anual: %v", got)
	}
}

// FR-73: só plano de aula original.
func TestCheckAdaptable(t *testing.T) {
	if err := CheckAdaptable(basePlan(), AIAdaptASD); err != nil {
		t.Fatal(err)
	}
	ad := basePlan()
	ad.Origin = OriginAdaptation
	got := fields(t, CheckAdaptable(ad, AISimplify))
	if !reflect.DeepEqual(got, []string{"action:not_allowed", "plan:not_adaptable"}) {
		t.Fatalf("= %v", got)
	}
	if err := CheckAdaptable(Plan{Kind: KindAnnual}, AIAdaptADHD); err == nil {
		t.Fatal("anual adaptado")
	}
}

func revise(t *testing.T, action AIAction, section Section, edit func(*Transformed)) (Revision, error) {
	t.Helper()
	req, err := NewTransformRequest(basePlan(), action, section, "")
	if err != nil {
		t.Fatal(err)
	}
	out := Transformed{Content: cloneContent(req.Content), Summary: " Simplifiquei. "}
	edit(&out)
	return CheckRevision(req, out, cand)
}

// BR-53, AC-73: só a seção pedida muda; campos do professor ficam.
func TestCheckRevisionSection(t *testing.T) {
	rev, err := revise(t, AISimplify, SectionStages, func(o *Transformed) {
		o.Content.Stages = []Stage{{Name: "Única", DurationMinutes: 50, Description: "simples"}}
		o.Content.Objectives = []string{"a IA mexeu aqui também"}
		o.Content.Notes = "Mantido sem alteração"
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(rev.Content.Stages) != 1 || rev.Content.Objectives[0] != "Comparar frações" || rev.Content.Notes != "Notas do professor" || rev.Summary != "Simplifiquei." || rev.DurationMinutes != 50 {
		t.Fatalf("= %+v", rev)
	}
	// Seção alvo apagada → recusa.
	_, err = revise(t, AISimplify, SectionStages, func(o *Transformed) { o.Content.Stages = nil })
	kindOf(t, err, errs.BadGateway, MsgInvalidOutput)
	// Enchimento numa seção que não é alvo vira vazio e volta do original.
	rev, err = revise(t, AIRewrite, SectionAll, func(o *Transformed) { o.Content.Syllabus = "[]" })
	if err != nil || rev.Content.Syllabus != "Frações" {
		t.Fatalf("enchimento restaurado: %+v %v", rev.Content.Syllabus, err)
	}
	// Etapa que só tinha enchimento fica sem texto → recusa (como na main).
	_, err = revise(t, AIRewrite, SectionAll, func(o *Transformed) { o.Content.Stages[0].Description = "null" })
	kindOf(t, err, errs.BadGateway, MsgInvalidOutput)
	// Enchimento na seção pedida: vira etapa sem nome → recusa.
	_, err = revise(t, AISimplify, SectionStages, func(o *Transformed) { o.Content.Stages[1].Name = "[]" })
	kindOf(t, err, errs.BadGateway, "")
}

// BR-53: plano inteiro como alvo — seção esquecida volta; lixo é recusado.
func TestCheckRevisionAll(t *testing.T) {
	rev, err := revise(t, AIRewrite, SectionAll, func(o *Transformed) {
		o.Content.Resources = nil // esquecida
		o.Content.Stages[0].Description = "reescrita"
	})
	if err != nil || !reflect.DeepEqual(rev.Content.Resources, []string{"Quadro"}) || rev.Content.Stages[0].Description != "reescrita" {
		t.Fatalf("restaurar esquecida: %+v %v", rev, err)
	}
	// Mais da metade das seções apagadas → recusa.
	_, err = revise(t, AIRewrite, SectionAll, func(o *Transformed) {
		o.Content.Objectives, o.Content.Syllabus, o.Content.Methodology, o.Content.Resources, o.Content.Assessment = nil, "", "", nil, nil
		o.Content.Competencies = nil
	})
	kindOf(t, err, errs.BadGateway, "")
	// Alvo da ação (etapas) apagado com plano inteiro → recusa.
	_, err = revise(t, AIInsertDynamic, SectionAll, func(o *Transformed) { o.Content.Stages = nil })
	kindOf(t, err, errs.BadGateway, "")
}

// BR-53: tarefa de casa só por "gerar tarefa"; observações só na adaptação.
func TestKeepTeacherFields(t *testing.T) {
	rev, _ := revise(t, AIRewrite, SectionAll, func(o *Transformed) { o.Content.Homework = "Lista 1"; o.Content.Notes = "x" })
	if rev.Content.Homework != "" || rev.Content.Notes != "Notas do professor" {
		t.Fatalf("reescrita: %+v", rev.Content)
	}
	rev, _ = revise(t, AIGenerateHomework, SectionAll, func(o *Transformed) { o.Content.Homework = "Lista 1" })
	if rev.Content.Homework != "Lista 1" {
		t.Fatal("gerar tarefa de casa")
	}
	rev, _ = revise(t, AIAdaptASD, SectionAll, func(o *Transformed) { o.Content.Notes = "Rotina visual" })
	if rev.Content.Notes != "Rotina visual" {
		t.Fatal("adaptação muda observações")
	}
	// "Sem tarefa de casa." onde estava vazio vira vazio (CleanFiller).
	c := CleanFiller(Content{}, Content{Homework: "Sem tarefa de casa.", Notes: "Nenhuma", Objectives: []string{"[]", "ok"}})
	if c.Homework != "" || c.Notes != "" || !reflect.DeepEqual(c.Objectives, []string{"ok"}) {
		t.Fatalf("enchimento = %+v", c)
	}
	if c := CleanFiller(Content{Homework: "x"}, Content{Homework: "Sem usar calculadora, resolva..."}); c.Homework == "" {
		t.Fatal("tarefa de verdade apagada")
	}
}

// BR-53, AC-73: encurtar e ampliar precisam mudar a carga; resumo escrito pelo servidor.
func TestRevisedDuration(t *testing.T) {
	rev, err := revise(t, AIShorten, SectionAll, func(o *Transformed) {
		o.Content.Stages = []Stage{{Name: "Abertura", DurationMinutes: 10, Description: "a"}, {Name: "Prática", DurationMinutes: 20, Description: "b"}}
	})
	if err != nil || rev.DurationMinutes != 30 || !strings.HasPrefix(rev.Summary, "Reduzi a aula de 50 para 30 minutos: Abertura (10 min), Prática (20 min)") {
		t.Fatalf("encurtar: %+v %v", rev, err)
	}
	_, err = revise(t, AIShorten, SectionAll, func(o *Transformed) {})
	kindOf(t, err, errs.BadGateway, "")
	if d, ok := RevisedDuration(AILengthen, 50, nil, []Stage{{DurationMinutes: 80}}); !ok || d != 80 {
		t.Fatal("ampliar")
	}
	for _, c := range []struct {
		a      AIAction
		after  int
		wantOK bool
	}{{AILengthen, 40, false}, {AIShorten, MaxDurationMinutes + 1, false}, {AIShorten, 0, false}, {AIRewrite, 10, true}} {
		if _, ok := RevisedDuration(c.a, 50, []Stage{{DurationMinutes: 50}}, []Stage{{DurationMinutes: c.after}}); ok != c.wantOK {
			t.Errorf("%+v", c)
		}
	}
	if !strings.HasPrefix(DurationSummary(AILengthen, 50, 80, nil), "Ampliei a aula de 50 para 80 minutos.") {
		t.Fatal("resumo de ampliar")
	}
}

// BR-53: a limpeza não pode deixar sem BNCC um plano que tinha.
func TestCheckRevisionBNCC(t *testing.T) {
	_, err := revise(t, AIRewrite, SectionAll, func(o *Transformed) { o.Content.Skills = []BNCCRef{{Code: "EF09HI01"}} })
	kindOf(t, err, errs.BadGateway, "")
	rev, err := revise(t, AIRewrite, SectionAll, func(o *Transformed) {
		o.Content.Skills = []BNCCRef{{Code: "EF05MA03"}, {Code: "EF09HI01"}}
	})
	if err != nil || !reflect.DeepEqual(rev.BnccRemoved, []string{"EF09HI01"}) || rev.Content.Skills[0].Description != "Oficial MA03" {
		t.Fatalf("= %+v %v", rev, err)
	}
	// Etapa vazia na resposta → recusa.
	_, err = revise(t, AIRewrite, SectionAll, func(o *Transformed) { o.Content.Stages[0] = Stage{Name: "Abertura"} })
	kindOf(t, err, errs.BadGateway, "")
}

// FR-72: revisão do anual mantém a estrutura do ano e não pode perder os períodos.
func TestCheckRevisionAnnual(t *testing.T) {
	g := annualOut(2)
	b := Briefing{ClassGroupID: "c", SubjectID: "s", Kind: KindAnnual, PeriodKind: PeriodBimester}.Normalize()
	if _, err := PostProcess(&g, b, cand); err != nil {
		t.Fatal(err)
	}
	p := Plan{Kind: KindAnnual, Content: g.Content, Annual: g.Annual}
	req, err := NewTransformRequest(p, AISimplify, "", "")
	if err != nil {
		t.Fatal(err)
	}
	out := Transformed{Content: cloneContent(req.Content), Annual: cloneAnnual(req.Annual)}
	out.Annual.PeriodKind, out.Annual.LessonsPerWeek = PeriodSemester, 9
	out.Annual.Periods[0].Units[0].Title = "Simplificada"
	rev, err := CheckRevision(req, out, cand)
	if err != nil || rev.Annual.PeriodKind != PeriodBimester || rev.Annual.LessonsPerWeek != 2 || rev.Annual.Periods[0].Units[0].Title != "Simplificada" || rev.DurationMinutes != 0 {
		t.Fatalf("= %+v %v", rev.Annual, err)
	}
	out.Annual = nil
	_, err = CheckRevision(req, out, cand)
	kindOf(t, err, errs.BadGateway, "")
	// Anual feito à mão sem divisão: não entra em pânico.
	bare := Plan{Kind: KindAnnual, Content: Content{Skills: []BNCCRef{{Code: "EF05MA03"}}}}
	req2, _ := NewTransformRequest(bare, AIRewrite, "", "")
	if _, err := CheckRevision(req2, Transformed{Content: cloneContent(bare.Content)}, cand); err != nil {
		t.Fatalf("anual sem divisão: %v", err)
	}
}

// FR-66: limpeza das perguntas; anual não passa pelo esclarecimento.
func TestCleanQuestions(t *testing.T) {
	in := []ClarifyQuestion{
		{Question: " Qual o foco? ", Options: []string{"A", " a ", "B", "", "C", "D", "E", "F"}},
		{Question: "Sem opções suficientes", Options: []string{"Só uma"}},
		{Question: " ", Options: []string{"A", "B"}},
		{Question: "Dois", Options: []string{"X", "Y"}},
		{Question: "Três", Options: []string{"X", "Y"}},
		{Question: "Quatro", Options: []string{"X", "Y"}},
	}
	got := CleanQuestions(in)
	if len(got) != 3 || got[0].Question != "Qual o foco?" || !reflect.DeepEqual(got[0].Options, []string{"A", "B", "C", "D", "E"}) || got[2].Question != "Três" {
		t.Fatalf("= %+v", got)
	}
	if got := CleanQuestions(nil); got == nil || len(got) != 0 {
		t.Fatal("lista vazia deve ser [], não nil")
	}
	if !SkipsClarify(Briefing{Kind: KindAnnual}) || SkipsClarify(Briefing{Kind: KindLesson}) {
		t.Fatal("anual")
	}
}

// main keepAnnualStructure: período a mais sai, esquecido volta, nomes do original.
func TestKeepAnnualStructure(t *testing.T) {
	orig := &Annual{PeriodKind: PeriodBimester, LessonsPerWeek: 2, Periods: []AnnualPeriod{{Name: "1º bimestre", Units: []AnnualUnit{{Title: "A"}}}, {Name: "2º bimestre", Units: []AnnualUnit{{Title: "B"}}}}}
	out := &Annual{PeriodKind: PeriodSemester, Periods: []AnnualPeriod{{Name: "x", Units: []AnnualUnit{{Title: "A2"}}}}}
	KeepAnnualStructure(out, orig)
	if out.PeriodKind != PeriodBimester || out.LessonsPerWeek != 2 || len(out.Periods) != 2 || out.Periods[0].Name != "1º bimestre" ||
		out.Periods[0].Units[0].Title != "A2" || out.Periods[1].Units[0].Title != "B" {
		t.Fatalf("= %+v", out)
	}
	out.Periods[1].Units[0].Title = "mudou"
	if orig.Periods[1].Units[0].Title != "B" {
		t.Fatal("período restaurado compartilha o original")
	}
	longer := &Annual{Periods: []AnnualPeriod{{}, {}, {}}}
	KeepAnnualStructure(longer, orig)
	if len(longer.Periods) != 2 {
		t.Fatal("período a mais ficou")
	}
}
