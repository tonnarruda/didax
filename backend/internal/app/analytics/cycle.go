package analytics

import (
	"context"
	"sort"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// UngradedAssessment é uma avaliação com entregas sem correção numa turma.
type UngradedAssessment struct {
	ID        string          `json:"id"`
	Title     string          `json:"title"`
	Kind      assessment.Kind `json:"kind"`
	Ungraded  int             `json:"ungraded"`
	CreatedAt time.Time       `json:"-"`
}

// CycleRow é uma turma e disciplina do professor, com o que há para corrigir
// e o que já foi avaliado no período atual.
type CycleRow struct {
	Class   *classroom.Class
	Subject string
	// Ungraded vem da avaliação mais antiga para a mais nova, no ano letivo.
	Ungraded []UngradedAssessment
	// Awaiting são as provas e simulados do período atual, publicadas pelo professor, sem
	// nenhuma entrega: em geral, prova em papel à espera das fotos. Da mais
	// antiga para a mais nova.
	Awaiting []UngradedAssessment
	// UngradedInPeriod são as entregas sem correção do período atual.
	UngradedInPeriod int
	// PublishedInPeriod e GradedInPeriod contam avaliações do período atual;
	// corrigida é a que tem alguma entrega corrigida.
	PublishedInPeriod int
	GradedInPeriod    int
}

// Cycle reúne, numa leitura só, o que o próximo passo de cada turma usa
// (F-03). O número de consultas ao banco não depende do número de turmas.
type Cycle struct {
	UpdatedAt time.Time
	// Period é o período de hoje.
	Period PeriodRef
	Rows   []CycleRow
	// Attention é a mesma lista de Attention no ano letivo; nula sem skills.
	Attention *AttentionResult
	// Facts são as notas por habilidade das avaliações visíveis no ano.
	Facts []correction.SkillFact
	// Statuses é a situação das avaliações do recorte, por ID.
	Statuses map[string]assessment.Status
}

// Cycle lê o ciclo das turmas e disciplinas em que o professor dá aula. As
// regras de acesso são as dos indicadores. skills falso não lê as notas por
// habilidade (escola sem o recurso de intervenções).
func (s *Service) Cycle(ctx context.Context, actor lessonplan.Actor, skills bool) (*Cycle, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if actor.Role != lessonplan.RoleProfessor {
		return nil, lessonplan.Forbidden("o próximo passo das turmas é do professor")
	}
	if skills && s.facts == nil {
		return nil, lessonplan.Internal("diagnóstico indisponível", nil)
	}
	sc, err := s.resolve(ctx, actor, Query{WholeYear: true})
	if err != nil {
		return nil, err
	}
	var (
		scores []ports.ScoreRow
		load   *diagLoad
	)
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() (err error) {
		scores, err = s.scores.ListScores(gctx, actor.TenantID, sc.ids)
		return err
	})
	if skills {
		g.Go(func() (err error) {
			load, err = s.loadDiagnosisIn(gctx, actor, sc, DiagnosisQuery{})
			return err
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}

	p := sc.tm.PeriodAt(s.terms.Today())
	res := &Cycle{UpdatedAt: s.now().UTC(), Period: PeriodRef{ID: p.ID, Name: p.Name}, Statuses: map[string]assessment.Status{}}
	if load != nil {
		res.Attention = s.attentionFrom(load, AttentionQuery{}, "")
		res.Facts = load.facts
	}
	ungraded, graded := map[*unit]int{}, map[*unit]int{}
	for _, r := range scores {
		u := sc.units[r.AssessmentID+"|"+r.ClassID]
		switch {
		case u == nil:
		case r.Status == correction.StatusGraded:
			graded[u]++
		default:
			ungraded[u]++
		}
	}

	type key struct{ class, subject string }
	rows := map[key]*CycleRow{}
	order := []key{}
	for _, c := range sc.classes {
		if !c.IsActive() {
			continue
		}
		for _, subject := range c.SubjectsTaughtBy(actor) {
			k := key{c.ID, subject}
			// Turma sem disciplina informada (anterior à F1-02): nenhuma
			// avaliação se liga a ela, então não há o que recomendar.
			if strings.TrimSpace(subject) == "" || rows[k] != nil {
				continue
			}
			rows[k] = &CycleRow{Class: c, Subject: subject}
			order = append(order, k)
		}
	}
	for _, u := range sc.units {
		res.Statuses[u.a.ID] = u.a.Status
		row := rows[key{u.c.ID, u.subject}]
		if row == nil {
			continue
		}
		now := u.period == p.ID
		if now {
			row.PublishedInPeriod++
			if graded[u] > 0 {
				row.GradedInPeriod++
			}
		}
		// Só o que o professor consegue corrigir: a publicada e dele. A
		// arquivada não aparece em Correções, e a de quem deu a disciplina
		// antes é do outro professor. Sem isso o passo nunca sairia da tela.
		if u.a.Status != assessment.StatusPublished || !access.AllowsOn(actor, access.Correction, access.Manage, u.a.OwnerID) {
			continue
		}
		n := ungraded[u]
		if n == 0 {
			if kind := u.a.Kind.Effective(); now && graded[u] == 0 && (kind == assessment.KindExam || kind == assessment.KindMock) {
				row.Awaiting = append(row.Awaiting, UngradedAssessment{ID: u.a.ID, Title: u.a.Title, Kind: kind, CreatedAt: u.a.CreatedAt})
			}
			continue
		}
		row.Ungraded = append(row.Ungraded, UngradedAssessment{ID: u.a.ID, Title: u.a.Title, Kind: u.a.Kind.Effective(), Ungraded: n, CreatedAt: u.a.CreatedAt})
		if now {
			row.UngradedInPeriod += n
		}
	}
	for _, k := range order {
		row := rows[k]
		sortOldestFirst(row.Ungraded)
		sortOldestFirst(row.Awaiting)
		res.Rows = append(res.Rows, *row)
	}
	sort.Slice(res.Rows, func(i, j int) bool {
		a, b := res.Rows[i], res.Rows[j]
		if a.Class.Name != b.Class.Name {
			return a.Class.Name < b.Class.Name
		}
		if a.Class.ID != b.Class.ID {
			return a.Class.ID < b.Class.ID
		}
		return a.Subject < b.Subject
	})
	return res, nil
}

func sortOldestFirst(list []UngradedAssessment) {
	sort.Slice(list, func(i, j int) bool {
		a, b := list[i], list[j]
		if !a.CreatedAt.Equal(b.CreatedAt) {
			return a.CreatedAt.Before(b.CreatedAt)
		}
		return a.ID < b.ID
	})
}
