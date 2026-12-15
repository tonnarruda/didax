package app

import (
	"context"
	"reflect"
	"strings"
	"testing"

	identityapi "github.com/tonnarruda/didax/backend/services/identity/api"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/domain"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/llm"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/prompts"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
)

// seedPlan gera um plano de aula do professor (custa 6) com observações e tarefa.
func (a *aiEnv) seedPlan(t *testing.T) domain.Plan {
	t.Helper()
	a.gen.generate = func(context.Context, domain.Kind, llm.Progress) (domain.Generated, error) {
		g := lessonOut()
		g.Content.Notes, g.Content.Homework, g.Content.Syllabus = "Anotação do professor", "Lista 3", "Frações equivalentes"
		return g, nil
	}
	res, err := a.svc.Generate(context.Background(), a.rc, GenerateInput{Briefing: lessonBriefing()})
	if err != nil {
		t.Fatal(err)
	}
	a.calls.reset()
	return res.Plan
}

func (a *aiEnv) seedAnnual(t *testing.T) domain.Plan {
	t.Helper()
	a.gen.generate = func(context.Context, domain.Kind, llm.Progress) (domain.Generated, error) { return annualOut(2), nil }
	b := domain.Briefing{ClassGroupID: classID, SubjectID: mathID, Kind: domain.KindAnnual, PeriodKind: domain.PeriodSemester}
	res, err := a.svc.Generate(context.Background(), a.rc, GenerateInput{Briefing: b})
	if err != nil {
		t.Fatal(err)
	}
	a.calls.reset()
	return res.Plan
}

// revised devolve o plano inteiro com as etapas reescritas e o resto mexido
// (objetivos e observações), para provar que só a seção pedida entra.
func revised(p domain.Plan) func(prompts.Message) (domain.Transformed, error) {
	return func(prompts.Message) (domain.Transformed, error) {
		c := p.Content
		c.Objectives = []string{"objetivo trocado pela IA"}
		c.Notes = "observação trocada pela IA"
		c.Stages = []domain.Stage{{Name: "Abertura simples", DurationMinutes: 20, Description: "Pizza."}, {Name: "Prática simples", DurationMinutes: 30, Description: "Dupla."}}
		return domain.Transformed{Content: c, Summary: "Etapas simplificadas."}, nil
	}
}

func emptiedStages(p domain.Plan) func(prompts.Message) (domain.Transformed, error) {
	return func(prompts.Message) (domain.Transformed, error) {
		c := p.Content
		c.Stages = nil
		return domain.Transformed{Content: c}, nil
	}
}

// AC-73: só a seção pedida muda, os campos do professor ficam, versão + 1, custo 1.
func TestIntegrationTransform(t *testing.T) {
	a := newAIEnv(t, 600)
	ctx := context.Background()
	p := a.seedPlan(t)
	_, err := a.svc.Transform(ctx, a.rc, TransformInput{PlanID: p.ID, Action: domain.AISimplify, Section: domain.SectionStages, ExpectedVersion: 2})
	kindOf(t, err, errs.Conflict)
	if a.calls.snapshot()["model"] != 0 {
		t.Fatal("versão velha chamou a IA")
	}
	a.gen.transforms = 0
	a.gen.transform = []func(prompts.Message) (domain.Transformed, error){revised(p)}
	res, err := a.svc.Transform(ctx, a.rc, TransformInput{PlanID: p.ID, Action: domain.AISimplify, Section: domain.SectionStages,
		Instruction: "  mais curto  ", ExpectedVersion: 1})
	if err != nil {
		t.Fatal(err)
	}
	got := res.Plan
	if got.Version != 2 || got.Content.Stages[0].Name != "Abertura simples" || !reflect.DeepEqual(got.Content.Objectives, p.Content.Objectives) ||
		got.Content.Notes != "Anotação do professor" || res.Summary != "Etapas simplificadas." || res.CreditsUsed != 1 || res.Available != 593 {
		t.Fatalf("res = %+v", res)
	}
	saved, _ := a.repo.PlanByID(ctx, a.school, p.ID)
	if saved.Version != 2 || saved.Content.Stages[1].Name != "Prática simples" {
		t.Fatalf("gravado = %+v", saved)
	}
	d := a.debits(t)
	if len(d) != 2 || d[0].Action != domain.ActionTransform || d[0].LessonPlanID != p.ID || d[0].Credits != 1 {
		t.Fatalf("débitos = %+v", d)
	}
	if m := msgText(a.gen.last()); !strings.Contains(m, "mais curto") || !strings.Contains(m, p.Title) {
		t.Fatal("instrução ou título fora do prompt")
	}
	want := map[string]int{"db.plans.read": 1, "school.access": 1, "billing.canConsume": 1, "curriculum.subjects": 1,
		"curriculum.grades": 1, "curriculum.skills": 1, "model": 1, "db.calls.insert": 1, "db.wallet.read": 2,
		"db.wallet.save": 2, "db.plans.update": 1, "db.ledger.insert": 1}
	a.calls.reset()
	a.gen.transforms = 0
	a.gen.transform = []func(prompts.Message) (domain.Transformed, error){revised(saved)}
	if _, err := a.svc.Transform(ctx, a.rc, TransformInput{PlanID: p.ID, Action: domain.AISimplify, Section: domain.SectionStages, ExpectedVersion: 2}); err != nil {
		t.Fatal(err)
	}
	if got := a.calls.snapshot(); !reflect.DeepEqual(got, want) {
		t.Fatalf("NF-13: %v", got)
	}
}

