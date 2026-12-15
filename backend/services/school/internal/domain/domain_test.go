package domain

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	billingapi "github.com/tonnarruda/didax/backend/services/billing/api"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
)

var t0 = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

func ptr[T any](v T) *T { return &v }

// details devolve "campo:motivo" de um erro Invalid, na ordem.
func details(t *testing.T, err error) []string {
	t.Helper()
	e, ok := errs.As(err)
	if !ok || e.Kind != errs.Invalid {
		t.Fatalf("erro = %v, quero Invalid", err)
	}
	var out []string
	for _, d := range e.Details {
		out = append(out, d.Field+":"+d.Reason)
	}
	return out
}

func wantKind(t *testing.T, err error, k errs.Kind) {
	t.Helper()
	if !errs.Is(err, k) {
		t.Fatalf("erro = %v, quero %v", err, k)
	}
}

// FR-35, regra da main: CNPJ com dígitos verificadores.
func TestValidCNPJ(t *testing.T) {
	for _, ok := range []string{"11.222.333/0001-81", "11222333000181", "11.444.777/0001-61", "00.000.000/0001-91"} {
		if !ValidCNPJ(ok) {
			t.Errorf("%s deveria ser válido", ok)
		}
	}
	for _, bad := range []string{"", "11.222.333/0001-80", "11.222.333/0001-71", "11111111111111", "1122233300018", "112223330001811"} {
		if ValidCNPJ(bad) {
			t.Errorf("%s deveria ser inválido", bad)
		}
	}
}

// FR-35: guarda só dígitos, vazio é permitido, letras são recusadas.
func TestNormalizeDocument(t *testing.T) {
	cases := []struct {
		in, want string
		ok       bool
	}{
		{"11.222.333/0001-81", "11222333000181", true},
		{" 11222333000181 ", "11222333000181", true},
		{"", "", true},
		{"   ", "", true},
		{"11.222.333/0001-80", "", false},
		{"11a222333000181", "", false},
		{"11.222.333/0001-81x", "", false},
	}
	for _, c := range cases {
		got, err := NormalizeDocument(c.in)
		if c.ok && (err != nil || got != c.want) {
			t.Errorf("%q → %q, %v; quero %q", c.in, got, err, c.want)
		}
		if !c.ok && !reflect.DeepEqual(details(t, err), []string{"document:invalid"}) {
			t.Errorf("%q: erro %v", c.in, err)
		}
	}
}

// FR-35: nome de 2 a 160 caracteres, contados em runas.
func TestNormalizeSchoolName(t *testing.T) {
	if n, err := NormalizeSchoolName("  Colégio   Ação  "); err != nil || n != "Colégio Ação" {
		t.Fatalf("= %q, %v", n, err)
	}
	if _, err := NormalizeSchoolName("Éé"); err != nil {
		t.Fatalf("2 runas com acento: %v", err)
	}
	if _, err := NormalizeSchoolName(strings.Repeat("é", 160)); err != nil {
		t.Fatalf("160 runas: %v", err)
	}
	for raw, reason := range map[string]string{
		"":                       "required",
		"  ":                     "required",
		"X":                      "too_short",
		strings.Repeat("a", 161): "too_long",
	} {
		_, err := NormalizeSchoolName(raw)
		if got := details(t, err); !reflect.DeepEqual(got, []string{"name:" + reason}) {
			t.Errorf("%q → %v", raw, got)
		}
	}
}

