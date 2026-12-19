package literacy

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

// Painel da coordenação: redação parada (por atividade), turma sem atividade,
// intervenção parada; só a gestão vê.
func TestManagementOverview(t *testing.T) {
	ctx := context.Background()
	f := newFlow(t) // atividade publicada no 5º A
	if _, err := f.s.ManagementOverview(ctx, prof); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("professor no painel = %v", err)
	}
	f.submit(t, "al1")
	if _, err := f.s.CreateIntervention(ctx, prof, []string{"al2"}, "manual", lit.Recommendation{Skill: "Pontuação", Activity: "Ditado", Goal: "Usar ponto final"}); err != nil {
		t.Fatal(err)
	}
	m, err := f.s.ManagementOverview(ctx, coord)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Stalled) != 0 || len(m.Interventions) != 0 {
		t.Fatalf("recém-entregue já parada: %+v %+v", m.Stalled, m.Interventions)
	}
	idle := map[string]bool{}
	for _, c := range m.Idle {
		idle[c.Name] = true
	}
	if idle["5º A"] || !idle["7º B"] {
		t.Fatalf("turmas sem atividade = %v (5º A tem atividade; 7º B não)", idle)
	}
	if len(m.Classes) == 0 {
		t.Fatal("sem turmas no painel")
	}

	f.clock.Advance(22 * 24 * time.Hour)
	m, err = f.s.ManagementOverview(ctx, coord)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Stalled) != 1 || m.Stalled[0].Count != 1 || m.Stalled[0].OldestDays < 7 || m.Stalled[0].ENEM {
		t.Fatalf("redação parada = %+v", m.Stalled)
	}
	if len(m.Interventions) != 1 || m.Interventions[0].StudentName != "Beto" || m.Interventions[0].Days < 21 {
		t.Fatalf("intervenção parada = %+v", m.Interventions)
	}
	f.clock.Advance(9 * 24 * time.Hour) // 31 dias desde a publicação
	m, _ = f.s.ManagementOverview(ctx, coord)
	idle = map[string]bool{}
	for _, c := range m.Idle {
		idle[c.Name] = true
	}
	if !idle["5º A"] {
		t.Fatalf("5º A deveria estar sem atividade depois de 30 dias: %v", idle)
	}

	// Corrigida e publicada: deixa de estar parada.
	f.drain(t)
	pending, _ := f.s.PendingReviews(ctx, prof)
	for _, p := range pending {
		if _, err := f.s.PublishResult(ctx, prof, p.Result.ID); err != nil {
			t.Fatal(err)
		}
	}
	m, _ = f.s.ManagementOverview(ctx, coord)
	if len(m.Stalled) != 0 {
		t.Fatalf("publicada continua parada: %+v", m.Stalled)
	}
	// O gráfico de níveis conta o aluno da correção publicada.
	for _, c := range m.Classes {
		if c.Name != "5º A" {
			continue
		}
		n := 0
		for _, v := range c.Levels {
			n += v
		}
		if c.Reading == nil || c.Readers != 0 {
			t.Fatalf("leitura do 5º A sem leituras = %v, %d", c.Reading, c.Readers)
		}
		if n != len(pending) || n == 0 || c.EnemCount != 0 {
			t.Fatalf("níveis do 5º A = %v (publicadas %d), enem = %d", c.Levels, len(pending), c.EnemCount)
		}
	}
}