// AC-74 e BR-52: até 3 tentativas com um débito só; as 3 recusadas → 502 sem débito.
func TestIntegrationTransformAttempts(t *testing.T) {
	a := newAIEnv(t, 600)
	ctx := context.Background()
	p := a.seedPlan(t)
	in := TransformInput{PlanID: p.ID, Action: domain.AISimplify, Section: domain.SectionStages, ExpectedVersion: 1}
	a.gen.transforms = 0
	a.gen.transform = []func(prompts.Message) (domain.Transformed, error){emptiedStages(p)}
	_, err := a.svc.Transform(ctx, a.rc, in)
	kindOf(t, err, errs.BadGateway)
	if n := a.calls.snapshot()["model"]; n != domain.MaxTransformAttempts {
		t.Fatalf("tentativas = %d", n)
	}
	a.noChargeSince(t, 594, 1)
	if calls := a.aiCalls(t); len(calls) != 1+domain.MaxTransformAttempts {
		t.Fatalf("ai_calls = %d", len(calls))
	}
	// recusada na 1ª, aceita na 2ª: um débito só
	a.calls.reset()
	a.gen.transforms = 0
	a.gen.transform = []func(prompts.Message) (domain.Transformed, error){emptiedStages(p), revised(p)}
	res, err := a.svc.Transform(ctx, a.rc, in)
	if err != nil || res.CreditsUsed != 1 || a.calls.snapshot()["model"] != 2 || len(a.debits(t)) != 2 {
		t.Fatalf("res = %+v, err = %v, chamadas = %v", res, err, a.calls.snapshot())
	}
}

// noChargeSince confere a carteira sem reservas e o número de débitos.
func (a *aiEnv) noChargeSince(t *testing.T, remaining, debits int) {
	t.Helper()
	w := a.wallet(t, a.school)
	if w.MonthlyRemaining != remaining || len(w.Reservations) != 0 || len(a.debits(t)) != debits {
		t.Fatalf("carteira = %+v, débitos = %d", w, len(a.debits(t)))
	}
}