// FR-35: padrões e limites do cadastro.
func TestNormalizeCreateSchool(t *testing.T) {
	got, err := NormalizeCreateSchool(CreateSchoolInput{Name: " Escola  X ", Document: "11.222.333/0001-81", TeacherSeats: 10}, t0)
	if err != nil {
		t.Fatal(err)
	}
	want := CreateSchoolInput{Name: "Escola X", Document: "11222333000181", InitialAcademicYear: 2026, TeacherSeats: 10, PlanCode: billingapi.DefaultPlanCode}
	if got != want {
		t.Fatalf("= %+v, quero %+v", got, want)
	}

	for _, ok := range []CreateSchoolInput{
		{Name: "AB", TeacherSeats: 0, InitialAcademicYear: 2000},
		{Name: "AB", TeacherSeats: billingapi.MaxTeacherSeats, InitialAcademicYear: 2100, PlanCode: strings.Repeat("P", MaxPlanCodeLength)},
	} {
		if _, err := NormalizeCreateSchool(ok, t0); err != nil {
			t.Errorf("%+v: %v", ok, err)
		}
	}

	// Todos os erros juntos, na ordem dos campos.
	_, err = NormalizeCreateSchool(CreateSchoolInput{
		Name: "", Document: "123", InitialAcademicYear: 1999, TeacherSeats: -1, PlanCode: strings.Repeat("P", 41),
	}, t0)
	wantDetails := []string{"name:required", "document:invalid", "initialAcademicYear:out_of_range", "teacherSeats:out_of_range", "planCode:too_long"}
	if got := details(t, err); !reflect.DeepEqual(got, wantDetails) {
		t.Fatalf("= %v", got)
	}
	for _, in := range []CreateSchoolInput{
		{Name: "AB", InitialAcademicYear: 2101},
		{Name: "AB", TeacherSeats: billingapi.MaxTeacherSeats + 1},
	} {
		if _, err := NormalizeCreateSchool(in, t0); err == nil {
			t.Errorf("%+v deveria falhar", in)
		}
	}
}

// FR-35: o ano padrão é o de America/Sao_Paulo, não o de UTC.
func TestCurrentYearSaoPaulo(t *testing.T) {
	newYearUTC := time.Date(2027, 1, 1, 2, 0, 0, 0, time.UTC) // 31/12/2026 23h em Brasília
	if y := CurrentYear(newYearUTC); y != 2026 {
		t.Fatalf("= %d, quero 2026", y)
	}
	if y := CurrentYear(time.Date(2027, 1, 1, 3, 0, 0, 0, time.UTC)); y != 2027 {
		t.Fatalf("= %d, quero 2027", y)
	}
	got, _ := NormalizeCreateSchool(CreateSchoolInput{Name: "AB"}, newYearUTC)
	if got.InitialAcademicYear != 2026 {
		t.Fatalf("ano inicial = %d", got.InitialAcademicYear)
	}
}

// FR-37: PATCH da escola.
func TestSchoolApply(t *testing.T) {
	s := School{Name: "Escola", Document: "11222333000181", UpdatedAt: t0}
	later := t0.Add(time.Hour)
	if err := s.Apply(SchoolChange{}, later); !reflect.DeepEqual(details(t, err), []string{"body:required"}) {
		t.Fatal(err)
	}
	if err := s.Apply(SchoolChange{Name: ptr("X"), Document: ptr("1")}, later); !reflect.DeepEqual(details(t, err), []string{"name:too_short", "document:invalid"}) {
		t.Fatal(err)
	}
	if s.Name != "Escola" || s.Document != "11222333000181" || !s.UpdatedAt.Equal(t0) {
		t.Fatalf("erro alterou a escola: %+v", s)
	}
	if err := s.Apply(SchoolChange{Name: ptr(" Nova  Escola ")}, later); err != nil || s.Name != "Nova Escola" || s.Document != "11222333000181" || !s.UpdatedAt.Equal(later) {
		t.Fatalf("só nome: %+v, %v", s, err)
	}
	if err := s.Apply(SchoolChange{Document: ptr("")}, later); err != nil || s.Document != "" {
		t.Fatalf("apagar CNPJ: %+v, %v", s, err)
	}
}

// FR-56: espelho do status da assinatura.
func TestStatusForSubscription(t *testing.T) {
	for in, want := range map[string]SchoolStatus{
		billingapi.StatusActive: SchoolActive, billingapi.StatusPastDue: SchoolActive,
		billingapi.StatusSuspended: SchoolSuspended, billingapi.StatusCanceled: SchoolSuspended,
	} {
		if got, ok := StatusForSubscription(in); !ok || got != want {
			t.Errorf("%s → %s, %v", in, got, ok)
		}
	}
	if _, ok := StatusForSubscription("TRIALING"); ok {
		t.Error("status desconhecido não pode mexer na escola")
	}
}

