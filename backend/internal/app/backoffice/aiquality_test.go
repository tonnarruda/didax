package backoffice_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func item(prompt string) assessment.AssessmentItem {
	return assessment.AssessmentItem{Prompt: prompt, Type: question.TypeOpen, Points: 1, Difficulty: question.DifficultyEasy}
}

// F2-10: aprovação, edição antes de publicar e uso efetivo por
// funcionalidade, com falha e custo do registro de chamadas.
//
// Provas geradas (5): p1 publicada sem editar e com 2 envios; p2 publicada
// com 1 das 4 questões reescrita, sem envio; p3 rascunho; p4 na lixeira;
// p5 gerada antes da F2-10 (sem acompanhamento), publicada, com envio.
// Recuperação (1): publicada com 1 questão tirada de 2, com envio.
// Material (2): m1 publicado com 1 slide de 2 mudado; m2 rascunho.
// Prova manual e prova gerada há 40 dias ficam fora.
func TestAIQuality(t *testing.T) {
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	clock := &sys.FixedClock{T: now}
	repo := memrepo.New()
	ctx := context.Background()
	day := now.Add(-24 * time.Hour)
	mk := func(id string, origin assessment.Origin, at time.Time, rec bool, items ...assessment.AssessmentItem) *assessment.Assessment {
		in := assessment.Input{Title: id, Subject: "Ciências", Grade: "7º ano", Items: items, Kind: assessment.KindExam}
		if rec {
			in.Recovery = &diagnosis.Snapshot{ClassID: "c"}
		}
		a, err := assessment.New(id, "sch_a", "u", in, origin, at)
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
	save := func(a *assessment.Assessment) {
		if err := repo.InsertAssessment(ctx, a); err != nil {
			t.Fatal(err)
		}
	}
	pub := func(a *assessment.Assessment) {
		if err := a.Publish(now); err != nil {
			t.Fatal(err)
		}
	}
	four := []assessment.AssessmentItem{item("a"), item("b"), item("c"), item("d")}
	p1 := mk("p1", assessment.OriginAI, day, false, four...)
	pub(p1)
	p2 := mk("p2", assessment.OriginAI, day, false, four...)
	p2.Items = append([]assessment.AssessmentItem{item("a reescrita")}, p2.Items[1:]...)
	pub(p2)
	p3 := mk("p3", assessment.OriginAI, day, false, four...)
	p4 := mk("p4", assessment.OriginAI, day, false, four...)
	p4.Status = assessment.StatusTrashed
	p5 := mk("p5", assessment.OriginAI, day, false, four...)
	p5.AITrack = nil // gerada antes da F2-10
	pub(p5)
	r1 := mk("r1", assessment.OriginAI, day, true, item("x"), item("y"))
	r1.Items = r1.Items[:1]
	pub(r1)
	manual := mk("manual", assessment.OriginManual, day, false, item("m"))
	pub(manual)
	old := mk("old", assessment.OriginAI, now.Add(-40*24*time.Hour), false, item("o"))
	for _, a := range []*assessment.Assessment{p1, p2, p3, p4, p5, r1, manual, old} {
		save(a)
	}
	// p3 (rascunho) tem um envio: não conta como uso.
	for i, asm := range []string{"p1", "p1", "p5", "r1", "manual", "p3"} {
		if err := repo.InsertSubmission(ctx, &correction.Submission{ID: fmt.Sprintf("s%d", i), TenantID: "sch_a", AssessmentID: asm,
			StudentID: fmt.Sprintf("st%d", i), Status: correction.StatusPending, CreatedAt: now, UpdatedAt: now}); err != nil {
			t.Fatal(err)
		}
	}
	slides := []material.Slide{{Title: "s1"}, {Title: "s2"}}
	m1, err := material.New("m1", "sch_a", "u", material.Input{Title: "m1", Type: material.TypeSlides, Subject: "Ciências", Grade: "7º ano", Slides: slides}, material.OriginAI, day)
	if err != nil {
		t.Fatal(err)
	}
	// Editado como a tela edita (Update normaliza os slides).
	edited := []material.Slide{{Title: "s1"}, {Title: "s2 corrigido"}}
	if err := m1.Update(material.Patch{Slides: &edited}, now); err != nil {
		t.Fatal(err)
	}
	if err := m1.Publish(now); err != nil {
		t.Fatal(err)
	}
	m2, _ := material.New("m2", "sch_a", "u", material.Input{Title: "m2", Type: material.TypeSlides, Subject: "Ciências", Grade: "7º ano", Slides: slides}, material.OriginAI, day)
	for _, m := range []*material.Material{m1, m2} {
		if err := repo.InsertMaterial(ctx, m); err != nil {
			t.Fatal(err)
		}
	}
	// Chamadas: prova 10 (1 falha, 2000 µUS$), recuperação 2 (0 falha, 600 µUS$).
	for i := range 10 {
		_ = repo.RecordAICall(ctx, ports.AICall{TenantID: "sch_a", Feature: usage.FeatureAssessment, Model: "m", OK: i != 0, At: day, CostMicroUSD: 200, Priced: true})
	}
	for range 2 {
		_ = repo.RecordAICall(ctx, ports.AICall{TenantID: "sch_a", Feature: usage.FeatureRecovery, Model: "m", OK: true, At: day, CostMicroUSD: 300, Priced: true})
	}

	svc := backoffice.New(backoffice.Deps{Clock: clock, Usage: repo, AIContent: repo})
	got, err := svc.AIQuality(ctx, 30)
	if err != nil {
		t.Fatal(err)
	}
	row := map[usage.Feature]backoffice.AIQualityRow{}
	for _, r := range got.Rows {
		row[r.Feature] = r
	}
	f := func(p *float64) string {
		if p == nil {
			return "—"
		}
		return fmt.Sprintf("%.2f", *p)
	}
	line := func(r backoffice.AIQualityRow) string {
		cost := "—"
		if r.AvgCostMicroUSD != nil {
			cost = fmt.Sprint(*r.AvgCostMicroUSD)
		}
		return fmt.Sprintf("ger %d pub %d pend %d desc %d apr %s | ed %d/%d %s parte %s semreg %d | uso %d %s | cham %d falha %s custo %s",
			r.Generated, r.Published, r.Pending, r.Discarded, f(r.Approval), r.Edited, r.Tracked, f(r.EditRate), f(r.ChangedShare),
			r.Untracked, r.Used, f(r.UseRate), r.Calls, f(r.FailureRate), cost)
	}
	want := map[usage.Feature]string{
		// Aprovação 3/5; edição 1 de 2 acompanhadas (1 de 8 questões); uso 2/5.
		usage.FeatureAssessment: "ger 5 pub 3 pend 1 desc 1 apr 0.60 | ed 1/2 0.50 parte 0.12 semreg 1 | uso 2 0.40 | cham 10 falha 0.10 custo 200",
		// Tirar 1 de 2 questões: 1 mudança sobre 2 (o maior entre gerado e publicado).
		usage.FeatureRecovery: "ger 1 pub 1 pend 0 desc 0 apr 1.00 | ed 1/1 1.00 parte 0.50 semreg 0 | uso 1 1.00 | cham 2 falha 0.00 custo 300",
		usage.FeatureMaterial: "ger 2 pub 1 pend 1 desc 0 apr 0.50 | ed 1/1 1.00 parte 0.50 semreg 0 | uso 0 — | cham 0 falha — custo —",
	}
	for feat, w := range want {
		if g := line(row[feat]); g != w {
			t.Errorf("%s:\n %s\nquer\n %s", feat, g, w)
		}
	}
	if g := line(got.Total); g != "ger 8 pub 5 pend 2 desc 1 apr 0.62 | ed 3/4 0.75 parte 0.25 semreg 1 | uso 3 0.50 | cham 12 falha 0.08 custo 216" {
		t.Errorf("total = %s", g)
	}
	if _, err := svc.AIQuality(ctx, 15); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("período fora da lista: %v", err)
	}
}
