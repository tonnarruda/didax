package app

import (
	"bytes"
	"context"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	curriculumapi "github.com/tonnarruda/didax/backend/services/curriculum/api"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/domain"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/llm"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/prompts"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/store"
	schoolapi "github.com/tonnarruda/didax/backend/services/school/api"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
)

var (
	classID   = newID()
	mathID    = newID()
	portID    = newID()
	gradeID   = newID()
	yearID    = newID()
	teacherID = newID()
	otherID   = newID()
)

// aiEnv é o ambiente das ações: Mongo de verdade, serviços vizinhos e IA falsos.
type aiEnv struct {
	*env
	school string
	calls  *counter
	gen    *fakeGen
	bill   *fakeBilling
	rc     reqctx.RequestContext
}

func newAIEnv(t *testing.T, allowance int) *aiEnv {
	t.Helper()
	calls := &counter{}
	gen := &fakeGen{calls: calls, generate: func(context.Context, domain.Kind, llm.Progress) (domain.Generated, error) {
		return lessonOut(), nil
	}, clarify: func() ([]domain.ClarifyQuestion, error) { return nil, nil }}
	bill := &fakeBilling{calls: calls}
	acc := schoolapi.ClassSubjectAccess{GradeLevelID: gradeID, AcademicYearID: yearID}
	school := &fakeSchool{calls: calls, access: map[string]schoolapi.ClassSubjectAccess{
		classID + "|" + mathID + "|" + teacherID: acc,
		classID + "|" + portID + "|" + otherID:   acc,
	}}
	cur := &fakeCurriculum{calls: calls, skills: []curriculumapi.BnccSkill{
		{Code: "EF06MA01", Description: "Comparar, ordenar, ler e escrever números naturais e racionais."},
		{Code: "EF06MA07", Description: "Compreender, comparar e ordenar frações associadas às ideias de partes de inteiros."},
		{Code: "EF06MA09", Description: "Resolver problemas que envolvam o cálculo da fração de uma quantidade."},
	}}
	e := newEnv(t, func(d *Deps) {
		d.Repo = countingRepo{Repo: d.Repo.(*store.Repo), calls: calls}
		d.School, d.Billing, d.Curriculum, d.Generator = school, bill, cur, gen
		d.Identity = &fakeIdentity{}
	})
	a := &aiEnv{env: e, calls: calls, gen: gen, bill: bill, school: newID()}
	a.rc = reqctx.RequestContext{UserID: teacherID, ActiveSchoolID: a.school, Role: reqctx.RoleTeacher}
	if err := e.svc.HandleSchoolCreated(context.Background(), schoolCreated(a.school, allowance)); err != nil {
		t.Fatal(err)
	}
	calls.reset()
	return a
}

func lessonOut() domain.Generated {
	return domain.Generated{Title: "Frações no cotidiano", Content: domain.Content{
		Summary:      "Aula sobre frações.",
		Objectives:   []string{"Comparar frações"},
		Competencies: []domain.BNCCRef{{Code: "CG02", Description: "Pensamento científico"}},
		Skills:       []domain.BNCCRef{{Code: "EF06MA07", Description: "inventada"}, {Code: "EF99XX99", Description: "não existe"}},
		Stages: []domain.Stage{
			{Name: "Abertura", DurationMinutes: 10, Description: "Pizza dividida."},
			{Name: "Prática", DurationMinutes: 30, Description: "Exercícios em dupla.", Skills: []string{"EF06MA07"}},
		},
	}}
}

func annualOut(periods int) domain.Generated {
	g := domain.Generated{Title: "Matemática 6º ano", Content: domain.Content{
		Objectives:   []string{"Dominar frações"},
		Competencies: []domain.BNCCRef{{Code: "CE-MAT-3"}},
	}, Annual: &domain.Annual{}}
	for i := 0; i < periods; i++ {
		g.Annual.Periods = append(g.Annual.Periods, domain.AnnualPeriod{Name: "x", Units: []domain.AnnualUnit{
			{Title: "Unidade", Contents: []string{"frações"}, Skills: []domain.BNCCRef{{Code: "EF06MA09"}}, Lessons: 8},
		}})
	}
	return g
}

