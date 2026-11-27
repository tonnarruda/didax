package plans

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/calevent"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Aulas agendadas (P1.1): uma aula é um evento do calendário do tipo "aula",
// com a turma e a referência ao plano. O plano não guarda datas; o calendário
// é a fonte, e um mesmo plano pode ser dado em várias datas e turmas.

// defaultLessonMinutes é a duração da aula quando o plano não informa a dele.
const defaultLessonMinutes = 50

// SetSchedule liga o plano ao calendário e às turmas. Sem isso, as operações
// de aula respondem que o recurso está indisponível.
func (s *Service) SetSchedule(cal ports.CalendarRepository, classes ports.ClassRepository) {
	s.calendar = cal
	s.classes = classes
}

// ScheduleInput agenda uma aula do plano.
type ScheduleInput struct {
	ClassID string
	// Date é o dia da aula (AAAA-MM-DD), no fuso da escola.
	Date string
	// StartTime ("HH:MM") sobrepõe o horário da turma. Vazio usa o da turma.
	StartTime string
}

// Lessons lista as aulas agendadas do plano, em ordem de data.
func (s *Service) Lessons(ctx context.Context, actor lessonplan.Actor, planID string) ([]*calevent.Event, error) {
	if err := s.scheduleReady(); err != nil {
		return nil, err
	}
	if lessonplan.IsStudent(actor) {
		return nil, lessonplan.NotFound("plano não encontrado")
	}
	p, err := s.load(ctx, actor, planID, lessonplan.CapView)
	if err != nil {
		return nil, err
	}
	return s.calendar.ListCalendarEventsByRef(ctx, p.TenantID, calevent.RefLessonPlan, []string{p.ID})
}

// ScheduleLesson cria a aula no calendário. A turma passa a constar no plano
// (filtro por turma e cobertura BNCC), se ainda não constava.
func (s *Service) ScheduleLesson(ctx context.Context, actor lessonplan.Actor, planID string, in ScheduleInput) (*calevent.Event, error) {
	if err := s.scheduleReady(); err != nil {
		return nil, err
	}
	p, err := s.load(ctx, actor, planID, lessonplan.CapEdit)
	if err != nil {
		return nil, err
	}
	if p.Kind.OrLesson() != lessonplan.KindLesson {
		return nil, lessonplan.Invalid("só plano de aula pode ser agendado",
			lessonplan.FieldError{Field: "plan", Reason: "not_a_lesson"})
	}
	class, err := s.ownClass(ctx, actor, in.ClassID)
	if err != nil {
		return nil, err
	}
	start := strings.TrimSpace(in.StartTime)
	if start == "" {
		start = class.LessonStart()
	}
	ev, err := s.newLessonEvent(actor, p, class.ID, in.Date, start)
	if err != nil {
		return nil, err
	}
	if err := s.linkClass(ctx, actor, p, class.ID); err != nil {
		return nil, err
	}
	if err := s.calendar.InsertCalendarEvent(ctx, ev); err != nil {
		return nil, err
	}
	return ev, nil
}

// UnscheduleLesson remove uma aula do plano.
func (s *Service) UnscheduleLesson(ctx context.Context, actor lessonplan.Actor, planID, eventID string) error {
	if err := s.scheduleReady(); err != nil {
		return err
	}
	p, err := s.load(ctx, actor, planID, lessonplan.CapEdit)
	if err != nil {
		return err
	}
	ev, err := s.calendar.FindCalendarEventByID(ctx, p.TenantID, eventID)
	if err != nil {
		return err
	}
	if ev.RefType != calevent.RefLessonPlan || ev.RefID != p.ID {
		return lessonplan.NotFound("aula não encontrada")
	}
	return s.calendar.DeleteCalendarEvent(ctx, p.TenantID, ev.ID)
}

func (s *Service) scheduleReady() error {
	if s.calendar == nil || s.classes == nil {
		return lessonplan.Internal("agenda de aulas indisponível", nil)
	}
	return nil
}

// ownClass carrega a turma e exige que seja do ator: agendar aula na turma de
// outro professor colocaria o plano no calendário dos alunos dele.
func (s *Service) ownClass(ctx context.Context, actor lessonplan.Actor, classID string) (*classroom.Class, error) {
	classID = strings.TrimSpace(classID)
	if classID == "" {
		return nil, lessonplan.Invalid("escolha a turma",
			lessonplan.FieldError{Field: "class_id", Reason: "required"})
	}
	c, err := s.classes.FindClassByID(ctx, actor.TenantID, classID)
	if err != nil || !c.CanManage(actor) {
		return nil, lessonplan.Invalid("turma não encontrada",
			lessonplan.FieldError{Field: "class_id", Reason: "not_found"})
	}
	return c, nil
}

