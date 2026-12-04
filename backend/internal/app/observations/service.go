// Package observations orquestra a observação pedagógica sobre um aluno
// (F2-05, PRD §7.2). Só os professores da turma e a coordenação (com o
// recorte das turmas atribuídas) leem e escrevem; só o autor edita ou apaga.
// Todo acesso, leitura inclusa, entra no histórico da escola, sem o texto.
package observations

import (
	"context"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/observation"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Service lê e grava observações.
type Service struct {
	repo    ports.ObservationRepository
	classes ports.ClassRepository
	clock   sys.Clock
	ids     sys.IDGen
	audit   ports.AuditRecorder
}

// New monta o serviço.
func New(repo ports.ObservationRepository, classes ports.ClassRepository, clock sys.Clock, ids sys.IDGen) *Service {
	return &Service{repo: repo, classes: classes, clock: clock, ids: ids}
}

// WithAudit liga o histórico de alterações da escola (F0-06).
func (s *Service) WithAudit(a ports.AuditRecorder) *Service {
	s.audit = a
	return s
}

// target confere o acesso do ator à turma e devolve a turma e o aluno. Quem
// não pode ver recebe "não encontrado", para não revelar que o aluno existe.
func (s *Service) target(ctx context.Context, actor lessonplan.Actor, classID, studentID string) (*classroom.Class, classroom.Student, error) {
	var none classroom.Student
	if err := actor.Validate(); err != nil {
		return nil, none, err
	}
	scope := access.ScopeOf(actor.Role, access.Observation, access.View)
	if scope == access.None {
		return nil, none, lessonplan.Forbidden("só os professores da turma e a coordenação acessam as observações pedagógicas")
	}
	c, err := s.classes.FindClassByID(ctx, actor.TenantID, strings.TrimSpace(classID))
	if err != nil {
		return nil, none, err
	}
	allowed := (scope == access.Own && c.HasTeacher(actor.UserID)) || (scope == access.Tenant && actor.SeesClass(c.ID))
	if !allowed {
		return nil, none, lessonplan.NotFound("turma não encontrada")
	}
	studentID = strings.TrimSpace(studentID)
	for _, st := range c.Students {
		if st.ID == studentID {
			return c, st, nil
		}
	}
	return nil, none, lessonplan.NotFound("aluno não encontrado nesta turma")
}

// List devolve as observações do aluno na turma e registra a leitura.
func (s *Service) List(ctx context.Context, actor lessonplan.Actor, classID, studentID string) ([]*observation.Observation, error) {
	c, st, err := s.target(ctx, actor, classID, studentID)
	if err != nil {
		return nil, err
	}
	list, err := s.repo.ListObservations(ctx, actor.TenantID, c.ID, st.ID)
	if err != nil {
		return nil, err
	}
	s.record(ctx, actor, audit.ObservationRead, c, st, nil)
	return list, nil
}

// Input é o que a tela envia.
type Input struct {
	Text      string
	SkillCode string
}

// Create registra uma observação.
func (s *Service) Create(ctx context.Context, actor lessonplan.Actor, classID, studentID string, in Input) (*observation.Observation, error) {
	c, st, err := s.target(ctx, actor, classID, studentID)
	if err != nil {
		return nil, err
	}
	o, err := observation.New(s.ids.NewID("obs"), actor.TenantID, c.ID, st.ID, actor, in.Text, in.SkillCode, s.clock.Now())
	if err != nil {
		return nil, err
	}
	if err := s.repo.InsertObservation(ctx, o); err != nil {
		return nil, err
	}
	s.record(ctx, actor, audit.ObservationCreate, c, st, nil)
	return o, nil
}

// own busca a observação e confere que o ator ainda acessa a turma e é o
// autor: ninguém edita ou apaga a observação de outra pessoa.
func (s *Service) own(ctx context.Context, actor lessonplan.Actor, id string) (*observation.Observation, *classroom.Class, classroom.Student, error) {
	var none classroom.Student
	if err := actor.Validate(); err != nil {
		return nil, nil, none, err
	}
	o, err := s.repo.FindObservationByID(ctx, actor.TenantID, strings.TrimSpace(id))
	if err != nil {
		return nil, nil, none, err
	}
	c, st, err := s.target(ctx, actor, o.ClassID, o.StudentID)
	if err != nil {
		return nil, nil, none, err
	}
	if !o.IsAuthor(actor) {
		return nil, nil, none, lessonplan.Forbidden("só quem escreveu a observação pode alterá-la ou apagá-la")
	}
	return o, c, st, nil
}

// Update troca o texto (e a habilidade) da observação.
func (s *Service) Update(ctx context.Context, actor lessonplan.Actor, id string, in Input) (*observation.Observation, error) {
	o, c, st, err := s.own(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if err := o.Edit(in.Text, in.SkillCode, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateObservation(ctx, o); err != nil {
		return nil, err
	}
	s.record(ctx, actor, audit.ObservationEdit, c, st, []audit.Change{{Field: "Observação", Before: "texto anterior", After: "texto novo"}})
	return o, nil
}

// Delete apaga a observação.
func (s *Service) Delete(ctx context.Context, actor lessonplan.Actor, id string) error {
	o, c, st, err := s.own(ctx, actor, id)
	if err != nil {
		return err
	}
	if err := s.repo.DeleteObservation(ctx, actor.TenantID, o.ID); err != nil {
		return err
	}
	s.record(ctx, actor, audit.ObservationDelete, c, st, nil)
	return nil
}

// record vai para o histórico sem o texto: o alvo é o aluno (a anonimização
// troca o nome do rótulo pelo código, F4-03).
func (s *Service) record(ctx context.Context, actor lessonplan.Actor, action string, c *classroom.Class, st classroom.Student, ch []audit.Change) {
	if s.audit == nil {
		return
	}
	s.audit.Record(ctx, actor, audit.Entry{Action: action, ClassIDs: []string{c.ID}, Target: "student:" + st.ID, TargetLabel: st.Name, Changes: ch})
}
