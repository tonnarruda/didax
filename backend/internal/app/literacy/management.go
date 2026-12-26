package literacy

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Painel da coordenação (PRD §3.3, §12.3): o que precisa de atenção agora, a
// situação de cada turma e as dificuldades que se repetem por série. Calculado
// na hora a partir das avaliações publicadas (D-13), como os indicadores.

const (
	// StalledAfter: redação entregue e sem correção publicada há este tempo é "parada".
	StalledAfter = 7 * 24 * time.Hour
	// StaleInterventionAfter: intervenção aberta sem nenhuma atualização há este tempo.
	StaleInterventionAfter = 21 * 24 * time.Hour
	// IdleClassAfter: turma sem atividade (redação ou leitura) publicada neste período.
	IdleClassAfter = 30 * 24 * time.Hour
)

// FlaggedStudent é um aluno sinalizado sem intervenção aberta.
type FlaggedStudent struct {
	StudentID, Name, ClassID, ClassName string
	Reasons                             []string
}

// StalledActivity junta, por atividade, as redações entregues e paradas. Por
// atividade e não por professor: a coordenação apoia, não ranqueia (PRD §22).
type StalledActivity struct {
	ActivityID, Title string
	ClassNames        []string
	Count             int
	OldestDays        int
	ENEM              bool
}

// StaleIntervention é uma intervenção aberta sem atualização há muito tempo.
type StaleIntervention struct {
	ID, StudentName, ClassName, Skill string
	Status                            lit.InterventionStatus
	Days                              int
}

// IdleClass é uma turma sem atividade no período.
type IdleClass struct {
	ClassID, Name, Grade string
	LastActivity         *time.Time
}

// ManagementClass é a linha da turma no painel.
type ManagementClass struct {
	ClassID, Name, Grade string
	Stage                lit.Stage
	Students             int
	Participating        int
	NeedsAttention       int
	WritingLevel         string           // nível mais comum na última produção
	Levels               map[string]int   // alunos por nível da última produção
	EnemCount            int              // alunos com redação ENEM corrigida
	Readers              int              // alunos com leitura publicada
	Reading              []lit.MonthPoint // média de palavras corretas por minuto por mês (só meses com leitura)
	AvgWCPM              float64
	EnemAvg              *float64
	Weakest              string // critério de escrita mais fraco
}

// GradeDifficulty são as dificuldades que se repetem numa série.
type GradeDifficulty struct {
	Grade        lit.Grade
	Classes      int
	Writing      []string           // até dois critérios mais fracos
	EnemWeakest  string             // competência ENEM mais fraca (c1..c5), na trilha
	EnemAverages map[string]float64 // média por aluno (não por turma)
	EnemStudents int
}

// Management é o painel inteiro.
type Management struct {
	Flagged       []FlaggedStudent
	Stalled       []StalledActivity
	Interventions []StaleIntervention
	Idle          []IdleClass
	Classes       []ManagementClass
	Difficulties  []GradeDifficulty
}

