package classes

import (
	"context"
	"sort"
	"strconv"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
)

// Ano letivo e virada do ano (F1-18).

// CurrentYear é o ano letivo de hoje, no fuso da escola.
func (s *Service) CurrentYear() int { return classroom.YearOf(s.clock.Now()) }

// FilterYear separa as turmas de um ano e devolve também os anos que
// existem na lista (para o filtro da tela), sempre com o ano atual. year 0
// devolve todas.
func FilterYear(list []*classroom.Class, year, current int) ([]*classroom.Class, []int) {
	seen := map[int]bool{current: true}
	out := list[:0:0]
	for _, c := range list {
		seen[c.Year()] = true
		if year == 0 || c.Year() == year {
			out = append(out, c)
		}
	}
	years := make([]int, 0, len(seen))
	for y := range seen {
		years = append(years, y)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(years)))
	return out, years
}

// RolloverItem é uma turma do ano de origem na tela da virada.
type RolloverItem struct {
	ClassID      string `json:"class_id"`
	Name         string `json:"name"`
	Grade        string `json:"grade"`
	Status       string `json:"status"`
	Teachers     int    `json:"teachers"`
	Coordinators int    `json:"coordinators"`
	Students     int    `json:"students"`
	// SuggestedName e SuggestedGrade são a sugestão para o ano novo ("7º A"
	// vira "8º A"); a administração revisa antes de confirmar.
	SuggestedName  string `json:"suggested_name"`
	SuggestedGrade string `json:"suggested_grade"`
	// EndsStage: "fundamental" (9º ano) ou "medio" (3ª série). A tela deixa
	// a turma desmarcada: os alunos saem da etapa e muitas vezes da escola.
	EndsStage string `json:"ends_stage,omitempty"`
	// PromotedTo é a turma do ano novo, quando a virada já foi feita.
	PromotedTo     string `json:"promoted_to,omitempty"`
	PromotedToName string `json:"promoted_to_name,omitempty"`
}

// RolloverPlan é a tela da virada: as turmas do ano de origem.
type RolloverPlan struct {
	FromYear int            `json:"from_year"`
	ToYear   int            `json:"to_year"`
	Items    []RolloverItem `json:"items"`
}

func (s *Service) requireAdmin(actor lessonplan.Actor) error {
	if err := actor.Validate(); err != nil {
		return err
	}
	if access.ScopeOf(actor.Role, access.Class, access.Manage) != access.Tenant {
		return lessonplan.Forbidden("a virada do ano letivo é feita pela administração da escola")
	}
	return nil
}

// checkRolloverYears confere de que ano para qual: do ano de origem para o
// seguinte, e o ano novo precisa ser o atual ou o próximo (em dezembro já
// dá para montar o ano seguinte; um ano antigo não recebe turma nova).
func (s *Service) checkRolloverYears(fromYear int) error {
	if fromYear <= 0 {
		return lessonplan.Invalid("informe o ano de origem", lessonplan.FieldError{Field: "from_year", Reason: "required"})
	}
	return classroom.ValidYear(fromYear+1, s.CurrentYear())
}

// RolloverPreview lista as turmas de fromYear para a virada (só a
// administração). As arquivadas ficam fora.
func (s *Service) RolloverPreview(ctx context.Context, actor lessonplan.Actor, fromYear int) (*RolloverPlan, error) {
	if err := s.requireAdmin(actor); err != nil {
		return nil, err
	}
	if err := s.checkRolloverYears(fromYear); err != nil {
		return nil, err
	}
	all, err := s.repo.ListClasses(ctx, actor.TenantID, "")
	if err != nil {
		return nil, err
	}
	byID := map[string]*classroom.Class{}
	for _, c := range all {
		byID[c.ID] = c
	}
	plan := &RolloverPlan{FromYear: fromYear, ToYear: fromYear + 1, Items: []RolloverItem{}}
	for _, c := range all {
		if c.Year() != fromYear || c.Status.Effective() == classroom.StatusArchived {
			continue
		}
		it := RolloverItem{
			ClassID: c.ID, Name: c.Name, Grade: c.Grade, Status: string(c.Status.Effective()),
			Teachers: len(c.Teachers), Coordinators: len(c.Coordinators), Students: activeStudents(c),
			SuggestedName: classroom.NextName(c.Name, c.Grade), SuggestedGrade: classroom.NextGrade(c.Grade),
			EndsStage:  string(classroom.EndsStage(c.Grade)),
			PromotedTo: c.PromotedTo,
		}
		if n := byID[c.PromotedTo]; n != nil {
			it.PromotedToName = n.Name
		}
		plan.Items = append(plan.Items, it)
	}
	sortItems(plan.Items)
	return plan, nil
}

