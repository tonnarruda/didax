package school

import (
	"fmt"
	"slices"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Letramento por professor: o módulo é da escola, mas o contrato pode
// cobrir só parte dos professores (em geral os de Língua Portuguesa).

// SetFluencyLimit troca quantos professores têm o Letramento. 0 = todos.
// Baixar o limite abaixo dos já escolhidos é permitido: ninguém perde o
// acesso, mas ninguém entra até a escola tirar alguém.
func (s *School) SetFluencyLimit(n int) error {
	if n < 0 || n > MaxTeacherLimit {
		return lessonplan.Invalid("o limite de professores com Letramento deve ficar entre 0 (todos) e 100.000",
			lessonplan.FieldError{Field: "fluency_limit", Reason: "out_of_range"})
	}
	s.FluencyLimit = n
	return nil
}

// FluencyRestricted: o Letramento vale só para os escolhidos.
func (s *School) FluencyRestricted() bool { return s.FluencyLimit > 0 }

// FluencyAllowed diz se o professor cria e publica tarefas de Letramento.
func (s *School) FluencyAllowed(userID string) bool {
	return !s.FluencyRestricted() || slices.Contains(s.FluencyTeachers, userID)
}

// FluencyOverLimit: mais escolhidos que o limite (o limite baixou depois).
func (s *School) FluencyOverLimit() bool {
	return s.FluencyRestricted() && len(s.FluencyTeachers) > s.FluencyLimit
}

// SetFluencyTeachers troca os professores com Letramento. Sem limite não há
// o que escolher; com limite, a lista não passa dele. Tirar professores de
// uma lista acima do limite é sempre aceito.
func (s *School) SetFluencyTeachers(ids []string) error {
	if !s.FluencyRestricted() {
		return lessonplan.Conflict("a escola não tem limite: todos os professores já têm o Letramento")
	}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if id != "" && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	// Acima do limite só se tira gente: nem troca, nem entra ninguém.
	onlyRemoves := len(out) < len(s.FluencyTeachers)
	for _, id := range out {
		onlyRemoves = onlyRemoves && slices.Contains(s.FluencyTeachers, id)
	}
	if len(out) > s.FluencyLimit && !onlyRemoves {
		return lessonplan.Invalid(fmt.Sprintf("o contrato cobre %d professores com Letramento: escolha no máximo %d", s.FluencyLimit, s.FluencyLimit),
			lessonplan.FieldError{Field: "teacher_ids", Reason: "over_limit"})
	}
	slices.Sort(out)
	s.FluencyTeachers = out
	return nil
}

// SetLiteracyWriting liga ou desliga a feature flag da Produção Textual
// (SPEC-023 D-07). Ligar exige o Letramento contratado: a flag respeita o
// contrato. Desligar é sempre aceito.
func (s *School) SetLiteracyWriting(on bool) error {
	if on && !s.HasModule(ModuleFluencia) {
		return lessonplan.Invalid("a escola não contratou o Letramento: ligue o módulo antes de liberar",
			lessonplan.FieldError{Field: "literacy_writing", Reason: "module_required"})
	}
	s.LiteracyWriting = on
	return nil
}

// LiteracyWritingOn diz se a Produção Textual vale para a escola: flag ligada
// e módulo contratado. Se o módulo sair do contrato com a flag ligada, a
// Produção Textual some junto (o contrato manda).
func (s *School) LiteracyWritingOn() bool {
	return s.LiteracyWriting && s.HasModule(ModuleFluencia)
}
