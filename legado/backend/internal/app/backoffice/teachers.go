package backoffice

import (
	"context"
	"fmt"

	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/notification"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// TeacherSeats são os professores da escola (SPEC-022 LP-02). Para o limite
// conta quem ocupa vaga: ativo ou aguardando senha. Convite pendente ocupa
// vaga porque aceitar o convite não passa pelo limite; desativar libera.
type TeacherSeats struct {
	Active  int
	Pending int
}

// Used é o que conta para o limite.
func (t TeacherSeats) Used() int { return t.Active + t.Pending }

func (s *Service) teacherSeats(ctx context.Context, schoolID string) (TeacherSeats, error) {
	if s.users == nil { // CLI e testes sem diretório: não há o que contar
		return TeacherSeats{}, nil
	}
	users, err := s.users.ListUsersByTenant(ctx, schoolID)
	if err != nil {
		return TeacherSeats{}, err
	}
	return countTeacherSeats(users), nil
}

func countTeacherSeats(users []*domainid.User) TeacherSeats {
	var out TeacherSeats
	for _, u := range users {
		if u.Role != lessonplan.RoleProfessor {
			continue
		}
		switch u.Status.Effective() {
		case domainid.StatusActive:
			out.Active++
		case domainid.StatusPending:
			out.Pending++
		}
	}
	return out
}

// ensureTeacherSeats recusa entrar mais adding professores além do limite
// (LP-04). Nenhum professor já cadastrado é desativado.
func (s *Service) ensureTeacherSeats(ctx context.Context, schoolID string, adding int) error {
	if adding <= 0 {
		return nil
	}
	sc, err := s.schools.FindSchool(ctx, schoolID)
	if err != nil {
		return err
	}
	if sc.TeacherLimit == 0 {
		return nil
	}
	seats, err := s.teacherSeats(ctx, schoolID)
	if err != nil {
		return err
	}
	if !sc.TeacherSeatsFree(seats.Used(), adding) {
		return school.ErrTeacherLimit(sc.TeacherLimit, seats.Used())
	}
	return nil
}

// SetSchoolTeacherLimit troca o limite de professores (LP-01), com
// auditoria. Baixar o limite abaixo do que a escola já tem é permitido:
// ninguém é desativado, só não entra mais professor.
func (s *Service) SetSchoolTeacherLimit(ctx context.Context, schoolID string, limit int) (*school.School, error) {
	sc, err := s.schools.FindSchool(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	before := sc.TeacherLimit
	if err := sc.SetTeacherLimit(limit); err != nil {
		return nil, err
	}
	if before == limit {
		return sc, nil
	}
	sc.UpdatedAt = s.clock.Now()
	if err := s.schools.UpdateSchool(ctx, sc); err != nil {
		return nil, err
	}
	detail := fmt.Sprintf("limite de professores: %s → %s", limitLabel(before), limitLabel(limit))
	if err := s.record(ctx, operator.ActionTeacherLimit, sc.ID, sc.ID, detail); err != nil {
		return nil, err
	}
	s.warnTeacherLimit(ctx, sc.ID)
	return sc, nil
}

func limitLabel(n int) string {
	if n == 0 {
		return "sem limite"
	}
	return fmt.Sprint(n)
}

// warnTeacherLimit avisa administração e direção quando a escola chega a 90%
// e a 100% do limite (LP-03). A chave inclui o limite e a faixa: o mesmo aviso
// não se repete; um limite novo pode avisar de novo. Falha aqui não desfaz a
// ação que a disparou.
func (s *Service) warnTeacherLimit(ctx context.Context, schoolID string) {
	if s.notifications == nil || s.users == nil {
		return
	}
	sc, err := s.schools.FindSchool(ctx, schoolID)
	if err != nil || sc.TeacherLimit == 0 {
		return
	}
	users, err := s.users.ListUsersByTenant(ctx, schoolID)
	if err != nil {
		return
	}
	used := countTeacherSeats(users).Used()
	band := 0
	switch {
	case used >= sc.TeacherLimit:
		band = 100
	case used*100 >= sc.TeacherLimit*school.TeacherLimitWarnPercent:
		band = school.TeacherLimitWarnPercent
	}
	if band == 0 {
		return
	}
	title := fmt.Sprintf("A escola está perto do limite de professores: %d de %d", used, sc.TeacherLimit)
	if band == 100 {
		title = fmt.Sprintf("A escola chegou ao limite de professores: %d de %d", used, sc.TeacherLimit)
	}
	now := s.clock.Now()
	for _, u := range users {
		if (u.Role != lessonplan.RoleAdmin && u.Role != lessonplan.RoleDirector) || u.Status.Effective() == domainid.StatusDisabled {
			continue
		}
		_, _ = s.notifications.AddNotification(ctx, &notification.Notification{
			TenantID: schoolID, UserID: u.ID, Key: fmt.Sprintf("teacher_limit:%d:%d", sc.TeacherLimit, band),
			Kind: notification.KindTeacherLimit, Title: title,
			Body:   "Professores convidados contam desde o convite. Para aumentar o limite, fale com o Didax.",
			Reason: "Você cuida da escola no Didax.", Link: "/configuracoes?aba=plano",
			CreatedAt: now, UpdatedAt: now,
		})
	}
}