// FR-38, FR-39, FR-40, D-23: transições do ano letivo.
func TestAcademicYearTransitions(t *testing.T) {
	if _, err := NewAcademicYear("y", "s", 1999, t0); !reflect.DeepEqual(details(t, err), []string{"year:out_of_range"}) {
		t.Fatal(err)
	}
	y, err := NewAcademicYear("y", "s", 2027, t0)
	if err != nil || y.Status != YearDraft || y.Year != 2027 {
		t.Fatalf("= %+v, %v", y, err)
	}
	if err := y.AllowsClassGroupChanges(); err != nil {
		t.Fatalf("DRAFT aceita turma: %v", err)
	}
	wantKind(t, y.Close(t0), errs.Conflict)          // DRAFT não fecha
	wantKind(t, y.Activate(true, t0), errs.Conflict) // outro ACTIVE na escola
	if y.Status != YearDraft {
		t.Fatal("erro mudou o status")
	}
	later := t0.Add(time.Hour)
	if err := y.Activate(false, later); err != nil || y.Status != YearActive || !y.UpdatedAt.Equal(later) {
		t.Fatalf("ativar: %+v, %v", y, err)
	}
	wantKind(t, y.Activate(false, t0), errs.Conflict) // já ativo
	if err := y.AllowsClassGroupChanges(); err != nil {
		t.Fatalf("ACTIVE aceita turma: %v", err)
	}
	if err := y.Close(later); err != nil || y.Status != YearClosed {
		t.Fatalf("fechar: %+v, %v", y, err)
	}
	// CLOSED é final.
	wantKind(t, y.Activate(false, t0), errs.Conflict)
	wantKind(t, y.Close(t0), errs.Conflict)
	wantKind(t, y.AllowsClassGroupChanges(), errs.Conflict)
}

// D-26: nameKey ignora caixa e espaços.
func TestNameKey(t *testing.T) {
	if NameKey("6º A") != NameKey("  6º   a ") || NameKey("6º A") != "6º a" {
		t.Fatalf("%q × %q", NameKey("6º A"), NameKey("  6º   a "))
	}
	if NameKey("6º A") == NameKey("6º B") {
		t.Fatal("nomes diferentes deram a mesma chave")
	}
}

// FR-41, FR-42.
func TestNewClassGroup(t *testing.T) {
	cg, err := NewClassGroup(NewClassGroupInput{ID: "c", SchoolID: "s", AcademicYearID: "y", GradeLevelID: "g", Name: " 6º  A ", Shift: ShiftMorning}, t0)
	if err != nil {
		t.Fatal(err)
	}
	if cg.Name != "6º A" || cg.NameKey != "6º a" || cg.Status != ClassGroupActive || cg.Shift != ShiftMorning || !cg.CreatedAt.Equal(t0) {
		t.Fatalf("= %+v", cg)
	}
	if _, err := NewClassGroup(NewClassGroupInput{Name: strings.Repeat("é", 60), AcademicYearID: "y", GradeLevelID: "g", Shift: ShiftFullTime}, t0); err != nil {
		t.Fatalf("60 runas: %v", err)
	}
	_, err = NewClassGroup(NewClassGroupInput{Name: " ", Shift: ""}, t0)
	if got := details(t, err); !reflect.DeepEqual(got, []string{"academicYearId:required", "gradeLevelId:required", "name:required", "shift:required"}) {
		t.Fatalf("= %v", got)
	}
	_, err = NewClassGroup(NewClassGroupInput{AcademicYearID: "y", GradeLevelID: "g", Name: strings.Repeat("a", 61), Shift: "NIGHT"}, t0)
	if got := details(t, err); !reflect.DeepEqual(got, []string{"name:too_long", "shift:not_allowed"}) {
		t.Fatalf("= %v", got)
	}
	for _, s := range []Shift{ShiftMorning, ShiftAfternoon, ShiftEvening, ShiftFullTime} {
		if !s.Valid() {
			t.Errorf("%s", s)
		}
	}
}

