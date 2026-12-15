package app

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	billingapi "github.com/tonnarruda/didax/backend/services/billing/api"
	curriculumapi "github.com/tonnarruda/didax/backend/services/curriculum/api"
	identityapi "github.com/tonnarruda/didax/backend/services/identity/api"
	schoolapi "github.com/tonnarruda/didax/backend/services/school/api"
	"github.com/tonnarruda/didax/backend/services/school/internal/domain"
	"github.com/tonnarruda/didax/backend/services/school/internal/store"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/events"
	"github.com/tonnarruda/didax/backend/shared/mongox/mongotest"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

var t0 = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

func newID() string { return bson.NewObjectID().Hex() }

// Catálogo fixo dos testes.
var (
	grade1, gradeOff                       = newID(), newID()
	subMat, subPor, subCie, subFis, subIng = newID(), newID(), newID(), newID(), newID()
)

type env struct {
	svc      *Service
	repo     *store.Repo
	db       *mongo.Database
	curr     *fakeCurriculum
	id       *fakeIdentity
	billing  *fakeBilling
	seats    *fakeSeats
	bus      *events.MemoryBus
	clock    *sys.FixedClock
	mu       sync.Mutex
	received []events.Envelope[schoolapi.SchoolCreated]
	updated  []schoolapi.ClassGroupSubjectsUpdated
	billFail bool
}

func newEnv(t *testing.T) *env {
	t.Helper()
	db := mongotest.Database(t)
	repo := store.New(db)
	if err := repo.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	clock := sys.NewFixedClock(t0)
	e := &env{
		repo:  repo,
		db:    db,
		clock: clock,
		bus:   events.NewMemoryBus(clock),
		curr: &fakeCurriculum{
			grades: map[string]curriculumapi.GradeLevel{
				grade1:   {ID: grade1, Code: "EF1_01", Name: "1º ano", IsActive: true},
				gradeOff: {ID: gradeOff, Code: "EF1_02", Name: "2º ano", IsActive: false},
			},
			subjects: map[string]curriculumapi.Subject{
				subMat: {ID: subMat, Code: "MAT", Name: "Matemática", IsActive: true},
				subPor: {ID: subPor, Code: "POR", Name: "Língua Portuguesa", IsActive: true},
				subCie: {ID: subCie, Code: "CIE", Name: "Ciências", IsActive: true},
				subFis: {ID: subFis, Code: "FIS", Name: "Física", IsActive: true},
				subIng: {ID: subIng, Code: "ING", Name: "Língua Inglesa", IsActive: false},
			},
			matrix: map[string]map[string]int{grade1: {subMat: 5, subPor: 6, subCie: 2, subIng: 2}},
		},
		id:      &fakeIdentity{members: map[[2]string]identityapi.Membership{}, users: map[string]identityapi.User{}, inviteErr: map[string]error{}},
		billing: &fakeBilling{subs: map[string]billingapi.Subscription{}},
		seats:   &fakeSeats{used: map[string]int{}},
	}
	events.Subscribe(e.bus, schoolapi.TopicSchoolCreated, "billing.test", func(_ context.Context, ev events.Envelope[schoolapi.SchoolCreated]) error {
		e.mu.Lock()
		defer e.mu.Unlock()
		if e.billFail {
			return errors.New("billing fora do ar")
		}
		e.received = append(e.received, ev)
		return nil
	})
	events.Subscribe(e.bus, schoolapi.TopicClassGroupSubjectsUpdated, "audit.test", func(_ context.Context, ev events.Envelope[schoolapi.ClassGroupSubjectsUpdated]) error {
		e.mu.Lock()
		defer e.mu.Unlock()
		e.updated = append(e.updated, ev.Payload)
		return nil
	})
	e.svc = New(Deps{
		Repo: repo, Curriculum: e.curr, Identity: e.id, Billing: e.billing, Seats: e.seats, Bus: e.bus,
		Flusher: events.NewDispatcher(e.bus, clock, time.Hour, repo), Clock: clock, IDs: sys.ObjectIDGen{},
	})
	return e
}

func wantKind(t *testing.T, err error, k errs.Kind) *errs.Error {
	t.Helper()
	e, ok := errs.As(err)
	if !ok || e.Kind != k {
		t.Fatalf("erro = %v, quero %v", err, k)
	}
	return e
}

func details(t *testing.T, err error) []string {
	t.Helper()
	e := wantKind(t, err, errs.Invalid)
	var out []string
	for _, d := range e.Details {
		out = append(out, d.Field+":"+d.Reason)
	}
	return out
}

// schoolFixture cria uma escola pelo caso de uso e devolve os contextos de cada papel.
type schoolFixture struct {
	id, year                  string
	admin, coord, teacher, t2 reqctx.RequestContext
}

func (e *env) school(t *testing.T, name string) schoolFixture {
	t.Helper()
	res, err := e.svc.CreateSchool(context.Background(), "ops", CreateSchoolInput{
		CreateSchoolInput: domain.CreateSchoolInput{Name: name, TeacherSeats: 10},
		Admin:             Person{Name: "Diretora", Email: "dir@" + strings.ToLower(strings.ReplaceAll(name, " ", "")) + ".test"},
	})
	if err != nil {
		t.Fatal(err)
	}
	f := schoolFixture{id: res.School.ID, year: res.AcademicYear.ID}
	rc := func(role reqctx.Role) reqctx.RequestContext {
		u := newID()
		e.id.member(u, f.id, string(role), identityapi.StatusActive)
		e.id.users[u] = identityapi.User{ID: u, Name: "Pessoa " + string(role) + " " + u[18:]}
		return reqctx.RequestContext{UserID: u, ActiveSchoolID: f.id, Role: role}
	}
	f.admin, f.coord, f.teacher, f.t2 = rc(reqctx.RoleSchoolAdmin), rc(reqctx.RoleCoordinator), rc(reqctx.RoleTeacher), rc(reqctx.RoleTeacher)
	return f
}

func ptr[T any](v T) *T { return &v }