func lessonBriefing() domain.Briefing {
	return domain.Briefing{ClassGroupID: classID, SubjectID: mathID, Theme: "Frações", PreferredSkills: []string{"ef06ma01"},
		Clarifications: []domain.Clarification{{Question: "Qual o foco?", Answer: "Situações do dia a dia"}}}
}

func (a *aiEnv) ledger(t *testing.T) []domain.LedgerEntry {
	t.Helper()
	l, err := a.repo.LedgerOfSchool(context.Background(), a.school, 100)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func (a *aiEnv) debits(t *testing.T) []domain.LedgerEntry {
	var out []domain.LedgerEntry
	for _, e := range a.ledger(t) {
		if e.Kind == domain.LedgerDebit {
			out = append(out, e)
		}
	}
	return out
}

func (a *aiEnv) aiCalls(t *testing.T) []bson.M {
	t.Helper()
	cur, err := a.db.Collection(store.CollCalls).Find(context.Background(), bson.M{"schoolId": oid(t, a.school)})
	if err != nil {
		t.Fatal(err)
	}
	var out []bson.M
	if err := cur.All(context.Background(), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// noCharge confere que a ação não deixou rastro na carteira.
func (a *aiEnv) noCharge(t *testing.T, remaining int) {
	t.Helper()
	w := a.wallet(t, a.school)
	if w.MonthlyRemaining != remaining || len(w.Reservations) != 0 || len(a.debits(t)) != 0 {
		t.Fatalf("carteira = %+v, débitos = %d", w, len(a.debits(t)))
	}
}

func oid(t *testing.T, hex string) bson.ObjectID {
	t.Helper()
	id, err := bson.ObjectIDFromHex(hex)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func msgText(m prompts.Message) string {
	var b strings.Builder
	for _, blk := range m.Blocks {
		b.WriteString(blk.Text)
	}
	return b.String()
}

// AC-59 + NF-13: geração de aula cobra 6, registra a chamada e grava o plano.
func TestIntegrationGenerateLesson(t *testing.T) {
	a := newAIEnv(t, 600)
	ctx := context.Background()
	var sections []string
	a.gen.generate = func(_ context.Context, _ domain.Kind, p llm.Progress) (domain.Generated, error) {
		p("title")
		p("content")
		return lessonOut(), nil
	}
	res, err := a.svc.Generate(ctx, a.rc, GenerateInput{Briefing: lessonBriefing(), Progress: func(s string) { sections = append(sections, s) }})
	if err != nil {
		t.Fatal(err)
	}
	p := res.Plan
	if res.Replayed || res.CreditsUsed != 6 || res.Available != 594 || !reflect.DeepEqual(res.BnccRemoved, []string{"EF99XX99"}) {
		t.Fatalf("resultado = %+v", res)
	}
	if p.Origin != domain.OriginAI || p.Kind != domain.KindLesson || p.AuthorUserID != teacherID || p.GradeLevelID != gradeID ||
		p.AcademicYearID != yearID || p.DurationMinutes != 50 || p.Version != 1 || p.Wizard == nil || p.Wizard.Theme != "Frações" ||
		p.Content.Skills[0].Description != "Compreender, comparar e ordenar frações associadas às ideias de partes de inteiros." {
		t.Fatalf("plano = %+v", p)
	}
	if got := p.Content.Stages[0].DurationMinutes + p.Content.Stages[1].DurationMinutes; got != 50 {
		t.Fatalf("etapas somam %d", got)
	}
	if !reflect.DeepEqual(sections, []string{"title", "content"}) {
		t.Fatalf("progresso = %v", sections)
	}
	saved, err := a.repo.PlanByID(ctx, a.school, p.ID)
	if err != nil || saved.Title != "Frações no cotidiano" {
		t.Fatalf("gravado = %+v, %v", saved, err)
	}
	d := a.debits(t)
	if len(d) != 1 || d[0].ID != p.OperationID || d[0].Credits != 6 || d[0].Action != domain.ActionGenerateLesson ||
		d[0].LessonPlanID != p.ID || d[0].UserID != teacherID || d[0].CreditTableVersion != domain.CreditTableVersion {
		t.Fatalf("débito = %+v", d)
	}
	if w := a.wallet(t, a.school); w.MonthlyRemaining != 594 || len(w.Reservations) != 0 {
		t.Fatalf("carteira = %+v", w)
	}
	calls := a.aiCalls(t)
	if len(calls) != 1 || calls[0]["ok"] != true || calls[0]["operationId"] != p.OperationID || calls[0]["userId"] != teacherID || calls[0]["inputTokens"] != int64(1000) ||
		calls[0]["costMicroUSD"] != int64(7000) {
		t.Fatalf("ai_calls = %v", calls)
	}
	// o prompt leva a habilidade pedida com a descrição oficial, as respostas do
	// esclarecimento e a lista do recorte
	text := msgText(a.gen.last())
	for _, want := range []string{"Habilidades BNCC preferidas:\n  - EF06MA01: Comparar, ordenar, ler e escrever números naturais e racionais.", "Situações do dia a dia", "<habilidades_bncc_do_recorte>", "Matemática", "6º ano"} {
		if !strings.Contains(text, want) {
			t.Fatalf("prompt sem %q", want)
		}
	}
	// NF-13: número fixo de idas a outros serviços e ao banco
	want := map[string]int{"school.access": 1, "billing.canConsume": 1, "curriculum.subjects": 1, "curriculum.grades": 1,
		"curriculum.skills": 1, "model": 1, "db.wallet.read": 2, "db.wallet.save": 2, "db.calls.insert": 1,
		"db.plans.insert": 1, "db.ledger.insert": 1}
	if got := a.calls.snapshot(); !reflect.DeepEqual(got, want) {
		t.Fatalf("chamadas = %v", got)
	}
}

// AC-60: sem saldo para o custo inteiro, nada é reservado e a IA não é chamada.
func TestIntegrationGenerateInsufficient(t *testing.T) {
	a := newAIEnv(t, 5)
	_, err := a.svc.Generate(context.Background(), a.rc, GenerateInput{Briefing: lessonBriefing()})
	kindOf(t, err, errs.PaymentRequired)
	a.noCharge(t, 5)
	if a.calls.snapshot()["model"] != 0 {
		t.Fatal("chamou a IA sem saldo")
	}
}

// AC-61: a cota vai primeiro, o restante sai dos extras; o débito guarda as duas origens.
func TestIntegrationGenerateMixedOrigins(t *testing.T) {
	a := newAIEnv(t, 3)
	ctx := context.Background()
	if _, err := a.svc.Grant(ctx, "ops", a.school, 10, "piloto"); err != nil {
		t.Fatal(err)
	}
	res, err := a.svc.Generate(ctx, a.rc, GenerateInput{Briefing: lessonBriefing()})
	if err != nil {
		t.Fatal(err)
	}
	d := a.debits(t)
	if len(d) != 1 || d[0].FromMonthly != 3 || d[0].FromExtra != 3 || res.Available != 7 {
		t.Fatalf("débito = %+v, disponível = %d", d, res.Available)
	}
}

// AC-62 e AC-80: qualquer falha do modelo ou da saída devolve a reserva, sem débito.
func TestIntegrationGenerateFailures(t *testing.T) {
	inventedOnly := lessonOut()
	inventedOnly.Content.Skills = []domain.BNCCRef{{Code: "EF99XX99"}, {Code: "EF09MA01"}}
	inventedOnly.Content.Stages[1].Skills = nil
	noStages := lessonOut()
	noStages.Content.Stages = nil
	cases := []struct {
		name string
		out  domain.Generated
		err  error
		kind errs.Kind
	}{
		{"5xx ou prazo", domain.Generated{}, errs.New(errs.Unavailable, domain.MsgUnavailable), errs.Unavailable},
		{"recusa ou max_tokens", domain.Generated{}, domain.InvalidOutput(nil), errs.BadGateway},
		{"fora do schema", noStages, nil, errs.BadGateway},
		{"AC-80 só códigos inventados", inventedOnly, nil, errs.BadGateway},
		{"plano anual no lugar de aula", annualOut(4), nil, errs.BadGateway},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := newAIEnv(t, 600)
			a.gen.generate = func(_ context.Context, _ domain.Kind, p llm.Progress) (domain.Generated, error) {
				p("title") // falha no meio do progresso (AC-70)
				return c.out, c.err
			}
			_, err := a.svc.Generate(context.Background(), a.rc, GenerateInput{Briefing: lessonBriefing(), Progress: func(string) {}})
			kindOf(t, err, c.kind)
			a.noCharge(t, 600)
			calls := a.aiCalls(t)
			if len(calls) != 1 || calls[0]["ok"] != (c.err == nil) {
				t.Fatalf("ai_calls = %v", calls)
			}
			if n, _ := a.db.Collection(store.CollPlans).CountDocuments(context.Background(), bson.M{}); n != 0 {
				t.Fatalf("%d planos gravados", n)
			}
		})
	}
}

// BR-43: cliente que desconecta no meio ainda tem a reserva devolvida.
func TestIntegrationGenerateClientGone(t *testing.T) {
	a := newAIEnv(t, 600)
	ctx, cancel := context.WithCancel(context.Background())
	a.gen.generate = func(ctx context.Context, _ domain.Kind, _ llm.Progress) (domain.Generated, error) {
		cancel()
		<-ctx.Done()
		return domain.Generated{}, errs.New(errs.Unavailable, domain.MsgUnavailable)
	}
	_, err := a.svc.Generate(ctx, a.rc, GenerateInput{Briefing: lessonBriefing()})
	kindOf(t, err, errs.Unavailable)
	a.noCharge(t, 600)
	if len(a.aiCalls(t)) != 1 {
		t.Fatal("chamada cortada não registrada")
	}
}

func TestIntegrationGenerateDeadline(t *testing.T) {
	a := newAIEnv(t, 600)
	var deadline time.Time
	a.gen.generate = func(ctx context.Context, _ domain.Kind, _ llm.Progress) (domain.Generated, error) {
		deadline, _ = ctx.Deadline()
		return lessonOut(), nil
	}
	start := time.Now()
	if _, err := a.svc.Generate(context.Background(), a.rc, GenerateInput{Briefing: lessonBriefing()}); err != nil {
		t.Fatal(err)
	}
	if d := deadline.Sub(start); d < 2*time.Minute || d > 3*time.Minute+time.Second {
		t.Fatalf("prazo da ação = %v (quero 3 × 1 min)", d)
	}
}

// AC-64: duas gerações ao mesmo tempo com saldo para uma.
func TestIntegrationGenerateConcurrent(t *testing.T) {
	a := newAIEnv(t, 8)
	a.gen.generate = func(context.Context, domain.Kind, llm.Progress) (domain.Generated, error) {
		time.Sleep(30 * time.Millisecond)
		return lessonOut(), nil
	}
	var wg sync.WaitGroup
	errsOut := make([]error, 2)
	for i := range errsOut {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errsOut[i] = a.svc.Generate(context.Background(), a.rc, GenerateInput{Briefing: lessonBriefing()})
		}()
	}
	wg.Wait()
	ok, paid := 0, 0
	for _, err := range errsOut {
		switch {
		case err == nil:
			ok++
		case errs.Is(err, errs.PaymentRequired):
			paid++
		}
	}
	if ok != 1 || paid != 1 {
		t.Fatalf("erros = %v", errsOut)
	}
	if w := a.wallet(t, a.school); w.MonthlyRemaining != 2 || len(w.Reservations) != 0 {
		t.Fatalf("carteira = %+v", w)
	}
}

// AC-66: mesma chave → o mesmo plano, um débito; durante a geração → 409.
func TestIntegrationGenerateIdempotency(t *testing.T) {
	a := newAIEnv(t, 600)
	ctx := context.Background()
	started, release := make(chan struct{}), make(chan struct{})
	a.gen.generate = func(context.Context, domain.Kind, llm.Progress) (domain.Generated, error) {
		close(started)
		<-release
		return lessonOut(), nil
	}
	in := GenerateInput{Briefing: lessonBriefing(), IdempotencyKey: "chave-1"}
	done := make(chan PlanResult)
	go func() {
		res, err := a.svc.Generate(ctx, a.rc, in)
		if err != nil {
			t.Error(err)
		}
		done <- res
	}()
	<-started
	_, err := a.svc.Generate(ctx, a.rc, in)
	if !errs.Is(err, errs.Conflict) || !strings.Contains(err.Error(), MsgInProgress) {
		t.Fatalf("durante: %v", err)
	}
	// outra chave do mesmo usuário e a mesma chave de outro usuário não são barradas
	a.gen.generate = func(context.Context, domain.Kind, llm.Progress) (domain.Generated, error) { return lessonOut(), nil }
	if _, err := a.svc.Generate(ctx, a.rc, GenerateInput{Briefing: lessonBriefing(), IdempotencyKey: "chave-2"}); err != nil {
		t.Fatal(err)
	}
	other := a.rc
	other.UserID = otherID
	otherIn := in
	otherIn.Briefing.SubjectID, otherIn.Briefing.PreferredSkills = portID, nil
	if res, err := a.svc.Generate(ctx, other, otherIn); err != nil || res.Replayed {
		t.Fatalf("outro usuário durante: %+v %v", res, err)
	}
	close(release)
	first := <-done
	a.calls.reset()
	again, err := a.svc.Generate(ctx, a.rc, in)
	if err != nil {
		t.Fatal(err)
	}
	if got := a.calls.snapshot(); got["model"] != 0 || got["billing.canConsume"] != 0 || got["db.wallet.save"] != 0 {
		t.Fatalf("repetição foi além do plano gravado: %v", got)
	}
	if !again.Replayed || again.Plan.ID != first.Plan.ID || again.CreditsUsed != 0 || again.Available != 582 ||
		!reflect.DeepEqual(again.BnccRemoved, []string{"EF99XX99"}) {
		t.Fatalf("repetição = %+v", again)
	}
	if n := len(a.debits(t)); n != 3 {
		t.Fatalf("débitos = %d", n)
	}
	_, err = a.svc.Generate(ctx, a.rc, GenerateInput{Briefing: lessonBriefing(), IdempotencyKey: strings.Repeat("k", 101)})
	kindOf(t, err, errs.Invalid)
}

// FR-70: duas execuções com a mesma chave que passaram juntas pela conferência:
// a segunda a gravar devolve o plano da primeira e não cobra.
func TestIntegrationGenerateKeyRace(t *testing.T) {
	a := newAIEnv(t, 600)
	ctx := context.Background()
	var winner domain.Plan
	a.gen.generate = func(context.Context, domain.Kind, llm.Progress) (domain.Generated, error) {
		p := domain.Plan{ID: newID(), SchoolID: a.school, ClassGroupID: classID, SubjectID: mathID, GradeLevelID: gradeID,
			AcademicYearID: yearID, AuthorUserID: teacherID, Kind: domain.KindLesson, Origin: domain.OriginAI, Title: "vencedor",
			DurationMinutes: 50, IdempotencyKey: "k", Version: 1, CreatedAt: t0, UpdatedAt: t0}
		var err error
		if winner, err = a.repo.InsertPlan(ctx, p); err != nil {
			t.Fatal(err)
		}
		return lessonOut(), nil
	}
	res, err := a.svc.Generate(ctx, a.rc, GenerateInput{Briefing: lessonBriefing(), IdempotencyKey: "k"})
	if err != nil || !res.Replayed || res.Plan.ID != winner.ID {
		t.Fatalf("res = %+v, err = %v", res, err)
	}
	a.noCharge(t, 600)
}

// AC-67, AC-68 e as demais recusas antes de reservar.
func TestIntegrationGenerateRefusedBeforeReserving(t *testing.T) {
	cases := []struct {
		name string
		mod  func(a *aiEnv, rc *reqctx.RequestContext, b *domain.Briefing)
		kind errs.Kind
	}{
		{"AC-67 assinatura bloqueada", func(a *aiEnv, _ *reqctx.RequestContext, _ *domain.Briefing) { a.bill.blocked = true }, errs.PaymentRequired},
		{"AC-68 disciplina de outro professor", func(_ *aiEnv, _ *reqctx.RequestContext, b *domain.Briefing) { b.SubjectID = portID }, errs.Forbidden},
		{"habilidade fora da série", func(_ *aiEnv, _ *reqctx.RequestContext, b *domain.Briefing) { b.PreferredSkills = []string{"EF09MA01"} }, errs.Invalid},
		{"briefing inválido", func(_ *aiEnv, _ *reqctx.RequestContext, b *domain.Briefing) { b.Theme = "" }, errs.Invalid},
		{"sem escola ativa", func(_ *aiEnv, rc *reqctx.RequestContext, _ *domain.Briefing) { rc.ActiveSchoolID = "" }, errs.Forbidden},
		{"admin da plataforma", func(_ *aiEnv, rc *reqctx.RequestContext, _ *domain.Briefing) { rc.Role = reqctx.RolePlatformAdmin }, errs.Forbidden},
		{"IA desligada", func(a *aiEnv, _ *reqctx.RequestContext, _ *domain.Briefing) { a.svc.Generator = nil }, errs.Unavailable},
		{"escola sem carteira", func(a *aiEnv, rc *reqctx.RequestContext, _ *domain.Briefing) {
			rc.ActiveSchoolID = newID()
			a.svc.School.(*fakeSchool).access = map[string]schoolapi.ClassSubjectAccess{classID + "|" + mathID + "|" + teacherID: {GradeLevelID: gradeID}}
		}, errs.PaymentRequired},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := newAIEnv(t, 600)
			rc, b := a.rc, lessonBriefing()
			c.mod(a, &rc, &b)
			_, err := a.svc.Generate(context.Background(), rc, GenerateInput{Briefing: b})
			kindOf(t, err, c.kind)
			a.noCharge(t, 600)
			if a.calls.snapshot()["model"] != 0 {
				t.Fatal("chamou a IA")
			}
		})
	}
	a := newAIEnv(t, 600)
	b := lessonBriefing()
	b.PreferredSkills = []string{"EF06MA01", "EF09MA01"}
	_, err := a.svc.Generate(context.Background(), a.rc, GenerateInput{Briefing: b})
	if e, _ := errs.As(err); e == nil || len(e.Details) != 1 || e.Details[0].Field != "preferredSkills.EF09MA01" || e.Details[0].Reason != domain.ReasonUnknownSkill {
		t.Fatalf("details = %+v", err)
	}
}