// FR-47.
func TestClassGroupApply(t *testing.T) {
	cg := ClassGroup{Name: "6º A", NameKey: "6º a", Shift: ShiftMorning, Status: ClassGroupActive, UpdatedAt: t0}
	later := t0.Add(time.Hour)
	if err := cg.Apply(ClassGroupChange{}, later); !reflect.DeepEqual(details(t, err), []string{"body:required"}) {
		t.Fatal(err)
	}
	err := cg.Apply(ClassGroupChange{Name: ptr(""), Shift: ptr(Shift("X")), Status: ptr(ClassGroupStatus("DELETED"))}, later)
	if got := details(t, err); !reflect.DeepEqual(got, []string{"name:required", "shift:not_allowed", "status:not_allowed"}) {
		t.Fatalf("= %v", got)
	}
	if cg.Name != "6º A" || !cg.UpdatedAt.Equal(t0) {
		t.Fatal("erro alterou a turma")
	}
	if err := cg.Apply(ClassGroupChange{Name: ptr(" 6º  B ")}, later); err != nil || cg.Name != "6º B" || cg.NameKey != "6º b" || cg.Shift != ShiftMorning || !cg.UpdatedAt.Equal(later) {
		t.Fatalf("nome: %+v, %v", cg, err)
	}
	if err := cg.Apply(ClassGroupChange{Shift: ptr(ShiftEvening), Status: ptr(ClassGroupArchived)}, later); err != nil || cg.Shift != ShiftEvening || cg.Status != ClassGroupArchived {
		t.Fatalf("turno e status: %+v, %v", cg, err)
	}
	wantKind(t, cg.AllowsSubjectChanges(), errs.Conflict) // FR-46
	cg.Status = ClassGroupActive
	if err := cg.AllowsSubjectChanges(); err != nil {
		t.Fatal(err)
	}
}

// FR-41, AC-46: formato das disciplinas pedidas.
func TestCheckSubjectRequests(t *testing.T) {
	if err := CheckSubjectRequests(nil); err != nil {
		t.Fatalf("lista vazia: %v", err)
	}
	ok := []SubjectRequest{{SubjectID: "mat", WeeklyLessons: ptr(0)}, {SubjectID: "por", TeacherUserID: "u1", WeeklyLessons: ptr(20)}, {SubjectID: "cie"}}
	if err := CheckSubjectRequests(ok); err != nil {
		t.Fatal(err)
	}
	err := CheckSubjectRequests([]SubjectRequest{
		{SubjectID: "mat"},
		{SubjectID: ""},
		{SubjectID: "mat", WeeklyLessons: ptr(21)},
		{SubjectID: "por", WeeklyLessons: ptr(-1)},
	})
	want := []string{"subjects[1].subjectId:required", "subjects[2].subjectId:duplicate", "subjects[2].weeklyLessons:out_of_range", "subjects[3].weeklyLessons:out_of_range"}
	if got := details(t, err); !reflect.DeepEqual(got, want) {
		t.Fatalf("= %v", got)
	}
}

func idSeq() func() string {
	n := 0
	return func() string { n++; return "n" + string(rune('0'+n)) }
}

// FR-41: na criação todos os registros são novos e ativos.
func TestPlanSubjectsCreate(t *testing.T) {
	cg := ClassGroup{ID: "c", SchoolID: "s"}
	plan := PlanSubjects(cg, nil, []ResolvedSubject{{SubjectID: "mat", TeacherUserID: "u1", WeeklyLessons: 5}, {SubjectID: "por", WeeklyLessons: 4}}, t0, idSeq())
	want := []ClassGroupSubject{
		{ID: "n1", SchoolID: "s", ClassGroupID: "c", SubjectID: "mat", TeacherUserID: "u1", WeeklyLessons: 5, IsActive: true, CreatedAt: t0, UpdatedAt: t0},
		{ID: "n2", SchoolID: "s", ClassGroupID: "c", SubjectID: "por", WeeklyLessons: 4, IsActive: true, CreatedAt: t0, UpdatedAt: t0},
	}
	if !reflect.DeepEqual(plan.Upserts, want) || !reflect.DeepEqual(plan.Active, want) {
		t.Fatalf("= %+v", plan)
	}
	if !reflect.DeepEqual(plan.ActiveSubjectIDs(), []string{"mat", "por"}) {
		t.Fatal(plan.ActiveSubjectIDs())
	}
}

