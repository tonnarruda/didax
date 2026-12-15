// Package domain contém as regras do pedagogical-ai-service (SPEC-004): créditos,
// carteira e reserva; briefing, plano e ações. Não conhece banco, HTTP, SDK da
// Anthropic nem os outros serviços.
package domain

import (
	"fmt"
	"time"

	"github.com/tonnarruda/didax/backend/shared/errs"
)

// Action é uma ação de IA cobrada (SPEC-004 §2).
type Action string

// Ações cobradas.
const (
	ActionClarify        Action = "CLARIFY"
	ActionGenerateLesson Action = "GENERATE_LESSON"
	ActionGenerateAnnual Action = "GENERATE_ANNUAL"
	ActionTransform      Action = "TRANSFORM"
	ActionAdapt          Action = "ADAPT"
)

// CreditTableVersion é a versão da tabela de custo, gravada em cada débito (BR-40).
// Mudar um valor é mudar a tabela e esta versão.
const CreditTableVersion = "2026-12-v1"

// creditTable são os custos da main (D-29): 1 crédito ≈ US$ 0,02 de referência.
var creditTable = map[Action]int{
	ActionClarify:        1,
	ActionGenerateLesson: 6,
	ActionGenerateAnnual: 7,
	ActionTransform:      1,
	ActionAdapt:          1,
}

// Valid diz se a é uma ação conhecida.
func (a Action) Valid() bool { _, ok := creditTable[a]; return ok }

// Cost devolve o custo da ação. Ação desconhecida é erro de programação (Internal).
func Cost(a Action) (int, error) {
	c, ok := creditTable[a]
	if !ok {
		return 0, errs.Wrap(errs.Internal, "", fmt.Errorf("ai: ação sem custo na tabela %s: %q", CreditTableVersion, a))
	}
	return c, nil
}

// saoPaulo cai para UTC-3 fixo sem a base de fusos: o Brasil não tem horário de
// verão desde 2019, e aqui só importam o ano e o mês.
var saoPaulo = func() *time.Location {
	if loc, err := time.LoadLocation("America/Sao_Paulo"); err == nil {
		return loc
	}
	return time.FixedZone("-03", -3*60*60)
}()

// Period é o mês civil de now em America/Sao_Paulo, "YYYY-MM" (§2, cota do mês).
// 31/12 às 22h em Brasília ainda é dezembro, mesmo já sendo janeiro em UTC.
func Period(now time.Time) string { return now.In(saoPaulo).Format("2006-01") }