// BR-46: o limite de uso vale antes de qualquer coisa e não cobra.
func TestIntegrationGenerateRateLimited(t *testing.T) {
	a := newAIEnv(t, 600)
	for i := 0; i < UserLimit; i++ {
		_ = a.svc.Limits.Allow(teacherID, a.school, a.clock.Now())
	}
	_, err := a.svc.Generate(context.Background(), a.rc, GenerateInput{Briefing: lessonBriefing()})
	kindOf(t, err, errs.RateLimited)
	a.noCharge(t, 600)
	if got := a.calls.snapshot(); len(got) != 0 {
		t.Fatalf("chamadas = %v", got)
	}
}

// AC-71: plano anual em bimestres custa 7 e sai com 4 períodos.
func TestIntegrationGenerateAnnual(t *testing.T) {
	a := newAIEnv(t, 600)
	a.gen.generate = func(_ context.Context, k domain.Kind, _ llm.Progress) (domain.Generated, error) {
		if k != domain.KindAnnual {
			t.Errorf("tipo = %s", k)
		}
		return annualOut(6), nil
	}
	b := domain.Briefing{ClassGroupID: classID, SubjectID: mathID, Kind: domain.KindAnnual, PeriodKind: domain.PeriodBimester}
	res, err := a.svc.Generate(context.Background(), a.rc, GenerateInput{Briefing: b})
	if err != nil {
		t.Fatal(err)
	}
	an := res.Plan.Annual
	if res.CreditsUsed != 7 || an == nil || len(an.Periods) != 4 || an.Periods[3].Name != "4º bimestre" || an.LessonsPerWeek != 2 ||
		res.Plan.DurationMinutes != 0 || a.debits(t)[0].Action != domain.ActionGenerateAnnual {
		t.Fatalf("anual = %+v", res)
	}
}

