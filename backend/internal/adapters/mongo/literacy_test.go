package mongo_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// SPEC-023 Entrega B: rubricas DIDAX são vistas por todas as escolas; as da
// escola, só por ela; semear de novo não duplica; versão nova não apaga a antiga.
func TestLiteracyRubrics(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	defaults := literacy.DefaultRubrics(t0)
	if err := repo.SeedRubrics(ctx, defaults); err != nil {
		t.Fatal(err)
	}
	if err := repo.SeedRubrics(ctx, defaults); err != nil {
		t.Fatalf("semear de novo: %v", err)
	}
	all, err := repo.ListActiveRubrics(ctx, tenant, ports.RubricFilter{})
	if err != nil || len(all) != len(defaults) {
		t.Fatalf("lista = %d %v, quer %d", len(all), err, len(defaults))
	}
	if !all[0].Global() {
		t.Fatal("rubrica DIDAX tem de voltar com TenantID vazio")
	}

	own := *defaults[1]
	own.ID, own.RubricID, own.TenantID, own.Provisional = "rub_own_v1", "rub_own", tenant, false
	if err := repo.InsertRubric(ctx, &own); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.FindRubric(ctx, other, own.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("outra escola leu a rubrica da escola: %v", err)
	}
	v2 := own
	v2.ID, v2.Version, v2.Name = "rub_own_v2", 2, "Versão 2"
	if err := repo.InsertRubric(ctx, &v2); err != nil {
		t.Fatal(err)
	}
	if err := repo.RetireRubric(ctx, tenant, own.ID); err != nil {
		t.Fatal(err)
	}
	old, err := repo.FindRubricVersion(ctx, tenant, "rub_own", 1)
	if err != nil || old.Status != literacy.RubricRetired || old.Name == "Versão 2" {
		t.Fatalf("versão 1 = %+v %v", old, err)
	}
	if err := repo.RetireRubric(ctx, tenant, defaults[0].ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("escola aposentou rubrica DIDAX: %v", err)
	}
	f, err := repo.ListActiveRubrics(ctx, tenant, ports.RubricFilter{Grade: "EF8", Genre: literacy.GenreArtigoOpiniao})
	if err != nil || len(f) != 1 || f[0].RubricID != "rub_didax_ef_argumentativo" {
		t.Fatalf("filtro série+gênero = %v %v", f, err)
	}
}

// SPEC-023 Fase 1: atividade, produção, versões, fila e correção no Mongo,
// com o vigia de tenant ligado (o setup reprova violação).
func TestLiteracyFlowRepos(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	r := literacy.DefaultRubrics(t0)[1]
	p, _ := literacy.NewPrompt("wpr1", tenant, "usr_prof", literacy.PromptInput{Title: "Meu bairro", Grade: "EF5", Genre: literacy.GenreRelato, RubricID: r.RubricID}, literacy.OriginManual, t0)
	_ = p.Approve(r, t0)
	if err := repo.InsertPrompt(ctx, p); err != nil {
		t.Fatal(err)
	}
	a, err := literacy.NewActivity("lac1", tenant, "usr_prof", p, r, literacy.ActivityInput{ClassIDs: []string{"c1"}}, t0)
	if err != nil {
		t.Fatal(err)
	}
	_ = a.Publish(t0)
	if err := repo.InsertActivity(ctx, a); err != nil {
		t.Fatal(err)
	}
	got, err := repo.ListActivities(ctx, tenant, ports.ActivityFilter{AnyClassIDs: []string{"c1"}})
	if err != nil || len(got) != 1 || got[0].Prompt.Title != "Meu bairro" || got[0].RubricVersion != 1 {
		t.Fatalf("atividades = %+v %v", got, err)
	}

	sub := literacy.NewSubmission("wsb1", tenant, a.ID, "al1", "Ana", "c1", t0)
	if err := repo.InsertWritingSubmission(ctx, sub); err != nil {
		t.Fatal(err)
	}
	dup := literacy.NewSubmission("wsb2", tenant, a.ID, "al1", "Ana", "c1", t0)
	if err := repo.InsertWritingSubmission(ctx, dup); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("segunda produção do mesmo aluno = %v", err)
	}
	_ = sub.SaveDraft("Era uma vez um menino que morava perto do rio e gostava muito de pescar com o avô aos domingos de manhã cedo.", 0, t0)
	v, err := sub.Submit("wvr1", false, t0)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertWritingVersion(ctx, v); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpdateWritingSubmission(ctx, sub); err != nil {
		t.Fatal(err)
	}

	j := literacy.NewJob("ljb1", tenant, literacy.JobEvaluate, sub.ID, v.ID, literacy.JobKey(literacy.JobEvaluate, v.ID), "trc", t0)
	if _, created, err := repo.EnqueueLiteracyJob(ctx, j); err != nil || !created {
		t.Fatalf("enfileirar = %v %v", created, err)
	}
	again := literacy.NewJob("ljb2", tenant, literacy.JobEvaluate, sub.ID, v.ID, literacy.JobKey(literacy.JobEvaluate, v.ID), "trc", t0)
	if existing, created, err := repo.EnqueueLiteracyJob(ctx, again); err != nil || created || existing.ID != "ljb1" {
		t.Fatalf("enfileirar de novo = %v %v %v", existing, created, err)
	}
	claimed, err := repo.ClaimLiteracyJob(ctx, t0.Add(time.Second), literacy.JobLease)
	if err != nil || claimed == nil || claimed.Attempts != 1 || claimed.Status != literacy.JobProcessing {
		t.Fatalf("pegar = %+v %v", claimed, err)
	}
	if none, _ := repo.ClaimLiteracyJob(ctx, t0.Add(time.Minute), literacy.JobLease); none != nil {
		t.Fatal("dois workers pegaram a mesma tarefa")
	}
	if stale, _ := repo.ClaimLiteracyJob(ctx, t0.Add(literacy.JobLease+time.Minute), literacy.JobLease); stale == nil || stale.Attempts != 2 {
		t.Fatalf("lease vencido não voltou: %+v", stale)
	}

	ev, err := literacy.BuildEvaluation(r, v.Content, literacy.Evaluation{Criteria: func() []literacy.CriterionResult {
		var cs []literacy.CriterionResult
		for _, c := range r.Criteria {
			cs = append(cs, literacy.CriterionResult{Key: c.Key, LevelCode: literacy.LevelAdequado, Confidence: 0.9,
				Evidence: []literacy.Evidence{{Quote: "menino que morava", Comment: "ok"}}})
		}
		return cs
	}()})
	if err != nil {
		t.Fatal(err)
	}
	res, err := literacy.NewAssessment("lar1", sub, v, r, ev, literacy.ModelMetadata{Model: "m"}, t0)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertLiteracyResult(ctx, res); err != nil {
		t.Fatal(err)
	}
	back, err := repo.FindLiteracyResultByVersion(ctx, tenant, v.ID)
	if err != nil || back.Score != res.Score || len(back.AI.Criteria) != len(r.Criteria) || back.AI.Criteria[0].Evidence[0].Quote != "menino que morava" {
		t.Fatalf("correção = %+v %v", back, err)
	}
	if _, err := repo.FindLiteracyResult(ctx, other, res.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("outra escola leu a correção: %v", err)
	}
}