func activeStudents(c *classroom.Class) int {
	n := 0
	for _, st := range c.Students {
		if !st.Anonymized() {
			n++
		}
	}
	return n
}

func sortItems(items []RolloverItem) {
	sort.SliceStable(items, func(i, j int) bool {
		if oi, oj := classroom.GradeOrder(items[i].Grade), classroom.GradeOrder(items[j].Grade); oi != oj {
			return oi < oj
		}
		if items[i].Grade != items[j].Grade {
			return items[i].Grade < items[j].Grade
		}
		return items[i].Name < items[j].Name
	})
}

// RolloverClass é uma turma a passar, com o nome e a série revisados.
type RolloverClass struct {
	ClassID string
	Name    string
	Grade   string
	// SkipStudents são os alunos desmarcados (repetência, saída): ficam sem
	// matrícula no ano novo (SPEC-025 VA-02).
	SkipStudents []string
}

// RolloverInput é a virada confirmada pela administração.
type RolloverInput struct {
	FromYear int
	Classes  []RolloverClass
	Copy     classroom.PromoteOptions
	// EndOld encerra (F1-03) as turmas de FromYear já passadas para o ano
	// novo, inclusive as de uma virada anterior. Em dezembro a tela deixa
	// desligado: as turmas ainda têm chamada e notas até o fim do ano.
	EndOld bool
}

// RolloverResult é o que a virada fez.
type RolloverResult struct {
	Created []*classroom.Class
	Ended   []*classroom.Class
	// Reenrolled conta as rematrículas; AlreadyEnrolled são os alunos que já
	// tinham matrícula no ano novo e foram pulados (SPEC-025 VA-02).
	Reenrolled      int
	AlreadyEnrolled []string
}

// Rollover cria as turmas do ano seguinte a partir das escolhidas (F1-18),
// numa ação: nome e série revisados, a grade de horários e, conforme
// Copy, professores, coordenadores e alunos. Turma já passada não é passada
// de novo. Sem transação: se a gravação da turma antiga falhar depois de
// criar a nova, rodar de novo acha a nova pelo elo PromotedFrom e só
// completa a marcação, sem duplicar.
func (s *Service) Rollover(ctx context.Context, actor lessonplan.Actor, in RolloverInput) (*RolloverResult, error) {
	if err := s.requireAdmin(actor); err != nil {
		return nil, err
	}
	if err := s.checkRolloverYears(in.FromYear); err != nil {
		return nil, err
	}
	if len(in.Classes) == 0 && !in.EndOld {
		return nil, lessonplan.Invalid("escolha ao menos uma turma", lessonplan.FieldError{Field: "classes", Reason: "required"})
	}
	all, err := s.repo.ListClasses(ctx, actor.TenantID, "")
	if err != nil {
		return nil, err
	}
	byID := map[string]*classroom.Class{}
	childOf := map[string]*classroom.Class{}
	for _, c := range all {
		byID[c.ID] = c
		if c.PromotedFrom != "" {
			childOf[c.PromotedFrom] = c
		}
	}
	// Confere tudo antes de gravar qualquer coisa.
	seen := map[string]bool{}
	for _, it := range in.Classes {
		c := byID[strings.TrimSpace(it.ClassID)]
		if c == nil {
			return nil, lessonplan.NotFound("turma não encontrada: " + it.ClassID)
		}
		if seen[c.ID] {
			return nil, lessonplan.Invalid("turma repetida na virada: "+c.Name, lessonplan.FieldError{Field: "classes", Reason: "duplicate"})
		}
		seen[c.ID] = true
		if c.Year() != in.FromYear {
			return nil, lessonplan.Invalid("a turma "+c.Name+" não é de "+strconv.Itoa(in.FromYear),
				lessonplan.FieldError{Field: "classes", Reason: "wrong_year"})
		}
		if c.PromotedTo != "" {
			return nil, lessonplan.Conflict("a turma " + c.Name + " já foi passada para o ano seguinte")
		}
		if c.Status.Effective() == classroom.StatusArchived {
			return nil, lessonplan.Conflict("a turma " + c.Name + " está arquivada")
		}
	}

	now := s.clock.Now()
	res := &RolloverResult{Created: []*classroom.Class{}, Ended: []*classroom.Class{}}
	for _, it := range in.Classes {
		old := byID[strings.TrimSpace(it.ClassID)]
		next := childOf[old.ID]
		if next == nil {
			next, err = old.Promote(s.ids.NewID("cls"), it.Name, it.Grade, in.FromYear+1, in.Copy, now)
			if err != nil {
				return nil, err
			}
			// A turma não grava a lista de alunos: os levados viram matrícula
			// na turma nova (SPEC-025 VA-01).
			carried := next.Students
			next.Students = nil
			if err := s.repo.InsertClass(ctx, next); err != nil {
				return nil, err
			}
			if in.Copy.Students {
				if err := s.reenroll(ctx, actor, old, next, carried, it.SkipStudents, res); err != nil {
					return nil, err
				}
			}
		} else {
			// Virada anterior interrompida: a nova já existe.
			old.PromotedTo, old.UpdatedAt = next.ID, now
		}
		if err := s.repo.UpdateClass(ctx, old); err != nil {
			return nil, err
		}
		byID[next.ID] = next
		res.Created = append(res.Created, next)
		if s.audit != nil {
			s.audit.Record(ctx, actor, audit.Entry{Action: audit.ClassRollover, ClassIDs: []string{old.ID, next.ID},
				Target: "class:" + old.ID, TargetLabel: old.Name, Changes: []audit.Change{{
					Field: "Ano seguinte", Before: "", After: next.Name + " (" + strconv.Itoa(next.SchoolYear) + ")",
				}}})
		}
	}
	if in.EndOld {
		for _, c := range all {
			if c.Year() != in.FromYear || c.PromotedTo == "" || c.Status.Effective() != classroom.StatusActive {
				continue
			}
			if err := c.SetStatus(classroom.StatusEnded, now); err != nil {
				return nil, err
			}
			if err := s.repo.UpdateClass(ctx, c); err != nil {
				return nil, err
			}
			// Turma encerrada na virada: as matrículas do ano fecham com o fim
			// do ano letivo e continuam como histórico da turma.
			if err := s.closeYearEnrollments(ctx, actor, c); err != nil {
				return nil, err
			}
			res.Ended = append(res.Ended, c)
			if s.audit != nil {
				s.audit.Record(ctx, actor, audit.Entry{Action: audit.ClassStatus, ClassIDs: []string{c.ID}, Target: "class:" + c.ID,
					TargetLabel: c.Name, Reason: "virada do ano letivo",
					Changes: []audit.Change{{Field: "Situação", Before: statusLabel[classroom.StatusActive], After: statusLabel[classroom.StatusEnded]}}})
			}
		}
	}
	return res, nil
}