// FR-46, AC-50, D-24: retirar inativa, devolver reativa o mesmo registro.
func TestPlanSubjectsReplace(t *testing.T) {
	cg := ClassGroup{ID: "c", SchoolID: "s"}
	existing := []ClassGroupSubject{
		{ID: "a", SchoolID: "s", ClassGroupID: "c", SubjectID: "mat", TeacherUserID: "u1", WeeklyLessons: 5, IsActive: true, CreatedAt: t0, UpdatedAt: t0},
		{ID: "b", SchoolID: "s", ClassGroupID: "c", SubjectID: "por", TeacherUserID: "u2", WeeklyLessons: 4, IsActive: true, CreatedAt: t0, UpdatedAt: t0},
		{ID: "d", SchoolID: "s", ClassGroupID: "c", SubjectID: "his", WeeklyLessons: 2, IsActive: false, CreatedAt: t0, UpdatedAt: t0},
	}
	later := t0.Add(time.Hour)

	// Tira Matemática; Português sem mudança.
	plan := PlanSubjects(cg, existing, []ResolvedSubject{{SubjectID: "por", TeacherUserID: "u2", WeeklyLessons: 4}}, later, idSeq())
	if len(plan.Upserts) != 1 || plan.Upserts[0].ID != "a" || plan.Upserts[0].IsActive || !plan.Upserts[0].UpdatedAt.Equal(later) ||
		plan.Upserts[0].TeacherUserID != "u1" {
		t.Fatalf("tirar: %+v", plan.Upserts)
	}
	if !reflect.DeepEqual(plan.ActiveSubjectIDs(), []string{"por"}) {
		t.Fatal(plan.ActiveSubjectIDs())
	}

	// Devolve Matemática (mesmo _id), troca o professor de Português, reativa História.
	afterRemoval := []ClassGroupSubject{plan.Upserts[0], existing[1], existing[2]}
	plan = PlanSubjects(cg, afterRemoval, []ResolvedSubject{
		{SubjectID: "mat", TeacherUserID: "u1", WeeklyLessons: 5},
		{SubjectID: "por", TeacherUserID: "u3", WeeklyLessons: 4},
		{SubjectID: "his", WeeklyLessons: 2},
		{SubjectID: "geo", WeeklyLessons: 2},
	}, later, idSeq())
	ids := map[string]string{}
	for _, u := range plan.Upserts {
		if !u.IsActive || !u.UpdatedAt.Equal(later) {
			t.Fatalf("upsert inativo ou sem data: %+v", u)
		}
		ids[u.SubjectID] = u.ID
	}
	if !reflect.DeepEqual(ids, map[string]string{"mat": "a", "por": "b", "his": "d", "geo": "n1"}) {
		t.Fatalf("ids = %v", ids)
	}
	if plan.Active[1].TeacherUserID != "u3" || !plan.Active[1].CreatedAt.Equal(t0) {
		t.Fatalf("troca de professor: %+v", plan.Active[1])
	}
	if !reflect.DeepEqual(plan.ActiveSubjectIDs(), []string{"mat", "por", "his", "geo"}) {
		t.Fatal(plan.ActiveSubjectIDs())
	}

	// Mesmo conjunto de novo: nada a gravar.
	plan = PlanSubjects(cg, existing[:2], []ResolvedSubject{{SubjectID: "mat", TeacherUserID: "u1", WeeklyLessons: 5}, {SubjectID: "por", TeacherUserID: "u2", WeeklyLessons: 4}}, later, idSeq())
	if len(plan.Upserts) != 0 || len(plan.Active) != 2 {
		t.Fatalf("sem mudança: %+v", plan)
	}
	// Só a carga muda.
	plan = PlanSubjects(cg, existing[:1], []ResolvedSubject{{SubjectID: "mat", TeacherUserID: "u1", WeeklyLessons: 6}}, later, idSeq())
	if len(plan.Upserts) != 1 || plan.Upserts[0].WeeklyLessons != 6 {
		t.Fatalf("carga: %+v", plan)
	}
}