// AC-72: o PDF vai ao modelo como documento e não é gravado; arquivo falso ou grande → 422.
func TestIntegrationGenerateBook(t *testing.T) {
	pdf := append([]byte("%PDF-1.7\n"), bytes.Repeat([]byte("a"), 1<<20)...)
	a := newAIEnv(t, 600)
	b := domain.Briefing{ClassGroupID: classID, SubjectID: mathID, Base: domain.BaseBook, BookFile: &domain.File{Name: "livro.pdf", Data: pdf}}
	res, err := a.svc.Generate(context.Background(), a.rc, GenerateInput{Briefing: b})
	if err != nil {
		t.Fatal(err)
	}
	var doc bool
	for _, blk := range a.gen.last().Blocks {
		doc = doc || (blk.Type == prompts.BlockDocument && blk.MediaType == "application/pdf")
	}
	if !doc {
		t.Fatal("PDF não foi como bloco de documento")
	}
	raw, err := a.db.Collection(store.CollPlans).FindOne(context.Background(), bson.M{}).Raw()
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, []byte("aaaaaaaaaaaaaaaa")) || res.Plan.Wizard.BookFile == nil || res.Plan.Wizard.BookFile.Data != nil {
		t.Fatal("bytes do arquivo gravados")
	}
	for name, data := range map[string][]byte{
		"exe renomeado": append([]byte("MZ\x90\x00"), bytes.Repeat([]byte("x"), 100)...),
		"13 MB":         append([]byte("%PDF-1.7\n"), make([]byte, 13<<20)...),
	} {
		b.BookFile = &domain.File{Name: "livro.pdf", Data: data}
		_, err := a.svc.Generate(context.Background(), a.rc, GenerateInput{Briefing: b})
		if !errs.Is(err, errs.Invalid) {
			t.Fatalf("%s: %v", name, err)
		}
	}
	if w := a.wallet(t, a.school); w.MonthlyRemaining != 594 || len(w.Reservations) != 0 || len(a.debits(t)) != 1 {
		t.Fatalf("recusas cobraram: %+v", w)
	}
}

