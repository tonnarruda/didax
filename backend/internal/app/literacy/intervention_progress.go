package literacy

import (
	"context"
	"fmt"
	"slices"
	"sort"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// D-23: a intervenção mede o critério que a motivou, aluno por aluno: o
// "antes" fica gravado na criação; o "depois" sai das atividades vinculadas.
// O sistema propõe concluir para quem avançou; quem conclui é o professor.

// measures são as avaliações publicadas do aluno no critério, em ordem:
// critério da rubrica (escrita ou ENEM) ou leitura ("leitura": precisão;
// "leitura_expressividade": prosódia).
func (s *Service) measures(ctx context.Context, tenantID, studentID, competency string, cache rubricCache) ([]lit.Snapshot, error) {
	var out []lit.Snapshot
	switch competency {
	case "":
		return nil, nil
	case "leitura", "leitura_expressividade":
		if s.reading == nil {
			return nil, nil
		}
		attempts, err := s.reading.ListReadingAttempts(ctx, tenantID, ports.ReadingAttemptFilter{StudentID: studentID})
		if err != nil {
			return nil, err
		}
		for _, t := range attempts {
			tx, ok := t.PartResult(lit.PartText)
			if t.Status != lit.ReadingPublished || t.PublishedAt == nil || !ok || tx.Metrics == nil {
				continue
			}
			m := tx.Metrics
			snap := lit.Snapshot{Rank: m.Accuracy, Label: fmt.Sprintf("%d%% de precisão", int(m.Accuracy*100+0.5)), ActivityID: t.ActivityID, At: *t.PublishedAt}
			if competency == "leitura_expressividade" {
				snap.Rank, snap.Label = m.Prosody.Score, "expressividade "+m.Prosody.Label
			}
			out = append(out, snap)
		}
	default:
		if s.results == nil {
			return nil, nil
		}
		results, err := s.results.ListLiteracyResults(ctx, tenantID, ports.ResultFilter{StudentID: studentID, Status: lit.ReviewPublished})
		if err != nil {
			return nil, err
		}
		for _, r := range results {
			if r.PublishedAt == nil {
				continue
			}
			i := slices.IndexFunc(r.Final.Criteria, func(c lit.CriterionResult) bool { return c.Key == competency })
			if i < 0 {
				continue
			}
			c := r.Final.Criteria[i]
			rub := s.rubricFor(ctx, cache, tenantID, r.RubricID, r.RubricVersion)
			if rub == nil {
				continue
			}
			rc, ok := rub.Criterion(c.Key)
			if !ok || len(rc.Levels) < 2 {
				continue
			}
			idx := slices.IndexFunc(rc.Levels, func(l lit.Level) bool { return l.Code == c.LevelCode })
			if idx < 0 {
				continue
			}
			label := c.LevelLabel
			if rub.Kind == lit.RubricENEM {
				label = fmt.Sprintf("%s · %d pontos", c.LevelLabel, c.Points)
			}
			out = append(out, lit.Snapshot{Rank: float64(idx) / float64(len(rc.Levels)-1), Label: label, ActivityID: r.ActivityID, At: *r.PublishedAt})
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].At.Before(out[b].At) })
	return out, nil
}

// baseline grava o "antes" de cada aluno: a última avaliação no critério.
func (s *Service) baseline(ctx context.Context, tenantID string, i *lit.Intervention) error {
	cache := rubricCache{}
	for _, id := range i.StudentIDs {
		ms, err := s.measures(ctx, tenantID, id, i.Competency, cache)
		if err != nil {
			return err
		}
		if n := len(ms); n > 0 {
			if i.Baseline == nil {
				i.Baseline = map[string]lit.Snapshot{}
			}
			i.Baseline[id] = ms[n-1]
		}
	}
	return nil
}

// StudentProgress é o andamento de um aluno na intervenção.
type StudentProgress struct {
	StudentID string
	Name      string
	Before    *lit.Snapshot
	After     *lit.Snapshot
	Outcome   string // aguardando, avancou, nao_avancou
	Concluded bool
}

// LinkedActivity é uma atividade aplicada para a intervenção.
type LinkedActivity struct {
	ID, Title, Kind string // kind: redacao ou leitura
	Published       bool
}

