package app

import (
	"context"
	"sync"
	"time"

	curriculumapi "github.com/tonnarruda/didax/backend/services/curriculum/api"
	identityapi "github.com/tonnarruda/didax/backend/services/identity/api"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/domain"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/llm"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/prompts"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/store"
	schoolapi "github.com/tonnarruda/didax/backend/services/school/api"
	"github.com/tonnarruda/didax/backend/shared/errs"
)

// counter conta chamadas por nome (NF-13).
type counter struct {
	mu sync.Mutex
	n  map[string]int
}

func (c *counter) inc(name string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.n == nil {
		c.n = map[string]int{}
	}
	c.n[name]++
}

func (c *counter) snapshot() map[string]int {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := map[string]int{}
	for k, v := range c.n {
		out[k] = v
	}
	return out
}

func (c *counter) reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n = nil
}

// fakeSchool libera a turma e disciplina de access; o resto é 403.
type fakeSchool struct {
	calls  *counter
	access map[string]schoolapi.ClassSubjectAccess // chave: classGroupId|subjectId|userId
}

func (f *fakeSchool) ValidateClassSubjectAccess(_ context.Context, _, classGroupID, subjectID, userID, _ string) (schoolapi.ClassSubjectAccess, error) {
	f.calls.inc("school.access")
	if a, ok := f.access[classGroupID+"|"+subjectID+"|"+userID]; ok {
		return a, nil
	}
	return schoolapi.ClassSubjectAccess{}, errs.NewForbidden("sem acesso à disciplina da turma")
}

func (f *fakeSchool) SchoolExists(context.Context, string) (bool, error) { return true, nil }

type fakeBilling struct {
	calls   *counter
	blocked bool
}

func (f *fakeBilling) CanConsumeAi(context.Context, string) (bool, error) {
	f.calls.inc("billing.canConsume")
	return !f.blocked, nil
}

type fakeCurriculum struct {
	curriculumapi.CurriculumClient
	calls  *counter
	skills []curriculumapi.BnccSkill
}

func (f *fakeCurriculum) GetSubjectsByIDs(_ context.Context, ids []string) (map[string]curriculumapi.Subject, error) {
	f.calls.inc("curriculum.subjects")
	return map[string]curriculumapi.Subject{ids[0]: {ID: ids[0], Name: "Matemática"}}, nil
}

func (f *fakeCurriculum) GetGradeLevelsByIDs(_ context.Context, ids []string) (map[string]curriculumapi.GradeLevel, error) {
	f.calls.inc("curriculum.grades")
	return map[string]curriculumapi.GradeLevel{ids[0]: {ID: ids[0], Name: "6º ano", EducationStage: "EF2"}}, nil
}

func (f *fakeCurriculum) ListBnccSkills(context.Context, string, string) ([]curriculumapi.BnccSkill, error) {
	f.calls.inc("curriculum.skills")
	return f.skills, nil
}

type fakeIdentity struct{ users map[string]identityapi.User }

func (f *fakeIdentity) GetUsersByIDs(_ context.Context, ids []string) (map[string]identityapi.User, error) {
	out := map[string]identityapi.User{}
	for _, id := range ids {
		if u, ok := f.users[id]; ok {
			out[id] = u
		}
	}
	return out, nil
}

// fakeGen é o gerador falso: devolve o que as funções mandam e guarda as mensagens.
type fakeGen struct {
	calls     *counter
	mu        sync.Mutex
	messages  []prompts.Message
	generate  func(ctx context.Context, kind domain.Kind, progress llm.Progress) (domain.Generated, error)
	clarify   func() ([]domain.ClarifyQuestion, error)
	transform []func(m prompts.Message) (domain.Transformed, error)
	// transforms conta só as chamadas de Transform: escolhe a resposta da vez.
	transforms int
}

