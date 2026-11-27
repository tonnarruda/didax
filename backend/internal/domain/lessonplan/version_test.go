package lessonplan

import "testing"

// Cobre o diff de versões (FR-17) e a validação da saída da IA (BR-03).

func TestDiffDetectsActivityFieldChanges(t *testing.T) {
	from := Snapshot{Content: Content{Activities: []Activity{{Title: "Lista", Description: "A", DurationMinutes: 10}}}}
	to := Snapshot{Content: Content{Activities: []Activity{{Title: "Prova", Description: "B", DurationMinutes: 20}}}}
	got := map[string]bool{}
	for _, c := range DiffSnapshots(from, to) {
		got[c.Field] = true
	}
	for _, want := range []string{
		"content.activities[0].title",
		"content.activities[0].description",
		"content.activities[0].duration_minutes",
	} {
		if !got[want] {
			t.Errorf("faltou %q em %v", want, got)
		}
	}
}

func TestDiffDetectsInfoClassIDsAndGrade(t *testing.T) {
	from := Snapshot{Info: Info{Title: "A", Grade: "5º ano", ClassIDs: []string{"cls_1"}}}
	to := Snapshot{Info: Info{Title: "A", Grade: "6º ano", ClassIDs: []string{"cls_1", "cls_2"}}}
	got := map[string]bool{}
	for _, c := range DiffSnapshots(from, to) {
		got[c.Field] = true
	}
	if !got["info.grade"] || !got["info.class_ids"] {
		t.Fatalf("diff = %v, quer info.grade e info.class_ids", got)
	}
}

func TestDiffDetectsScalarAndListChanges(t *testing.T) {
	from := Snapshot{
		Info:    Info{Title: "Frações", DurationMinutes: 50},
		Content: Content{Methodology: "Aula expositiva", Objectives: []string{"a"}},
	}
	to := Snapshot{
		Info:    Info{Title: "Frações heterogêneas", DurationMinutes: 100},
		Content: Content{Methodology: "Sala invertida", Objectives: []string{"a", "b"}},
	}

	changes := DiffSnapshots(from, to)
	got := map[string]bool{}
	for _, c := range changes {
		got[c.Field] = true
	}

	for _, want := range []string{
		"info.title", "info.duration_minutes",
		"content.methodology", "content.objectives",
	} {
		if !got[want] {
			t.Errorf("diff não detectou %q; campos: %v", want, keys(got))
		}
	}
}

func TestDiffOfIdenticalSnapshotsIsEmpty(t *testing.T) {
	s := Snapshot{
		Info: Info{Title: "Frações", ClassIDs: []string{"cls_9a"}},
		Content: Content{
			Stages:     []Stage{{Name: "Introdução", DurationMinutes: 10, Description: "x"}},
			Activities: []Activity{{Title: "Lista", DurationMinutes: 20}},
			Skills:     []BNCCRef{{Code: "EF09MA01"}},
		},
	}
	if changes := DiffSnapshots(s, s.Clone()); len(changes) != 0 {
		t.Errorf("snapshots iguais deveriam gerar diff vazio, veio %v", changes)
	}
}

func TestDiffStagesFieldByField(t *testing.T) {
	// Etapas têm identidade posicional: o diff aponta o campo interno.
	from := Snapshot{Content: Content{Stages: []Stage{
		{Name: "Introdução", DurationMinutes: 10, Description: "antes"},
	}}}
	to := Snapshot{Content: Content{Stages: []Stage{
		{Name: "Introdução", DurationMinutes: 15, Description: "depois"},
	}}}

	changes := DiffSnapshots(from, to)
	got := map[string]bool{}
	for _, c := range changes {
		got[c.Field] = true
	}
	if !got["content.stages[0].duration_minutes"] || !got["content.stages[0].description"] {
		t.Errorf("quer diff por campo da etapa, veio %v", keys(got))
	}
	if got["content.stages[0].name"] {
		t.Error("o nome não mudou e não deveria aparecer no diff")
	}
}

func TestDiffStageAddedAndRemoved(t *testing.T) {
	one := Snapshot{Content: Content{Stages: []Stage{{Name: "Introdução"}}}}
	two := Snapshot{Content: Content{Stages: []Stage{{Name: "Introdução"}, {Name: "Prática"}}}}

	added := DiffSnapshots(one, two)
	if len(added) != 1 || added[0].Field != "content.stages[1]" || added[0].Before != nil {
		t.Errorf("etapa acrescentada: veio %v", added)
	}

	removed := DiffSnapshots(two, one)
	if len(removed) != 1 || removed[0].Field != "content.stages[1]" || removed[0].After != nil {
		t.Errorf("etapa removida: veio %v", removed)
	}
}

func TestReasonHelpers(t *testing.T) {
	if got := ReasonRestored(3); got != "restored:3" {
		t.Errorf("ReasonRestored = %q", got)
	}
	if got := ReasonAI(ActionSimplify); got != "ai:simplify" {
		t.Errorf("ReasonAI = %q", got)
	}
}