func TestIntegrationTransformRefusals(t *testing.T) {
	a := newAIEnv(t, 600)
	ctx := context.Background()
	p := a.seedPlan(t)
	other := a.rc
	other.UserID = otherID
	coord := reqctx.RequestContext{UserID: newID(), ActiveSchoolID: a.school, Role: reqctx.RoleCoordinator}
	cases := []struct {
		name string
		rc   reqctx.RequestContext
		in   TransformInput
		kind errs.Kind
	}{
		{"ação desconhecida", a.rc, TransformInput{PlanID: p.ID, Action: "translate", ExpectedVersion: 1}, errs.Invalid},
		{"seção desconhecida", a.rc, TransformInput{PlanID: p.ID, Action: domain.AIRewrite, Section: "title", ExpectedVersion: 1}, errs.Invalid},
		{"plano de outro professor", other, TransformInput{PlanID: p.ID, Action: domain.AIRewrite, ExpectedVersion: 1}, errs.NotFound},
		{"coordenador não é o autor", coord, TransformInput{PlanID: p.ID, Action: domain.AIRewrite, ExpectedVersion: 1}, errs.Forbidden},
		{"plano inexistente", a.rc, TransformInput{PlanID: newID(), Action: domain.AIRewrite, ExpectedVersion: 1}, errs.NotFound},
	}
	a.svc.School.(*fakeSchool).access[classID+"|"+mathID+"|"+coord.UserID] = a.svc.School.(*fakeSchool).access[classID+"|"+mathID+"|"+teacherID]
	for _, c := range cases {
		_, err := a.svc.Transform(ctx, c.rc, c.in)
		if !errs.Is(err, c.kind) {
			t.Fatalf("%s: %v", c.name, err)
		}
	}
	_, err := a.svc.Transform(ctx, coord, TransformInput{PlanID: p.ID, Action: domain.AIRewrite, ExpectedVersion: 1})
	if err == nil || !strings.Contains(err.Error(), domain.MsgOnlyAuthor) {
		t.Fatalf("coordenador: %v", err)
	}
	if a.calls.snapshot()["model"] != 0 {
		t.Fatal("recusa chamou a IA")
	}
	a.svc.Generator = nil
	_, err = a.svc.Transform(ctx, a.rc, TransformInput{PlanID: p.ID, Action: domain.AIRewrite, ExpectedVersion: 1})
	kindOf(t, err, errs.Unavailable)
	a.svc.Generator = a.gen
	a.noChargeSince(t, 594, 1)
	for i := 0; i < UserLimit; i++ {
		_ = a.svc.Limits.Allow(teacherID, a.school, a.clock.Now())
	}
	_, err = a.svc.Transform(ctx, a.rc, TransformInput{PlanID: p.ID, Action: domain.AIRewrite, ExpectedVersion: 1})
	kindOf(t, err, errs.RateLimited)
	_, err = a.svc.Adapt(ctx, a.rc, p.ID, domain.AIAdaptASD)
	kindOf(t, err, errs.RateLimited)
	a.svc.Limits = NewRateLimiter()
	a.bill.blocked = true
	_, err = a.svc.Transform(ctx, a.rc, TransformInput{PlanID: p.ID, Action: domain.AIRewrite, ExpectedVersion: 1})
	kindOf(t, err, errs.PaymentRequired)
	a.bill.blocked = false
	// IA fora do ar: uma tentativa só, reserva devolvida
	a.gen.transforms = 0
	a.gen.transform = []func(prompts.Message) (domain.Transformed, error){func(prompts.Message) (domain.Transformed, error) {
		return domain.Transformed{}, errs.New(errs.Unavailable, domain.MsgUnavailable)
	}}
	_, err = a.svc.Transform(ctx, a.rc, TransformInput{PlanID: p.ID, Action: domain.AIRewrite, ExpectedVersion: 1})
	kindOf(t, err, errs.Unavailable)
	if a.calls.snapshot()["model"] != 1 {
		t.Fatalf("tentou de novo com a IA fora: %v", a.calls.snapshot())
	}
	a.noChargeSince(t, 594, 1)
}

// FR-76 durante a ação: alguém editou o plano no meio → 409 e a reserva volta.
func TestIntegrationTransformConcurrentEdit(t *testing.T) {
	a := newAIEnv(t, 600)
	ctx := context.Background()
	p := a.seedPlan(t)
	title := "editado em outra aba"
	a.gen.transforms = 0
	a.gen.transform = []func(prompts.Message) (domain.Transformed, error){func(m prompts.Message) (domain.Transformed, error) {
		if _, err := a.svc.UpdatePlan(ctx, a.rc, p.ID, domain.Edit{Title: &title}, 1); err != nil {
			t.Fatal(err)
		}
		return revised(p)(m)
	}}
	_, err := a.svc.Transform(ctx, a.rc, TransformInput{PlanID: p.ID, Action: domain.AISimplify, Section: domain.SectionStages, ExpectedVersion: 1})
	kindOf(t, err, errs.Conflict)
	a.noChargeSince(t, 594, 1)
	if saved, _ := a.repo.PlanByID(ctx, a.school, p.ID); saved.Title != title || saved.Version != 2 {
		t.Fatalf("gravado = %+v", saved)
	}
}

