package main

import (
	"context"
	"fmt"
	"time"

	mongoadapter "github.com/tonnarruda/didax/backend/internal/adapters/mongo"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

const absent = -1

// Trajetórias por aluno (ordem da turma), por atividade. Com cinco alunos e
// quatro níveis, em cada atividade um aluno não entrega: assim ninguém entrega
// o mesmo texto que o colega e a falta também aparece.
var (
	writingPlan = [5][2]int{{otimo, otimo}, {bom, bom}, {regular, absent}, {ruim, regular}, {absent, ruim}}
	enemPlan    = [5][2]int{{otimo, otimo}, {bom, regular}, {regular, bom}, {absent, ruim}, {ruim, absent}}
)

// planned é uma atividade da semente numa turma.
type planned struct {
	task    writingTask
	at      time.Time
	slot    int  // coluna do plano (0 ou 1)
	all     bool // os cinco entregam (usa a redação extra no quinto)
	pending bool // entregue e ainda sem correção
}

// Cada turma tem os próprios textos (nenhuma redação se repete entre turmas) e
// um padrão próprio de faltas, para os resultados não saírem iguais.
var writingSchedule = map[lit.Grade][]planned{
	"EF1": {{task: ef1Tasks[0], at: day(2026, 5, 18), slot: 0}, {task: ef1Tasks[1], at: day(2026, 10, 19), slot: 1}},
	"EF5": {{task: ef5Tasks[0], at: day(2026, 5, 11), slot: 0}, {task: ef5Tasks[1], at: day(2026, 10, 13), slot: 1}},
	"EF9": {
		{task: ef9Tasks[0], at: day(2026, 5, 12), slot: 0}, {task: ef9Tasks[1], at: day(2026, 10, 14), slot: 1},
		{task: enemTasks[0], at: day(2026, 9, 15), slot: 0},
		{task: enemEF9Pending, at: day(2026, 12, 1), slot: 1, pending: true},
	},
	"EM1": {{task: emWritingTask, at: day(2026, 4, 14), all: true}, {task: enemEM1[0], at: day(2026, 5, 20), slot: 0}, {task: enemEM1[1], at: day(2026, 10, 14), slot: 1}},
	"EM3": {{task: em3WritingTask, at: day(2026, 4, 15), all: true}, {task: enemTasks[1], at: day(2026, 5, 21), slot: 0}, {task: enemEM3Extra, at: day(2026, 10, 15), slot: 1}},
}

// Plano por série, coerente com o perfil de leitor de cada aluno (o 1º lê
// melhor, o 4º melhora, o 5º está estagnado): a falta muda de lugar.
var planByGrade = map[lit.Grade][5][2]int{
	"EF1": {{otimo, otimo}, {regular, bom}, {bom, absent}, {ruim, regular}, {absent, ruim}},
	"EF9": {{otimo, otimo}, {bom, regular}, {regular, bom}, {absent, ruim}, {ruim, absent}},
}

func day(y, m, d int) time.Time { return time.Date(y, time.Month(m), d, 10, 0, 0, 0, time.Local) }

var levelCode = map[string]string{"I": lit.LevelInicial, "D": lit.LevelEmDesenvolvimento, "A": lit.LevelAdequado, "V": lit.LevelAvancado}

// seedWriting cria propostas, atividades, entregas e correções publicadas
// (ou pendentes) das turmas do professor.
func seedWriting(ctx context.Context, repo *mongoadapter.Repo, tenant, profID string, classes []classDoc) (published, pending int) {
	rubrics := map[string]*lit.Rubric{}
	for _, r := range lit.DefaultRubrics(day(2026, 1, 1)) {
		rubrics[r.RubricID] = r
	}
	for _, cls := range classes {
		grade, ok := lit.ParseGrade(cls.Grade)
		if !ok || len(cls.Students) != 5 {
			continue
		}
		for k, pl := range writingSchedule[grade] {
			r := rubrics[pl.task.rubric]
			key := fmt.Sprintf("%s_%d", cls.ID, k+1)
			input := lit.PromptInput{Title: pl.task.title, Theme: pl.task.theme, Grade: grade, Genre: pl.task.genre, RubricID: r.RubricID}
			p, err := lit.NewPrompt(prefix+"wpr_"+key, tenant, profID, input, lit.OriginManual, pl.at.AddDate(0, 0, -5))
			must(err)
			must(p.Approve(r, pl.at.AddDate(0, 0, -5)))
			must(repo.InsertPrompt(ctx, p))
			ai := lit.ActivityInput{ClassIDs: []string{cls.ID}}
			if pl.task.enem {
				ai.TimeLimitMinutes = 90
			}
			due := pl.at.AddDate(0, 0, 7)
			ai.DueAt = &due
			a, err := lit.NewActivity(prefix+"lac_"+key, tenant, profID, p, r, ai, pl.at.AddDate(0, 0, -1))
			must(err)
			must(a.Publish(pl.at))
			if !pl.pending {
				a.Status = lit.ActivityClosed
			}
			must(repo.InsertActivity(ctx, a))
			for i, st := range cls.Students {
				var lv int
				var es essay
				switch {
				case pl.all:
					lv = [5]int{otimo, bom, regular, ruim, ruim}[i]
					if grade == "EM3" && i == 4 {
						lv = regular // a 3ª série escreve melhor: o quinto texto fica no nível regular
					}
					es = pl.task.essays[lv]
					if i == 4 && pl.task.extra != nil {
						es = *pl.task.extra
					}
				case pl.task.enem:
					lv = enemPlan[i][pl.slot]
				default:
					plan, ok := planByGrade[grade]
					if !ok {
						plan = writingPlan
					}
					lv = plan[i][pl.slot]
				}
				if lv == absent {
					continue
				}
				if !pl.all {
					es = pl.task.essays[lv]
				}
				at := pl.at.Add(time.Duration(30+i*17) * time.Minute)
				sid := fmt.Sprintf("%s_%d", key, i+1)
				sub := lit.NewSubmission(prefix+"wsb_"+sid, tenant, a.ID, st.ID, st.Name, cls.ID, at)
				must(sub.SaveDraft(es.text, sub.DraftVersion, at))
				v, err := sub.Submit(prefix+"wvr_"+sid, false, at)
				must(err)
				if pl.pending {
					must(repo.InsertWritingSubmission(ctx, sub))
					must(repo.InsertWritingVersion(ctx, v))
					pending++
					continue
				}
				sub.MarkStatus(lit.SubmissionCompleted, "", at)
				must(repo.InsertWritingSubmission(ctx, sub))
				must(repo.InsertWritingVersion(ctx, v))
				ev := lit.Evaluation{Strengths: []string{es.strength}, Difficulties: []string{es.difficulty}, NextSteps: []string{es.next}}
				for c, crit := range r.Criteria {
					code := ""
					if pl.task.enem {
						n := enemLevels[lv][c]
						if grade == "EF9" && (crit.Key == "c2" || crit.Key == "c5") || grade == "EM1" && crit.Key == "c5" {
							n = max(0, n-1) // 9º ano e 1ª série ainda constroem repertório e proposta
						}
						code = fmt.Sprintf("n%d", n)
					} else {
						code = levelCode[rubricLevels[r.RubricID][lv][crit.Key]]
					}
					desc := ""
					for _, l := range crit.Levels {
						if l.Code == code {
							desc = l.Descriptor
						}
					}
					ev.Criteria = append(ev.Criteria, lit.CriterionResult{Key: crit.Key, LevelCode: code, Confidence: 0.86,
						Evidence: []lit.Evidence{{Quote: es.quotes[c%3], Comment: desc}}})
				}
				ev, err = lit.BuildEvaluation(r, es.text, ev)
				must(err)
				res, err := lit.NewAssessment(prefix+"asr_"+sid, sub, v, r, ev, lit.ModelMetadata{Provider: "semente", Model: "semente-escola"}, at.Add(time.Hour))
				must(err)
				must(res.Publish(profID, pl.at.AddDate(0, 0, 3+i%3)))
				must(repo.InsertLiteracyResult(ctx, res))
				published++
			}
		}
	}
	return published, pending
}
