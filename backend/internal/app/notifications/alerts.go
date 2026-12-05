package notifications

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/app/analytics"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/notification"
)

// Alertas novos da F4-01. Quem recebe (decisão de 2026-12-05): o professor,
// das turmas e disciplinas dele, e a coordenação, no recorte dela (F1-01b).
// Direção e administração não recebem. Cada alerta é calculado com o acesso
// da própria pessoa, então o recorte é o mesmo dos indicadores.

// RecurrentMin é a partir de quantas habilidades em dificuldade o aluno tem
// dificuldade recorrente (a recorrência da F2-04).
const RecurrentMin = 2

func receivesClassAlerts(actor lessonplan.Actor) bool {
	return actor.Role == lessonplan.RoleProfessor || actor.Role == lessonplan.RoleCoordinator
}

func classReason(actor lessonplan.Actor) string {
	if actor.Role == lessonplan.RoleCoordinator {
		return "Você acompanha esta turma."
	}
	return "Você dá aula nesta turma."
}

// computeAlerts grava os alertas de turma abaixo do critério e de
// dificuldade recorrente do período atual, sem repetir.
func (s *Service) computeAlerts(ctx context.Context, actor lessonplan.Actor) error {
	if s.analytics == nil || s.store == nil || !receivesClassAlerts(actor) {
		return nil
	}
	now := s.clock.Now()
	r, err := s.analytics.Compute(ctx, actor, analytics.Query{})
	if err != nil {
		return err
	}
	for _, g := range r.ByClass {
		if g.Average == nil || *g.Average >= r.MinGrade || g.Students == 0 {
			continue
		}
		n := &notification.Notification{
			TenantID: actor.TenantID, UserID: actor.UserID, Kind: notification.KindClassBelow,
			Key:   "class-below:" + g.Key + ":" + r.Period.ID,
			Title: "Turma abaixo da média mínima",
			Body: fmt.Sprintf("%s: média %s no %s, abaixo da média mínima de %s.",
				g.Label, grade(*g.Average), strings.ToLower(r.Period.Name), grade(r.MinGrade)),
			Reason:    classReason(actor),
			Link:      "/relatorios?relatorio=turma&turma=" + g.Key + "&periodo=" + r.Period.ID,
			CreatedAt: now, UpdatedAt: now,
		}
		if _, err := s.store.AddNotification(ctx, n); err != nil {
			return err
		}
	}

	att, err := s.analytics.Attention(ctx, actor, analytics.AttentionQuery{OnlyDifficulty: true})
	if err != nil {
		return err
	}
	type cls struct {
		name string
		n    int
	}
	byClass := map[string]*cls{}
	for _, st := range att.Students {
		if st.Difficulties < RecurrentMin {
			continue
		}
		c := byClass[st.ClassID]
		if c == nil {
			c = &cls{name: st.ClassName}
			byClass[st.ClassID] = c
		}
		c.n++
	}
	ids := make([]string, 0, len(byClass))
	for id := range byClass {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		c := byClass[id]
		// O diagnóstico olha o ano letivo todo por padrão: a evidência de
		// uma habilidade se junta ao longo do ano (F2-02).
		when := "no " + strings.ToLower(att.Period.Name)
		if att.Period.ID == strconv.Itoa(att.Year) {
			when = "em " + att.Period.ID
		}
		body := fmt.Sprintf("%d %s da %s com dificuldade em %d ou mais habilidades %s.",
			c.n, plural(c.n, "aluno", "alunos"), c.name, RecurrentMin, when)
		n := &notification.Notification{
			TenantID: actor.TenantID, UserID: actor.UserID, Kind: notification.KindRecurrentDifficulty,
			Key:    "recurrent:" + id + ":" + att.Period.ID,
			Title:  "Dificuldade recorrente",
			Body:   body,
			Reason: classReason(actor),
			Link:   "/diagnostico?visao=atencao&turma=" + id,
			Count:  c.n, CreatedAt: now, UpdatedAt: now,
		}
		created, err := s.store.AddNotification(ctx, n)
		if err != nil {
			return err
		}
		if created {
			continue
		}
		// O aviso da turma já existe: aluno novo atualiza e devolve como não
		// lido; aluno que saiu só corrige o número, sem acender o sino.
		old, err := s.store.FindNotification(ctx, actor.TenantID, actor.UserID, n.Key)
		if err != nil {
			return err
		}
		if old.Count == c.n {
			continue
		}
		grew := c.n > old.Count
		old.Body, old.Count, old.UpdatedAt = body, c.n, now
		if grew {
			old.CreatedAt = now
		}
		if err := s.store.UpdateNotification(ctx, old); err != nil {
			return err
		}
		if grew {
			if err := s.store.ClearNotificationRead(ctx, actor.TenantID, actor.UserID, n.Key); err != nil {
				return err
			}
		}
	}
	return nil
}

// InterventionDone grava o aviso de intervenção concluída (F4-01) para a
// coordenação da turma e para quem registrou a intervenção, menos quem
// concluiu. Turma sem coordenador atribuído: a coordenação ativa sem
// recorte (F1-01b), que vê a escola inteira; quem tem recorte não recebe
// aviso de turma que não vê. Concluir de novo depois de reabrir é outro aviso.
func (s *Service) InterventionDone(ctx context.Context, actor lessonplan.Actor, it *intervention.Intervention, class *classroom.Class) error {
	if s.store == nil || it == nil || class == nil {
		return nil
	}
	now := s.clock.Now()
	at := now
	if it.ClosedAt != nil {
		at = *it.ClosedAt
	}
	coords := append([]string(nil), class.Coordinators...)
	if len(coords) == 0 && s.users != nil && s.classes != nil {
		all, err := s.users.ListUsersByTenant(ctx, actor.TenantID)
		if err != nil {
			return err
		}
		classes, err := s.classes.ListClasses(ctx, actor.TenantID, "")
		if err != nil {
			return err
		}
		scoped := map[string]bool{}
		for _, c := range classes {
			for _, id := range c.Coordinators {
				scoped[id] = true
			}
		}
		for _, u := range all {
			if u.Role == lessonplan.RoleCoordinator && u.Status != identity.StatusDisabled && !scoped[u.ID] {
				coords = append(coords, u.ID)
			}
		}
	}
	reasons := map[string]string{}
	for _, id := range coords {
		reasons[id] = "Você acompanha esta turma."
	}
	if it.CreatedBy != "" {
		if _, ok := reasons[it.CreatedBy]; !ok {
			reasons[it.CreatedBy] = "Você registrou esta intervenção."
		}
	}
	delete(reasons, actor.UserID)
	who := strings.TrimSpace(actor.Name)
	if who == "" {
		who = "alguém da escola"
	}
	for uid, reason := range reasons {
		n := &notification.Notification{
			TenantID: actor.TenantID, UserID: uid, Kind: notification.KindInterventionDone,
			Key:       "intervention-done:" + it.ID + ":" + strconv.FormatInt(at.UnixNano(), 10),
			Title:     "Intervenção concluída",
			Body:      fmt.Sprintf("%s · %s. Concluída por %s.", it.Title, class.Name, who),
			Reason:    reason,
			Link:      "/intervencoes/" + it.ID,
			CreatedAt: now, UpdatedAt: now,
		}
		if _, err := s.store.AddNotification(ctx, n); err != nil {
			return err
		}
	}
	return nil
}

func grade(v float64) string {
	return strings.Replace(strconv.FormatFloat(float64(int(v*10+0.5))/10, 'f', 1, 64), ".", ",", 1)
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