// FR-72: anual só com reescrita, seção forçada a all.
func TestIntegrationTransformAnnual(t *testing.T) {
	a := newAIEnv(t, 600)
	ctx := context.Background()
	p := a.seedAnnual(t)
	_, err := a.svc.Transform(ctx, a.rc, TransformInput{PlanID: p.ID, Action: domain.AIInsertDynamic, ExpectedVersion: 1})
	kindOf(t, err, errs.Invalid)
	a.gen.transforms = 0
	a.gen.transform = []func(prompts.Message) (domain.Transformed, error){func(prompts.Message) (domain.Transformed, error) {
		an := *p.Annual
		an.Periods = append([]domain.AnnualPeriod(nil), an.Periods...)
		an.Periods[0].Units = []domain.AnnualUnit{{Title: "Unidade simples", Skills: []domain.BNCCRef{{Code: "EF06MA09"}}}}
		return domain.Transformed{Content: p.Content, Annual: &an, Summary: "ok"}, nil
	}}
	res, err := a.svc.Transform(ctx, a.rc, TransformInput{PlanID: p.ID, Action: domain.AISimplify, Section: domain.SectionStages, ExpectedVersion: 1})
	if err != nil {
		t.Fatal(err)
	}
	if res.Plan.Annual == nil || res.Plan.Annual.Periods[0].Units[0].Title != "Unidade simples" || res.Plan.Version != 2 {
		t.Fatalf("anual = %+v", res.Plan.Annual)
	}
	if m := a.gen.last(); m.Task.Name != prompts.TransformAnnual.Name {
		t.Fatalf("prompt = %s", m.Task.Name)
	}
}

// AC-75: a adaptação TEA cria um plano novo; a 2ª vez devolve o mesmo, sem cobrar.
func TestIntegrationAdapt(t *testing.T) {
	a := newAIEnv(t, 600)
	ctx := context.Background()
	p := a.seedPlan(t)
	a.gen.transforms = 0
	a.gen.transform = []func(prompts.Message) (domain.Transformed, error){revised(p)}
	res, err := a.svc.Adapt(ctx, a.rc, p.ID, domain.AIAdaptASD)
	if err != nil {
		t.Fatal(err)
	}
	ad := res.Plan
	if res.Replayed || ad.ID == p.ID || ad.Title != "Frações no cotidiano (TEA)" || ad.Origin != domain.OriginAdaptation ||
		ad.SourcePlanID != p.ID || ad.Adaptation != string(domain.AIAdaptASD) || ad.AuthorUserID != teacherID || ad.Version != 1 ||
		ad.Content.Notes != "observação trocada pela IA" || res.CreditsUsed != 1 || res.Available != 593 {
		t.Fatalf("adaptação = %+v", res)
	}
	d := a.debits(t)
	if len(d) != 2 || d[0].Action != domain.ActionAdapt || d[0].LessonPlanID != ad.ID {
		t.Fatalf("débitos = %+v", d)
	}
	if orig, _ := a.repo.PlanByID(ctx, a.school, p.ID); orig.Version != 1 || orig.Content.Notes != "Anotação do professor" {
		t.Fatal("o original mudou")
	}
	a.calls.reset()
	again, err := a.svc.Adapt(ctx, a.rc, p.ID, domain.AIAdaptASD)
	if err != nil || !again.Replayed || again.Plan.ID != ad.ID || again.CreditsUsed != 0 || again.Available != 593 {
		t.Fatalf("2ª vez = %+v %v", again, err)
	}
	if got := a.calls.snapshot(); got["model"] != 0 || got["billing.canConsume"] != 0 {
		t.Fatalf("2ª vez foi além: %v", got)
	}
	p2 := a.seedPlan(t)
	a.gen.transforms = 0
	a.gen.transform = []func(prompts.Message) (domain.Transformed, error){revised(p2)}
	if _, err := a.svc.Adapt(ctx, a.rc, p2.ID, domain.AIAdaptASD); err != nil {
		t.Fatal(err)
	}
	page, err := a.svc.Adaptations(ctx, a.rc, p.ID)
	if err != nil || len(page.Items) != 1 || page.Items[0].ID != ad.ID {
		t.Fatalf("adaptações = %+v %v", page, err)
	}
	_, err = a.svc.Adapt(ctx, a.rc, ad.ID, domain.AIAdaptADHD)
	kindOf(t, err, errs.Invalid) // adaptação não se adapta
	_, err = a.svc.Adapt(ctx, a.rc, p.ID, domain.AIRewrite)
	kindOf(t, err, errs.Invalid)
	an := a.seedAnnual(t)
	_, err = a.svc.Adapt(ctx, a.rc, an.ID, domain.AIAdaptASD)
	kindOf(t, err, errs.Invalid)
	other := a.rc
	other.UserID = otherID
	_, err = a.svc.Adapt(ctx, other, p.ID, domain.AIAdaptASD)
	kindOf(t, err, errs.NotFound)
	_, err = a.svc.Adaptations(ctx, other, p.ID)
	kindOf(t, err, errs.NotFound)
}

