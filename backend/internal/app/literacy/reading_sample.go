package literacy

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/domain/notification"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Fila de revisão e conferência por amostragem (PRD FL-001 §6.1, §10.3).

// visibleReadings aplica o recorte da coordenação.
func visibleReadings(actor lessonplan.Actor, list []*lit.ReadingAttempt) []*lit.ReadingAttempt {
	return access.InScope(actor, list, func(a lessonplan.Actor, t *lit.ReadingAttempt) bool { return a.SeesClass(t.ClassID) })
}

// QueueItem é uma leitura à espera de alguém.
type QueueItem struct {
	Attempt   *lit.ReadingAttempt
	Title     string
	ClassName string
	Reasons   []string
	Since     time.Time
	State     lit.SampleState // só na conferência
}

// ReadingQueue lista as leituras medidas que esperam a decisão do professor: as
// dele, ou as da escola para a gestão. Primeiro as que pedem revisão; em cada
// grupo, a que espera há mais tempo.
func (s *Service) ReadingQueue(ctx context.Context, actor lessonplan.Actor) ([]QueueItem, error) {
	if actor.Role == lessonplan.RoleStudent {
		return nil, lessonplan.Forbidden("sem permissão")
	}
	activities, err := s.ListReadingActivities(ctx, actor)
	if err != nil {
		return nil, err
	}
	f := ports.ReadingAttemptFilter{Status: lit.ReadingCompleted}
	if access.ScopeFor(actor, access.Literacy, access.View) != access.Tenant {
		f.ActivityIDs = []string{}
		for _, a := range activities {
			f.ActivityIDs = append(f.ActivityIDs, a.ID)
		}
	}
	list, err := s.reading.ListReadingAttempts(ctx, actor.TenantID, f)
	if err != nil {
		return nil, err
	}
	items, err := s.queueItems(ctx, actor, visibleReadings(actor, list), activities)
	if err != nil {
		return nil, err
	}
	for i := range items {
		items[i].Reasons, items[i].Since = items[i].Attempt.QueueReasons(), items[i].Attempt.WaitingSince()
	}
	slices.SortStableFunc(items, func(a, b QueueItem) int {
		if a.Attempt.NeedsReview != b.Attempt.NeedsReview {
			if a.Attempt.NeedsReview {
				return -1
			}
			return 1
		}
		return a.Since.Compare(b.Since)
	})
	return items, nil
}

// queueItems junta o título do texto e o nome da turma.
func (s *Service) queueItems(ctx context.Context, actor lessonplan.Actor, list []*lit.ReadingAttempt, known []*lit.ReadingActivity) ([]QueueItem, error) {
	titles := map[string]string{}
	for _, a := range known {
		titles[a.ID] = a.Text.Title
	}
	names, err := s.classNames(ctx, actor.TenantID)
	if err != nil {
		return nil, err
	}
	out := make([]QueueItem, 0, len(list))
	for _, t := range list {
		if _, ok := titles[t.ActivityID]; !ok {
			a, err := s.reading.FindReadingActivity(ctx, actor.TenantID, t.ActivityID)
			if err != nil {
				return nil, err
			}
			titles[t.ActivityID] = a.Text.Title
		}
		out = append(out, QueueItem{Attempt: t, Title: titles[t.ActivityID], ClassName: names[t.ClassID]})
	}
	return out, nil
}

func (s *Service) classNames(ctx context.Context, tenantID string) (map[string]string, error) {
	classes, err := s.classes.ListClasses(ctx, tenantID, "")
	if err != nil {
		return nil, err
	}
	names := map[string]string{}
	for _, c := range classes {
		names[c.ID] = c.Name
	}
	return names, nil
}

// SampleOverview é a conferência por amostragem na visão do ator.
type SampleOverview struct {
	Undrawn   int // aprovadas que ainda não passaram por sorteio
	Expired   int // aprovadas nunca sorteadas e já sem áudio para ouvir
	Dropped   int // sorteadas que o professor rejeitou depois
	Items     []QueueItem
	Done      int
	Draws     []*lit.ReadingDraw // do mais novo ao mais antigo, só com as turmas visíveis
	CanManage bool
}

