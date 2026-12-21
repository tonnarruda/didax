package ports

import "context"

// WeeklyAIActions conta as ações de IA de cada pessoa na semana (limite
// semanal por turma, DIDAX-COM-002 D-21). Atômico por pessoa e semana.
type WeeklyAIActions interface {
	// AddWeeklyAIAction soma 1 se o total da semana ainda está abaixo de
	// limit. ok é false quando já chegou no limite (nada é somado).
	AddWeeklyAIAction(ctx context.Context, tenantID, userID, week string, limit int) (ok bool, err error)
	// UndoWeeklyAIAction desconta 1 (a IA falhou e a ação não entregou nada).
	UndoWeeklyAIAction(ctx context.Context, tenantID, userID, week string) error
}