// Falha na adaptação devolve a reserva e não cria plano; corrida pela mesma
// adaptação devolve a que gravou primeiro.
func TestIntegrationAdaptFailureAndRace(t *testing.T) {
	a := newAIEnv(t, 600)
	ctx := context.Background()
	p := a.seedPlan(t)
	a.gen.transforms = 0
	a.gen.transform = []func(prompts.Message) (domain.Transformed, error){emptiedStages(p)}
	_, err := a.svc.Adapt(ctx, a.rc, p.ID, domain.AIAdaptADHD)
	kindOf(t, err, errs.BadGateway)
	a.noChargeSince(t, 594, 1)
	var winner domain.Plan
	a.gen.transforms = 0
	a.gen.transform = []func(prompts.Message) (domain.Transformed, error){func(m prompts.Message) (domain.Transformed, error) {
		w := p
		w.ID, w.Origin, w.SourcePlanID, w.Adaptation, w.Title, w.IdempotencyKey = newID(), domain.OriginAdaptation, p.ID, string(domain.AIAdaptADHD), "vencedora", ""
		var err error
		if winner, err = a.repo.InsertPlan(ctx, w); err != nil {
			t.Fatal(err)
		}
		return revised(p)(m)
	}}
	res, err := a.svc.Adapt(ctx, a.rc, p.ID, domain.AIAdaptADHD)
	if err != nil || !res.Replayed || res.Plan.ID != winner.ID {
		t.Fatalf("res = %+v %v", res, err)
	}
	a.noChargeSince(t, 594, 1)
}

// FR-74: plano à mão, sem IA, sem crédito e sem billing.
func TestIntegrationCreateManual(t *testing.T) {
	a := newAIEnv(t, 600)
	ctx := context.Background()
	a.bill.blocked = true // assinatura bloqueada não impede o plano à mão
	p, err := a.svc.CreateManual(ctx, a.rc, ManualPlanInput{ClassGroupID: classID, SubjectID: mathID})
	if err != nil {
		t.Fatal(err)
	}
	if p.Origin != domain.OriginManual || p.Title != domain.DefaultManualTitle || p.DurationMinutes != 50 || p.Kind != domain.KindLesson ||
		p.Version != 1 || p.GradeLevelID != gradeID || p.AcademicYearID != yearID {
		t.Fatalf("plano = %+v", p)
	}
	an, err := a.svc.CreateManual(ctx, a.rc, ManualPlanInput{ClassGroupID: classID, SubjectID: mathID,
		ManualInput: domain.ManualInput{Kind: domain.KindAnnual, Title: "  Ano  ", DurationMinutes: 40,
			Content: domain.Content{Skills: []domain.BNCCRef{{Code: "EF06MA01"}}}}})
	if err != nil || an.DurationMinutes != 0 || an.Title != "Ano" {
		t.Fatalf("anual = %+v %v", an, err)
	}
	if got := a.calls.snapshot(); got["billing.canConsume"] != 0 || got["model"] != 0 {
		t.Fatalf("chamadas = %v", got)
	}
	a.noChargeSince(t, 600, 0)
	_, err = a.svc.CreateManual(ctx, a.rc, ManualPlanInput{ClassGroupID: classID, SubjectID: mathID,
		ManualInput: domain.ManualInput{Content: domain.Content{Skills: []domain.BNCCRef{{Code: "EF09MA01"}}}}})
	kindOf(t, err, errs.Invalid)
	_, err = a.svc.CreateManual(ctx, a.rc, ManualPlanInput{ClassGroupID: classID, SubjectID: portID})
	kindOf(t, err, errs.Forbidden)
	_, err = a.svc.CreateManual(ctx, a.rc, ManualPlanInput{SubjectID: mathID})
	kindOf(t, err, errs.Invalid)
	_, err = a.svc.CreateManual(ctx, reqctx.RequestContext{UserID: teacherID, Role: reqctx.RoleTeacher}, ManualPlanInput{ClassGroupID: classID, SubjectID: mathID})
	kindOf(t, err, errs.Forbidden)
}

