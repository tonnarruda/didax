package httpapi

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Limite semanal de ações de IA por pessoa (DIDAX-COM-002 D-21): ações por
// turma por semana (35 = 5 por dia × 7, editável no backoffice) × turmas do
// professor; quem não tem turma conta como 1. A semana vai de segunda a
// domingo, no horário de Brasília. A correção de provas não conta (tem a
// franquia de correções); o Letramento também não (pacote de correções).

// weeklyExempt: funcionalidades de correção, fora do limite.
var weeklyExempt = map[usage.Feature]bool{
	usage.FeatureOpenGrade:      true,
	usage.FeatureOpenGradeBatch: true,
	usage.FeatureTranscription:  true,
	usage.FeatureFeedback:       true,
}

var weeklyZone = func() *time.Location {
	if loc, err := time.LoadLocation("America/Sao_Paulo"); err == nil {
		return loc
	}
	return time.FixedZone("BRT", -3*60*60)
}()

// aiWeek é a semana ISO de t em Brasília: "2026-W52".
func aiWeek(t time.Time) string {
	y, w := t.In(weeklyZone).ISOWeek()
	return fmt.Sprintf("%d-W%02d", y, w)
}

// weeklyPerClass devolve o número de ações por turma por semana em vigor.
type weeklyPerClass func(ctx context.Context) int

type weeklyKey struct{}

type weeklyMark struct {
	mu                 sync.Mutex
	tenant, user, week string
	undone             bool
}

// SetWeeklyAIActions liga o limite semanal. perClass nil vale 35.
func (s *Server) SetWeeklyAIActions(store ports.WeeklyAIActions, perClass weeklyPerClass) *Server {
	s.weekly, s.weeklyPerClass = store, perClass
	return s
}

// weeklyLimit: ações por turma × turmas do professor (mínimo 1 turma).
func (s *Server) weeklyLimit(ctx context.Context, actor lessonplan.Actor) int {
	per := 35
	if s.weeklyPerClass != nil {
		if v := s.weeklyPerClass(ctx); v > 0 {
			per = v
		}
	}
	classes := 1
	if actor.Role == lessonplan.RoleProfessor && len(actor.ClassIDs) > 1 {
		classes = len(actor.ClassIDs)
	}
	return per * classes
}

// chargeWeekly conta a ação na semana. Sem saldo, responde 429 e devolve ok
// false. Falha do contador não bloqueia o professor (só registra).
func (s *Server) chargeWeekly(w http.ResponseWriter, r *http.Request, actor lessonplan.Actor, feature usage.Feature) (*http.Request, bool) {
	if s.weekly == nil || weeklyExempt[feature] || feature.Literacy() || actor.UserID == "" {
		return r, true
	}
	week := aiWeek(time.Now())
	limit := s.weeklyLimit(r.Context(), actor)
	ok, err := s.weekly.AddWeeklyAIAction(r.Context(), actor.TenantID, actor.UserID, week, limit)
	if err != nil {
		s.log.ErrorContext(r.Context(), "ia: limite semanal indisponível", slog.String("erro", err.Error()))
		return r, true
	}
	if !ok {
		s.log.InfoContext(r.Context(), "ia: limite semanal atingido",
			slog.String("tenant", actor.TenantID), slog.String("usuario", actor.UserID), slog.Int("limite", limit))
		s.writeError(w, r, errAIWeeklyLimit())
		return r, false
	}
	mark := &weeklyMark{tenant: actor.TenantID, user: actor.UserID, week: week}
	return r.WithContext(context.WithValue(r.Context(), weeklyKey{}, mark)), true
}

// undoWeekly devolve a ação da requisição, uma vez só.
func (s *Server) undoWeekly(r *http.Request) {
	if r == nil || s.weekly == nil {
		return
	}
	m, ok := r.Context().Value(weeklyKey{}).(*weeklyMark)
	if !ok {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.undone {
		return
	}
	m.undone = true
	if err := s.weekly.UndoWeeklyAIAction(context.WithoutCancel(r.Context()), m.tenant, m.user, m.week); err != nil {
		s.log.ErrorContext(r.Context(), "ia: devolução do limite semanal falhou", slog.String("erro", err.Error()))
	}
}
