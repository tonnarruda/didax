package lessonplan

import "strings"

// Generated é o plano produzido pela IA a partir do wizard — FR-02.
type Generated struct {
	Title   string
	Content Content
}

// Validate verifica o contrato da geração.
//
// BR-03 — "a IA sempre considera a BNCC" — é aplicada aqui: uma geração sem ao
// menos uma competência e uma habilidade é rejeitada. Também exigimos etapas e
// objetivos, porque um plano sem eles não é utilizável e devolvê-lo ao professor
// como se fosse válido seria pior que falhar.
func (g Generated) Validate() error {
	var v validation
	v.require(len(g.Content.Competencies) > 0, "competencies", "required_by_bncc")
	v.require(len(g.Content.Objectives) > 0, "objectives", "required")
	if a := g.Content.Annual; a != nil {
		// Plano anual (FR-40): habilidades ficam nas unidades; todo período
		// precisa de ao menos uma unidade.
		v.require(len(a.Skills()) > 0 || len(g.Content.Skills) > 0, "skills", "required_by_bncc")
		v.require(len(a.Periods) > 0, "annual.periods", "required")
		for n, p := range a.Periods {
			v.require(len(p.Units) > 0, indexed("annual.periods", n)+".units", "required")
		}
	} else {
		v.require(len(g.Content.Skills) > 0, "skills", "required_by_bncc")
		v.require(len(g.Content.Stages) > 0, "stages", "required")
	}
	requireFilledStages(&v, g.Content.Stages)
	if g.Content.Annual != nil {
		requireCompleteAnnual(&v, g.Title, g.Content)
	} else {
		requireCompleteLesson(&v, g.Title, g.Content)
	}
	if err := v.result("geração incompleta"); err != nil {
		return err
	}
	return g.Content.Validate()
}

// TransformInput é o pedido de transformação de conteúdo por IA — FR-31, FR-32.
type TransformInput struct {
	Action      AIAction
	Section     Section
	Instruction string // instrução extra do professor, opcional
	Info        Info
	Content     Content
}

// Validate verifica o pedido.
func (t TransformInput) Validate() error {
	var v validation
	v.require(t.Action.Valid(), "action", "invalid")
	v.require(!t.Action.IsHandoff(), "action", "not_a_transform")
	v.require(t.Section.Valid(), "section", "invalid")
	v.require(len([]rune(t.Instruction)) <= maxListItemLen, "instruction", "too_long")
	return v.result("pedido de IA inválido")
}

// Transformed é o resultado de uma transformação: o conteúdo completo já
// alterado, mais um resumo do que mudou (plan.md D6).
type Transformed struct {
	Content Content
	Summary string
}

// Validate verifica o resultado da transformação.
func (t Transformed) Validate() error {
	var v validation
	requireFilledStages(&v, t.Content.Stages)
	if err := v.result("revisão incompleta"); err != nil {
		return err
	}
	return t.Content.Validate()
}

// requireFilledStages recusa etapa vazia vinda da IA: sem nome de verdade ou
// sem nenhum texto (descrição, fala do professor, ação dos alunos). Um modelo
// que erra o esquema devolve, por exemplo, {"name": "x"} com o roteiro em
// atividades; gravar isso entregaria ao professor uma aula sem roteiro, o que
// é pior que falhar. Só vale para saída da IA: o rascunho do professor pode
// ter etapa ainda vazia.
func requireFilledStages(v *validation, stages []Stage) {
	for n, s := range stages {
		path := indexed("stages", n)
		v.require(len([]rune(strings.TrimSpace(s.Name))) >= 2, path+".name", "required")
		hasText := strings.TrimSpace(s.Description) != "" ||
			strings.TrimSpace(s.TeacherScript) != "" ||
			strings.TrimSpace(s.StudentAction) != ""
		v.require(hasText, path, "empty")
	}
}

// Handoff é o payload-semente entregue a outro módulo — FR-33.
type Handoff struct {
	Module string
	Seed   HandoffSeed
}

// HandoffSeed são os dados do plano projetados para a entrada do outro módulo.
type HandoffSeed struct {
	SourcePlanID    string
	Title           string
	Subject         string
	Grade           string
	DurationMinutes int
	Objectives      []string
	Competencies    []BNCCRef
	Skills          []BNCCRef
	Outline         []string
	Syllabus        string
}

// BuildHandoff projeta o plano para o formato do módulo de destino — FR-33.
//
// É uma transformação determinística de dados que já existem no plano, não uma
// geração: não há chamada de modelo, custo nem possibilidade de falha externa
// (plan.md D7).
func (p *Plan) BuildHandoff(action AIAction) (Handoff, error) {
	if !action.IsHandoff() {
		return Handoff{}, Invalid("ação não é delegada a outro módulo",
			FieldError{Field: "action", Reason: "not_a_handoff"})
	}

	outline := make([]string, 0, len(p.Content.Stages))
	for _, s := range p.Content.Stages {
		outline = append(outline, s.Name)
	}
	skills := cloneRefs(p.Content.Skills)
	syllabus := p.Content.Syllabus
	if a := p.Content.Annual; a != nil {
		// Plano anual (FR-43): a semente é o ano inteiro — habilidades de
		// todas as unidades, roteiro "período · unidade" e os conteúdos.
		var contents []string
		for _, per := range a.Periods {
			for _, u := range per.Units {
				outline = append(outline, per.Name+" · "+u.Title)
				contents = append(contents, u.Contents...)
			}
		}
		skills = append(skills, a.Skills()...)
		if syllabus == "" {
			syllabus = strings.Join(contents, "; ")
		}
	}

	return Handoff{
		Module: action.HandoffModule(),
		Seed: HandoffSeed{
			SourcePlanID:    p.ID,
			Title:           p.Info.Title,
			Subject:         p.Info.Subject,
			Grade:           p.Info.Grade,
			DurationMinutes: p.Info.DurationMinutes,
			Objectives:      cloneStrings(p.Content.Objectives),
			Competencies:    cloneRefs(p.Content.Competencies),
			Skills:          skills,
			Outline:         outline,
			Syllabus:        syllabus,
		},
	}, nil
}

// Clone devolve uma cópia isolada do handoff.
func (h Handoff) Clone() Handoff {
	return Handoff{
		Module: h.Module,
		Seed: HandoffSeed{
			SourcePlanID:    h.Seed.SourcePlanID,
			Title:           h.Seed.Title,
			Subject:         h.Seed.Subject,
			Grade:           h.Seed.Grade,
			DurationMinutes: h.Seed.DurationMinutes,
			Objectives:      cloneStrings(h.Seed.Objectives),
			Competencies:    cloneRefs(h.Seed.Competencies),
			Skills:          cloneRefs(h.Seed.Skills),
			Outline:         cloneStrings(h.Seed.Outline),
			Syllabus:        h.Seed.Syllabus,
		},
	}
}