// §6.7: a matriz de permissões inteira.
func TestPermissionMatrix(t *testing.T) {
	A, C, T := reqctx.RoleSchoolAdmin, reqctx.RoleCoordinator, reqctx.RoleTeacher
	want := map[Action][]reqctx.Role{
		ActionViewSchool:         {A, C, T},
		ActionEditSchool:         {A},
		ActionViewAcademicYears:  {A, C, T},
		ActionManageAcademicYear: {A},
		ActionManageClassGroup:   {A, C},
		ActionArchiveClassGroup:  {A},
		ActionViewClassGroups:    {A, C, T},
		ActionViewSeats:          {A, C},
	}
	for action := ActionViewSchool; action <= ActionViewSeats; action++ {
		allowed := map[reqctx.Role]bool{}
		for _, r := range want[action] {
			allowed[r] = true
		}
		for _, role := range []reqctx.Role{A, C, T, reqctx.RolePlatformAdmin, ""} {
			if Can(role, action) != allowed[role] {
				t.Errorf("Can(%q, %d) = %v", role, action, !allowed[role])
			}
			if err := Require(role, action); (err == nil) != allowed[role] || (err != nil && !errs.Is(err, errs.Forbidden)) {
				t.Errorf("Require(%q, %d) = %v", role, action, err)
			}
		}
	}
}

// FR-47, AC-56: coordenador renomeia, mas não arquiva; professor não mexe.
func TestCanChangeClassGroup(t *testing.T) {
	rename := ClassGroupChange{Name: ptr("x")}
	archive := ClassGroupChange{Status: ptr(ClassGroupArchived)}
	cases := []struct {
		role reqctx.Role
		ch   ClassGroupChange
		ok   bool
	}{
		{reqctx.RoleSchoolAdmin, rename, true},
		{reqctx.RoleSchoolAdmin, archive, true},
		{reqctx.RoleCoordinator, rename, true},
		{reqctx.RoleCoordinator, archive, false},
		{reqctx.RoleCoordinator, ClassGroupChange{Name: ptr("x"), Status: ptr(ClassGroupActive)}, false},
		{reqctx.RoleTeacher, rename, false},
		{reqctx.RoleTeacher, archive, false},
	}
	for _, c := range cases {
		err := CanChangeClassGroup(c.role, c.ch)
		if (err == nil) != c.ok || (err != nil && !errs.Is(err, errs.Forbidden)) {
			t.Errorf("%s %+v → %v", c.role, c.ch, err)
		}
	}
}

// FR-45, AC-48: o professor vê só as próprias disciplinas ativas.
func TestVisibleSubjects(t *testing.T) {
	subjects := []ClassGroupSubject{
		{SubjectID: "mat", TeacherUserID: "u1", IsActive: true},
		{SubjectID: "por", TeacherUserID: "u2", IsActive: true},
		{SubjectID: "his", TeacherUserID: "u1", IsActive: false},
		{SubjectID: "geo", IsActive: true},
	}
	ids := func(s []ClassGroupSubject) (out []string) {
		for _, x := range s {
			out = append(out, x.SubjectID)
		}
		return out
	}
	for _, role := range []reqctx.Role{reqctx.RoleSchoolAdmin, reqctx.RoleCoordinator} {
		got, ok := VisibleSubjects(role, "u9", subjects)
		if !ok || !reflect.DeepEqual(ids(got), []string{"mat", "por", "geo"}) {
			t.Errorf("%s: %v, %v", role, ids(got), ok)
		}
	}
	got, ok := VisibleSubjects(reqctx.RoleTeacher, "u1", subjects)
	if !ok || !reflect.DeepEqual(ids(got), []string{"mat"}) {
		t.Errorf("professor u1: %v, %v", ids(got), ok)
	}
	// Professor só de disciplina inativa não vê a turma.
	if got, ok := VisibleSubjects(reqctx.RoleTeacher, "u1", subjects[2:3]); ok || len(got) != 0 {
		t.Errorf("só inativa: %v, %v", got, ok)
	}
	for _, c := range []struct {
		role reqctx.Role
		user string
	}{{reqctx.RoleTeacher, "u3"}, {reqctx.RoleTeacher, ""}, {reqctx.RolePlatformAdmin, "u1"}, {"", "u1"}} {
		if got, ok := VisibleSubjects(c.role, c.user, subjects); ok || len(got) != 0 {
			t.Errorf("%+v: %v, %v", c, got, ok)
		}
	}
	// Professor sem userID não casa com disciplina sem professor.
	if _, ok := VisibleSubjects(reqctx.RoleTeacher, "", subjects[3:]); ok {
		t.Error("professor vazio viu disciplina sem professor")
	}
}

