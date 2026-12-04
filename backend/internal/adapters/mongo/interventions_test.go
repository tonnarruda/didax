package mongo_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// F2-08: a intervenção volta do banco inteira (foto inclusa), e a lista
// respeita escola, turmas e situação.
func TestInterventionRoundTripAndList(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	snap := &diagnosis.Snapshot{ClassID: "cls_7a", Subject: "Ciências", Period: "2026", SkillCodes: []string{"EF07CI02"},
		Students: []diagnosis.SnapshotStudent{
			{StudentID: "s1", SkillCode: "EF07CI02", Status: diagnosis.StatusDifficulty, Confidence: diagnosis.ConfidenceHigh, Percent: 25, Questions: 6, Assessments: 3},
			{StudentID: "s2", SkillCode: "EF07CI02", Status: diagnosis.StatusHypothesis, Confidence: diagnosis.ConfidenceMedium, Percent: 62.5, Questions: 4, Assessments: 2},
		},
		Criteria: diagnosis.DefaultCriteria(), DiagnosedAt: t0}
	mk := func(id, class string, students ...string) *intervention.Intervention {
		s := snap.Clone()
		s.ClassID = class
		it, err := intervention.New(id, tenant, s, students, "", "Reforço às terças", "usr_ana", "Prof. Ana", "usr_ana", t0)
		if err != nil {
			t.Fatal(err)
		}
		return it
	}
	a := mk("itv_a", "cls_7a", "s1", "s2")
	_ = a.AddActivity("asm_1", t0)
	for _, it := range []*intervention.Intervention{a, mk("itv_b", "cls_7b", "s1")} {
		if err := repo.InsertIntervention(ctx, it); err != nil {
			t.Fatal(err)
		}
	}
	got, err := repo.FindInterventionByID(ctx, tenant, "itv_a")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, a) {
		t.Fatalf("ida e volta:\n %+v\nquer\n %+v", got, a)
	}
	if err := got.SetStatus(intervention.StatusDone, t0); err != nil {
		t.Fatal(err)
	}
	final := &diagnosis.Snapshot{ClassID: "cls_7a", Subject: "Ciências", SkillCodes: []string{"EF07CI02"}, Criteria: diagnosis.DefaultCriteria(), DiagnosedAt: t0,
		Students: []diagnosis.SnapshotStudent{{StudentID: "s1", SkillCode: "EF07CI02", Status: diagnosis.StatusAdequate, Percent: 80, Questions: 4, Assessments: 2}}}
	got.Freeze(final)
	if err := repo.UpdateIntervention(ctx, got); err != nil {
		t.Fatal(err)
	}
	again, _ := repo.FindInterventionByID(ctx, tenant, "itv_a")
	if again.Status != intervention.StatusDone || again.ClosedAt == nil || !again.ClosedAt.Equal(t0) || !reflect.DeepEqual(again.Baseline, snap) ||
		!reflect.DeepEqual(again.Final, final) {
		t.Fatalf("depois de concluir = %+v", again)
	}
	count := func(f ports.InterventionFilter) int {
		l, err := repo.ListInterventions(ctx, tenant, f)
		if err != nil {
			t.Fatal(err)
		}
		return len(l)
	}
	if count(ports.InterventionFilter{}) != 2 || count(ports.InterventionFilter{ClassIDs: []string{"cls_7b"}}) != 1 ||
		count(ports.InterventionFilter{ClassIDs: []string{}}) != 0 || count(ports.InterventionFilter{Status: intervention.StatusActive}) != 1 {
		t.Fatal("filtros da lista")
	}
	if l, _ := repo.ListInterventions(ctx, "sch_outra", ports.InterventionFilter{}); len(l) != 0 {
		t.Fatal("outra escola viu intervenções")
	}
	if _, err := repo.FindInterventionByID(ctx, "sch_outra", "itv_a"); err == nil {
		t.Fatal("outra escola abriu a intervenção")
	}
}
