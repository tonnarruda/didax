package mongo_test

import (
	"context"
	"fmt"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
	"github.com/tonnarruda/didax/backend/internal/domain/investigation"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/privacy"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/domain/skilllink"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func releasedKit(t *testing.T) *investigation.Kit {
	t.Helper()
	k := &investigation.Kit{ID: "kit_1", TenantID: tenant, OwnerID: "usr_ana", OwnerName: "Prof. Ana", SkillCode: "EF06MA03", Subject: "Matemática", Grade: "6º ano",
		Prerequisites: []string{"EF05MA08"}, Status: investigation.KitDraft, CreatedAt: t0, UpdatedAt: t0}
	add := func(code string, d question.Difficulty) {
		for i := range 3 {
			q := investigation.Question{ID: fmt.Sprintf("%s-%s-%d", code, d, i), SkillCode: code, Difficulty: d, Prompt: "Quanto?", Choices: []string{"1", "2", "3"}, Answer: 1}
			if err := k.Add(q, t0); err != nil {
				t.Fatal(err)
			}
			if err := k.SetReviewed(q.ID, true, t0); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, d := range []question.Difficulty{question.DifficultyEasy, question.DifficultyMedium, question.DifficultyHard} {
		add("EF06MA03", d)
	}
	add("EF05MA08", question.DifficultyMedium)
	if err := k.Release(t0); err != nil {
		t.Fatal(err)
	}
	return k
}

func TestRadarRoundTrip(t *testing.T) {
	repo, ctx := setup(t), context.Background()
	k := releasedKit(t)
	if err := repo.SaveKit(ctx, k); err != nil {
		t.Fatal(err)
	}
	got, err := repo.FindKit(ctx, tenant, k.ID)
	if err != nil || !reflect.DeepEqual(got, k) {
		t.Fatalf("conjunto:\n %+v\nquer\n %+v (%v)", got, k, err)
	}
	if _, err := repo.FindKit(ctx, "sch_outra", k.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("outra escola leu o conjunto: %v", err)
	}
	if list, _ := repo.ListKits(ctx, tenant, "EF06MA03"); len(list) != 1 {
		t.Fatalf("lista = %d", len(list))
	}

	open := func(id, class, student string) *investigation.Investigation {
		x, err := investigation.New(id, k, class, student, "", "usr_ana", "Prof. Ana", nil, t0)
		if err != nil {
			t.Fatal(err)
		}
		return x
	}
	x := open("inv_1", "cls_7a", "s1")
	if err := repo.InsertInvestigation(ctx, x); err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertInvestigation(ctx, open("inv_2", "cls_7a", "s1")); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("duas abertas para o mesmo aluno e habilidade: %v", err)
	}
	if err := repo.InsertInvestigation(ctx, open("inv_3", "cls_7b", "s2")); err != nil {
		t.Fatal(err)
	}
	back, err := repo.FindInvestigation(ctx, tenant, "inv_1")
	if err != nil || !reflect.DeepEqual(back, x) {
		t.Fatalf("investigação:\n %+v\nquer\n %+v (%v)", back, x, err)
	}
	for name, c := range map[string]struct {
		f    ports.InvestigationFilter
		want int
	}{"todas": {ports.InvestigationFilter{}, 2}, "uma turma": {ports.InvestigationFilter{ClassIDs: []string{"cls_7b"}}, 1},
		"nenhuma turma": {ports.InvestigationFilter{ClassIDs: []string{}}, 0}, "aluno": {ports.InvestigationFilter{StudentID: "s1"}, 1},
		"encerradas": {ports.InvestigationFilter{Status: investigation.StatusDone}, 0}} {
		if list, err := repo.ListInvestigations(ctx, tenant, c.f); err != nil || len(list) != c.want {
			t.Errorf("%s = %d, quer %d (%v)", name, len(list), c.want, err)
		}
	}

	// Duas respostas ao mesmo tempo: só uma grava, a outra recebe conflito.
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := range errs {
		y, err := repo.FindInvestigation(ctx, tenant, "inv_1")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := y.Respond(y.Next().ID, i, t0); err != nil {
			t.Fatal(err)
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = repo.UpdateInvestigation(ctx, y)
		}()
	}
	wg.Wait()
	if (errs[0] == nil) == (errs[1] == nil) {
		t.Fatalf("gravações simultâneas = %v", errs)
	}
	if y, _ := repo.FindInvestigation(ctx, tenant, "inv_1"); len(y.Answers) != 1 || y.Version != 2 {
		t.Fatalf("depois = %d respostas, versão %d", len(y.Answers), y.Version)
	}

	sug := &intervention.Suggestion{ID: "sug_1", TenantID: tenant, ClassID: "cls_7a", Subject: "Matemática", SkillCodes: []string{"EF06MA03"},
		Plan: intervention.Plan{Objective: "o", Strategies: []string{"a"}, Activities: []string{"b"}, SuccessCriteria: "c"}, Model: "m", Prompt: "p",
		RequestedBy: "usr_ana", CreatedAt: t0, Decision: intervention.DecisionPending}
	if err := repo.SaveSuggestion(ctx, sug); err != nil {
		t.Fatal(err)
	}
	if s, err := repo.FindSuggestion(ctx, tenant, "sug_1"); err != nil || !reflect.DeepEqual(s, sug) {
		t.Fatalf("sugestão = %+v, %v", s, err)
	}

	l, _ := skilllink.New("EF06MA03", "EF05MA08", skilllink.TypePrerequisite, "Usa a divisão.", skilllink.OriginSeed, t0)
	if n, err := repo.AddSkillLinks(ctx, []*skilllink.Link{l}); n != 1 || err != nil {
		t.Fatalf("carga = %d, %v", n, err)
	}
	if err := l.Review(skilllink.StatusApproved, l.Type, l.Justification, "rev", t0); err != nil {
		t.Fatal(err)
	}
	if err := repo.SaveSkillLink(ctx, l); err != nil {
		t.Fatal(err)
	}
	again, _ := skilllink.New("EF06MA03", "EF05MA08", skilllink.TypePrerequisite, "Outra.", skilllink.OriginAI, t0)
	if n, err := repo.AddSkillLinks(ctx, []*skilllink.Link{again}); n != 0 || err != nil {
		t.Fatalf("segunda carga = %d, %v", n, err)
	}
	if list, err := repo.ListSkillLinks(ctx, skilllink.StatusApproved); err != nil || len(list) != 1 || !reflect.DeepEqual(list[0], l) {
		t.Fatalf("aprovadas = %+v, %v", list, err)
	}
}

// Anonimizar encerra a investigação aberta e guarda a concluída sob o código.
func TestAnonymizeInvestigations(t *testing.T) {
	repo, ctx := setup(t), context.Background()
	seedPrivacyStudent(t, repo)
	k := releasedKit(t)
	at := t0.Add(time.Hour)
	for i, student := range []string{"usr_ana_aluna", "stu_bia"} {
		x, err := investigation.New(fmt.Sprintf("inv_%d", i), k, "cls_7a", student, "", "usr_ana", "Prof.", nil, at)
		if err != nil {
			t.Fatal(err)
		}
		if err := repo.InsertInvestigation(ctx, x); err != nil {
			t.Fatal(err)
		}
	}
	f, err := repo.StudentFootprint(ctx, tenant, "usr_ana_aluna")
	if err != nil || len(f.Investigations) != 1 {
		t.Fatalf("pegada = %+v, %v", f, err)
	}
	rep, err := repo.AnonymizeStudent(ctx, tenant, "usr_ana_aluna", "Ana Souza", privacy.Alias(tenant, "usr_ana_aluna"))
	if err != nil || rep.Investigations != 1 {
		t.Fatalf("relatório = %+v, %v", rep, err)
	}
	for id, want := range map[string]investigation.Status{"inv_0": investigation.StatusDone, "inv_1": investigation.StatusOpen} {
		x, err := repo.FindInvestigation(ctx, tenant, id)
		if err != nil || x.Status != want {
			t.Fatalf("%s = %+v, %v", id, x, err)
		}
		if want == investigation.StatusDone && x.Conclusion != diagnosis.ConclusionInconclusive {
			t.Fatalf("conclusão sem respostas = %s", x.Conclusion)
		}
	}
}