// AC-76: professor vê os próprios; coordenador vê todos; outro por ID → 404.
func TestIntegrationListAndGet(t *testing.T) {
	a := newAIEnv(t, 600)
	ctx := context.Background()
	coordID := newID()
	a.svc.Identity = &fakeIdentity{users: map[string]identityapi.User{teacherID: {Name: "Ana"}, otherID: {Name: "Bruno"}}}
	mine := a.seedPlan(t)
	other := a.rc
	other.UserID = otherID
	theirs, err := a.svc.CreateManual(ctx, other, ManualPlanInput{ClassGroupID: classID, SubjectID: portID})
	if err != nil {
		t.Fatal(err)
	}
	ids := func(p PlanPage) []string {
		out := []string{}
		for _, it := range p.Items {
			out = append(out, it.ID)
		}
		return out
	}
	page, err := a.svc.ListPlans(ctx, a.rc, PlanQuery{})
	if err != nil || !reflect.DeepEqual(ids(page), []string{mine.ID}) || page.Items[0].AuthorName != "Ana" || len(page.Items[0].Content.Stages) != 0 {
		t.Fatalf("professor: %+v %v", page, err)
	}
	coord := reqctx.RequestContext{UserID: coordID, ActiveSchoolID: a.school, Role: reqctx.RoleCoordinator}
	a.calls.reset()
	page, err = a.svc.ListPlans(ctx, coord, PlanQuery{})
	if err != nil || !reflect.DeepEqual(ids(page), []string{theirs.ID, mine.ID}) || page.Items[0].AuthorName != "Bruno" {
		t.Fatalf("coordenador: %+v %v", page, err)
	}
	if page, _ = a.svc.ListPlans(ctx, coord, PlanQuery{Origin: domain.OriginManual}); !reflect.DeepEqual(ids(page), []string{theirs.ID}) {
		t.Fatalf("filtro: %v", ids(page))
	}
	if page, _ = a.svc.ListPlans(ctx, coord, PlanQuery{Limit: 1}); len(page.Items) != 1 || page.NextCursor == "" {
		t.Fatalf("página: %+v", page)
	}
	for _, bad := range []PlanQuery{{Limit: 101}, {Limit: -1}, {Kind: "WEEKLY"}, {Origin: "IMPORT"}} {
		_, err := a.svc.ListPlans(ctx, coord, bad)
		kindOf(t, err, errs.Invalid)
	}
	_, err = a.svc.ListPlans(ctx, reqctx.RequestContext{UserID: coordID, Role: reqctx.RoleCoordinator}, PlanQuery{})
	kindOf(t, err, errs.Forbidden)
	got, err := a.svc.GetPlan(ctx, a.rc, mine.ID)
	if err != nil || len(got.Content.Stages) != 2 {
		t.Fatalf("completo: %+v %v", got, err)
	}
	_, err = a.svc.GetPlan(ctx, a.rc, theirs.ID)
	kindOf(t, err, errs.NotFound)
	if _, err := a.svc.GetPlan(ctx, coord, theirs.ID); err != nil {
		t.Fatal(err)
	}
	// página vazia não vai ao identity
	a.svc.Identity = nil
	if page, err := a.svc.ListPlans(ctx, a.rc, PlanQuery{Kind: domain.KindAnnual}); err != nil || len(page.Items) != 0 {
		t.Fatalf("vazia: %+v %v", page, err)
	}
}