var okCall = llm.Call{Model: "claude-sonnet-5", OK: true, InputTokens: 1000, OutputTokens: 500, CostMicroUSD: 7000, Priced: true, Duration: time.Second}

func failedCall(kind string) llm.Call {
	return llm.Call{Model: "claude-sonnet-5", ErrorKind: kind, InputTokens: 1000, CostMicroUSD: 2000, Priced: true}
}

func (f *fakeGen) record(m prompts.Message) {
	f.calls.inc("model")
	f.mu.Lock()
	defer f.mu.Unlock()
	f.messages = append(f.messages, m)
}

func (f *fakeGen) last() prompts.Message {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.messages[len(f.messages)-1]
}

func callFor(err error) llm.Call {
	if err != nil {
		return failedCall(errKind(err).String())
	}
	return okCall
}

func errKind(err error) errs.Kind {
	if e, ok := errs.As(err); ok {
		return e.Kind
	}
	return errs.Internal
}

func (f *fakeGen) Generate(ctx context.Context, m prompts.Message, kind domain.Kind, progress llm.Progress) (domain.Generated, llm.Call, error) {
	f.record(m)
	g, err := f.generate(ctx, kind, progress)
	return g, callFor(err), err
}

func (f *fakeGen) Clarify(_ context.Context, m prompts.Message) ([]domain.ClarifyQuestion, llm.Call, error) {
	f.record(m)
	q, err := f.clarify()
	return q, callFor(err), err
}

func (f *fakeGen) Transform(_ context.Context, m prompts.Message, _ domain.Kind) (domain.Transformed, llm.Call, error) {
	f.record(m)
	f.mu.Lock()
	f.transforms++
	fn := f.transform[min(f.transforms, len(f.transform))-1]
	f.mu.Unlock()
	out, err := fn(m)
	return out, callFor(err), err
}

// countingRepo conta as idas ao banco (NF-13).
type countingRepo struct {
	*store.Repo
	calls *counter
}

func (r countingRepo) WalletBySchool(ctx context.Context, id string) (domain.Wallet, error) {
	r.calls.inc("db.wallet.read")
	return r.Repo.WalletBySchool(ctx, id)
}

func (r countingRepo) SaveWallet(ctx context.Context, w domain.Wallet, v int64) (domain.Wallet, error) {
	r.calls.inc("db.wallet.save")
	return r.Repo.SaveWallet(ctx, w, v)
}

func (r countingRepo) InsertLedger(ctx context.Context, e domain.LedgerEntry) (bool, error) {
	r.calls.inc("db.ledger.insert")
	return r.Repo.InsertLedger(ctx, e)
}

func (r countingRepo) InsertCall(ctx context.Context, c store.CallRecord) error {
	r.calls.inc("db.calls.insert")
	return r.Repo.InsertCall(ctx, c)
}

func (r countingRepo) InsertPlan(ctx context.Context, p domain.Plan) (domain.Plan, error) {
	r.calls.inc("db.plans.insert")
	return r.Repo.InsertPlan(ctx, p)
}

func (r countingRepo) PlanByID(ctx context.Context, school, id string) (domain.Plan, error) {
	r.calls.inc("db.plans.read")
	return r.Repo.PlanByID(ctx, school, id)
}

func (r countingRepo) PlanByIdempotencyKey(ctx context.Context, school, author, key string) (domain.Plan, error) {
	r.calls.inc("db.plans.byKey")
	return r.Repo.PlanByIdempotencyKey(ctx, school, author, key)
}

func (r countingRepo) UpdatePlan(ctx context.Context, p domain.Plan, expected int) error {
	r.calls.inc("db.plans.update")
	return r.Repo.UpdatePlan(ctx, p, expected)
}

func (r countingRepo) AdaptationOf(ctx context.Context, school, source, action, author string) (domain.Plan, error) {
	r.calls.inc("db.plans.adaptation")
	return r.Repo.AdaptationOf(ctx, school, source, action, author)
}