// ManagementOverview monta o painel. Só para quem vê o Letramento da escola
// inteira (coordenação, direção, administração); o professor tem a Evolução.
func (s *Service) ManagementOverview(ctx context.Context, actor lessonplan.Actor) (*Management, error) {
	if err := s.activitiesReady(); err != nil {
		return nil, err
	}
	if err := canView(actor); err != nil {
		return nil, err
	}
	if access.ScopeFor(actor, access.Literacy, access.View) != access.Tenant {
		return nil, lessonplan.Forbidden("o painel é da coordenação e da direção")
	}
	now := s.clock.Now()
	classes, err := s.classes.ListClasses(ctx, actor.TenantID, "")
	if err != nil {
		return nil, err
	}
	classes = access.InScope(actor, classes, func(a lessonplan.Actor, c *classroom.Class) bool { return a.SeesClass(c.ID) })
	out := &Management{Flagged: []FlaggedStudent{}, Stalled: []StalledActivity{}, Interventions: []StaleIntervention{}, Idle: []IdleClass{},
		Classes: []ManagementClass{}, Difficulties: []GradeDifficulty{}}
	cache, titles := rubricCache{}, map[string]string{}
	type gradeAcc struct {
		classes int
		crit    map[string]*struct {
			name       string
			sum, count float64
		}
		enem      map[string]float64
		enemCount int
	}
	grades := map[lit.Grade]*gradeAcc{}
	var active []*classroom.Class
	for _, c := range classes {
		g, ok := lit.ParseGrade(c.Grade)
		if c.Status.Effective() != classroom.StatusActive || !ok {
			continue
		}
		active = append(active, c)
		ind, err := s.classIndicators(ctx, actor.TenantID, c, cache, titles)
		if err != nil {
			return nil, err
		}
		row := ManagementClass{ClassID: c.ID, Name: c.Name, Grade: c.Grade, Stage: g.Stage(), Students: ind.Students, Participating: ind.Participating,
			NeedsAttention: len(ind.NeedsAttention), AvgWCPM: ind.ReadingAvgWCPM, WritingLevel: mostCommon(ind.LevelDistribution),
			Levels: ind.LevelDistribution, EnemCount: ind.EnemCount, Readers: ind.ReadingStudents, Reading: readingMonths(ind.Monthly)}
		if len(ind.Criteria) > 0 {
			row.Weakest = ind.Criteria[0].Name
		}
		if t, ok := ind.EnemAvg["total"]; ok {
			row.EnemAvg = &t
		}
		out.Classes = append(out.Classes, row)

		// Sinalizados sem intervenção aberta.
		open := map[string]bool{}
		if s.interv != nil {
			list, err := s.interv.ListLiteracyInterventions(ctx, actor.TenantID, ports.LiteracyInterventionFilter{ClassID: c.ID})
			if err != nil {
				return nil, err
			}
			names := map[string]string{}
			for _, st := range c.Students {
				names[st.ID] = st.Name
			}
			for _, iv := range list {
				if iv.Status != lit.InterventionPlanned && iv.Status != lit.InterventionOngoing {
					continue
				}
				var who []string
				for _, id := range iv.OpenStudents() {
					open[id] = true
					who = append(who, names[id])
				}
				if days := int(now.Sub(iv.UpdatedAt).Hours() / 24); now.Sub(iv.UpdatedAt) >= StaleInterventionAfter {
					out.Interventions = append(out.Interventions, StaleIntervention{ID: iv.ID, StudentName: strings.Join(who, ", "), ClassName: c.Name,
						Skill: iv.Skill, Status: iv.Status, Days: days})
				}
			}
		}
		for _, a := range ind.NeedsAttention {
			if !open[a.StudentID] {
				out.Flagged = append(out.Flagged, FlaggedStudent{StudentID: a.StudentID, Name: a.Name, ClassID: c.ID, ClassName: c.Name, Reasons: a.Reasons})
			}
		}

		// Dificuldades por série.
		acc := grades[g]
		if acc == nil {
			acc = &gradeAcc{crit: map[string]*struct {
				name       string
				sum, count float64
			}{}, enem: map[string]float64{}}
			grades[g] = acc
		}
		if len(ind.Criteria) > 0 || ind.EnemCount > 0 {
			acc.classes++ // só turma com avaliação conta para a série
		}
		for _, cs := range ind.Criteria {
			x := acc.crit[cs.Key]
			if x == nil {
				x = &struct {
					name       string
					sum, count float64
				}{name: cs.Name}
				acc.crit[cs.Key] = x
			}
			x.sum += cs.AvgRank * float64(cs.Count)
			x.count += float64(cs.Count)
		}
		if ind.EnemCount > 0 {
			for _, k := range []string{"c1", "c2", "c3", "c4", "c5"} {
				acc.enem[k] += ind.EnemAvg[k] * float64(ind.EnemCount)
			}
			acc.enemCount += ind.EnemCount
		}
	}

	if err := s.stalledAndIdle(ctx, actor, active, now, out, cache); err != nil {
		return nil, err
	}

	for g, acc := range grades {
		d := GradeDifficulty{Grade: g, Classes: acc.classes, Writing: []string{}, EnemAverages: map[string]float64{}}
		type kv struct {
			name string
			avg  float64
		}
		var list []kv
		for _, x := range acc.crit {
			if x.count > 0 {
				list = append(list, kv{x.name, x.sum / x.count})
			}
		}
		sort.Slice(list, func(i, j int) bool {
			if list[i].avg != list[j].avg {
				return list[i].avg < list[j].avg
			}
			return list[i].name < list[j].name
		})
		for i := 0; i < len(list) && i < 2; i++ {
			d.Writing = append(d.Writing, list[i].name)
		}
		if acc.enemCount > 0 {
			best := ""
			for _, k := range []string{"c1", "c2", "c3", "c4", "c5"} {
				d.EnemAverages[k] = round1(acc.enem[k] / float64(acc.enemCount))
				if best == "" || d.EnemAverages[k] < d.EnemAverages[best] {
					best = k
				}
			}
			d.EnemWeakest, d.EnemStudents = best, acc.enemCount
		}
		if len(d.Writing) > 0 || d.EnemWeakest != "" {
			out.Difficulties = append(out.Difficulties, d)
		}
	}
	sort.Slice(out.Difficulties, func(i, j int) bool { return out.Difficulties[i].Grade.Index() < out.Difficulties[j].Grade.Index() })
	sort.SliceStable(out.Classes, func(i, j int) bool {
		gi, _ := lit.ParseGrade(out.Classes[i].Grade)
		gj, _ := lit.ParseGrade(out.Classes[j].Grade)
		if gi.Index() != gj.Index() {
			return gi.Index() < gj.Index()
		}
		return out.Classes[i].Name < out.Classes[j].Name
	})
	sort.SliceStable(out.Flagged, func(i, j int) bool {
		if out.Flagged[i].ClassName != out.Flagged[j].ClassName {
			return out.Flagged[i].ClassName < out.Flagged[j].ClassName
		}
		return out.Flagged[i].Name < out.Flagged[j].Name
	})
	sort.SliceStable(out.Interventions, func(i, j int) bool { return out.Interventions[i].Days > out.Interventions[j].Days })
	return out, nil
}