// FR-76: edição do autor, sem crédito; exclusão do autor ou do admin; o débito fica.
func TestIntegrationUpdateAndDelete(t *testing.T) {
	a := newAIEnv(t, 600)
	ctx := context.Background()
	p := a.seedPlan(t)
	title, dur := "Novo título", 45
	got, err := a.svc.UpdatePlan(ctx, a.rc, p.ID, domain.Edit{Title: &title, DurationMinutes: &dur}, 1)
	if err != nil || got.Version != 2 || got.Title != title || got.DurationMinutes != 45 {
		t.Fatalf("edição = %+v %v", got, err)
	}
	if saved, _ := a.repo.PlanByID(ctx, a.school, p.ID); saved.Version != 2 || saved.Title != title {
		t.Fatalf("gravado = %+v", saved)
	}
	_, err = a.svc.UpdatePlan(ctx, a.rc, p.ID, domain.Edit{Title: &title}, 1)
	kindOf(t, err, errs.Conflict)
	bad := p.Content
	bad.Skills = []domain.BNCCRef{{Code: "EF09MA01"}}
	_, err = a.svc.UpdatePlan(ctx, a.rc, p.ID, domain.Edit{Content: &bad}, 2)
	kindOf(t, err, errs.Invalid)
	coord := reqctx.RequestContext{UserID: newID(), ActiveSchoolID: a.school, Role: reqctx.RoleCoordinator}
	_, err = a.svc.UpdatePlan(ctx, coord, p.ID, domain.Edit{Title: &title}, 2)
	kindOf(t, err, errs.Forbidden)
	other := a.rc
	other.UserID = otherID
	_, err = a.svc.UpdatePlan(ctx, other, p.ID, domain.Edit{Title: &title}, 2)
	kindOf(t, err, errs.NotFound)
	a.noChargeSince(t, 594, 1)

	kindOf(t, a.svc.DeletePlan(ctx, coord, p.ID), errs.Forbidden)
	kindOf(t, a.svc.DeletePlan(ctx, other, p.ID), errs.NotFound)
	admin := reqctx.RequestContext{UserID: newID(), ActiveSchoolID: a.school, Role: reqctx.RoleSchoolAdmin}
	if err := a.svc.DeletePlan(ctx, admin, p.ID); err != nil {
		t.Fatal(err)
	}
	_, err = a.svc.GetPlan(ctx, a.rc, p.ID)
	kindOf(t, err, errs.NotFound)
	mine := a.seedPlan(t)
	if err := a.svc.DeletePlan(ctx, a.rc, mine.ID); err != nil {
		t.Fatal(err)
	}
	if len(a.debits(t)) != 2 {
		t.Fatal("a exclusão levou o débito")
	}
}

// FR-73: a mesma adaptação em andamento responde 409.
func TestIntegrationAdaptInProgress(t *testing.T) {
	a := newAIEnv(t, 600)
	ctx := context.Background()
	p := a.seedPlan(t)
	started, release := make(chan struct{}), make(chan struct{})
	a.gen.transforms = 0
	a.gen.transform = []func(prompts.Message) (domain.Transformed, error){func(m prompts.Message) (domain.Transformed, error) {
		close(started)
		<-release
		return revised(p)(m)
	}, revised(p)}
	done := make(chan error)
	go func() {
		_, err := a.svc.Adapt(ctx, a.rc, p.ID, domain.AIAdaptASD)
		done <- err
	}()
	<-started
	_, err := a.svc.Adapt(ctx, a.rc, p.ID, domain.AIAdaptASD)
	if !errs.Is(err, errs.Conflict) || !strings.Contains(err.Error(), MsgInProgress) {
		t.Fatalf("durante: %v", err)
	}
	if _, err := a.svc.Adapt(ctx, a.rc, p.ID, domain.AIAdaptADHD); err != nil {
		t.Fatalf("outra adaptação: %v", err)
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

// staleUpdate perde a corrida da gravação, como outra aba gravando entre a
// leitura e a escrita.
type staleUpdate struct{ countingRepo }

func (staleUpdate) UpdatePlan(context.Context, domain.Plan, int) error {
	return errs.NewConflict(domain.MsgVersionConflict)
}

func TestIntegrationUpdatePlanRace(t *testing.T) {
	a := newAIEnv(t, 600)
	p := a.seedPlan(t)
	a.svc.Repo = staleUpdate{a.svc.Repo.(countingRepo)}
	title := "x"
	_, err := a.svc.UpdatePlan(context.Background(), a.rc, p.ID, domain.Edit{Title: &title}, 1)
	kindOf(t, err, errs.Conflict)
}