func TestNewVersionSnapshotsCurrentState(t *testing.T) {
	p := draft()
	p.Content.Objectives = []string{"original"}
	v := NewVersion("lpv_1", p, 2, ReasonUpdated, professor("usr_ana"), t0)

	if v.Number != 2 || v.PlanID != p.ID || v.TenantID != p.TenantID {
		t.Errorf("metadados errados: %+v", v)
	}
	if v.Author.UserID != "usr_ana" || v.Author.Role != RoleProfessor {
		t.Errorf("autor errado: %+v", v.Author)
	}

	p.Content.Objectives[0] = "alterado"
	if v.Content.Objectives[0] != "original" {
		t.Error("a versão compartilhou memória com o plano")
	}
}

// ------------------------------------------------------------- IA / BR-03 ----

func TestGeneratedValidateRequiresBNCC(t *testing.T) {
	// BR-03 — geração sem competência ou habilidade é inválida.
	base := Content{
		Objectives: []string{"objetivo"},
		Stages:     []Stage{{Name: "Introdução", Description: "Retomada do tema."}},
	}

	withBNCC := base.Clone()
	withBNCC.Competencies = []BNCCRef{{Code: "EF09MA01"}}
	withBNCC.Skills = []BNCCRef{{Code: "EF09MA02"}}
	if err := (Generated{Title: "x", Content: withBNCC}).Validate(); err != nil {
		t.Errorf("geração completa rejeitada: %v", err)
	}

	noComp := withBNCC.Clone()
	noComp.Competencies = nil
	if err := (Generated{Content: noComp}).Validate(); CodeOf(err) != CodeValidation {
		t.Errorf("sem competências: quer validation_failed, veio %v", CodeOf(err))
	}

	noSkills := withBNCC.Clone()
	noSkills.Skills = nil
	if err := (Generated{Content: noSkills}).Validate(); CodeOf(err) != CodeValidation {
		t.Errorf("sem habilidades: quer validation_failed, veio %v", CodeOf(err))
	}
}

func TestGeneratedValidateRequiresObjectivesAndStages(t *testing.T) {
	c := Content{
		Competencies: []BNCCRef{{Code: "EF09MA01"}},
		Skills:       []BNCCRef{{Code: "EF09MA02"}},
	}
	if err := (Generated{Content: c}).Validate(); CodeOf(err) != CodeValidation {
		t.Errorf("sem objetivos/etapas: quer validation_failed, veio %v", CodeOf(err))
	}
}

func TestTransformInputRejectsHandoffActions(t *testing.T) {
	// FR-33 — ações delegadas não passam pelo caminho de transformação.
	in := TransformInput{Action: ActionGenerateSlides, Section: SectionAll}
	if err := in.Validate(); CodeOf(err) != CodeValidation {
		t.Errorf("quer validation_failed, veio %v", CodeOf(err))
	}
}

func TestBuildHandoffProjectsPlan(t *testing.T) {
	// FR-33 — o handoff projeta dados que já existem, sem chamar IA.
	p := draft()
	p.Info.Subject = "História"
	p.Info.Grade = "9º ano"
	p.Content.Objectives = []string{"Identificar causas"}
	p.Content.Stages = []Stage{{Name: "Introdução"}, {Name: "Encerramento"}}
	p.Content.Competencies = []BNCCRef{{Code: "EF09HI03"}}

	h, err := p.BuildHandoff(ActionGenerateSlides)
	if err != nil {
		t.Fatalf("BuildHandoff: %v", err)
	}
	if h.Module != "slides" {
		t.Errorf("module = %q, quer slides", h.Module)
	}
	if h.Seed.SourcePlanID != p.ID || h.Seed.Subject != "História" {
		t.Errorf("seed incompleta: %+v", h.Seed)
	}
	if len(h.Seed.Outline) != 2 || h.Seed.Outline[0] != "Introdução" {
		t.Errorf("outline = %v, quer os nomes das etapas", h.Seed.Outline)
	}

	if _, err := p.BuildHandoff(ActionSimplify); CodeOf(err) != CodeValidation {
		t.Errorf("ação não delegada: quer validation_failed, veio %v", CodeOf(err))
	}
}

func TestHandoffModuleMapping(t *testing.T) {
	if got := ActionGenerateAssessment.HandoffModule(); got != "avaliacoes" {
		t.Errorf("module = %q, quer avaliacoes", got)
	}
	if !ActionGenerateSlides.IsHandoff() || ActionSimplify.IsHandoff() {
		t.Error("IsHandoff classificou errado")
	}
}

// Clone auxilia os testes de diff.
func (s Snapshot) Clone() Snapshot {
	return Snapshot{Info: s.Info.Clone(), Content: s.Content.Clone()}
}

func keys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