// newLessonEvent monta o evento da aula: título do plano, início no dia e
// horário dados (fuso da escola) e fim pela duração do plano.
func (s *Service) newLessonEvent(actor lessonplan.Actor, p *lessonplan.Plan, classID, date, startTime string) (*calevent.Event, error) {
	starts, err := time.ParseInLocation("2006-01-02 15:04", strings.TrimSpace(date)+" "+startTime, calevent.SchoolZone)
	if err != nil {
		return nil, lessonplan.Invalid("data ou horário inválido: use AAAA-MM-DD e HH:MM",
			lessonplan.FieldError{Field: "date", Reason: "invalid"})
	}
	minutes := p.Info.DurationMinutes
	if minutes <= 0 {
		minutes = defaultLessonMinutes
	}
	title := strings.TrimSpace(p.Info.Title)
	if title == "" {
		title = "Aula"
	}
	return calevent.New(s.ids.NewID("evt"), p.TenantID, actor.UserID, title, calevent.KindClass,
		starts.UTC(), starts.Add(time.Duration(minutes)*time.Minute).UTC(),
		classID, calevent.RefLessonPlan, p.ID, s.clock.Now())
}

// linkClass inclui a turma no plano quando ela ainda não está lá. É uma
// alteração de informação comum, versionada como qualquer edição.
func (s *Service) linkClass(ctx context.Context, actor lessonplan.Actor, p *lessonplan.Plan, classID string) error {
	for _, id := range p.Info.ClassIDs {
		if id == classID {
			return nil
		}
	}
	if err := p.EnsureMutable(); err != nil {
		return err
	}
	ids := append(append([]string(nil), p.Info.ClassIDs...), classID)
	versioned, err := p.Apply(lessonplan.Patch{Info: &lessonplan.InfoPatch{ClassIDs: &ids}}, s.clock.Now())
	if err != nil {
		return err
	}
	return s.persistChange(ctx, p, versioned, lessonplan.ReasonUpdated, actor)
}

// RecordInput é o registro pós-aula (P3.1).
type RecordInput struct {
	Outcome   calevent.Outcome
	Carryover string
	Notes     string
}

// RecordLesson grava como foi a aula. Só quem edita o plano registra, e só
// depois de a aula começar.
func (s *Service) RecordLesson(ctx context.Context, actor lessonplan.Actor, planID, eventID string, in RecordInput) (*calevent.Event, error) {
	if err := s.scheduleReady(); err != nil {
		return nil, err
	}
	p, err := s.load(ctx, actor, planID, lessonplan.CapEdit)
	if err != nil {
		return nil, err
	}
	ev, err := s.calendar.FindCalendarEventByID(ctx, p.TenantID, eventID)
	if err != nil {
		return nil, err
	}
	if ev.RefType != calevent.RefLessonPlan || ev.RefID != p.ID {
		return nil, lessonplan.NotFound("aula não encontrada")
	}
	if err := ev.SetRecord(in.Outcome, in.Carryover, in.Notes, actor.UserID, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.calendar.UpdateCalendarEvent(ctx, ev); err != nil {
		return nil, err
	}
	return ev, nil
}

// previousLessonRecords resume os registros da aula anterior da mesma
// sequência, para a IA retomar o que ficou pendente (P3.1). Vazio quando não
// há aula anterior ou ela não tem registro.
func (s *Service) previousLessonRecords(ctx context.Context, actor lessonplan.Actor, p *lessonplan.Plan) []string {
	q := p.Sequence
	if q == nil || q.Position <= 1 || s.calendar == nil {
		return nil
	}
	page, err := s.List(ctx, actor, lessonplan.Query{Limit: lessonplan.MaxLimit}.Normalize())
	if err != nil {
		return nil
	}
	var prev *lessonplan.Plan
	for _, c := range page.Items {
		if r := c.Sequence; r != nil && r.AnnualPlanID == q.AnnualPlanID && r.PeriodIndex == q.PeriodIndex &&
			r.UnitIndex == q.UnitIndex && r.Position == q.Position-1 {
			prev = c
			break
		}
	}
	if prev == nil {
		return nil
	}
	events, err := s.calendar.ListCalendarEventsByRef(ctx, p.TenantID, calevent.RefLessonPlan, []string{prev.ID})
	if err != nil {
		return nil
	}
	var out []string
	for _, ev := range events {
		r := ev.Record
		if r == nil {
			continue
		}
		line := fmt.Sprintf("Na aula anterior (\"%s\", %s), %s.", prev.Info.Title,
			ev.StartsAt.In(calevent.SchoolZone).Format("02/01"), r.Outcome.Label())
		if r.Carryover != "" {
			line += " Ficou para esta aula: " + r.Carryover + "."
		}
		if r.Notes != "" {
			line += " Observações do professor: " + r.Notes + "."
		}
		out = append(out, line)
	}
	return out
}