// AC-69: esclarecer cobra 1 e limpa as perguntas; anual não passa por aqui.
func TestIntegrationClarify(t *testing.T) {
	a := newAIEnv(t, 600)
	ctx := context.Background()
	a.gen.clarify = func() ([]domain.ClarifyQuestion, error) {
		return []domain.ClarifyQuestion{
			{Question: "Qual o foco?", Options: []string{"Dia a dia", "Cálculo"}},
			{Question: "Sem opções", Options: []string{"só uma"}},
			{Question: "Nível?", Options: []string{"Básico", "básico", "Avançado"}},
			{Question: "Material?", Options: []string{"Papel", "Tela"}},
			{Question: "Quarta?", Options: []string{"a", "b"}},
		}, nil
	}
	res, err := a.svc.Clarify(ctx, a.rc, lessonBriefing())
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Questions) != 3 || res.Questions[1].Question != "Nível?" || len(res.Questions[1].Options) != 2 || res.CreditsUsed != 1 || res.Available != 599 {
		t.Fatalf("res = %+v", res)
	}
	d := a.debits(t)
	if len(d) != 1 || d[0].Action != domain.ActionClarify || d[0].Credits != 1 || d[0].LessonPlanID != "" {
		t.Fatalf("débito = %+v", d)
	}
	if m := a.gen.last(); m.Task.Name != prompts.Clarify.Name || !strings.Contains(msgText(m), "Habilidades BNCC preferidas:\n  - EF06MA01: Comparar") {
		t.Fatalf("mensagem = %+v", m)
	}
	a.calls.reset()
	an := domain.Briefing{ClassGroupID: classID, SubjectID: mathID, Kind: domain.KindAnnual, PeriodKind: domain.PeriodSemester}
	res, err = a.svc.Clarify(ctx, a.rc, an)
	if err != nil || len(res.Questions) != 0 || res.Questions == nil || res.CreditsUsed != 0 || res.Available != 599 {
		t.Fatalf("anual: %+v %v", res, err)
	}
	if a.calls.snapshot()["model"] != 0 || len(a.debits(t)) != 1 {
		t.Fatal("anual chamou a IA ou cobrou")
	}
	a.gen.clarify = func() ([]domain.ClarifyQuestion, error) {
		return nil, errs.New(errs.Unavailable, domain.MsgUnavailable)
	}
	_, err = a.svc.Clarify(ctx, a.rc, lessonBriefing())
	kindOf(t, err, errs.Unavailable)
	if w := a.wallet(t, a.school); w.MonthlyRemaining != 599 || len(w.Reservations) != 0 {
		t.Fatalf("falha cobrou: %+v", w)
	}
	if calls := a.aiCalls(t); len(calls) != 2 || calls[0]["action"] != "CLARIFY" || calls[1]["ok"] != false {
		t.Fatalf("ai_calls = %v", calls)
	}
	other := a.rc
	other.UserID = otherID
	_, err = a.svc.Clarify(ctx, other, lessonBriefing())
	kindOf(t, err, errs.Forbidden)
	_, err = a.svc.Clarify(ctx, a.rc, domain.Briefing{})
	kindOf(t, err, errs.Invalid)
	a.bill.blocked = true
	_, err = a.svc.Clarify(ctx, a.rc, lessonBriefing())
	kindOf(t, err, errs.PaymentRequired)
}