func (e *env) group(t *testing.T, f schoolFixture, name string, subjects ...domain.SubjectRequest) ClassGroupView {
	t.Helper()
	v, err := e.svc.CreateClassGroup(context.Background(), f.coord, CreateClassGroupInput{
		AcademicYearID: f.year, GradeLevelID: grade1, Name: name, Shift: domain.ShiftMorning, Subjects: subjects,
	})
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// --- escola -------------------------------------------------------------------------------

// AC-41: escola com admin, coordenador e 10 vagas; ano corrente ACTIVE; 2 convites; SchoolCreated entregue.
func TestIntegrationAC41CreateSchool(t *testing.T) {
	e := newEnv(t)
	res, err := e.svc.CreateSchool(context.Background(), "ops-1", CreateSchoolInput{
		CreateSchoolInput: domain.CreateSchoolInput{Name: " Colégio  Ágape ", Document: "11.222.333/0001-81", TeacherSeats: 10},
		Admin:             Person{Name: "Diretora Ana", Email: " Ana@Agape.test "},
		Coordinator:       &Person{Name: "Coord Bia", Email: "bia@agape.test"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.School.Name != "Colégio Ágape" || res.School.Document != "11222333000181" || res.School.Status != domain.SchoolActive || res.School.CreatedBy != "ops-1" {
		t.Fatalf("escola = %+v", res.School)
	}
	if res.AcademicYear.Year != 2026 || res.AcademicYear.Status != domain.YearActive || res.AcademicYear.SchoolID != res.School.ID {
		t.Fatalf("ano = %+v", res.AcademicYear)
	}
	if len(res.Invites) != 2 || res.Invites[0].Role != identityapi.RoleSchoolAdmin || res.Invites[1].Role != identityapi.RoleCoordinator ||
		!strings.HasPrefix(res.Invites[0].Link, "https://") || len(res.InviteErrors) != 0 {
		t.Fatalf("convites = %+v / %+v", res.Invites, res.InviteErrors)
	}
	if e.id.invites[0].Email != "ana@agape.test" || e.id.invites[0].InvitedBy != "ops-1" || e.id.invites[0].SchoolID != res.School.ID {
		t.Fatalf("pedido de convite = %+v", e.id.invites[0])
	}
	// SchoolCreated publicado na hora pelo outbox, com o contrato da BR-39.
	want := schoolapi.SchoolCreated{SchoolID: res.School.ID, SchoolName: "Colégio Ágape", CreatedByUserID: "ops-1",
		InitialAcademicYear: 2026, TeacherSeats: 10, PlanCode: billingapi.DefaultPlanCode}
	if len(e.received) != 1 || e.received[0].Payload != want {
		t.Fatalf("SchoolCreated = %+v", e.received)
	}
	if p, _ := e.repo.Pending(context.Background(), 10); len(p) != 0 {
		t.Fatalf("pendentes = %+v", p)
	}
}

// AC-42 (lado da escola): billing fora na criação → escola criada e evento pendente; a rodada seguinte entrega.
func TestIntegrationAC42OutboxPendingAfterFailure(t *testing.T) {
	e := newEnv(t)
	e.billFail = true
	res, err := e.svc.CreateSchool(context.Background(), "ops", CreateSchoolInput{
		CreateSchoolInput: domain.CreateSchoolInput{Name: "Escola X", TeacherSeats: 3},
		Admin:             Person{Name: "Ana", Email: "ana@x.test"},
	})
	if err != nil {
		t.Fatalf("falha do assinante não pode desfazer a escola: %v", err)
	}
	if p, _ := e.repo.Pending(context.Background(), 10); len(p) != 1 || p[0].OwnerID != res.School.ID || p[0].Attempts != 1 {
		t.Fatalf("pendentes = %+v", p)
	}
	e.billFail = false
	if r, err := e.svc.Flusher.RunOnce(context.Background()); err != nil || r.Published != 1 {
		t.Fatalf("2ª rodada: %+v %v", r, err)
	}
	if len(e.received) != 1 || e.received[0].Payload.TeacherSeats != 3 {
		t.Fatalf("entregue = %+v", e.received)
	}
}

// FR-34, FR-35: validação antes de qualquer escrita; convite que falha não desfaz a escola.
func TestIntegrationCreateSchoolValidationAndInviteErrors(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	_, err := e.svc.CreateSchool(ctx, "ops", CreateSchoolInput{
		CreateSchoolInput: domain.CreateSchoolInput{Name: "X", TeacherSeats: -1},
		Admin:             Person{Name: " ", Email: "sem-arroba"},
		Coordinator:       &Person{Name: "C", Email: ""},
	})
	want := []string{"name:too_short", "teacherSeats:out_of_range", "admin.name:required", "admin.email:invalid", "coordinator.email:required"}
	if got := details(t, err); !reflect.DeepEqual(got, want) {
		t.Fatalf("= %v", got)
	}
	_, err = e.svc.CreateSchool(ctx, "ops", CreateSchoolInput{
		CreateSchoolInput: domain.CreateSchoolInput{Name: "Escola"},
		Admin:             Person{Name: "A", Email: "mesmo@x.test"},
		Coordinator:       &Person{Name: "C", Email: " MESMO@x.test"},
	})
	if got := details(t, err); !reflect.DeepEqual(got, []string{"coordinator.email:duplicate"}) {
		t.Fatalf("= %v", got)
	}
	if list, _ := e.repo.ListSchools(ctx, store.SchoolFilter{}); len(list) != 0 || e.id.count("InviteMember") != 0 {
		t.Fatalf("escreveu antes de validar: %d escolas, %d convites", len(list), e.id.count("InviteMember"))
	}

	e.id.inviteErr[identityapi.RoleCoordinator] = errs.NewConflict("conta desativada")
	e.id.inviteErr[identityapi.RoleSchoolAdmin] = errors.New("identity caiu")
	res, err := e.svc.CreateSchool(ctx, "ops", CreateSchoolInput{
		CreateSchoolInput: domain.CreateSchoolInput{Name: "Escola Y", InitialAcademicYear: 2027},
		Admin:             Person{Name: "A", Email: "a@y.test"},
		Coordinator:       &Person{Name: "C", Email: "c@y.test"},
	})
	if err != nil {
		t.Fatal(err)
	}
	wantErrs := []InviteError{
		{Role: identityapi.RoleSchoolAdmin, Email: "a@y.test", Kind: errs.Internal, Message: "Erro interno ao convidar."},
		{Role: identityapi.RoleCoordinator, Email: "c@y.test", Kind: errs.Conflict, Message: "conta desativada"},
	}
	if len(res.Invites) != 0 || !reflect.DeepEqual(res.InviteErrors, wantErrs) || res.AcademicYear.Year != 2027 {
		t.Fatalf("= %+v", res)
	}
	if ok, _ := e.repo.SchoolExists(ctx, res.School.ID); !ok {
		t.Fatal("escola desfeita")
	}
	// Invalid sem mensagem: o primeiro campo vira a mensagem.
	if got := inviteError("R", "x", errs.NewInvalid("email", "invalid")); got.Message != "Dados inválidos: email" || got.Kind != errs.Invalid {
		t.Fatalf("= %+v", got)
	}
}

// AC-43.
func TestIntegrationAC43Document(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	in := CreateSchoolInput{CreateSchoolInput: domain.CreateSchoolInput{Name: "Escola", Document: "11.222.333/0001-80"}, Admin: Person{Name: "A", Email: "a@x.test"}}
	_, err := e.svc.CreateSchool(ctx, "ops", in)
	if got := details(t, err); !reflect.DeepEqual(got, []string{"document:invalid"}) {
		t.Fatalf("= %v", got)
	}
	in.Document = "11222333000181"
	if _, err := e.svc.CreateSchool(ctx, "ops", in); err != nil {
		t.Fatal(err)
	}
	_, err = e.svc.CreateSchool(ctx, "ops", in)
	wantKind(t, err, errs.Conflict)
	// O ano gravado antes da escola recusada foi apagado.
	if n, _ := e.db.Collection(store.CollAcademicYears).CountDocuments(ctx, bson.M{}); n != 1 {
		t.Fatalf("%d anos letivos (quero só o da escola criada)", n)
	}
}

// failingYears falha na gravação do ano, para provar que a escola não é gravada.
type failingYears struct {
	*store.Repo
	insertErr, deleteErr error
	deleted              int
}

func (f *failingYears) InsertAcademicYear(ctx context.Context, y domain.AcademicYear) (domain.AcademicYear, error) {
	if f.insertErr != nil {
		return domain.AcademicYear{}, f.insertErr
	}
	return f.Repo.InsertAcademicYear(ctx, y)
}

func (f *failingYears) DeleteAcademicYear(ctx context.Context, schoolID, id string) error {
	f.deleted++
	if f.deleteErr != nil {
		return f.deleteErr
	}
	return f.Repo.DeleteAcademicYear(ctx, schoolID, id)
}

// FR-34 sem transação: falha no ano não deixa escola, evento nem convite; a nova tentativa não duplica.
func TestIntegrationCreateSchoolYearFailureWritesNothing(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	repo := &failingYears{Repo: e.repo, insertErr: errors.New("banco caiu")}
	e.svc.Repo = repo
	in := CreateSchoolInput{CreateSchoolInput: domain.CreateSchoolInput{Name: "Sem CNPJ"}, Admin: Person{Name: "A", Email: "a@x.test"}}
	if _, err := e.svc.CreateSchool(ctx, "ops", in); err == nil {
		t.Fatal("deveria falhar")
	}
	if list, _ := e.repo.ListSchools(ctx, store.SchoolFilter{}); len(list) != 0 || len(e.received) != 0 || e.id.count("InviteMember") != 0 {
		t.Fatalf("gravou algo: %d escolas, %d eventos, %d convites", len(list), len(e.received), e.id.count("InviteMember"))
	}
	repo.insertErr = nil
	if _, err := e.svc.CreateSchool(ctx, "ops", in); err != nil {
		t.Fatal(err)
	}
	if list, _ := e.repo.ListSchools(ctx, store.SchoolFilter{}); len(list) != 1 || len(e.received) != 1 {
		t.Fatalf("nova tentativa: %d escolas, %d eventos", len(list), len(e.received))
	}
	// Falha ao apagar o ano órfão só vai para o log; o 409 da escola continua.
	repo.deleteErr = errors.New("banco caiu")
	in.Document = "11222333000181"
	_, _ = e.svc.CreateSchool(ctx, "ops", in)
	in.Name = "Outra"
	_, err := e.svc.CreateSchool(ctx, "ops", in)
	wantKind(t, err, errs.Conflict)
	if repo.deleted != 1 {
		t.Fatalf("apagou %d vezes", repo.deleted)
	}
}

// FR-36: assinatura e vagas numa chamada a cada serviço.
func TestIntegrationListSchools(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	a := e.school(t, "Escola A")
	b := e.school(t, "Escola B")
	e.billing.subs[a.id] = billingapi.Subscription{SchoolID: a.id, PlanCode: "PADRAO", Status: billingapi.StatusActive, TeacherSeats: 10}
	e.seats.used[a.id] = 4
	list, err := e.svc.ListSchools(ctx, store.SchoolFilter{})
	if err != nil || len(list) != 2 {
		t.Fatal(list, err)
	}
	if list[0].School.ID != a.id || list[0].Subscription == nil || list[0].Subscription.TeacherSeats != 10 || list[0].UsedSeats != 4 {
		t.Fatalf("A = %+v", list[0])
	}
	if list[1].School.ID != b.id || list[1].Subscription != nil || list[1].UsedSeats != 0 {
		t.Fatalf("B = %+v", list[1])
	}
	if e.billing.count("GetSubscriptions") != 1 || e.seats.count("UsedTeacherSeats") != 1 {
		t.Fatal("mais de uma chamada por serviço")
	}
	_, err = e.svc.ListSchools(ctx, store.SchoolFilter{Status: "TRIAL"})
	wantKind(t, err, errs.Invalid)
	e.billing.reset()
	if list, _ := e.svc.ListSchools(ctx, store.SchoolFilter{Query: "nada"}); len(list) != 0 || e.billing.count("GetSubscriptions") != 0 {
		t.Fatal("lista vazia chamou o billing")
	}
	// Sem billing nem contador (modo isolado).
	e.svc.Billing, e.svc.Seats = nil, nil
	if list, err := e.svc.ListSchools(ctx, store.SchoolFilter{}); err != nil || len(list) != 2 || list[0].Subscription != nil {
		t.Fatal(list, err)
	}
}

// FR-37 e §6.7.
func TestIntegrationCurrentSchool(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	f := e.school(t, "Escola A")
	for _, rc := range []reqctx.RequestContext{f.admin, f.coord, f.teacher} {
		if got, err := e.svc.CurrentSchool(ctx, rc); err != nil || got.ID != f.id {
			t.Fatalf("%s: %+v %v", rc.Role, got, err)
		}
	}
	for _, rc := range []reqctx.RequestContext{f.coord, f.teacher} {
		_, err := e.svc.UpdateCurrentSchool(ctx, rc, domain.SchoolChange{Name: ptr("Outra")})
		wantKind(t, err, errs.Forbidden)
	}
	got, err := e.svc.UpdateCurrentSchool(ctx, f.admin, domain.SchoolChange{Name: ptr("Escola Nova"), Document: ptr("11.444.777/0001-61")})
	if err != nil || got.Name != "Escola Nova" || got.Document != "11444777000161" {
		t.Fatal(got, err)
	}
	_, err = e.svc.UpdateCurrentSchool(ctx, f.admin, domain.SchoolChange{Document: ptr("1")})
	wantKind(t, err, errs.Invalid)
	_, err = e.svc.CurrentSchool(ctx, reqctx.RequestContext{UserID: "u", Role: reqctx.RoleSchoolAdmin})
	wantKind(t, err, errs.Forbidden)
	if ok, err := e.svc.SchoolExists(ctx, f.id); !ok || err != nil {
		t.Fatal(ok, err)
	}
}

// --- anos letivos -------------------------------------------------------------------------

// AC-44, FR-38..FR-40, AC-56 (coordenador abre ano).
func TestIntegrationAC44AcademicYears(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	f := e.school(t, "Escola A")

	_, err := e.svc.CreateAcademicYear(ctx, f.admin, 2026)
	wantKind(t, err, errs.Conflict) // repetido
	_, err = e.svc.CreateAcademicYear(ctx, f.coord, 2027)
	wantKind(t, err, errs.Forbidden) // AC-56
	_, err = e.svc.CreateAcademicYear(ctx, f.admin, 1999)
	wantKind(t, err, errs.Invalid)
	y27, err := e.svc.CreateAcademicYear(ctx, f.admin, 2027)
	if err != nil || y27.Status != domain.YearDraft {
		t.Fatal(y27, err)
	}
	_, err = e.svc.ActivateAcademicYear(ctx, f.admin, y27.ID)
	wantKind(t, err, errs.Conflict) // outro ACTIVE
	_, err = e.svc.CloseAcademicYear(ctx, f.coord, f.year)
	wantKind(t, err, errs.Forbidden)

	// Turma no ano DRAFT é permitida (FR-40).
	if _, err := e.svc.CreateClassGroup(ctx, f.coord, CreateClassGroupInput{AcademicYearID: y27.ID, GradeLevelID: grade1, Name: "Futura", Shift: domain.ShiftMorning}); err != nil {
		t.Fatalf("turma em DRAFT: %v", err)
	}
	if y, err := e.svc.CloseAcademicYear(ctx, f.admin, f.year); err != nil || y.Status != domain.YearClosed {
		t.Fatal(y, err)
	}
	if y, err := e.svc.ActivateAcademicYear(ctx, f.admin, y27.ID); err != nil || y.Status != domain.YearActive {
		t.Fatal(y, err)
	}
	_, err = e.svc.ActivateAcademicYear(ctx, f.admin, y27.ID)
	wantKind(t, err, errs.Conflict) // já ativo
	_, err = e.svc.CreateClassGroup(ctx, f.coord, CreateClassGroupInput{AcademicYearID: f.year, GradeLevelID: grade1, Name: "6A", Shift: domain.ShiftMorning})
	wantKind(t, err, errs.Conflict) // ano CLOSED

	list, err := e.svc.ListAcademicYears(ctx, f.teacher)
	if err != nil || len(list) != 2 || list[0].Year != 2027 {
		t.Fatal(list, err)
	}
	_, err = e.svc.ActivateAcademicYear(ctx, f.admin, newID())
	wantKind(t, err, errs.NotFound)
}

// --- turmas -------------------------------------------------------------------------------

// FR-41, FR-43: criação com carga padrão da matriz, professor e enriquecimento.
func TestIntegrationCreateClassGroup(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	f := e.school(t, "Escola A")
	v := e.group(t, f, " 1º  A ", domain.SubjectRequest{SubjectID: subMat, TeacherUserID: f.teacher.UserID}, domain.SubjectRequest{SubjectID: subPor, WeeklyLessons: ptr(0)})
	if v.Name != "1º A" || v.Grade != (GradeRef{ID: grade1, Code: "EF1_01", Name: "1º ano"}) || len(v.Subjects) != 2 {
		t.Fatalf("= %+v", v)
	}
	mat, por := v.Subjects[0], v.Subjects[1]
	if mat.Code != "MAT" || mat.Name != "Matemática" || mat.WeeklyLessons != 5 || mat.Teacher == nil || mat.Teacher.ID != f.teacher.UserID || mat.Teacher.Name == "" {
		t.Fatalf("MAT = %+v", mat)
	}
	if por.WeeklyLessons != 0 || por.Teacher != nil {
		t.Fatalf("POR = %+v", por)
	}
	// Sem disciplinas é permitido.
	if v := e.group(t, f, "1º B"); len(v.Subjects) != 0 || v.Subjects == nil {
		t.Fatalf("sem disciplinas = %#v", v.Subjects)
	}
	// Série inativa ou inexistente; ano de outra escola.
	for _, g := range []string{gradeOff, newID(), "x"} {
		_, err := e.svc.CreateClassGroup(ctx, f.coord, CreateClassGroupInput{AcademicYearID: f.year, GradeLevelID: g, Name: "Z", Shift: domain.ShiftMorning})
		if got := details(t, err); !reflect.DeepEqual(got, []string{"gradeLevelId:not_found"}) {
			t.Fatalf("série %s: %v", g, got)
		}
	}
	other := e.school(t, "Escola B")
	_, err := e.svc.CreateClassGroup(ctx, f.coord, CreateClassGroupInput{AcademicYearID: other.year, GradeLevelID: grade1, Name: "Z", Shift: domain.ShiftMorning})
	wantKind(t, err, errs.NotFound)
	_, err = e.svc.CreateClassGroup(ctx, f.coord, CreateClassGroupInput{Name: "", Shift: "X"})
	wantKind(t, err, errs.Invalid)
}

// AC-45: disciplina fora da matriz e inativa → 422 com details por disciplina (DO-03).
func TestIntegrationAC45Matrix(t *testing.T) {
	e := newEnv(t)
	f := e.school(t, "Escola A")
	_, err := e.svc.CreateClassGroup(context.Background(), f.coord, CreateClassGroupInput{
		AcademicYearID: f.year, GradeLevelID: grade1, Name: "1º A", Shift: domain.ShiftMorning,
		Subjects: []domain.SubjectRequest{{SubjectID: subMat}, {SubjectID: subFis}, {SubjectID: subIng}, {SubjectID: newID()}, {SubjectID: "x"}},
	})
	want := []string{"subjects[4].subjectId:invalid", "subjects[1].subjectId:NOT_IN_MATRIX", "subjects[2].subjectId:INACTIVE", "subjects[3].subjectId:NOT_FOUND"}
	if got := details(t, err); !reflect.DeepEqual(got, want) {
		t.Fatalf("= %v", got)
	}
	if list, _ := e.svc.ListClassGroups(context.Background(), f.coord, ListFilter{}); len(list) != 0 {
		t.Fatal("turma criada apesar do 422")
	}
}

// AC-46.
func TestIntegrationAC46Duplicates(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	f := e.school(t, "Escola A")
	e.group(t, f, "1º A")
	_, err := e.svc.CreateClassGroup(ctx, f.admin, CreateClassGroupInput{AcademicYearID: f.year, GradeLevelID: grade1, Name: " 1º   a ", Shift: domain.ShiftMorning})
	wantKind(t, err, errs.Conflict)
	_, err = e.svc.CreateClassGroup(ctx, f.admin, CreateClassGroupInput{AcademicYearID: f.year, GradeLevelID: grade1, Name: "1º C", Shift: domain.ShiftMorning,
		Subjects: []domain.SubjectRequest{{SubjectID: subMat}, {SubjectID: subMat}}})
	if got := details(t, err); !reflect.DeepEqual(got, []string{"subjects[1].subjectId:duplicate"}) {
		t.Fatalf("= %v", got)
	}
}

// AC-47: professor sem vínculo, de outra escola, suspenso, coordenador → 422 nos quatro.
func TestIntegrationAC47Teachers(t *testing.T) {
	e := newEnv(t)
	f := e.school(t, "Escola A")
	other := e.school(t, "Escola B")
	suspended := newID()
	e.id.member(suspended, f.id, identityapi.RoleTeacher, identityapi.StatusSuspended)
	invited := newID()
	e.id.member(invited, f.id, identityapi.RoleTeacher, identityapi.StatusInvited)
	_, err := e.svc.CreateClassGroup(context.Background(), f.coord, CreateClassGroupInput{
		AcademicYearID: f.year, GradeLevelID: grade1, Name: "1º A", Shift: domain.ShiftMorning,
		Subjects: []domain.SubjectRequest{
			{SubjectID: subMat, TeacherUserID: newID()},
			{SubjectID: subPor, TeacherUserID: other.teacher.UserID},
			{SubjectID: subCie, TeacherUserID: suspended},
			{SubjectID: subIng, TeacherUserID: f.coord.UserID},
		},
	})
	got := details(t, err)
	want := []string{"subjects[3].subjectId:INACTIVE", "subjects[0].teacherUserId:NOT_MEMBER", "subjects[1].teacherUserId:NOT_MEMBER",
		"subjects[2].teacherUserId:TEACHER_NOT_ACTIVE", "subjects[3].teacherUserId:NOT_TEACHER"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("= %v", got)
	}
	// Convidado também não pode; mesmo professor em duas disciplinas é conferido uma vez.
	e.id.reset()
	_, err = e.svc.CreateClassGroup(context.Background(), f.coord, CreateClassGroupInput{
		AcademicYearID: f.year, GradeLevelID: grade1, Name: "1º A", Shift: domain.ShiftMorning,
		Subjects: []domain.SubjectRequest{{SubjectID: subMat, TeacherUserID: invited}, {SubjectID: subPor, TeacherUserID: invited}, {SubjectID: subCie, TeacherUserID: "x"}},
	})
	if got := details(t, err); !reflect.DeepEqual(got, []string{"subjects[0].teacherUserId:TEACHER_NOT_ACTIVE", "subjects[1].teacherUserId:TEACHER_NOT_ACTIVE", "subjects[2].teacherUserId:invalid"}) {
		t.Fatalf("= %v", got)
	}
	if n := e.id.count("VerifyMembership"); n != 1 {
		t.Fatalf("VerifyMembership chamado %d vezes", n)
	}
}

// AC-48, FR-45: professor vê só as próprias turmas e disciplinas; turma alheia por ID → 404.
func TestIntegrationAC48TeacherVisibility(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	f := e.school(t, "Escola A")
	a := e.group(t, f, "1º A", domain.SubjectRequest{SubjectID: subMat, TeacherUserID: f.teacher.UserID}, domain.SubjectRequest{SubjectID: subPor, TeacherUserID: f.t2.UserID})
	b := e.group(t, f, "1º B", domain.SubjectRequest{SubjectID: subMat, TeacherUserID: f.t2.UserID})
	e.group(t, f, "1º C")

	list, err := e.svc.ListClassGroups(ctx, f.teacher, ListFilter{})
	if err != nil || len(list) != 1 || list[0].ID != a.ID || len(list[0].Subjects) != 1 || list[0].Subjects[0].SubjectID != subMat {
		t.Fatalf("professor = %+v %v", list, err)
	}
	if got, err := e.svc.GetClassGroup(ctx, f.teacher, a.ID); err != nil || len(got.Subjects) != 1 {
		t.Fatalf("GET própria: %+v %v", got, err)
	}
	_, err = e.svc.GetClassGroup(ctx, f.teacher, b.ID)
	wantKind(t, err, errs.NotFound)
	for _, rc := range []reqctx.RequestContext{f.coord, f.admin} {
		list, err := e.svc.ListClassGroups(ctx, rc, ListFilter{})
		if err != nil || len(list) != 3 || len(list[0].Subjects) != 2 {
			t.Fatalf("%s = %+v %v", rc.Role, list, err)
		}
	}
	// Professor sem turma nenhuma: lista vazia.
	lonely := reqctx.RequestContext{UserID: newID(), ActiveSchoolID: f.id, Role: reqctx.RoleTeacher}
	if list, err := e.svc.ListClassGroups(ctx, lonely, ListFilter{}); err != nil || len(list) != 0 {
		t.Fatal(list, err)
	}
	// Filtros: status ARCHIVED, ano de outra escola, status inválido.
	if _, err := e.svc.UpdateClassGroup(ctx, f.admin, b.ID, domain.ClassGroupChange{Status: ptr(domain.ClassGroupArchived)}); err != nil {
		t.Fatal(err)
	}
	if list, _ := e.svc.ListClassGroups(ctx, f.coord, ListFilter{Status: domain.ClassGroupArchived}); len(list) != 1 || list[0].ID != b.ID {
		t.Fatalf("arquivadas = %+v", list)
	}
	_, err = e.svc.ListClassGroups(ctx, f.coord, ListFilter{Status: "DELETED"})
	wantKind(t, err, errs.Invalid)
	other := e.school(t, "Escola B")
	_, err = e.svc.ListClassGroups(ctx, f.coord, ListFilter{AcademicYearID: other.year})
	wantKind(t, err, errs.NotFound)
	if list, err := e.svc.ListClassGroups(ctx, f.coord, ListFilter{AcademicYearID: f.year}); err != nil || len(list) != 2 {
		t.Fatal(list, err)
	}
	// Sem ano ativo: lista vazia.
	if _, err := e.svc.CloseAcademicYear(ctx, f.admin, f.year); err != nil {
		t.Fatal(err)
	}
	if list, err := e.svc.ListClassGroups(ctx, f.coord, ListFilter{}); err != nil || len(list) != 0 {
		t.Fatal(list, err)
	}
}

// AC-49.
func TestIntegrationAC49OtherSchool(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	a := e.school(t, "Escola A")
	b := e.school(t, "Escola B")
	g := e.group(t, b, "1º A")
	_, err := e.svc.GetClassGroup(ctx, a.admin, g.ID)
	wantKind(t, err, errs.NotFound)
	_, err = e.svc.ReplaceSubjects(ctx, a.admin, g.ID, nil)
	wantKind(t, err, errs.NotFound)
	_, err = e.svc.UpdateClassGroup(ctx, a.admin, g.ID, domain.ClassGroupChange{Name: ptr("x")})
	wantKind(t, err, errs.NotFound)
}

// AC-50, FR-46: tira Matemática e devolve; mesmo _id; evento com as ativas.
func TestIntegrationAC50ReplaceSubjects(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	f := e.school(t, "Escola A")
	g := e.group(t, f, "1º A", domain.SubjectRequest{SubjectID: subMat, TeacherUserID: f.teacher.UserID}, domain.SubjectRequest{SubjectID: subPor})
	before, _ := e.repo.SubjectsOf(ctx, f.id, []string{g.ID})
	matID := before[0].ID

	v, err := e.svc.ReplaceSubjects(ctx, f.coord, g.ID, []domain.SubjectRequest{{SubjectID: subPor}})
	if err != nil || len(v.Subjects) != 1 || v.Subjects[0].SubjectID != subPor {
		t.Fatal(v, err)
	}
	after, _ := e.repo.SubjectsOf(ctx, f.id, []string{g.ID})
	if len(after) != 2 || after[0].IsActive {
		t.Fatalf("inativada = %+v", after)
	}
	v, err = e.svc.ReplaceSubjects(ctx, f.coord, g.ID, []domain.SubjectRequest{{SubjectID: subMat, TeacherUserID: f.t2.UserID}, {SubjectID: subPor}})
	if err != nil || len(v.Subjects) != 2 || v.Subjects[0].Teacher.ID != f.t2.UserID || v.Subjects[0].WeeklyLessons != 5 {
		t.Fatal(v, err)
	}
	after, _ = e.repo.SubjectsOf(ctx, f.id, []string{g.ID})
	if len(after) != 2 || after[0].ID != matID || !after[0].IsActive {
		t.Fatalf("reativada = %+v", after)
	}
	want := []schoolapi.ClassGroupSubjectsUpdated{
		{SchoolID: f.id, ClassGroupID: g.ID, ActiveSubjectIDs: []string{subPor}},
		{SchoolID: f.id, ClassGroupID: g.ID, ActiveSubjectIDs: []string{subMat, subPor}},
	}
	if !reflect.DeepEqual(e.updated, want) {
		t.Fatalf("eventos = %+v", e.updated)
	}
	// Validações da FR-41 no PUT; turma arquivada e ano fechado → 409; professor → 403.
	_, err = e.svc.ReplaceSubjects(ctx, f.coord, g.ID, []domain.SubjectRequest{{SubjectID: subFis}})
	wantKind(t, err, errs.Invalid)
	_, err = e.svc.ReplaceSubjects(ctx, f.teacher, g.ID, nil)
	wantKind(t, err, errs.Forbidden)
	if _, err := e.svc.UpdateClassGroup(ctx, f.admin, g.ID, domain.ClassGroupChange{Status: ptr(domain.ClassGroupArchived)}); err != nil {
		t.Fatal(err)
	}
	_, err = e.svc.ReplaceSubjects(ctx, f.coord, g.ID, nil)
	wantKind(t, err, errs.Conflict)
	if _, err := e.svc.CloseAcademicYear(ctx, f.admin, f.year); err != nil {
		t.Fatal(err)
	}
	_, err = e.svc.ReplaceSubjects(ctx, f.coord, g.ID, nil)
	wantKind(t, err, errs.Conflict)
	_, err = e.svc.UpdateClassGroup(ctx, f.admin, g.ID, domain.ClassGroupChange{Status: ptr(domain.ClassGroupActive)})
	wantKind(t, err, errs.Conflict) // FR-40: ano CLOSED é só leitura
}

// FR-47, AC-56: coordenador renomeia mas não arquiva; professor não cria.
func TestIntegrationAC56Permissions(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	f := e.school(t, "Escola A")
	g := e.group(t, f, "1º A", domain.SubjectRequest{SubjectID: subMat, TeacherUserID: f.teacher.UserID})
	e.group(t, f, "1º B")

	_, err := e.svc.CreateClassGroup(ctx, f.teacher, CreateClassGroupInput{AcademicYearID: f.year, GradeLevelID: grade1, Name: "X", Shift: domain.ShiftMorning})
	wantKind(t, err, errs.Forbidden)
	_, err = e.svc.UpdateClassGroup(ctx, f.coord, g.ID, domain.ClassGroupChange{Status: ptr(domain.ClassGroupArchived)})
	wantKind(t, err, errs.Forbidden)
	_, err = e.svc.UpdateClassGroup(ctx, f.teacher, g.ID, domain.ClassGroupChange{Name: ptr("X")})
	wantKind(t, err, errs.Forbidden)
	_, err = e.svc.UpdateClassGroup(ctx, reqctx.RequestContext{Role: reqctx.RoleSchoolAdmin}, g.ID, domain.ClassGroupChange{Name: ptr("X")})
	wantKind(t, err, errs.Forbidden)

	v, err := e.svc.UpdateClassGroup(ctx, f.coord, g.ID, domain.ClassGroupChange{Name: ptr("1º Z"), Shift: ptr(domain.ShiftEvening)})
	if err != nil || v.Name != "1º Z" || v.Shift != domain.ShiftEvening || len(v.Subjects) != 1 {
		t.Fatal(v, err)
	}
	_, err = e.svc.UpdateClassGroup(ctx, f.coord, g.ID, domain.ClassGroupChange{Name: ptr("1º b"), Shift: ptr(domain.ShiftMorning)})
	wantKind(t, err, errs.Conflict)
	_, err = e.svc.UpdateClassGroup(ctx, f.coord, g.ID, domain.ClassGroupChange{})
	wantKind(t, err, errs.Invalid)
}

// AC-51, AC-57: SchoolClient.ValidateClassSubjectAccess.
func TestIntegrationAC51SubjectAccess(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	f := e.school(t, "Escola A")
	g := e.group(t, f, "1º A", domain.SubjectRequest{SubjectID: subMat, TeacherUserID: f.teacher.UserID}, domain.SubjectRequest{SubjectID: subPor, TeacherUserID: f.t2.UserID}, domain.SubjectRequest{SubjectID: subCie})
	arch := e.group(t, f, "1º B", domain.SubjectRequest{SubjectID: subMat, TeacherUserID: f.teacher.UserID})
	if _, err := e.svc.UpdateClassGroup(ctx, f.admin, arch.ID, domain.ClassGroupChange{Status: ptr(domain.ClassGroupArchived)}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.ReplaceSubjects(ctx, f.coord, g.ID, []domain.SubjectRequest{{SubjectID: subMat, TeacherUserID: f.teacher.UserID}, {SubjectID: subPor, TeacherUserID: f.t2.UserID}}); err != nil {
		t.Fatal(err)
	}
	other := e.school(t, "Escola B")
	var client schoolapi.SchoolClient = e.svc
	cases := []struct {
		name                     string
		school, group, subj, usr string
		role                     reqctx.Role
		want                     errs.Kind // Internal = sucesso
	}{
		{"coordenador", f.id, g.ID, subPor, f.coord.UserID, reqctx.RoleCoordinator, errs.Internal},
		{"admin", f.id, g.ID, subMat, f.admin.UserID, reqctx.RoleSchoolAdmin, errs.Internal},
		{"professor da disciplina", f.id, g.ID, subMat, f.teacher.UserID, reqctx.RoleTeacher, errs.Internal},
		{"AC-57 professor de POR pede MAT", f.id, g.ID, subMat, f.t2.UserID, reqctx.RoleTeacher, errs.Forbidden},
		{"turma arquivada", f.id, arch.ID, subMat, f.coord.UserID, reqctx.RoleCoordinator, errs.NotFound},
		{"disciplina inativa", f.id, g.ID, subCie, f.coord.UserID, reqctx.RoleCoordinator, errs.NotFound},
		{"disciplina fora da turma", f.id, g.ID, subFis, f.coord.UserID, reqctx.RoleCoordinator, errs.NotFound},
		{"turma de outra escola", other.id, g.ID, subMat, f.coord.UserID, reqctx.RoleCoordinator, errs.NotFound},
		{"turma inexistente", f.id, newID(), subMat, f.coord.UserID, reqctx.RoleCoordinator, errs.NotFound},
	}
	for _, c := range cases {
		got, err := client.ValidateClassSubjectAccess(ctx, c.school, c.group, c.subj, c.usr, string(c.role))
		if c.want == errs.Internal {
			if err != nil || got.GradeLevelID != grade1 || got.AcademicYearID != f.year {
				t.Errorf("%s: %+v %v", c.name, got, err)
			}
			continue
		}
		if !errs.Is(err, c.want) {
			t.Errorf("%s: %v, quero %v", c.name, err, c.want)
		}
	}
}

// NF-08: listar 30 turmas faz 1 chamada de séries, 1 de disciplinas e 1 de usuários.
func TestIntegrationNF08FixedCalls(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	f := e.school(t, "Escola A")
	for i := 0; i < 30; i++ {
		teacher := newID()
		e.id.member(teacher, f.id, identityapi.RoleTeacher, identityapi.StatusActive)
		e.id.users[teacher] = identityapi.User{ID: teacher, Name: fmt.Sprintf("Prof %d", i)}
		e.group(t, f, fmt.Sprintf("Turma %02d", i), domain.SubjectRequest{SubjectID: subMat, TeacherUserID: teacher}, domain.SubjectRequest{SubjectID: subPor, TeacherUserID: f.teacher.UserID})
	}
	e.curr.reset()
	e.id.reset()
	list, err := e.svc.ListClassGroups(ctx, f.coord, ListFilter{})
	if err != nil || len(list) != 30 {
		t.Fatal(len(list), err)
	}
	calls := map[string]int{
		"GetGradeLevelsByIDs": e.curr.count("GetGradeLevelsByIDs"),
		"GetSubjectsByIDs":    e.curr.count("GetSubjectsByIDs"),
		"GetUsersByIDs":       e.id.count("GetUsersByIDs"),
		"VerifyMembership":    e.id.count("VerifyMembership"),
	}
	if !reflect.DeepEqual(calls, map[string]int{"GetGradeLevelsByIDs": 1, "GetSubjectsByIDs": 1, "GetUsersByIDs": 1, "VerifyMembership": 0}) {
		t.Fatalf("chamadas = %v", calls)
	}
	names := []string{}
	for _, v := range list {
		names = append(names, v.Subjects[0].Teacher.Name)
	}
	if !sort.StringsAreSorted([]string{list[0].Name, list[1].Name}) || names[0] != "Prof 0" {
		t.Fatalf("ordem/nomes: %v", names[:3])
	}
}

// FR-55: vagas da escola ativa; professor não vê.
func TestIntegrationSeatUsage(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	f := e.school(t, "Escola A")
	e.billing.subs[f.id] = billingapi.Subscription{SchoolID: f.id, TeacherSeats: 3}
	e.seats.used[f.id] = 5 // reduziu abaixo do ocupado (FR-53)
	for _, rc := range []reqctx.RequestContext{f.admin, f.coord} {
		if got, err := e.svc.SeatUsage(ctx, rc); err != nil || got != (SeatsView{TeacherSeats: 3, Used: 5, Available: 0}) {
			t.Fatalf("%s: %+v %v", rc.Role, got, err)
		}
	}
	e.seats.used[f.id] = 1
	if got, _ := e.svc.SeatUsage(ctx, f.admin); got.Available != 2 {
		t.Fatalf("= %+v", got)
	}
	_, err := e.svc.SeatUsage(ctx, f.teacher)
	wantKind(t, err, errs.Forbidden)
	e.svc.Billing, e.svc.Seats = nil, nil
	if got, err := e.svc.SeatUsage(ctx, f.admin); err != nil || got != (SeatsView{}) {
		t.Fatal(got, err)
	}
}

// failingStatus falha a gravação do status, para provar que o erro volta ao bus.
type failingStatus struct{ *store.Repo }

func (failingStatus) SetSchoolStatus(context.Context, string, domain.SchoolStatus, time.Time) error {
	return errors.New("banco caiu")
}

// FR-56, AC-54 (lado da escola): o status acompanha a assinatura pelo bus.
func TestIntegrationMirrorSubscriptionStatus(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.svc.SubscribeMirror(e.bus)
	f := e.school(t, "Escola A")
	other := e.school(t, "Escola B")
	publish := func(schoolID, status string) error {
		return events.Publish(ctx, e.bus, billingapi.TopicSubscriptionUpdated, newID(),
			billingapi.SubscriptionUpdated{SchoolID: schoolID, PlanCode: "PADRAO", Status: status, TeacherSeats: 10})
	}
	statusOf := func(id string) domain.SchoolStatus {
		s, err := e.repo.SchoolByID(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		return s.Status
	}
	steps := []struct {
		status string
		want   domain.SchoolStatus
	}{
		{billingapi.StatusSuspended, domain.SchoolSuspended},
		{billingapi.StatusActive, domain.SchoolActive},
		{billingapi.StatusCanceled, domain.SchoolSuspended},
		{billingapi.StatusPastDue, domain.SchoolActive},
	}
	for _, st := range steps {
		e.clock.Advance(time.Minute)
		if err := publish(f.id, st.status); err != nil {
			t.Fatal(err)
		}
		if got := statusOf(f.id); got != st.want {
			t.Fatalf("%s → %s, quero %s", st.status, got, st.want)
		}
	}
	if statusOf(other.id) != domain.SchoolActive {
		t.Fatal("espelho mexeu em outra escola")
	}
	// Status desconhecido e escola inexistente: nada muda, sem erro.
	if err := publish(f.id, "TRIALING"); err != nil || statusOf(f.id) != domain.SchoolActive {
		t.Fatal(err)
	}
	if err := publish(newID(), billingapi.StatusSuspended); err != nil {
		t.Fatal(err)
	}
	// A listagem do backoffice filtra pelo status espelhado.
	_ = publish(other.id, billingapi.StatusSuspended)
	list, _ := e.svc.ListSchools(ctx, store.SchoolFilter{Status: domain.SchoolSuspended})
	if len(list) != 1 || list[0].School.ID != other.id {
		t.Fatalf("suspensas = %+v", list)
	}
	// Erro do banco volta ao bus (o assinante falha e aparece no log).
	e.svc.Repo = failingStatus{e.repo}
	if err := e.svc.HandleSubscriptionUpdated(ctx, events.Envelope[billingapi.SubscriptionUpdated]{Payload: billingapi.SubscriptionUpdated{SchoolID: f.id, Status: billingapi.StatusSuspended}}); err == nil {
		t.Fatal("erro do banco engolido")
	}
}