// progress monta o andamento de cada aluno: o "depois" é a última avaliação
// do critério vinda de uma atividade vinculada.
func (s *Service) progress(ctx context.Context, tenantID string, i *lit.Intervention, names map[string]string) ([]StudentProgress, error) {
	cache := rubricCache{}
	out := make([]StudentProgress, 0, len(i.StudentIDs))
	for _, id := range i.StudentIDs {
		p := StudentProgress{StudentID: id, Name: names[id], Outcome: "aguardando", Concluded: i.IsConcluded(id)}
		if b, ok := i.Baseline[id]; ok {
			b := b
			p.Before = &b
		}
		ms, err := s.measures(ctx, tenantID, id, i.Competency, cache)
		if err != nil {
			return nil, err
		}
		for k := len(ms) - 1; k >= 0; k-- {
			if slices.Contains(i.ActivityIDs, ms[k].ActivityID) {
				a := ms[k]
				p.After = &a
				break
			}
		}
		if p.After != nil {
			p.Outcome = "nao_avancou"
			if lit.Improved(i.Competency, p.Before, *p.After) {
				p.Outcome = "avancou"
			}
		}
		out = append(out, p)
	}
	return out, nil
}

// linkedActivities lista as atividades vinculadas, com título e situação.
func (s *Service) linkedActivities(ctx context.Context, tenantID string, i *lit.Intervention) []LinkedActivity {
	out := []LinkedActivity{}
	for _, id := range i.ActivityIDs {
		if s.activities != nil {
			if a, err := s.activities.FindActivity(ctx, tenantID, id); err == nil {
				out = append(out, LinkedActivity{ID: id, Title: a.Prompt.Title, Kind: "redacao", Published: a.Status != lit.ActivityDraft})
				continue
			}
		}
		if s.reading != nil {
			if a, err := s.reading.FindReadingActivity(ctx, tenantID, id); err == nil {
				out = append(out, LinkedActivity{ID: id, Title: a.Text.Title, Kind: "leitura", Published: a.Status != lit.ActivityDraft})
			}
		}
	}
	return out
}

// interventionFor confere a intervenção a que a atividade vai ser vinculada:
// aberta, da turma escolhida e visível para quem aplica.
func (s *Service) interventionFor(ctx context.Context, actor lessonplan.Actor, id string, classIDs []string) (*lit.Intervention, error) {
	if s.interv == nil {
		return nil, lessonplan.Invalid("intervenções indisponíveis")
	}
	i, err := s.interv.FindLiteracyIntervention(ctx, actor.TenantID, id)
	if err != nil {
		return nil, err
	}
	if _, err := s.canSeeStudent(ctx, actor, i.StudentIDs[0]); err != nil {
		return nil, err
	}
	if i.Closed() {
		return nil, lessonplan.Conflict("intervenção encerrada")
	}
	if !slices.Contains(classIDs, i.ClassID) {
		return nil, lessonplan.Invalid("aplique para a turma da intervenção", lessonplan.FieldError{Field: "class_ids", Reason: "intervention_class"})
	}
	return i, nil
}

// startLinked põe em andamento as intervenções que têm a atividade vinculada
// (chamado ao publicar).
func (s *Service) startLinked(ctx context.Context, actor lessonplan.Actor, activityID, title string) {
	if s.interv == nil {
		return
	}
	list, err := s.interv.ListLiteracyInterventions(ctx, actor.TenantID, ports.LiteracyInterventionFilter{ActivityID: activityID})
	if err != nil {
		return
	}
	for _, i := range list {
		if err := i.Start(title, actor.UserID, s.clock.Now()); err == nil {
			_ = s.interv.UpdateLiteracyIntervention(ctx, i)
		}
	}
}

// ConcludeIntervention conclui a intervenção para os alunos escolhidos pelo
// professor (D-23): quem avançou sai do acompanhamento; os outros seguem.
func (s *Service) ConcludeIntervention(ctx context.Context, actor lessonplan.Actor, id string, studentIDs []string) (*lit.Intervention, error) {
	if err := s.interventionsReady(); err != nil {
		return nil, err
	}
	if err := canManage(actor); err != nil {
		return nil, err
	}
	i, err := s.interv.FindLiteracyIntervention(ctx, actor.TenantID, id)
	if err != nil {
		return nil, err
	}
	if _, err := s.canSeeStudent(ctx, actor, i.StudentIDs[0]); err != nil {
		return nil, err
	}
	if err := i.ConcludeFor(studentIDs, actor.UserID, s.clock.Now()); err != nil {
		return nil, err
	}
	return i, s.interv.UpdateLiteracyIntervention(ctx, i)
}