// stalledAndIdle acha as redações paradas (por atividade) e as turmas sem
// atividade no período.
func (s *Service) stalledAndIdle(ctx context.Context, actor lessonplan.Actor, classes []*classroom.Class, now time.Time, out *Management, cache rubricCache) error {
	if len(classes) == 0 {
		return nil
	}
	tenantID := actor.TenantID
	ids := make([]string, 0, len(classes))
	className := map[string]string{}
	for _, c := range classes {
		ids = append(ids, c.ID)
		className[c.ID] = c.Name
	}
	acts, err := s.activities.ListActivities(ctx, tenantID, ports.ActivityFilter{AnyClassIDs: ids})
	if err != nil {
		return err
	}
	last := map[string]time.Time{}
	touch := func(classIDs []string, at *time.Time) {
		if at == nil {
			return
		}
		for _, id := range classIDs {
			if at.After(last[id]) {
				last[id] = *at
			}
		}
	}
	for _, a := range acts {
		touch(a.ClassIDs, a.PublishedAt)
		if s.subs == nil {
			continue
		}
		subs, err := s.subs.ListWritingSubmissions(ctx, tenantID, ports.SubmissionFilter{ActivityID: a.ID,
			Statuses: []lit.SubmissionStatus{lit.SubmissionSubmitted, lit.SubmissionProcessing, lit.SubmissionEvaluating, lit.SubmissionAwaitingValidation, lit.SubmissionFailed, lit.SubmissionCompleted}})
		if err != nil {
			return err
		}
		st := StalledActivity{ActivityID: a.ID, Title: a.Prompt.Title}
		for _, sub := range access.InScope(actor, subs, seesSubmission) {
			if sub.SubmittedAt == nil || now.Sub(*sub.SubmittedAt) < StalledAfter {
				continue
			}
			if sub.Status == lit.SubmissionCompleted {
				// Corrigida pela IA, mas o professor ainda não publicou.
				if res, err := s.ResultForVersion(ctx, tenantID, sub.CurrentVersionID); err != nil || res.ReviewStatus == lit.ReviewPublished {
					continue
				}
			}
			st.Count++
			if d := int(now.Sub(*sub.SubmittedAt).Hours() / 24); d > st.OldestDays {
				st.OldestDays = d
			}
		}
		if st.Count > 0 {
			for _, id := range a.ClassIDs {
				if n, ok := className[id]; ok {
					st.ClassNames = append(st.ClassNames, n)
				}
			}
			r := s.rubricFor(ctx, cache, tenantID, a.RubricID, a.RubricVersion)
			st.ENEM = r != nil && r.IsENEM()
			out.Stalled = append(out.Stalled, st)
		}
	}
	if s.reading != nil {
		ras, err := s.reading.ListReadingActivities(ctx, tenantID, ports.ActivityFilter{AnyClassIDs: ids})
		if err != nil {
			return err
		}
		for _, ra := range ras {
			touch(ra.ClassIDs, ra.PublishedAt)
		}
	}
	for _, c := range classes {
		at, ok := last[c.ID]
		if ok && now.Sub(at) < IdleClassAfter {
			continue
		}
		ic := IdleClass{ClassID: c.ID, Name: c.Name, Grade: c.Grade}
		if ok {
			t := at
			ic.LastActivity = &t
		}
		out.Idle = append(out.Idle, ic)
	}
	sort.SliceStable(out.Stalled, func(i, j int) bool { return out.Stalled[i].OldestDays > out.Stalled[j].OldestDays })
	return nil
}

// mostCommon é o nível com mais alunos (empate: o mais baixo, para não esconder dificuldade).
func mostCommon(dist map[string]int) string {
	order := []string{lit.LevelInicial, lit.LevelEmDesenvolvimento, lit.LevelAdequado, lit.LevelAvancado}
	best, n := "", 0
	for _, l := range order {
		if dist[l] > n {
			best, n = l, dist[l]
		}
	}
	return best
}

// readingMonths são os meses com leitura, em ordem.
func readingMonths(ms []lit.MonthPoint) []lit.MonthPoint {
	out := []lit.MonthPoint{}
	for _, m := range ms {
		if m.Readings > 0 {
			out = append(out, m)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Month < out[j].Month })
	return out
}