func (s *Service) canSample(actor lessonplan.Actor, act access.Action) error {
	if err := s.readingReady(); err != nil {
		return err
	}
	if !access.Allows(actor, access.ReadingSample, act) {
		return lessonplan.Forbidden("a conferência por amostragem é da coordenação")
	}
	return nil
}

// visibleDraws lê os sorteios e deixa só as turmas que o ator vê.
func (s *Service) visibleDraws(ctx context.Context, actor lessonplan.Actor) (all, visible []*lit.ReadingDraw, err error) {
	if all, err = s.reading.ListReadingDraws(ctx, actor.TenantID); err != nil {
		return nil, nil, err
	}
	for _, d := range all {
		v := *d
		v.Classes = access.InScope(actor, d.Classes, func(a lessonplan.Actor, c lit.SampleClass) bool { return a.SeesClass(c.ClassID) })
		if len(v.Classes) > 0 {
			visible = append(visible, &v)
		}
	}
	return all, visible, nil
}

func (s *Service) sampleCandidates(ctx context.Context, actor lessonplan.Actor, draws []*lit.ReadingDraw) (classes []lit.SampleClass, expired int, err error) {
	published, err := s.reading.ListPublishedReadings(ctx, actor.TenantID)
	if err != nil {
		return nil, 0, err
	}
	published = access.InScope(actor, published, func(a lessonplan.Actor, p lit.PublishedReading) bool { return a.SeesClass(p.ClassID) })
	classes, expired = lit.SampleCandidates(published, draws, s.clock.Now())
	return classes, expired, nil
}

// ReadingSample mostra o que falta conferir, o que está com o professor e os
// sorteios já feitos.
func (s *Service) ReadingSample(ctx context.Context, actor lessonplan.Actor) (*SampleOverview, error) {
	if err := s.canSample(actor, access.View); err != nil {
		return nil, err
	}
	all, draws, err := s.visibleDraws(ctx, actor)
	if err != nil {
		return nil, err
	}
	candidates, expired, err := s.sampleCandidates(ctx, actor, all)
	if err != nil {
		return nil, err
	}
	out := &SampleOverview{Items: []QueueItem{}, Expired: expired, CanManage: access.Allows(actor, access.ReadingSample, access.Manage)}
	for _, c := range candidates {
		out.Undrawn += len(c.Universe)
	}
	// Uma leitura pode ter saído em mais de um sorteio: vale o mais novo.
	drawOf, ids := map[string]*lit.ReadingDraw{}, []string{}
	for _, d := range draws {
		for _, c := range d.Classes {
			for _, id := range c.Chosen {
				if drawOf[id] == nil {
					ids = append(ids, id)
				}
				drawOf[id] = d
			}
		}
	}
	var open []*lit.ReadingAttempt
	for chunk := range slices.Chunk(ids, 1000) {
		list, err := s.reading.ListReadingAttempts(ctx, actor.TenantID, ports.ReadingAttemptFilter{IDs: chunk})
		if err != nil {
			return nil, err
		}
		for _, t := range list {
			switch t.SampleState(drawOf[t.ID].ID) {
			case lit.SampleDone:
				out.Done++
			case lit.SampleDropped:
				out.Dropped++
			default:
				open = append(open, t)
			}
		}
	}
	if out.Items, err = s.queueItems(ctx, actor, open, nil); err != nil {
		return nil, err
	}
	for i := range out.Items {
		it := &out.Items[i]
		d := drawOf[it.Attempt.ID]
		it.State, it.Since = it.Attempt.SampleState(d.ID), d.At
		if p := it.Attempt.PublishedAt; p != nil && p.After(d.At) {
			it.Since = *p // voltou à coordenação depois de nova aprovação
		}
		it.Reasons = []string{fmt.Sprintf("sorteio nº %d", d.Number)}
	}
	slices.SortStableFunc(out.Items, func(a, b QueueItem) int {
		if a.State != b.State {
			if a.State == lit.SamplePending {
				return -1
			}
			return 1
		}
		return a.Since.Compare(b.Since)
	})
	slices.Reverse(draws)
	out.Draws = draws
	return out, nil
}

