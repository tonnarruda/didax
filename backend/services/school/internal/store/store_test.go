package store

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/tonnarruda/didax/backend/services/school/internal/domain"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/events"
	"github.com/tonnarruda/didax/backend/shared/mongox/mongotest"
)

var t0 = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

func newRepo(t *testing.T) (*Repo, *mongo.Database) {
	t.Helper()
	db := mongotest.Database(t)
	r := New(db)
	if err := r.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	return r, db
}

func newID() string { return bson.NewObjectID().Hex() }

func wantKind(t *testing.T, err error, k errs.Kind, msg string) {
	t.Helper()
	e, ok := errs.As(err)
	if !ok || e.Kind != k || (msg != "" && e.Message != msg) {
		t.Fatalf("erro = %v, quero %v %q", err, k, msg)
	}
}

func school(t *testing.T, r *Repo, name, document string, outbox ...OutboxEvent) domain.School {
	t.Helper()
	s, err := r.CreateSchool(context.Background(), domain.School{
		Name: name, Document: document, Status: domain.SchoolActive, CreatedBy: "ops", CreatedAt: t0, UpdatedAt: t0,
	}, outbox)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestIntegrationIndexes(t *testing.T) {
	r, db := newRepo(t)
	if err := r.EnsureIndexes(context.Background()); err != nil {
		t.Fatalf("2ª execução: %v", err)
	}
	want := map[string][]string{
		CollSchools:       {"document_1 unique partial", "status_1", "outbox.pending_1 partial"},
		CollAcademicYears: {"schoolId_1_year_1 unique", "schoolId_1_status_1", "schoolId_1_activeYear unique partial"},
		CollClassGroups:   {"schoolId_1_academicYearId_1_gradeLevelId_1_nameKey_1_shift_1 unique", "schoolId_1_academicYearId_1_status_1"},
		CollGroupSubjects: {"classGroupId_1_subjectId_1 unique", "schoolId_1_teacherUserId_1", "schoolId_1_classGroupId_1"},
	}
	for coll, idx := range want {
		cur, err := db.Collection(coll).Indexes().List(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		var specs []bson.M
		_ = cur.All(context.Background(), &specs)
		got := map[string]bool{}
		for _, s := range specs {
			name := s["name"].(string)
			if u, _ := s["unique"].(bool); u {
				name += " unique"
			}
			if _, ok := s["partialFilterExpression"]; ok {
				name += " partial"
			}
			got[name] = true
		}
		for _, w := range idx {
			if !got[w] {
				t.Errorf("%s: falta %q (tem %v)", coll, w, got)
			}
		}
	}
}

// --- escolas -----------------------------------------------------------------------------

// FR-35, AC-43: CNPJ único; escolas sem CNPJ não colidem entre si.
func TestIntegrationSchools(t *testing.T) {
	r, _ := newRepo(t)
	ctx := context.Background()
	a := school(t, r, "Colégio Ágape", "11222333000181")
	school(t, r, "Escola Sem CNPJ 1", "")
	b := school(t, r, "Escola Sem CNPJ 2", "")

	_, err := r.CreateSchool(ctx, domain.School{Name: "Outra", Document: "11222333000181", Status: domain.SchoolActive}, nil)
	wantKind(t, err, errs.Conflict, MsgDocumentTaken)

	got, err := r.SchoolByID(ctx, a.ID)
	if err != nil || got != a {
		t.Fatalf("SchoolByID = %+v, %v", got, err)
	}
	for _, id := range []string{newID(), "mal-formado"} {
		_, err := r.SchoolByID(ctx, id)
		wantKind(t, err, errs.NotFound, MsgSchoolNotFound)
		if ok, err := r.SchoolExists(ctx, id); ok || err != nil {
			t.Fatalf("SchoolExists(%s) = %v, %v", id, ok, err)
		}
	}
	if ok, err := r.SchoolExists(ctx, a.ID); !ok || err != nil {
		t.Fatalf("SchoolExists = %v, %v", ok, err)
	}

	// PATCH: CNPJ de outra escola → 409; apagar o CNPJ libera para outra escola.
	b.Document, b.UpdatedAt = "11222333000181", t0.Add(time.Hour)
	wantKind(t, r.UpdateSchool(ctx, b), errs.Conflict, MsgDocumentTaken)
	a.Name, a.Document, a.UpdatedAt = "Colégio Ágape II", "", t0.Add(time.Hour)
	if err := r.UpdateSchool(ctx, a); err != nil {
		t.Fatal(err)
	}
	if err := r.UpdateSchool(ctx, b); err != nil {
		t.Fatalf("CNPJ liberado: %v", err)
	}
	if got, _ := r.SchoolByID(ctx, a.ID); got.Name != "Colégio Ágape II" || got.Document != "" {
		t.Fatalf("depois do PATCH: %+v", got)
	}
	wantKind(t, r.UpdateSchool(ctx, domain.School{ID: newID(), Name: "X"}), errs.NotFound, MsgSchoolNotFound)

	// FR-56.
	later := t0.Add(2 * time.Hour)
	if err := r.SetSchoolStatus(ctx, a.ID, domain.SchoolSuspended, later); err != nil {
		t.Fatal(err)
	}
	if err := r.SetSchoolStatus(ctx, a.ID, domain.SchoolSuspended, later.Add(time.Hour)); err != nil {
		t.Fatalf("mesmo status: %v", err)
	}
	if got, _ := r.SchoolByID(ctx, a.ID); got.Status != domain.SchoolSuspended || !got.UpdatedAt.Equal(later) {
		t.Fatalf("status = %+v", got)
	}
	wantKind(t, r.SetSchoolStatus(ctx, newID(), domain.SchoolActive, later), errs.NotFound, MsgSchoolNotFound)
}

// FR-36: filtro por status, busca no nome (sem caixa nem acento) e no CNPJ, ordem de português.
func TestIntegrationListSchools(t *testing.T) {
	r, _ := newRepo(t)
	ctx := context.Background()
	school(t, r, "escola Zeta", "")
	agape := school(t, r, "Colégio Ágape", "11222333000181")
	school(t, r, "Colégio Beta", "11444777000161")
	school(t, r, "Abc (Unidade 1)", "")
	names := func(f SchoolFilter) []string {
		t.Helper()
		list, err := r.ListSchools(ctx, f)
		if err != nil {
			t.Fatal(err)
		}
		out := []string{}
		for _, s := range list {
			out = append(out, s.Name)
		}
		return out
	}
	if got := names(SchoolFilter{}); !reflect.DeepEqual(got, []string{"Abc (Unidade 1)", "Colégio Ágape", "Colégio Beta", "escola Zeta"}) {
		t.Fatalf("ordem = %v", got)
	}
	cases := map[string][]string{
		"colegio":     {"Colégio Ágape", "Colégio Beta"},
		"ÁGAPE":       {"Colégio Ágape"},
		"11.222.333":  {"Colégio Ágape"},
		"0001-61":     {"Colégio Beta"},
		"(Unidade":    {"Abc (Unidade 1)"}, // regex escapada
		".*":          {},
		"inexistente": {},
	}
	for q, want := range cases {
		if got := names(SchoolFilter{Query: q}); !reflect.DeepEqual(got, want) {
			t.Errorf("q=%q → %v, quero %v", q, got, want)
		}
	}
	_ = r.SetSchoolStatus(ctx, agape.ID, domain.SchoolSuspended, t0)
	if got := names(SchoolFilter{Status: domain.SchoolSuspended}); !reflect.DeepEqual(got, []string{"Colégio Ágape"}) {
		t.Fatalf("status = %v", got)
	}
}

// --- outbox (BR-36) -------------------------------------------------------------------------

func event(id string, at time.Time) OutboxEvent {
	return OutboxEvent{EventID: id, Type: "SchoolCreated", Payload: json.RawMessage(`{"schoolId":"x","teacherSeats":10}`), CreatedAt: at}
}

func TestIntegrationOutbox(t *testing.T) {
	r, db := newRepo(t)
	ctx := context.Background()
	a := school(t, r, "Escola A", "", event("ev-a", t0.Add(time.Minute)))
	b := school(t, r, "Escola B", "", event("ev-b", t0))
	school(t, r, "Escola C", "") // sem evento

	pending, err := r.Pending(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	want := []events.PendingEvent{
		{EventID: "ev-b", Type: "SchoolCreated", Payload: json.RawMessage(`{"schoolId":"x","teacherSeats":10}`), OwnerID: b.ID},
		{EventID: "ev-a", Type: "SchoolCreated", Payload: json.RawMessage(`{"schoolId":"x","teacherSeats":10}`), OwnerID: a.ID},
	}
	if !reflect.DeepEqual(pending, want) {
		t.Fatalf("Pending = %+v", pending)
	}
	if p, _ := r.Pending(ctx, 1); len(p) != 1 || p[0].EventID != "ev-b" {
		t.Fatalf("limit: %+v", p)
	}

	// Falha: soma tentativa e guarda o motivo; continua pendente.
	if err := r.MarkFailed(ctx, pending[0], t0, "billing fora"); err != nil {
		t.Fatal(err)
	}
	_ = r.MarkFailed(ctx, pending[0], t0, "billing fora de novo")
	pending, _ = r.Pending(ctx, 10)
	if len(pending) != 2 || pending[0].Attempts != 2 {
		t.Fatalf("depois da falha: %+v", pending)
	}

	// Publicado: sai dos pendentes; marcar de novo não faz nada.
	pubAt := t0.Add(time.Hour)
	if err := r.MarkPublished(ctx, pending[0], pubAt); err != nil {
		t.Fatal(err)
	}
	if err := r.MarkPublished(ctx, pending[0], pubAt.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	pending, _ = r.Pending(ctx, 10)
	if len(pending) != 1 || pending[0].EventID != "ev-a" {
		t.Fatalf("depois de publicar: %+v", pending)
	}
	var raw schoolDoc
	if err := db.Collection(CollSchools).FindOne(ctx, bson.M{"name": "Escola B"}).Decode(&raw); err != nil {
		t.Fatal(err)
	}
	if ev := raw.Outbox[0]; ev.Pending || ev.Attempts != 2 || ev.LastError != "billing fora de novo" || !ev.PublishedAt.Equal(pubAt) {
		t.Fatalf("documento = %+v", ev)
	}

	// O schoolByID não devolve o outbox nem quebra por causa dele.
	if got, err := r.SchoolByID(ctx, b.ID); err != nil || got.Name != "Escola B" {
		t.Fatal(got, err)
	}
	// Dono mal formado é erro interno, não pânico.
	wantKind(t, r.MarkPublished(ctx, events.PendingEvent{OwnerID: "x"}, t0), errs.Internal, "")
	wantKind(t, r.MarkFailed(ctx, events.PendingEvent{OwnerID: "x"}, t0, ""), errs.Internal, "")
}

// BR-36: o despachante de verdade sobre o store de verdade.
func TestIntegrationOutboxWithDispatcher(t *testing.T) {
	r, _ := newRepo(t)
	ctx := context.Background()
	s := school(t, r, "Escola A", "", event("ev-1", t0))
	bus := events.NewMemoryBus(fixedClock{})
	fail := true
	var got []string
	events.Subscribe(bus, events.Topic[json.RawMessage]{Name: "SchoolCreated"}, "billing", func(_ context.Context, e events.Envelope[json.RawMessage]) error {
		if fail {
			return fmt.Errorf("fora do ar")
		}
		got = append(got, e.EventID)
		return nil
	})
	d := events.NewDispatcher(bus, fixedClock{}, time.Hour, r)
	if res, err := d.RunOnce(ctx); err != nil || res.Failed != 1 {
		t.Fatalf("1ª rodada: %+v, %v", res, err)
	}
	fail = false
	if res, err := d.RunOnce(ctx); err != nil || res.Published != 1 {
		t.Fatalf("2ª rodada: %+v, %v", res, err)
	}
	if res, _ := d.RunOnce(ctx); res.Published != 0 {
		t.Fatal("publicou de novo")
	}
	if !reflect.DeepEqual(got, []string{"ev-1"}) {
		t.Fatalf("entregas = %v (escola %s)", got, s.ID)
	}
}

type fixedClock struct{}

func (fixedClock) Now() time.Time { return t0 }

// --- anos letivos ------------------------------------------------------------------------------

func year(t *testing.T, r *Repo, schoolID string, y int, status domain.YearStatus) domain.AcademicYear {
	t.Helper()
	got, err := r.InsertAcademicYear(context.Background(), domain.AcademicYear{SchoolID: schoolID, Year: y, Status: status, CreatedAt: t0, UpdatedAt: t0})
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// FR-38, FR-39, AC-44, D-23.
func TestIntegrationAcademicYears(t *testing.T) {
	r, _ := newRepo(t)
	ctx := context.Background()
	a, b := newID(), newID()
	y26 := year(t, r, a, 2026, domain.YearActive)
	y27 := year(t, r, a, 2027, domain.YearDraft)
	year(t, r, b, 2026, domain.YearActive) // outra escola: sem colisão

	_, err := r.InsertAcademicYear(ctx, domain.AcademicYear{SchoolID: a, Year: 2026, Status: domain.YearDraft})
	wantKind(t, err, errs.Conflict, MsgYearTaken)
	_, err = r.InsertAcademicYear(ctx, domain.AcademicYear{SchoolID: a, Year: 2028, Status: domain.YearActive})
	wantKind(t, err, errs.Conflict, MsgOtherYearOpen)

	list, err := r.ListAcademicYears(ctx, a)
	if err != nil || len(list) != 2 || list[0].Year != 2027 || list[1].Year != 2026 {
		t.Fatalf("lista = %+v, %v", list, err)
	}
	if got, found, err := r.ActiveAcademicYear(ctx, a); err != nil || !found || got.ID != y26.ID {
		t.Fatalf("ativo = %+v %v %v", got, found, err)
	}
	if _, found, err := r.ActiveAcademicYear(ctx, newID()); found || err != nil {
		t.Fatalf("sem ativo: %v %v", found, err)
	}

	// Ativar o 2027 com o 2026 ativo: o índice barra mesmo sem a conferência do domínio.
	y27.Status = domain.YearActive
	wantKind(t, r.UpdateAcademicYearStatus(ctx, y27, domain.YearDraft), errs.Conflict, MsgOtherYearOpen)
	// Fecha o 2026 e ativa o 2027.
	y26.Status = domain.YearClosed
	if err := r.UpdateAcademicYearStatus(ctx, y26, domain.YearActive); err != nil {
		t.Fatal(err)
	}
	if err := r.UpdateAcademicYearStatus(ctx, y27, domain.YearDraft); err != nil {
		t.Fatal(err)
	}
	// Transição a partir de um status que já mudou.
	wantKind(t, r.UpdateAcademicYearStatus(ctx, y27, domain.YearDraft), errs.Conflict, MsgYearChanged)

	if err := r.DeleteAcademicYear(ctx, b, y27.ID); err != nil {
		t.Fatalf("apagar de outra escola não é erro: %v", err)
	}
	if got, err := r.AcademicYearByID(ctx, a, y27.ID); err != nil || got.Status != domain.YearActive {
		t.Fatalf("ByID = %+v %v", got, err)
	}
	for _, c := range [][2]string{{b, y27.ID}, {a, newID()}, {a, "x"}, {"x", y27.ID}} {
		_, err := r.AcademicYearByID(ctx, c[0], c[1])
		wantKind(t, err, errs.NotFound, MsgYearNotFound)
	}
	extra := year(t, r, a, 2040, domain.YearDraft)
	if err := r.DeleteAcademicYear(ctx, a, extra.ID); err != nil {
		t.Fatal(err)
	}
	_, err = r.AcademicYearByID(ctx, a, extra.ID)
	wantKind(t, err, errs.NotFound, MsgYearNotFound)
	wantKind(t, r.DeleteAcademicYear(ctx, a, "x"), errs.NotFound, MsgYearNotFound)
	wantKind(t, r.DeleteAcademicYear(ctx, "x", extra.ID), errs.NotFound, MsgYearNotFound)
}

// D-23: dois pedidos simultâneos de ativação; só um vence.
func TestIntegrationOneActiveYearUnderRace(t *testing.T) {
	r, _ := newRepo(t)
	ctx := context.Background()
	s := newID()
	var drafts []domain.AcademicYear
	for y := 2030; y < 2040; y++ {
		drafts = append(drafts, year(t, r, s, y, domain.YearDraft))
	}
	var wg sync.WaitGroup
	results := make([]error, len(drafts))
	for i, d := range drafts {
		wg.Add(1)
		go func() {
			defer wg.Done()
			d.Status = domain.YearActive
			results[i] = r.UpdateAcademicYearStatus(ctx, d, domain.YearDraft)
		}()
	}
	wg.Wait()
	ok := 0
	for _, err := range results {
		if err == nil {
			ok++
		} else {
			wantKind(t, err, errs.Conflict, MsgOtherYearOpen)
		}
	}
	if ok != 1 {
		t.Fatalf("%d ativações venceram", ok)
	}
}

// --- turmas e disciplinas -------------------------------------------------------------------

type fixture struct {
	school, year, grade string
}

func group(t *testing.T, r *Repo, f fixture, name string, shift domain.Shift) domain.ClassGroup {
	t.Helper()
	cg, err := domain.NewClassGroup(domain.NewClassGroupInput{SchoolID: f.school, AcademicYearID: f.year, GradeLevelID: f.grade, Name: name, Shift: shift}, t0)
	if err != nil {
		t.Fatal(err)
	}
	got, err := r.InsertClassGroup(context.Background(), cg)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// FR-41, FR-42, FR-47, AC-46, AC-49.
func TestIntegrationClassGroups(t *testing.T) {
	r, _ := newRepo(t)
	ctx := context.Background()
	f := fixture{newID(), newID(), newID()}
	a := group(t, r, f, "6º A", domain.ShiftMorning)
	group(t, r, f, "6º A", domain.ShiftAfternoon) // outro turno
	b := group(t, r, f, "6º B", domain.ShiftMorning)

	dup, _ := domain.NewClassGroup(domain.NewClassGroupInput{SchoolID: f.school, AcademicYearID: f.year, GradeLevelID: f.grade, Name: " 6º  a ", Shift: domain.ShiftMorning}, t0)
	_, err := r.InsertClassGroup(ctx, dup)
	wantKind(t, err, errs.Conflict, MsgClassGroupDup)
	_, err = r.InsertClassGroup(ctx, domain.ClassGroup{SchoolID: f.school, AcademicYearID: "x", GradeLevelID: f.grade})
	wantKind(t, err, errs.Invalid, "")

	// Renomear para um nome que já existe → 409.
	b.Name, b.NameKey = "6º A", "6º a"
	wantKind(t, r.UpdateClassGroup(ctx, b), errs.Conflict, MsgClassGroupDup)
	b.Name, b.NameKey, b.Status = "6º C", "6º c", domain.ClassGroupArchived
	if err := r.UpdateClassGroup(ctx, b); err != nil {
		t.Fatal(err)
	}
	other := b
	other.SchoolID = newID()
	wantKind(t, r.UpdateClassGroup(ctx, other), errs.NotFound, MsgClassGroupNotFound)

	if got, err := r.ClassGroupByID(ctx, f.school, b.ID); err != nil || got.Name != "6º C" || got.Status != domain.ClassGroupArchived {
		t.Fatalf("ByID = %+v %v", got, err)
	}
	// AC-49: turma de outra escola → 404.
	for _, c := range [][2]string{{newID(), a.ID}, {f.school, newID()}, {f.school, "x"}} {
		_, err := r.ClassGroupByID(ctx, c[0], c[1])
		wantKind(t, err, errs.NotFound, MsgClassGroupNotFound)
	}

	list := func(flt ClassGroupFilter) []string {
		t.Helper()
		got, err := r.ListClassGroups(ctx, flt)
		if err != nil {
			t.Fatal(err)
		}
		out := []string{}
		for _, g := range got {
			out = append(out, g.Name+"/"+string(g.Shift))
		}
		return out
	}
	if got := list(ClassGroupFilter{SchoolID: f.school}); !reflect.DeepEqual(got, []string{"6º A/AFTERNOON", "6º A/MORNING", "6º C/MORNING"}) {
		t.Fatalf("todas = %v", got)
	}
	if got := list(ClassGroupFilter{SchoolID: f.school, AcademicYearID: f.year, Status: domain.ClassGroupActive}); len(got) != 2 {
		t.Fatalf("ativas = %v", got)
	}
	if got := list(ClassGroupFilter{SchoolID: f.school, AcademicYearID: newID()}); len(got) != 0 {
		t.Fatalf("outro ano = %v", got)
	}
	if got := list(ClassGroupFilter{SchoolID: f.school, IDs: []string{a.ID}}); !reflect.DeepEqual(got, []string{"6º A/MORNING"}) {
		t.Fatalf("por IDs = %v", got)
	}
	if got := list(ClassGroupFilter{SchoolID: f.school, IDs: []string{}}); len(got) != 0 {
		t.Fatalf("IDs vazio = %v", got)
	}
	if got := list(ClassGroupFilter{SchoolID: newID()}); len(got) != 0 {
		t.Fatalf("outra escola = %v", got)
	}
	_, err = r.ListClassGroups(ctx, ClassGroupFilter{SchoolID: f.school, AcademicYearID: "x"})
	wantKind(t, err, errs.Invalid, "")
}

func seq() func() string { return func() string { return newID() } }

// FR-46, AC-50, D-24: o plano do domínio gravado; mesmo _id ao reativar.
func TestIntegrationSubjects(t *testing.T) {
	r, _ := newRepo(t)
	ctx := context.Background()
	f := fixture{newID(), newID(), newID()}
	cg := group(t, r, f, "6º A", domain.ShiftMorning)
	other := group(t, r, f, "6º B", domain.ShiftMorning)
	mat, por, teacher, teacher2 := newID(), newID(), newID(), newID()

	plan := domain.PlanSubjects(cg, nil, []domain.ResolvedSubject{{SubjectID: mat, TeacherUserID: teacher, WeeklyLessons: 5}, {SubjectID: por, WeeklyLessons: 4}}, t0, seq())
	if err := r.SaveSubjects(ctx, plan.Upserts); err != nil {
		t.Fatal(err)
	}
	if err := r.SaveSubjects(ctx, domain.PlanSubjects(other, nil, []domain.ResolvedSubject{{SubjectID: mat, TeacherUserID: teacher2, WeeklyLessons: 3}}, t0, seq()).Upserts); err != nil {
		t.Fatal(err)
	}
	current, err := r.SubjectsOf(ctx, f.school, []string{cg.ID})
	if err != nil || !reflect.DeepEqual(current, plan.Upserts) {
		t.Fatalf("SubjectsOf = %+v, %v\nquero %+v", current, err, plan.Upserts)
	}
	matID := current[0].ID

	// Tira Matemática.
	later := t0.Add(time.Hour)
	plan = domain.PlanSubjects(cg, current, []domain.ResolvedSubject{{SubjectID: por, WeeklyLessons: 4}}, later, seq())
	if err := r.SaveSubjects(ctx, plan.Upserts); err != nil {
		t.Fatal(err)
	}
	current, _ = r.SubjectsOf(ctx, f.school, []string{cg.ID})
	if len(current) != 2 || current[0].IsActive || current[0].ID != matID || current[0].TeacherUserID != teacher {
		t.Fatalf("depois de tirar: %+v", current)
	}
	// Devolve Matemática sem professor: mesmo _id, createdAt original, professor apagado.
	plan = domain.PlanSubjects(cg, current, []domain.ResolvedSubject{{SubjectID: mat, WeeklyLessons: 6}, {SubjectID: por, WeeklyLessons: 4}}, later, seq())
	if err := r.SaveSubjects(ctx, plan.Upserts); err != nil {
		t.Fatal(err)
	}
	current, _ = r.SubjectsOf(ctx, f.school, []string{cg.ID})
	if !current[0].IsActive || current[0].ID != matID || !current[0].CreatedAt.Equal(t0) || current[0].TeacherUserID != "" || current[0].WeeklyLessons != 6 {
		t.Fatalf("reativada: %+v", current[0])
	}

	// Lote de várias turmas numa consulta; outra escola não vê nada.
	all, _ := r.SubjectsOf(ctx, f.school, []string{cg.ID, other.ID})
	if len(all) != 3 {
		t.Fatalf("lote = %d", len(all))
	}
	if none, _ := r.SubjectsOf(ctx, newID(), []string{cg.ID}); len(none) != 0 {
		t.Fatalf("outra escola viu %d", len(none))
	}
	if none, err := r.SubjectsOf(ctx, f.school, nil); err != nil || len(none) != 0 {
		t.Fatal(none, err)
	}

	// Corrida: dois PUT criam a mesma disciplina nova com _ids diferentes → o segundo dá 409.
	geo := newID()
	first := domain.PlanSubjects(cg, current, []domain.ResolvedSubject{{SubjectID: geo}}, later, seq())
	second := domain.PlanSubjects(cg, current, []domain.ResolvedSubject{{SubjectID: geo}}, later, seq())
	if err := r.SaveSubjects(ctx, first.Upserts); err != nil {
		t.Fatal(err)
	}
	wantKind(t, r.SaveSubjects(ctx, second.Upserts), errs.Conflict, MsgSubjectChanged)

	// Registro de outra turma não é sobrescrito por _id.
	hijack := current[0]
	hijack.ClassGroupID = other.ID
	wantKind(t, r.SaveSubjects(ctx, []domain.ClassGroupSubject{hijack}), errs.Conflict, "")
	if err := r.SaveSubjects(ctx, nil); err != nil {
		t.Fatal(err)
	}
	wantKind(t, r.SaveSubjects(ctx, []domain.ClassGroupSubject{{SchoolID: f.school, ClassGroupID: cg.ID, SubjectID: "x"}}), errs.Invalid, "")
}

// FR-45: turmas do professor; disciplina inativa não conta.
func TestIntegrationClassGroupIDsForTeacher(t *testing.T) {
	r, _ := newRepo(t)
	ctx := context.Background()
	f := fixture{newID(), newID(), newID()}
	a := group(t, r, f, "6º A", domain.ShiftMorning)
	b := group(t, r, f, "6º B", domain.ShiftMorning)
	c := group(t, r, f, "6º C", domain.ShiftMorning)
	ana, bia := newID(), newID()
	save := func(cg domain.ClassGroup, rs ...domain.ResolvedSubject) {
		existing, _ := r.SubjectsOf(ctx, f.school, []string{cg.ID})
		if err := r.SaveSubjects(ctx, domain.PlanSubjects(cg, existing, rs, t0, seq()).Upserts); err != nil {
			t.Fatal(err)
		}
	}
	m1, m2 := newID(), newID()
	save(a, domain.ResolvedSubject{SubjectID: m1, TeacherUserID: ana}, domain.ResolvedSubject{SubjectID: m2, TeacherUserID: ana})
	save(b, domain.ResolvedSubject{SubjectID: m1, TeacherUserID: bia})
	save(c, domain.ResolvedSubject{SubjectID: m1, TeacherUserID: ana})
	save(c) // ana sai da turma C (disciplina inativa)

	got, err := r.ClassGroupIDsForTeacher(ctx, f.school, ana)
	if err != nil || !reflect.DeepEqual(got, []string{a.ID}) {
		t.Fatalf("ana = %v, %v", got, err)
	}
	if got, _ := r.ClassGroupIDsForTeacher(ctx, newID(), ana); len(got) != 0 {
		t.Fatalf("outra escola = %v", got)
	}
	if got, _ := r.ClassGroupIDsForTeacher(ctx, f.school, newID()); got == nil || len(got) != 0 {
		t.Fatalf("sem turmas deve ser vazio, não nil: %#v", got)
	}
}

// T-05: a busca das turmas do professor usa {schoolId, teacherUserId}, sem hint.
func TestIntegrationTeacherQueryUsesIndex(t *testing.T) {
	r, db := newRepo(t)
	ctx := context.Background()
	f := fixture{newID(), newID(), newID()}
	teacher := newID()
	for i := 0; i < 30; i++ {
		cg := group(t, r, f, fmt.Sprintf("Turma %d", i), domain.ShiftMorning)
		tu := newID()
		if i%5 == 0 {
			tu = teacher
		}
		_ = r.SaveSubjects(ctx, domain.PlanSubjects(cg, nil, []domain.ResolvedSubject{{SubjectID: newID(), TeacherUserID: tu}}, t0, seq()).Upserts)
	}
	filter, err := teacherFilter(f.school, teacher)
	if err != nil {
		t.Fatal(err)
	}
	plan := explain(t, db, bson.D{
		{Key: "find", Value: CollGroupSubjects},
		{Key: "filter", Value: filter},
		{Key: "projection", Value: bson.M{"classGroupId": 1}},
	})
	if !strings.Contains(plan, "IXSCAN") || !strings.Contains(plan, "schoolId_1_teacherUserId_1") || strings.Contains(plan, "COLLSCAN") {
		t.Fatalf("plano: %s", plan)
	}
	// E o resultado bate com a consulta real.
	if ids, _ := r.ClassGroupIDsForTeacher(ctx, f.school, teacher); len(ids) != 6 {
		t.Fatalf("turmas = %d", len(ids))
	}
}

// BR-36: a busca dos pendentes usa o índice parcial, não varre as escolas.
func TestIntegrationPendingUsesIndex(t *testing.T) {
	r, db := newRepo(t)
	for i := 0; i < 20; i++ {
		school(t, r, fmt.Sprintf("Escola %d", i), "")
	}
	school(t, r, "Com evento", "", event("ev", t0))
	plan := explain(t, db, bson.D{
		{Key: "find", Value: CollSchools},
		{Key: "filter", Value: bson.M{"outbox.pending": true}},
	})
	if !strings.Contains(plan, "IXSCAN") || !strings.Contains(plan, "outbox.pending_1") || strings.Contains(plan, "COLLSCAN") {
		t.Fatalf("plano: %s", plan)
	}
}

func explain(t *testing.T, db *mongo.Database, cmd bson.D) string {
	t.Helper()
	var res struct {
		QueryPlanner struct {
			WinningPlan bson.Raw `bson:"winningPlan"`
		} `bson:"queryPlanner"`
	}
	err := db.RunCommand(context.Background(), bson.D{{Key: "explain", Value: cmd}, {Key: "verbosity", Value: "queryPlanner"}}).Decode(&res)
	if err != nil || res.QueryPlanner.WinningPlan == nil {
		t.Fatalf("explain: %v", err)
	}
	return res.QueryPlanner.WinningPlan.String()
}
