package backoffice

import (
	"context"
	"sort"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Indicadores de qualidade da IA (F2-10, PRD §11), por funcionalidade, do
// conteúdo gerado num período:
//   - aprovação: o que o professor publicou (aprovar é publicar, PRD §7.3);
//   - edição antes de publicar: das publicadas com acompanhamento, quantas
//     o professor mudou, e a parte das questões (ou slides) mudada;
//   - uso efetivo: avaliações publicadas que receberam envio de aluno;
//   - falha e custo médio por chamada, do registro de chamadas (BO-15).
//
// Conteúdo acompanhado: avaliações (prova e recuperação), materiais, planos
// de aula (gerados, anuais e aulas da unidade) e quizzes, em que a primeira
// partida faz o papel de publicar. Banco de questões, chat, correções e
// revisões não têm "publicar": entram só com chamadas, falha e custo
// (CallsOnly). O gerado antes do acompanhamento entra em aprovação e uso e
// fica fora da edição (Untracked).

// AIQualityPeriods são os períodos aceitos, em dias.
var AIQualityPeriods = []int{7, 30, 90}

// AIQualityRow é uma funcionalidade (ou o total).
type AIQualityRow struct {
	Feature usage.Feature `json:"feature"`
	// CallsOnly: funcionalidade sem conteúdo publicável; só chamadas,
	// falha e custo valem nela.
	CallsOnly bool `json:"calls_only"`
	Generated int  `json:"generated"`
	Published int  `json:"published"`
	Pending   int  `json:"pending"`
	Discarded int  `json:"discarded"`
	// Approval é Published / Generated.
	Approval *float64 `json:"approval"`
	// Tracked são as publicadas com acompanhamento; Edited, as que mudaram.
	Tracked  int      `json:"tracked"`
	Edited   int      `json:"edited"`
	EditRate *float64 `json:"edit_rate"`
	// ChangedShare é a parte das unidades (questões, slides) mudada, sobre o
	// maior entre o gerado e o publicado.
	ChangedShare *float64 `json:"changed_share"`
	// Untracked são as publicadas sem acompanhamento (geradas antes da F2-10).
	Untracked int `json:"untracked"`
	// Used são as avaliações publicadas com envio; UseRate, Used / Generated.
	// nil em material (não recebe envio).
	Used    int      `json:"used"`
	UseRate *float64 `json:"use_rate"`
	// UseBase são as avaliações geradas (a base do uso; material não entra).
	UseBase int `json:"use_base"`
	// Do registro de chamadas no mesmo período.
	Calls           int      `json:"calls"`
	Errors          int      `json:"errors"`
	FailureRate     *float64 `json:"failure_rate"`
	AvgCostMicroUSD *int64   `json:"avg_cost_micro_usd"`
}

// AIQuality é o painel.
type AIQuality struct {
	Days  int            `json:"days"`
	Since time.Time      `json:"since"`
	Rows  []AIQualityRow `json:"rows"`
	Total AIQualityRow   `json:"total"`
}

// qualityFeatures são as funcionalidades com conteúdo publicável.
var qualityFeatures = []usage.Feature{
	usage.FeatureAssessment, usage.FeatureRecovery, usage.FeatureMaterial,
	usage.FeaturePlanGenerate, usage.FeaturePlanAnnual, usage.FeaturePlanSequence, usage.FeatureQuiz,
}

// callFeatures são as funcionalidades sem conteúdo publicável: entram no
// painel só com chamadas, falha e custo.
var callFeatures = []usage.Feature{
	usage.FeaturePlanTransform, usage.FeaturePlanClarify, usage.FeatureQuestions, usage.FeatureScanGrade,
	usage.FeatureOpenGrade, usage.FeatureOpenGradeBatch, usage.FeatureTranscription, usage.FeatureFeedback, usage.FeatureChat, usage.FeatureQuizEdit,
	usage.FeatureLiteracyPrompt, usage.FeatureLiteracyTranscribe, usage.FeatureLiteracyEvaluate, usage.FeatureLiteracyEnem, usage.FeatureLiteracyReading,
}

// AIQuality calcula os indicadores dos últimos days dias.
func (s *Service) AIQuality(ctx context.Context, days int) (*AIQuality, error) {
	if s.aiContent == nil {
		return nil, lessonplan.Internal("indicadores de qualidade da IA indisponíveis", nil)
	}
	ok := false
	for _, d := range AIQualityPeriods {
		ok = ok || d == days
	}
	if !ok {
		return nil, lessonplan.Invalid("período inválido", lessonplan.FieldError{Field: "days", Reason: "enum"})
	}
	now := s.clock.Now()
	since := now.Add(-time.Duration(days) * 24 * time.Hour)
	items, err := s.aiContent.AIContentSince(ctx, since)
	if err != nil {
		return nil, err
	}
	type acc struct {
		AIQualityRow
		changed, units int
		assessments    int
	}
	by := map[usage.Feature]*acc{}
	for _, f := range qualityFeatures {
		by[f] = &acc{AIQualityRow: AIQualityRow{Feature: f}}
	}
	for _, f := range callFeatures {
		by[f] = &acc{AIQualityRow: AIQualityRow{Feature: f, CallsOnly: true}}
	}
	total := &acc{AIQualityRow: AIQualityRow{Feature: "total"}}
	add := func(a *acc, c ports.AIContent) {
		a.Generated++
		published := c.Status == "published" || c.Status == "archived" || (c.Track != nil && c.Track.PublishedAt != nil)
		switch {
		case c.Status == "trashed":
			a.Discarded++
		case published:
			a.Published++
		default:
			a.Pending++
		}
		if published && c.Status != "trashed" {
			if c.Track != nil && c.Track.PublishedAt != nil {
				a.Tracked++
				if c.Track.Changed > 0 {
					a.Edited++
				}
				// A base é o maior entre o gerado e o publicado: 4 questões
				// geradas e 1 publicada reescrita são 4 de 4 mudadas, não 400%.
				a.changed += c.Track.Changed
				a.units += max(len(c.Track.Units), c.Track.Total)
			} else {
				a.Untracked++
			}
		}
		// Uso efetivo: avaliação com envio de aluno, quiz com resposta numa
		// partida. Plano e material não têm envio.
		if c.Kind == "assessment" || c.Kind == "quiz" {
			a.assessments++
			if published && c.Submissions > 0 {
				a.Used++
			}
		}
	}
	for _, c := range items {
		a := by[c.Feature]
		if a == nil || a.CallsOnly {
			continue
		}
		add(a, c)
		add(total, c)
	}
	if s.usage != nil {
		rows, err := s.usage.AIUsageSince(ctx, usage.Day(since))
		if err != nil {
			return nil, err
		}
		cost := map[usage.Feature]int64{}
		for _, r := range rows {
			a := by[r.Feature]
			if a == nil {
				continue
			}
			a.Calls += r.Count
			a.Errors += r.Errors
			cost[r.Feature] += r.CostMicroUSD
			total.Calls += r.Count
			total.Errors += r.Errors
			cost["total"] += r.CostMicroUSD
		}
		for f, a := range by {
			a.AvgCostMicroUSD = avgCost(cost[f], a.Calls)
		}
		total.AvgCostMicroUSD = avgCost(cost["total"], total.Calls)
	}
	finish := func(a *acc) AIQualityRow {
		r := a.AIQualityRow
		r.Approval = qrate(r.Published, r.Generated)
		r.EditRate = qrate(r.Edited, r.Tracked)
		r.ChangedShare = qrate(a.changed, a.units)
		r.UseBase = a.assessments
		if a.assessments > 0 {
			r.UseRate = qrate(r.Used, a.assessments)
		}
		r.FailureRate = qrate(r.Errors, r.Calls)
		return r
	}
	out := &AIQuality{Days: days, Since: since.UTC(), Rows: []AIQualityRow{}}
	for _, f := range qualityFeatures {
		out.Rows = append(out.Rows, finish(by[f]))
	}
	for _, f := range callFeatures {
		out.Rows = append(out.Rows, finish(by[f]))
	}
	// Conteúdo publicável primeiro, do mais gerado ao menos; depois as de só
	// chamadas, da mais chamada à menos.
	sort.SliceStable(out.Rows, func(i, j int) bool {
		a, b := out.Rows[i], out.Rows[j]
		if a.CallsOnly != b.CallsOnly {
			return !a.CallsOnly
		}
		if a.CallsOnly {
			return a.Calls > b.Calls
		}
		return a.Generated > b.Generated
	})
	out.Total = finish(total)
	return out, nil
}

func qrate(n, d int) *float64 {
	if d == 0 {
		return nil
	}
	v := float64(n) / float64(d)
	return &v
}

func avgCost(sum int64, calls int) *int64 {
	if calls == 0 {
		return nil
	}
	v := sum / int64(calls)
	return &v
}
