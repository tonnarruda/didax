package home

import (
	"context"
	"sort"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Tela inicial da direção (F1-01): visão da escola, só leitura. Mínima por
// decisão de 2026-12-03: só números que o sistema já calcula de um jeito
// único (o mesmo resumo da tela de Relatórios), para a direção, a
// coordenação e os relatórios não mostrarem médias diferentes do mesmo dado.
// O painel estratégico (evolução, série, disciplina) é a F1-11, sobre o
// serviço único de indicadores (F1-08). Custo: uma leitura das turmas, dos
// envios corrigidos e das avaliações da escola, não importa quantas turmas.

// DirectorClassRow é uma turma ativa na comparação.
type DirectorClassRow struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Grade    string   `json:"grade"`
	Subjects string   `json:"subjects"`
	Students int      `json:"students"`
	AvgScore *float64 `json:"avg_score"`
	AtRisk   int      `json:"at_risk"`
}

// DirectorResult é a tela inicial da direção.
type DirectorResult struct {
	UpdatedAt     string             `json:"updated_at"`
	ActiveClasses int                `json:"active_classes"`
	EndedClasses  int                `json:"ended_classes"`
	Students      int                `json:"students"`
	AvgScore      *float64           `json:"avg_score"`
	AtRisk        int                `json:"at_risk"`
	Classes       []DirectorClassRow `json:"classes"`
}

// GetDirectorHome monta a visão da escola: turmas ativas e encerradas,
// alunos nas ativas, média e alunos em risco da escola e de cada turma ativa
// (a que mais precisa de atenção primeiro).
func (s *Service) GetDirectorHome(ctx context.Context, actor lessonplan.Actor) (*DirectorResult, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if access.ScopeOf(actor.Role, access.SchoolOverview, access.View) != access.Tenant {
		return nil, lessonplan.Forbidden("a visão da escola é da direção, da administração e da coordenação")
	}
	out := &DirectorResult{UpdatedAt: s.clock.Now().UTC().Format("2006-01-02T15:04:05Z"), Classes: []DirectorClassRow{}}
	// Uma leitura só do banco para a escola e todas as turmas (o mesmo
	// cálculo da tela de Relatórios).
	school, perClass, classes, err := s.reports.SchoolBreakdown(ctx, actor)
	if err != nil {
		return nil, err
	}
	out.AvgScore, out.AtRisk = school.AvgScore, len(school.AtRiskStudents)
	students := map[string]bool{}
	for _, c := range classes {
		if !c.IsActive() {
			out.EndedClasses++
			continue
		}
		out.ActiveClasses++
		for _, st := range c.Students {
			students[st.ID] = true
		}
		row := DirectorClassRow{ID: c.ID, Name: c.Name, Grade: c.Grade, Subjects: c.SubjectLabel(), Students: len(c.Students)}
		if sum := perClass[c.ID]; sum != nil {
			row.AvgScore, row.AtRisk = sum.AvgScore, len(sum.AtRiskStudents)
		}
		out.Classes = append(out.Classes, row)
	}
	out.Students = len(students)
	// Mais alunos em risco primeiro; depois a menor média; sem nota, no fim.
	sort.SliceStable(out.Classes, func(i, j int) bool {
		a, b := out.Classes[i], out.Classes[j]
		if a.AtRisk != b.AtRisk {
			return a.AtRisk > b.AtRisk
		}
		if (a.AvgScore == nil) != (b.AvgScore == nil) {
			return a.AvgScore != nil
		}
		if a.AvgScore != nil && *a.AvgScore != *b.AvgScore {
			return *a.AvgScore < *b.AvgScore
		}
		return strings.ToLower(a.Name) < strings.ToLower(b.Name)
	})
	return out, nil
}