// FR-67: busca sem acento, por códigos e com limite.
func TestIntegrationSearchSkills(t *testing.T) {
	a := newAIEnv(t, 600)
	ctx := context.Background()
	codes := func(in []prompts.Skill) []string {
		out := []string{}
		for _, s := range in {
			out = append(out, s.Code)
		}
		return out
	}
	q := SkillQuery{ClassGroupID: classID, SubjectID: mathID}
	cases := []struct {
		mod  func(*SkillQuery)
		want []string
	}{
		{func(*SkillQuery) {}, []string{"EF06MA01", "EF06MA07", "EF06MA09"}},
		{func(q *SkillQuery) { q.Q = "FRACAO" }, []string{"EF06MA09"}},
		{func(q *SkillQuery) { q.Q = "frações" }, []string{"EF06MA07"}},
		{func(q *SkillQuery) { q.Q = "ma07" }, []string{"EF06MA07"}},
		{func(q *SkillQuery) { q.Codes = []string{" ef06ma09", "EF06MA01", "EF09MA01"} }, []string{"EF06MA01", "EF06MA09"}},
		{func(q *SkillQuery) { q.Limit = 2 }, []string{"EF06MA01", "EF06MA07"}},
		{func(q *SkillQuery) { q.Q = "inexistente" }, []string{}},
	}
	for i, c := range cases {
		in := q
		c.mod(&in)
		got, err := a.svc.SearchSkills(ctx, a.rc, in)
		if err != nil || !reflect.DeepEqual(codes(got), c.want) {
			t.Fatalf("caso %d: %v %v", i, codes(got), err)
		}
	}
	for _, bad := range []SkillQuery{{SubjectID: mathID}, {ClassGroupID: classID}, {ClassGroupID: classID, SubjectID: mathID, Limit: 101},
		{ClassGroupID: classID, SubjectID: mathID, Limit: -1}, {ClassGroupID: classID, SubjectID: mathID, Codes: make([]string, 101)}} {
		_, err := a.svc.SearchSkills(ctx, a.rc, bad)
		kindOf(t, err, errs.Invalid)
	}
	_, err := a.svc.SearchSkills(ctx, a.rc, SkillQuery{ClassGroupID: classID, SubjectID: portID})
	kindOf(t, err, errs.Forbidden)
	if got, _ := a.svc.SearchSkills(ctx, a.rc, SkillQuery{ClassGroupID: classID, SubjectID: mathID, Limit: 100}); len(got) != 3 {
		t.Fatal("limite 100")
	}
}