// DrawReadingSample sorteia entre as leituras aprovadas que ainda não passaram
// por sorteio, nas turmas que o ator vê.
func (s *Service) DrawReadingSample(ctx context.Context, actor lessonplan.Actor) (*lit.ReadingDraw, error) {
	if err := s.canSample(actor, access.Manage); err != nil {
		return nil, err
	}
	all, err := s.reading.ListReadingDraws(ctx, actor.TenantID)
	if err != nil {
		return nil, err
	}
	classes, _, err := s.sampleCandidates(ctx, actor, all)
	if err != nil {
		return nil, err
	}
	number := 1
	if n := len(all); n > 0 {
		number = all[n-1].Number + 1
	}
	d, err := lit.NewReadingDraw(s.ids.NewID("rdw"), actor.TenantID, number, actor.UserID, s.ids.NewID("seed"), classes, s.clock.Now())
	if err != nil {
		return nil, err
	}
	if err := s.reading.InsertReadingDraw(ctx, d); err != nil {
		return nil, err
	}
	if s.audit != nil {
		ids := []string{}
		for _, c := range d.Classes {
			ids = append(ids, c.ClassID)
		}
		universe, chosen := d.Size()
		s.audit.Record(ctx, actor, audit.Entry{Action: audit.ReadingSampleDraw, ClassIDs: ids, Target: "reading_draw:" + d.ID,
			TargetLabel: fmt.Sprintf("Sorteio nº %d", d.Number), Origin: audit.OriginApp,
			Changes: []audit.Change{{Field: "Leituras sorteadas", After: fmt.Sprintf("%d de %d", chosen, universe)}}})
	}
	return d, nil
}

// ReadingDraw devolve um sorteio com a semente e o universo, para auditoria.
func (s *Service) ReadingDraw(ctx context.Context, actor lessonplan.Actor, number int) (*lit.ReadingDraw, error) {
	if err := s.canSample(actor, access.View); err != nil {
		return nil, err
	}
	_, draws, err := s.visibleDraws(ctx, actor)
	if err != nil {
		return nil, err
	}
	if i := slices.IndexFunc(draws, func(d *lit.ReadingDraw) bool { return d.Number == number }); i >= 0 {
		return draws[i], nil
	}
	return nil, lessonplan.NotFound("sorteio não encontrado")
}

// CheckReadingSample registra a conferência da coordenação: confere, ou devolve
// ao professor com o que rever.
func (s *Service) CheckReadingSample(ctx context.Context, actor lessonplan.Actor, id string, ok bool, note string) (*lit.ReadingAttempt, error) {
	if err := s.canSample(actor, access.Manage); err != nil {
		return nil, err
	}
	t, a, err := s.readingForTeacher(ctx, actor, id, false)
	if err != nil {
		return nil, err
	}
	_, draws, err := s.visibleDraws(ctx, actor)
	if err != nil {
		return nil, err
	}
	drawID := ""
	for _, d := range draws {
		for _, c := range d.Classes {
			if slices.Contains(c.Chosen, t.ID) {
				drawID = d.ID
			}
		}
	}
	if drawID == "" {
		return nil, lessonplan.Conflict("esta leitura não foi sorteada")
	}
	now := s.clock.Now()
	if err := t.CheckSample(drawID, ok, actor.UserID, note, now); err != nil {
		return nil, err
	}
	if err := s.reading.UpdateReadingAttempt(ctx, t); err != nil {
		return nil, err
	}
	result := "confere"
	if !ok {
		result = "devolvida ao professor"
	}
	if s.audit != nil {
		s.audit.Record(ctx, actor, audit.Entry{Action: audit.ReadingSampleCheck, ClassIDs: []string{t.ClassID}, Target: "reading:" + t.ID,
			TargetLabel: a.Text.Title + " · " + t.StudentName, Origin: audit.OriginApp, Changes: []audit.Change{{Field: "Conferência", After: result}}})
	}
	if !ok && s.notify != nil {
		_, _ = s.notify.AddNotification(ctx, &notification.Notification{TenantID: a.TenantID, UserID: a.AuthorID, Key: fmt.Sprintf("literacy_reading_returned:%s:%d", t.ID, len(t.Checks)),
			Kind: notification.KindLiteracyPending, Title: "A coordenação devolveu uma leitura", Body: a.Text.Title + " · " + t.StudentName,
			Reason: "Reveja a leitura e aprove de novo.", Link: "/letramento/leitura/" + a.ID + "?leitura=" + t.ID, CreatedAt: now, UpdatedAt: now})
	}
	return t, nil
}
