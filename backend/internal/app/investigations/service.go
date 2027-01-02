package investigations

import (
	"context"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/investigation"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Detail é a investigação para a escola.
type Detail struct {
	*investigation.Investigation
	StudentName             string
	ClassName               string
	Description             string
	PrerequisiteDescription string
	// CanClose: o ator é professor da disciplina na turma.
	CanClose bool
}

// StartInput inicia a investigação de um ou mais alunos.
type StartInput struct {
	KitID          string
	ClassID        string
	StudentIDs     []string
	InterventionID string
}

// Skipped é um aluno que não entrou, e por quê.
type Skipped struct {
	StudentID   string `json:"student_id"`
	StudentName string `json:"student_name"`
	Reason      string `json:"reason"`
}

// MaxStart é quantos alunos entram num pedido.
const MaxStart = 60

// Start inicia uma investigação por aluno. Quem já tem uma em andamento na
// habilidade ou ainda não entra no Didax fica de fora e volta em skipped.
func (s *Service) Start(ctx context.Context, actor lessonplan.Actor, in StartInput) ([]*Detail, []Skipped, error) {
	if err := canPrepare(actor); err != nil {
		return nil, nil, err
	}
	k, err := s.kit(ctx, actor, in.KitID)
	if err != nil {
		return nil, nil, err
	}
	class, err := s.classes.FindClassByID(ctx, actor.TenantID, strings.TrimSpace(in.ClassID))
	if err != nil {
		return nil, nil, err
	}
	if !teaches(actor, class, k.Subject) {
		return nil, nil, lessonplan.NotFound("turma não encontrada")
	}
	if err := class.EnsureActive(); err != nil {
		return nil, nil, err
	}
	if len(in.StudentIDs) == 0 || len(in.StudentIDs) > MaxStart {
		return nil, nil, lessonplan.Invalid("escolha os alunos", lessonplan.FieldError{Field: "student_ids", Reason: "required"})
	}
	names := map[string]string{}
	for _, st := range class.Students {
		if !st.Anonymized() {
			names[st.ID] = st.Name
		}
	}
	ids, seenID := []string{}, map[string]bool{}
	for _, id := range in.StudentIDs {
		if names[id] == "" {
			return nil, nil, lessonplan.Invalid("aluno não encontrado na turma", lessonplan.FieldError{Field: "student_ids", Reason: "not_in_class"})
		}
		if !seenID[id] {
			seenID[id] = true
			ids = append(ids, id)
		}
	}
	in.InterventionID = strings.TrimSpace(in.InterventionID)
	if in.InterventionID != "" {
		if s.itv == nil {
			return nil, nil, lessonplan.NotFound("intervenção não encontrada")
		}
		it, _, err := s.itv.ForActivity(ctx, actor, in.InterventionID)
		if err != nil {
			return nil, nil, err
		}
		if it.ClassID != class.ID || !it.HasSkill(k.SkillCode) {
			return nil, nil, lessonplan.Invalid("a intervenção é de outra turma ou habilidade", lessonplan.FieldError{Field: "intervention_id", Reason: "mismatch"})
		}
		for _, id := range ids {
			if !it.HasStudent(id) {
				return nil, nil, lessonplan.Invalid("aluno fora da intervenção", lessonplan.FieldError{Field: "student_ids", Reason: "not_in_intervention"})
			}
		}
	}
	seen, err := s.answered(ctx, actor.TenantID, ids, append([]string{k.SkillCode}, k.Prerequisites...))
	if err != nil {
		return nil, nil, err
	}
	var enters map[string]bool
	if s.enters != nil {
		if enters, err = s.enters(ctx, ids); err != nil {
			return nil, nil, err
		}
	}
	now := s.clock.Now()
	out, skipped := []*Detail{}, []Skipped{}
	for _, id := range ids {
		if s.enters != nil && !enters[id] {
			skipped = append(skipped, Skipped{StudentID: id, StudentName: names[id], Reason: "no_access"})
			continue
		}
		x, err := investigation.New(s.ids.NewID("inv"), k, class.ID, id, in.InterventionID, actor.UserID, actor.Name, seen[id], now)
		if err != nil {
			return nil, nil, err
		}
		if err := s.repo.InsertInvestigation(ctx, x); err != nil {
			if isConflict(err) {
				skipped = append(skipped, Skipped{StudentID: id, StudentName: names[id], Reason: "already_open"})
				continue
			}
			return nil, nil, err
		}
		s.record(ctx, actor, audit.InvestigationStart, x)
		out = append(out, s.detail(actor, x, class))
	}
	return out, skipped, nil
}

// answered são as questões que cada aluno já respondeu em avaliações.
func (s *Service) answered(ctx context.Context, tenantID string, students, skills []string) (map[string]map[string]bool, error) {
	out := map[string]map[string]bool{}
	if s.facts == nil {
		return out, nil
	}
	facts, err := s.facts.ListSkillFacts(ctx, tenantID, ports.SkillFactFilter{StudentIDs: students, SkillCodes: skills})
	if err != nil {
		return nil, err
	}
	for _, f := range facts {
		if f.QuestionID == "" {
			continue
		}
		if out[f.StudentID] == nil {
			out[f.StudentID] = map[string]bool{}
		}
		out[f.StudentID][f.QuestionID] = true
	}
	return out, nil
}

// teaches: o professor dá a disciplina na turma.
func teaches(actor lessonplan.Actor, c *classroom.Class, subject string) bool {
	if actor.Role != lessonplan.RoleProfessor {
		return false
	}
	for _, s := range c.SubjectsTaughtBy(actor) {
		if classroom.SameSubject(s, subject) {
			return true
		}
	}
	return false
}

// sees: o professor, as turmas e disciplinas dele; coordenação e direção, o
// recorte delas.
func sees(actor lessonplan.Actor, c *classroom.Class, subject string) bool {
	if actor.Role == lessonplan.RoleProfessor {
		return teaches(actor, c, subject)
	}
	return access.ScopeFor(actor, access.Intervention, access.View) == access.Tenant && actor.SeesClass(c.ID)
}

// Filter recorta a lista.
type Filter struct {
	ClassID, StudentID, SkillCode, InterventionID string
	Status                                        investigation.Status
}

// List devolve as investigações que o ator acompanha, da mais nova para a mais
// antiga. Aluno anonimizado sai da lista, como no resto do módulo.
func (s *Service) List(ctx context.Context, actor lessonplan.Actor, f Filter) ([]*Detail, error) {
	if _, err := s.subjects(ctx, actor); err != nil {
		return nil, err
	}
	if f.Status != "" && f.Status != investigation.StatusOpen && f.Status != investigation.StatusDone {
		return nil, lessonplan.Invalid("situação inválida", lessonplan.FieldError{Field: "status", Reason: "enum"})
	}
	all, err := s.classes.ListClasses(ctx, actor.TenantID, "")
	if err != nil {
		return nil, err
	}
	byID, ids := map[string]*classroom.Class{}, []string{}
	for _, c := range all {
		if f.ClassID == "" || c.ID == f.ClassID {
			byID[c.ID] = c
			ids = append(ids, c.ID)
		}
	}
	list, err := s.repo.ListInvestigations(ctx, actor.TenantID, ports.InvestigationFilter{ClassIDs: ids, StudentID: f.StudentID,
		SkillCode: f.SkillCode, InterventionID: f.InterventionID, Status: f.Status})
	if err != nil {
		return nil, err
	}
	out := []*Detail{}
	for _, x := range list {
		if c := byID[x.ClassID]; c != nil && sees(actor, c, x.Subject) && !c.IsAnonymized(x.StudentID) {
			out = append(out, s.detail(actor, x, c))
		}
	}
	return out, nil
}

// Get devolve uma investigação com as respostas.
func (s *Service) Get(ctx context.Context, actor lessonplan.Actor, id string) (*Detail, error) {
	x, c, err := s.load(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	return s.detail(actor, x, c), nil
}

func (s *Service) load(ctx context.Context, actor lessonplan.Actor, id string) (*investigation.Investigation, *classroom.Class, error) {
	if _, err := s.subjects(ctx, actor); err != nil {
		return nil, nil, err
	}
	x, err := s.repo.FindInvestigation(ctx, actor.TenantID, strings.TrimSpace(id))
	if err != nil {
		return nil, nil, err
	}
	c, err := s.classes.FindClassByID(ctx, actor.TenantID, x.ClassID)
	if err != nil || !sees(actor, c, x.Subject) || c.IsAnonymized(x.StudentID) {
		return nil, nil, lessonplan.NotFound("investigação não encontrada")
	}
	return x, c, nil
}

// Close encerra com o que já foi respondido.
func (s *Service) Close(ctx context.Context, actor lessonplan.Actor, id string) (*Detail, error) {
	if err := canPrepare(actor); err != nil {
		return nil, err
	}
	var c *classroom.Class
	x, err := s.change(ctx, func() (*investigation.Investigation, error) {
		x, class, err := s.load(ctx, actor, id)
		c = class
		return x, err
	}, func(x *investigation.Investigation, now time.Time) (bool, error) { return true, x.Close(now) })
	if err != nil {
		return nil, err
	}
	s.record(ctx, actor, audit.InvestigationClose, x)
	return s.detail(actor, x, c), nil
}

// change lê, muda e grava. Se outra resposta entrou no meio, lê de novo e
// repete: nada se perde nem se duplica.
func (s *Service) change(ctx context.Context, read func() (*investigation.Investigation, error),
	do func(*investigation.Investigation, time.Time) (bool, error)) (*investigation.Investigation, error) {
	var last error
	for range 5 {
		x, err := read()
		if err != nil {
			return nil, err
		}
		changed, err := do(x, s.clock.Now())
		if err != nil {
			return nil, err
		}
		if !changed {
			return x, nil
		}
		if last = s.repo.UpdateInvestigation(ctx, x); last == nil {
			return x, nil
		}
		if !isConflict(last) {
			return nil, last
		}
	}
	return nil, last
}

func (s *Service) detail(actor lessonplan.Actor, x *investigation.Investigation, c *classroom.Class) *Detail {
	d := &Detail{Investigation: x, ClassName: c.Name, StudentName: "Aluno fora da turma", Description: s.text(x.SkillCode),
		PrerequisiteDescription: s.text(x.PrerequisiteCode), CanClose: x.Status == investigation.StatusOpen && teaches(actor, c, x.Subject)}
	for _, st := range c.Students {
		if st.ID == x.StudentID {
			d.StudentName = st.Name
		}
	}
	return d
}

func (s *Service) record(ctx context.Context, actor lessonplan.Actor, action string, x *investigation.Investigation) {
	if s.audit == nil {
		return
	}
	s.audit.Record(ctx, actor, audit.Entry{Action: action, ClassIDs: []string{x.ClassID}, Target: "investigation:" + x.ID, TargetLabel: x.SkillCode})
}