// ledgerDown falha a gravação do débito.
type ledgerDown struct{ countingRepo }

func (ledgerDown) InsertLedger(context.Context, domain.LedgerEntry) (bool, error) {
	return false, errs.New(errs.Internal, "ledger fora do ar")
}

// BR-43 com o ledger fora: o plano já gravado fica, a reserva volta e a escola
// não paga (o erro favorece a escola).
func TestIntegrationGenerateLedgerDown(t *testing.T) {
	a := newAIEnv(t, 600)
	a.svc.Repo = ledgerDown{a.svc.Repo.(countingRepo)}
	res, err := a.svc.Generate(context.Background(), a.rc, GenerateInput{Briefing: lessonBriefing()})
	if err != nil || res.Available != 600 {
		t.Fatalf("res = %+v, err = %v", res, err)
	}
	a.noCharge(t, 600)
	if _, err := a.repo.PlanByID(context.Background(), a.school, res.Plan.ID); err != nil {
		t.Fatal(err)
	}
}

func TestIntegrationSearchSkillsNoSchool(t *testing.T) {
	a := newAIEnv(t, 600)
	rc := a.rc
	rc.ActiveSchoolID = ""
	_, err := a.svc.SearchSkills(context.Background(), rc, SkillQuery{ClassGroupID: classID, SubjectID: mathID})
	kindOf(t, err, errs.Forbidden)
	if a.calls.snapshot()["school.access"] != 0 {
		t.Fatal("foi ao school-service sem escola ativa")
	}
}