// reenroll matricula na turma nova os alunos da antiga, menos os desmarcados
// (VA-02), e fecha a matrícula antiga com o fim do ano letivo. Aluno que já
// tem matrícula no ano novo é pulado e volta no resultado.
func (s *Service) reenroll(ctx context.Context, actor lessonplan.Actor, old, next *classroom.Class, carried []classroom.Student, skip []string, res *RolloverResult) error {
	if s.enrollments == nil {
		return nil
	}
	skipped := map[string]bool{}
	for _, id := range skip {
		skipped[id] = true
	}
	// A matrícula do ano antigo continua ativa: o ano ainda está em aula
	// (chamada, notas, transferência). Ela fecha com year_closed quando a
	// administração encerra as turmas do ano (EndOld → closeYearEnrollments).
	// Desvio registrado da VA-01, que fechava as duas coisas juntas.
	now := s.clock.Now()
	for _, st := range carried {
		if skipped[st.ID] {
			continue
		}
		cur, err := s.activeIn(ctx, actor.TenantID, st.ID, next.Year())
		if err != nil {
			return err
		}
		if cur != nil {
			res.AlreadyEnrolled = append(res.AlreadyEnrolled, st.Name)
			continue
		}
		e := &student.Enrollment{ID: s.ids.NewID("enr"), TenantID: actor.TenantID, StudentID: st.ID, ClassID: next.ID,
			SchoolYear: next.Year(), Status: student.EnrollmentActive, StartedAt: now, CreatedBy: actor.UserID}
		if err := s.enrollments.InsertEnrollment(ctx, e); err != nil {
			if lessonplan.CodeOf(err) == lessonplan.CodeConflict {
				res.AlreadyEnrolled = append(res.AlreadyEnrolled, st.Name)
				continue
			}
			return err
		}
		res.Reenrolled++
	}
	return nil
}

// closeYearEnrollments fecha as matrículas ativas da turma com o fim do ano.
func (s *Service) closeYearEnrollments(ctx context.Context, actor lessonplan.Actor, c *classroom.Class) error {
	if s.enrollments == nil {
		return nil
	}
	enr, err := s.enrollments.ListEnrollmentsByClasses(ctx, actor.TenantID, []string{c.ID})
	if err != nil {
		return err
	}
	now := s.clock.Now()
	for _, e := range enr {
		if !e.IsActive() {
			continue
		}
		if err := e.End(student.ReasonYearClosed, actor.UserID, now); err != nil {
			return err
		}
		if err := s.enrollments.UpdateEnrollment(ctx, e); err != nil {
			return err
		}
	}
	return nil
}
