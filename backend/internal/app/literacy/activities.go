package literacy

import (
	"context"
	"slices"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/domain/notification"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Atividades (SPEC-023 Entrega D).

func (s *Service) activitiesReady() error {
	if s.activities == nil || s.prompts == nil || s.rubrics == nil || s.classes == nil {
		return lessonplan.Internal("atividades do Letramento indisponíveis", nil)
	}
	return nil
}

// ActivityResult é a atividade com os avisos que não bloqueiam (AT-03).
type ActivityResult struct {
	Activity *lit.Activity
	Warnings []string
}

// classesFor carrega as turmas pedidas e confere que o professor dá aula em
// todas (a administração publica em qualquer turma da escola).
func (s *Service) classesFor(ctx context.Context, actor lessonplan.Actor, ids []string) ([]*classroom.Class, error) {
	out := make([]*classroom.Class, 0, len(ids))
	for _, id := range ids {
		c, err := s.classes.FindClassByID(ctx, actor.TenantID, id)
		if err != nil {
			return nil, lessonplan.Invalid("turma não encontrada", lessonplan.FieldError{Field: "class_ids", Reason: "invalid"})
		}
		if access.ScopeFor(actor, access.Literacy, access.Manage) != access.Tenant && !c.TaughtBy(actor) {
			return nil, lessonplan.Forbidden("você só publica para as suas turmas")
		}
		out = append(out, c)
	}
	return out, nil
}

// CreateActivity monta a atividade a partir de uma proposta aprovada e
// visível, com a versão ativa da rubrica dela (RB-06). Série diferente da
// proposta é aviso, não bloqueio (AT-03).
func (s *Service) CreateActivity(ctx context.Context, actor lessonplan.Actor, in lit.ActivityInput) (*ActivityResult, error) {
	if err := s.activitiesReady(); err != nil {
		return nil, err
	}
	if err := canManage(actor); err != nil {
		return nil, err
	}
	p, err := s.GetPrompt(ctx, actor, in.PromptID)
	if err != nil {
		return nil, err
	}
	if err := s.requirePart(ctx, actor.TenantID, p.RubricID); err != nil {
		return nil, err
	}
	var r *lit.Rubric
	if p.RubricID != "" {
		if r, err = s.activeRubric(ctx, actor.TenantID, p.RubricID); err != nil {
			return nil, err
		}
	}
	classes, err := s.classesFor(ctx, actor, in.ClassIDs)
	if err != nil {
		return nil, err
	}
	for _, st := range in.StudentIDs {
		if !slices.ContainsFunc(classes, func(c *classroom.Class) bool { return c.HasStudent(st) }) {
			return nil, lessonplan.Invalid("aluno fora das turmas escolhidas", lessonplan.FieldError{Field: "student_ids", Reason: "invalid"})
		}
	}
	var iv *lit.Intervention
	if in.InterventionID != "" {
		if iv, err = s.interventionFor(ctx, actor, in.InterventionID, in.ClassIDs); err != nil {
			return nil, err
		}
		if len(in.StudentIDs) == 0 {
			in.StudentIDs = iv.OpenStudents() // a redação vai só para quem está em acompanhamento
		}
	}
	a, err := lit.NewActivity(s.ids.NewID("lac"), actor.TenantID, actor.UserID, p, r, in, s.clock.Now())
	if err != nil {
		return nil, err
	}
	if err := s.activities.InsertActivity(ctx, a); err != nil {
		return nil, err
	}
	if iv != nil {
		if err := iv.LinkActivity(a.ID, p.Title, actor.UserID, false, s.clock.Now()); err != nil {
			return nil, err
		}
		if err := s.interv.UpdateLiteracyIntervention(ctx, iv); err != nil {
			return nil, err
		}
	}
	var warnings []string
	for _, c := range classes {
		if g, ok := lit.ParseGrade(c.Grade); ok && g != p.Grade {
			warnings = append(warnings, "A turma "+c.Name+" é do "+g.Label()+"; a proposta é do "+p.Grade.Label()+".")
		}
	}
	return &ActivityResult{Activity: a, Warnings: warnings}, nil
}

func (s *Service) ownActivity(ctx context.Context, actor lessonplan.Actor, id string) (*lit.Activity, error) {
	if err := s.activitiesReady(); err != nil {
		return nil, err
	}
	if err := canManage(actor); err != nil {
		return nil, err
	}
	a, err := s.activities.FindActivity(ctx, actor.TenantID, id)
	if err != nil {
		return nil, err
	}
	if access.ScopeFor(actor, access.Literacy, access.Manage) != access.Tenant && a.AuthorID != actor.UserID {
		return nil, lessonplan.NotFound("atividade não encontrada")
	}
	return a, nil
}

// PublishActivity libera a atividade e avisa os alunos (AT-05).
func (s *Service) PublishActivity(ctx context.Context, actor lessonplan.Actor, id string) (*lit.Activity, error) {
	a, err := s.ownActivity(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if err := s.requirePart(ctx, actor.TenantID, a.RubricID); err != nil {
		return nil, err
	}
	if err := a.Publish(s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.activities.UpdateActivity(ctx, a); err != nil {
		return nil, err
	}
	s.notifyStudents(ctx, a)
	s.startLinked(ctx, actor, a.ID, a.Prompt.Title)
	return a, nil
}

// CloseActivity encerra os envios.
func (s *Service) CloseActivity(ctx context.Context, actor lessonplan.Actor, id string) (*lit.Activity, error) {
	a, err := s.ownActivity(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if err := a.Close(s.clock.Now()); err != nil {
		return nil, err
	}
	return a, s.activities.UpdateActivity(ctx, a)
}

// studentsOf lista os alunos a quem a atividade se dirige.
func (s *Service) studentsOf(ctx context.Context, a *lit.Activity) []classroom.Student {
	seen := map[string]bool{}
	var out []classroom.Student
	for _, id := range a.ClassIDs {
		c, err := s.classes.FindClassByID(ctx, a.TenantID, id)
		if err != nil {
			continue
		}
		for _, st := range c.Students {
			if seen[st.ID] || (len(a.StudentIDs) > 0 && !slices.Contains(a.StudentIDs, st.ID)) {
				continue
			}
			seen[st.ID] = true
			out = append(out, st)
		}
	}
	return out
}

// notifyStudents avisa cada aluno da atividade publicada. Falha no aviso não
// desfaz a publicação.
func (s *Service) notifyStudents(ctx context.Context, a *lit.Activity) {
	if s.notify == nil {
		return
	}
	now := s.clock.Now()
	for _, st := range s.studentsOf(ctx, a) {
		_, _ = s.notify.AddNotification(ctx, &notification.Notification{TenantID: a.TenantID, UserID: st.ID,
			Key: "literacy_activity:" + a.ID, Kind: notification.KindLiteracyActivity, Title: "Nova produção textual",
			Body: a.Prompt.Title, Reason: "Seu professor publicou uma proposta para a sua turma.",
			Link: "/letramento/producao-textual", CreatedAt: now, UpdatedAt: now})
	}
}

// GetActivity devolve a atividade: professor dono, gestão da escola ou aluno
// a quem ela se dirige (RN-003).
func (s *Service) GetActivity(ctx context.Context, actor lessonplan.Actor, id string) (*lit.Activity, error) {
	if err := s.activitiesReady(); err != nil {
		return nil, err
	}
	a, err := s.activities.FindActivity(ctx, actor.TenantID, id)
	if err != nil {
		return nil, err
	}
	if actor.Role == lessonplan.RoleStudent {
		classIDs, err := s.studentClassIDs(ctx, actor)
		if err != nil {
			return nil, err
		}
		if !a.VisibleTo(actor.UserID, classIDs, s.clock.Now()) {
			return nil, lessonplan.NotFound("atividade não encontrada")
		}
		return a, nil
	}
	if err := canView(actor); err != nil {
		return nil, err
	}
	if !seesActivity(actor, a) || (access.ScopeFor(actor, access.Literacy, access.View) != access.Tenant && a.AuthorID != actor.UserID) {
		return nil, lessonplan.NotFound("atividade não encontrada")
	}
	return a, nil
}

// ListActivities lista: para o aluno, as que se dirigem a ele; para o
// professor, as próprias; para a gestão, as da escola (coordenação: no recorte).
func (s *Service) ListActivities(ctx context.Context, actor lessonplan.Actor, f ports.ActivityFilter) ([]*lit.Activity, error) {
	if err := s.activitiesReady(); err != nil {
		return nil, err
	}
	if actor.Role == lessonplan.RoleStudent {
		classIDs, err := s.studentClassIDs(ctx, actor)
		if err != nil {
			return nil, err
		}
		if len(classIDs) == 0 {
			return []*lit.Activity{}, nil
		}
		all, err := s.activities.ListActivities(ctx, actor.TenantID, ports.ActivityFilter{AnyClassIDs: classIDs})
		if err != nil {
			return nil, err
		}
		now := s.clock.Now()
		out := []*lit.Activity{}
		for _, a := range all {
			if a.VisibleTo(actor.UserID, classIDs, now) {
				out = append(out, a)
			}
		}
		return out, nil
	}
	if err := canView(actor); err != nil {
		return nil, err
	}
	if access.ScopeFor(actor, access.Literacy, access.View) != access.Tenant {
		f.AuthorID = actor.UserID
	}
	list, err := s.activities.ListActivities(ctx, actor.TenantID, f)
	if err != nil {
		return nil, err
	}
	return access.InScope(actor, list, seesActivity), nil
}

func (s *Service) studentClassIDs(ctx context.Context, actor lessonplan.Actor) ([]string, error) {
	all, err := s.classes.ListClasses(ctx, actor.TenantID, "")
	if err != nil {
		return nil, err
	}
	ids := []string{}
	for _, c := range all {
		if c.Enrolls(actor) {
			ids = append(ids, c.ID)
		}
	}
	return ids, nil
}