// §6.4, AC-51, AC-57.
func TestCheckSubjectAccess(t *testing.T) {
	cg := ClassGroup{ID: "c", Status: ClassGroupActive}
	year := AcademicYear{Status: YearActive}
	mat := &ClassGroupSubject{ClassGroupID: "c", SubjectID: "mat", TeacherUserID: "u1", IsActive: true}
	noTeacher := &ClassGroupSubject{ClassGroupID: "c", SubjectID: "geo", IsActive: true}
	archived := cg
	archived.Status = ClassGroupArchived
	closed := year
	closed.Status = YearClosed
	inactive := *mat
	inactive.IsActive = false
	otherGroup := *mat
	otherGroup.ClassGroupID = "outra"

	cases := []struct {
		name    string
		cg      ClassGroup
		year    AcademicYear
		subject *ClassGroupSubject
		user    string
		role    reqctx.Role
		want    error
	}{
		{"coordenador", cg, year, mat, "u9", reqctx.RoleCoordinator, nil},
		{"admin", cg, year, mat, "u9", reqctx.RoleSchoolAdmin, nil},
		{"professor da disciplina", cg, year, mat, "u1", reqctx.RoleTeacher, nil},
		{"AC-57 professor de outra disciplina", cg, year, mat, "u2", reqctx.RoleTeacher, errs.NewForbidden("")},
		{"professor vazio × disciplina sem professor", cg, year, noTeacher, "", reqctx.RoleTeacher, errs.NewForbidden("")},
		{"platform admin", cg, year, mat, "u1", reqctx.RolePlatformAdmin, errs.NewForbidden("")},
		{"turma arquivada", archived, year, mat, "u9", reqctx.RoleCoordinator, errs.NewNotFound("")},
		{"ano fechado", cg, closed, mat, "u9", reqctx.RoleCoordinator, errs.NewNotFound("")},
		{"disciplina inativa", cg, year, &inactive, "u1", reqctx.RoleTeacher, errs.NewNotFound("")},
		{"disciplina fora da turma", cg, year, nil, "u9", reqctx.RoleCoordinator, errs.NewNotFound("")},
		{"disciplina de outra turma", cg, year, &otherGroup, "u1", reqctx.RoleTeacher, errs.NewNotFound("")},
	}
	for _, c := range cases {
		err := CheckSubjectAccess(c.cg, c.year, c.subject, c.user, c.role)
		switch {
		case c.want == nil && err != nil:
			t.Errorf("%s: %v", c.name, err)
		case c.want != nil && !errs.Is(err, errs.KindOf(c.want)):
			t.Errorf("%s: %v, quero %v", c.name, err, errs.KindOf(c.want))
		}
	}
	// Garante que os erros vêm do pacote errs (o HTTP depende do Kind).
	var e *errs.Error
	if !errors.As(CheckSubjectAccess(archived, year, mat, "u1", reqctx.RoleTeacher), &e) {
		t.Fatal("erro sem Kind")
	}
}

// SPEC-004 FR-62: cota mensal de IA negociada, de 0 a 1.000.000.
func TestNormalizeCreateSchoolAICredits(t *testing.T) {
	for _, ok := range []int{0, 600, billingapi.MaxAIMonthlyCredits} {
		got, err := NormalizeCreateSchool(CreateSchoolInput{Name: "AB", AIMonthlyCredits: ok}, t0)
		if err != nil || got.AIMonthlyCredits != ok {
			t.Errorf("%d: %+v %v", ok, got, err)
		}
	}
	for _, bad := range []int{-1, billingapi.MaxAIMonthlyCredits + 1} {
		_, err := NormalizeCreateSchool(CreateSchoolInput{Name: "AB", AIMonthlyCredits: bad}, t0)
		if got := details(t, err); !reflect.DeepEqual(got, []string{"aiMonthlyCredits:out_of_range"}) {
			t.Errorf("%d: %v", bad, got)
		}
	}
}