// Fase 4: intervenção grava, atualiza com histórico e filtra por aluno e turma,
// sem vazar entre escolas.
func TestLiteracyInterventionRepo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	rec := literacy.Recommendation{Competency: "coesao", Skill: "Usar conectivos", Activity: "Reescrever", Goal: "3 conectivos"}
	i, err := literacy.NewIntervention("lin1", tenant, []string{"al1", "al2"}, "c1", "usr_prof", "", rec, t0)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertLiteracyIntervention(ctx, i); err != nil {
		t.Fatal(err)
	}
	other, _ := literacy.NewIntervention("lin2", "sch_outra", []string{"al1"}, "c1", "usr_x", "", rec, t0)
	if err := repo.InsertLiteracyIntervention(ctx, other); err != nil {
		t.Fatal(err)
	}
	i.Baseline = map[string]literacy.Snapshot{"al1": {Rank: 0, Label: "Inicial", ActivityID: "lac0", At: t0}}
	_ = i.LinkActivity("lac9", "Carta", "usr_prof", false, t0)
	_ = i.ConcludeFor([]string{"al2"}, "usr_prof", t0)
	_ = i.SetStatus(literacy.InterventionOngoing, "começou", "usr_prof", t0.Add(time.Hour))
	if err := repo.UpdateLiteracyIntervention(ctx, i); err != nil {
		t.Fatal(err)
	}
	got, err := repo.FindLiteracyIntervention(ctx, tenant, "lin1")
	if err != nil || got.Status != literacy.InterventionOngoing || len(got.History) != 4 || got.Skill != "Usar conectivos" ||
		got.Baseline["al1"].Label != "Inicial" || len(got.ActivityIDs) != 1 || !got.IsConcluded("al2") {
		t.Fatalf("intervenção = %+v %v", got, err)
	}
	for _, f := range []ports.LiteracyInterventionFilter{{StudentID: "al1"}, {StudentID: "al2"}, {ClassID: "c1"}, {ActivityID: "lac9"}} {
		list, err := repo.ListLiteracyInterventions(ctx, tenant, f)
		if err != nil || len(list) != 1 {
			t.Fatalf("filtro %+v = %d %v", f, len(list), err)
		}
	}
	if _, err := repo.FindLiteracyIntervention(ctx, tenant, "lin2"); err == nil {
		t.Fatal("leu intervenção de outra escola")
	}
}

// D-17: rascunhos digitados e parados (sem salvar nem dar sinal) entram na
// lista; o que só foi aberto, o com sinal recente e o manuscrito não entram.
func TestLiteracyListIdleDrafts(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	old := t0.Add(-time.Hour)
	mk := func(id, student string, typed bool, input literacy.InputType, seen *time.Time) {
		s := literacy.NewSubmission(id, tenant, "lac_"+id, student, student, "c1", old)
		if typed {
			if err := s.SaveDraft("algum texto", 0, old); err != nil {
				t.Fatal(err)
			}
		}
		s.InputType, s.LastSeenAt = input, seen
		if err := repo.InsertWritingSubmission(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
	recent := t0.Add(-time.Minute)
	mk("idle", "al1", true, literacy.InputDigital, nil)
	mk("opened", "al2", false, literacy.InputDigital, nil)
	mk("seen", "al3", true, literacy.InputDigital, &recent)
	mk("paper", "al4", true, literacy.InputHandwritten, nil)
	list, err := repo.ListIdleDrafts(ctx, t0.Add(-10*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != "idle" {
		ids := []string{}
		for _, x := range list {
			ids = append(ids, x.ID)
		}
		t.Fatalf("parados = %v, quer [idle]", ids)
	}
}
