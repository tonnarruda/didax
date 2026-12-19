package guardians

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/app/corrections"
	"github.com/tonnarruda/didax/backend/internal/app/gradebook"
	appidentity "github.com/tonnarruda/didax/backend/internal/app/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/term"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// Escola do portal: 7º A com Bia (s1) e Caio (s2); 8º A com Davi (s3).
//
//	A1 publicada para a 7º A: Bia corrigida (8, com devolutiva), Caio enviou sem nota.
//	A2 publicada só para o Caio (direcionada, F2-06).
//	A3 rascunho na 7º A.
//	B1 publicada na 8º A: Davi corrigido (3).
const tenant = "sch_a"

var (
	admin = lessonplan.Actor{UserID: "usr_adm", Name: "Adm", Role: lessonplan.RoleAdmin, TenantID: tenant}
	prof  = lessonplan.Actor{UserID: "usr_ana", Name: "Ana", Role: lessonplan.RoleProfessor, TenantID: tenant}
	coord = lessonplan.Actor{UserID: "usr_coord", Name: "Célia", Role: lessonplan.RoleCoordinator, TenantID: tenant}
)

type fakeAccounts struct {
	mem     *memrepo.Repo
	invites int
}

func (f *fakeAccounts) CreatePendingUser(ctx context.Context, u domainid.User) (*domainid.User, error) {
	u.ID = "usr_g" + strings.Split(u.Email, "@")[0]
	u.Status = domainid.StatusPending
	if err := f.mem.InsertUser(ctx, &u); err != nil {
		return nil, err
	}
	return &u, nil
}

func (f *fakeAccounts) IssueInvite(ctx context.Context, userID string, _ time.Duration) (*appidentity.IssuedInvite, error) {
	f.invites++
	u, err := f.mem.FindUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return &appidentity.IssuedInvite{Token: "tok-" + userID, ExpiresAt: time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC), User: u.Public()}, nil
}

// fakeReports guarda o ator recebido: o boletim tem que ser lido como o aluno.
type fakeReports struct{ got lessonplan.Actor }

func (f *fakeReports) StudentReport(_ context.Context, actor lessonplan.Actor, year int) (*gradebook.ReportCard, error) {
	f.got = actor
	return &gradebook.ReportCard{Year: year, StudentName: actor.Name}, nil
}

type recorder struct{ entries []audit.Entry }

func (r *recorder) Record(_ context.Context, _ lessonplan.Actor, e audit.Entry) {
	r.entries = append(r.entries, e)
}

type fixture struct {
	svc      *Service
	mem      *memrepo.Repo
	accounts *fakeAccounts
	reports  *fakeReports
	audit    *recorder
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	ctx := context.Background()
	mem := memrepo.New()
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	class := func(id, name string, students ...[2]string) {
		c, err := classroom.New(id, tenant, "usr_ana", name, "7º ano", "Ciências", now)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range students {
			c.Students = append(c.Students, classroom.Student{ID: s[0], Name: s[1]})
		}
		if err := mem.InsertClass(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	class("cls_7a", "7º A", [2]string{"s1", "Bia"}, [2]string{"s2", "Caio"})
	class("cls_8a", "8º A", [2]string{"s3", "Davi"})
	for _, u := range []domainid.User{
		{ID: "usr_ana", Email: "ana@x.br", Name: "Ana", Role: lessonplan.RoleProfessor, TenantID: tenant, Status: domainid.StatusActive},
		{ID: "usr_other", Email: "outra@y.br", Name: "Outra", Role: lessonplan.RoleGuardian, TenantID: "sch_b", Status: domainid.StatusActive},
		{ID: "usr_gativo", Email: "ativo@x.br", Name: "Pai Ativo", Role: lessonplan.RoleGuardian, TenantID: tenant, Status: domainid.StatusActive},
	} {
		u := u
		if err := mem.InsertUser(ctx, &u); err != nil {
			t.Fatal(err)
		}
	}
	asm := func(id, classID string, status assessment.Status, students ...string) {
		a := &assessment.Assessment{ID: id, TenantID: tenant, OwnerID: "usr_ana", Title: "Avaliação " + id, Subject: "Ciências",
			ClassIDs: []string{classID}, StudentIDs: students, Status: status, Kind: assessment.KindExam, PeriodID: "2026-4", CreatedAt: now, UpdatedAt: now,
			Items: []assessment.AssessmentItem{{Prompt: "Enunciado secreto", Points: 10, Answer: "gabarito"}}}
		if err := mem.InsertAssessment(ctx, a); err != nil {
			t.Fatal(err)
		}
	}
	asm("A1", "cls_7a", assessment.StatusPublished)
	asm("A2", "cls_7a", assessment.StatusPublished, "s2")
	asm("A3", "cls_7a", assessment.StatusDraft)
	asm("B1", "cls_8a", assessment.StatusPublished)
	sub := func(asmID, classID, student string, score *float64) {
		s := &correction.Submission{ID: "sub_" + asmID + "_" + student, TenantID: tenant, OwnerID: "usr_ana", AssessmentID: asmID, ClassID: classID,
			StudentID: student, StudentName: student, Status: correction.StatusPending, Answers: []correction.Answer{{ItemIndex: 0, Text: "resposta do aluno"}},
			CreatedAt: now, UpdatedAt: now}
		if score != nil {
			s.Status, s.Score, s.Feedback = correction.StatusGraded, score, "devolutiva para o aluno"
		}
		if err := mem.InsertSubmission(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
	eight, three := 8.0, 3.0
	sub("A1", "cls_7a", "s1", &eight)
	sub("A1", "cls_7a", "s2", nil)
	sub("B1", "cls_8a", "s3", &three)

	clock := &sys.FixedClock{T: now}
	f := &fixture{mem: mem, accounts: &fakeAccounts{mem: mem}, reports: &fakeReports{}, audit: &recorder{}}
	f.svc = New(mem, mem, mem, f.accounts, clock, &sys.SeqIDGen{}).
		WithReaders(f.reports, assessments.New(mem, nil, clock, &sys.SeqIDGen{}, mem), corrections.New(mem, nil, clock, &sys.SeqIDGen{}, mem, mem, nil)).
		WithAudit(f.audit)
	return f
}

func code(err error) lessonplan.Code {
	var e *lessonplan.Error
	if errors.As(err, &e) {
		return e.Code
	}
	return ""
}

func (f *fixture) link(t *testing.T, email, name, classID, student string) *LinkResult {
	t.Helper()
	r, err := f.svc.CreateLink(context.Background(), admin, LinkInput{GuardianName: name, GuardianEmail: email, ClassID: classID, StudentID: student, Relationship: "mae"})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func guardianActor(id string) lessonplan.Actor {
	return lessonplan.Actor{UserID: id, Name: "Resp", Role: lessonplan.RoleGuardian, TenantID: tenant}
}

var director = lessonplan.Actor{UserID: "usr_dir", Name: "Diretora", Role: lessonplan.RoleDirector, TenantID: tenant}

// coordOf é a coordenação com o recorte das turmas atribuídas.
func coordOf(classes ...string) lessonplan.Actor {
	sc := &lessonplan.ViewScope{Classes: map[string]bool{}, Teachers: map[string]bool{}}
	for _, c := range classes {
		sc.Classes[c] = true
	}
	a := coord
	a.Scope = sc
	return a
}

func TestWhoManagesGuardians(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	link := func(a lessonplan.Actor, email, class, student string) error {
		_, err := f.svc.CreateLink(ctx, a, LinkInput{GuardianEmail: email, GuardianName: "Resp " + student, ClassID: class, StudentID: student, Relationship: "pai"})
		return err
	}
	// Professor e responsável: nada.
	for _, a := range []lessonplan.Actor{prof, guardianActor("usr_gativo")} {
		if _, err := f.svc.Admin(ctx, a); code(err) != lessonplan.CodeForbidden {
			t.Fatalf("%s vê os vínculos: %v", a.Role, err)
		}
		if err := link(a, "x@x.br", "cls_7a", "s1"); code(err) != lessonplan.CodeForbidden {
			t.Fatalf("%s cria vínculo: %v", a.Role, err)
		}
	}
	// Direção: libera pai e mãe na escola toda.
	if err := link(director, "pai.bia@x.br", "cls_7a", "s1"); err != nil {
		t.Fatalf("direção vincula: %v", err)
	}
	if v, err := f.svc.Admin(ctx, director); err != nil || len(v.Links) != 1 {
		t.Fatalf("direção: %+v %v", v, err)
	}
	// Coordenação sem recorte: vincula na escola toda.
	if err := link(coord, "mae.caio@x.br", "cls_7a", "s2"); err != nil {
		t.Fatalf("coordenação vincula: %v", err)
	}
	// Coordenação com recorte (só a 8º A): só os vínculos e alunos dela.
	c8 := coordOf("cls_8a")
	if err := link(c8, "mae.davi@x.br", "cls_8a", "s3"); err != nil {
		t.Fatalf("coordenação vincula na turma dela: %v", err)
	}
	if err := link(c8, "tio.bia@x.br", "cls_7a", "s1"); code(err) != lessonplan.CodeNotFound {
		t.Fatalf("coordenação vincula fora do recorte: %v", err)
	}
	v, err := f.svc.Admin(ctx, c8)
	if err != nil || len(v.Links) != 1 || v.Links[0].StudentName != "Davi" {
		t.Fatalf("coordenação com recorte vê: %+v %v", v, err)
	}
	all7, _ := f.svc.Admin(ctx, admin)
	var out7 string
	for _, l := range all7.Links {
		if l.ClassID == "cls_7a" {
			out7 = l.ID
		}
	}
	if _, err := f.svc.RevokeLink(ctx, c8, out7); code(err) != lessonplan.CodeNotFound {
		t.Fatalf("coordenação revoga fora do recorte: %v", err)
	}
	if _, err := f.svc.ReissueInvite(ctx, c8, out7); code(err) != lessonplan.CodeNotFound {
		t.Fatalf("coordenação reenvia convite fora do recorte: %v", err)
	}
	if _, err := f.svc.RevokeLink(ctx, c8, v.Links[0].ID); err != nil {
		t.Fatalf("coordenação revoga na turma dela: %v", err)
	}
	// A gestão também não entra no portal.
	for _, a := range []lessonplan.Actor{admin, director, coord} {
		if _, err := f.svc.Portal(ctx, a); code(err) != lessonplan.CodeForbidden {
			t.Fatalf("%s no portal: %v", a.Role, err)
		}
	}
}

func TestCreateLinkAccounts(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	// E-mail novo: conta pendente de responsável e convite.
	r := f.link(t, "mae.bia@x.br", "Mãe da Bia", "cls_7a", "s1")
	if r.Invite == nil || r.Invite.Token == "" || r.Link.StudentName != "Bia" || r.Link.ClassName != "7º A" || r.Link.RelationLabel != "Mãe" || r.Link.GuardianAccess != "pending" {
		t.Fatalf("vínculo novo: %+v convite %+v", r.Link, r.Invite)
	}
	u, _ := f.mem.FindUserByEmail(ctx, "mae.bia@x.br")
	if u.Role != lessonplan.RoleGuardian || u.TenantID != tenant {
		t.Fatalf("conta: %+v", u)
	}
	// Responsável que já ativou: reaproveita, sem convite (trocaria a senha).
	before := f.accounts.invites
	r2 := f.link(t, "ativo@x.br", "", "cls_7a", "s2")
	if r2.Invite != nil || f.accounts.invites != before || r2.Link.GuardianID != "usr_gativo" {
		t.Fatalf("responsável ativo ganhou convite: %+v", r2)
	}
	// Responsável ainda pendente vinculado a outro aluno: sem convite novo,
	// que revogaria o link já enviado.
	before = f.accounts.invites
	if r3 := f.link(t, "mae.bia@x.br", "", "cls_8a", "s3"); r3.Invite != nil || f.accounts.invites != before {
		t.Fatalf("segundo vínculo da conta pendente emitiu convite: %+v", r3.Invite)
	}
	// Mesmo vínculo ativo de novo: 409.
	if _, err := f.svc.CreateLink(ctx, admin, LinkInput{GuardianEmail: "ativo@x.br", ClassID: "cls_7a", StudentID: "s2", Relationship: "pai"}); code(err) != lessonplan.CodeConflict {
		t.Fatalf("duplicado: %v", err)
	}
	for name, in := range map[string]LinkInput{
		"e-mail de professor":    {GuardianEmail: "ana@x.br", ClassID: "cls_7a", StudentID: "s1", Relationship: "pai"},
		"e-mail de outra escola": {GuardianEmail: "outra@y.br", ClassID: "cls_7a", StudentID: "s1", Relationship: "pai"},
		"aluno de outra turma":   {GuardianEmail: "novo@x.br", GuardianName: "N", ClassID: "cls_7a", StudentID: "s3", Relationship: "pai"},
		"turma inexistente":      {GuardianEmail: "novo@x.br", GuardianName: "N", ClassID: "cls_zz", StudentID: "s1", Relationship: "pai"},
		"parentesco inválido":    {GuardianEmail: "novo@x.br", GuardianName: "N", ClassID: "cls_7a", StudentID: "s1", Relationship: "tio"},
		"sem nome":               {GuardianEmail: "novo2@x.br", ClassID: "cls_7a", StudentID: "s1", Relationship: "pai"},
	} {
		if _, err := f.svc.CreateLink(ctx, admin, in); err == nil {
			t.Errorf("%s: aceitou", name)
		}
	}
	// O professor continua professor.
	if u, _ := f.mem.FindUserByEmail(ctx, "ana@x.br"); u.Role != lessonplan.RoleProfessor {
		t.Fatalf("papel do professor mudou: %s", u.Role)
	}
	if len(f.audit.entries) != 3 || f.audit.entries[0].Action != audit.GuardianLink || f.audit.entries[0].Target != "student:s1" {
		t.Fatalf("histórico: %+v", f.audit.entries)
	}
}

// Sem chave de liga e desliga (decisão de produto de 06/12/2026): com o
// vínculo, o portal já mostra o aluno e as três seções.
func TestPortalOnWithTheLink(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	g := guardianActor("usr_gativo")
	// Antes do vínculo: nenhum aluno, e o aluno é "não encontrado".
	p, err := f.svc.Portal(ctx, g)
	if err != nil || len(p.Students) != 0 {
		t.Fatalf("sem vínculo: %+v %v", p, err)
	}
	if _, err := f.svc.ReportCard(ctx, g, "s1", 2026); code(err) != lessonplan.CodeNotFound {
		t.Fatalf("boletim sem vínculo: %v", err)
	}
	r := f.link(t, "ativo@x.br", "", "cls_7a", "s1")
	g = guardianActor(r.Link.GuardianID)
	p, _ = f.svc.Portal(ctx, g)
	if strings.Join(p.Sections, ",") != "report_card,activities,grades" || len(p.Students) != 1 || p.Students[0].StudentName != "Bia" {
		t.Fatalf("com vínculo: %+v", p)
	}
	for name, read := range map[string]func() error{
		"boletim":    func() error { _, err := f.svc.ReportCard(ctx, g, "s1", 2026); return err },
		"atividades": func() error { _, err := f.svc.Activities(ctx, g, "s1"); return err },
		"notas":      func() error { _, err := f.svc.Grades(ctx, g, "s1"); return err },
	} {
		if err := read(); err != nil {
			t.Fatalf("%s com vínculo: %v", name, err)
		}
	}
	// O boletim é lido como o próprio aluno, nunca como o responsável.
	if got := f.reports.got; got.UserID != "s1" || got.Role != lessonplan.RoleStudent || got.TenantID != tenant || strings.Join(got.ClassIDs, ",") != "cls_7a" {
		t.Fatalf("ator do boletim: %+v", got)
	}
}

func TestOnlyLinkedStudents(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	r := f.link(t, "mae.bia@x.br", "Mãe da Bia", "cls_7a", "s1")
	g := guardianActor(r.Link.GuardianID)
	// Caio (mesma turma) e Davi (outra turma): não encontrados, sem dizer se existem.
	for _, sid := range []string{"s2", "s3", "nao_existe"} {
		if _, err := f.svc.Grades(ctx, g, sid); code(err) != lessonplan.CodeNotFound {
			t.Fatalf("aluno %s sem vínculo: %v", sid, err)
		}
		if _, err := f.svc.ReportCard(ctx, g, sid, 0); code(err) != lessonplan.CodeNotFound {
			t.Fatalf("boletim de %s sem vínculo: %v", sid, err)
		}
	}
	// Responsável de outra escola com o mesmo ID de aluno não vê nada.
	other := lessonplan.Actor{UserID: r.Link.GuardianID, Name: "x", Role: lessonplan.RoleGuardian, TenantID: "sch_b"}
	if _, err := f.svc.Grades(ctx, other, "s1"); err == nil {
		t.Fatal("outra escola leu notas")
	}
}

func TestActivitiesAndGradesAreTheStudentsMinimal(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	bia := guardianActor(f.link(t, "mae.bia@x.br", "Mãe da Bia", "cls_7a", "s1").Link.GuardianID)
	caio := guardianActor(f.link(t, "pai.caio@x.br", "Pai do Caio", "cls_7a", "s2").Link.GuardianID)

	acts, err := f.svc.Activities(ctx, bia, "s1")
	if err != nil {
		t.Fatal(err)
	}
	// A2 é só do Caio; A3 é rascunho; B1 é de outra turma.
	if len(acts) != 1 || acts[0].ID != "A1" || acts[0].Status != "corrigida" || acts[0].ClassName != "7º A" {
		t.Fatalf("atividades da Bia: %+v", acts)
	}
	acts, _ = f.svc.Activities(ctx, caio, "s2")
	if len(acts) != 2 || acts[0].Status == "" {
		t.Fatalf("atividades do Caio: %+v", acts)
	}
	for _, a := range acts {
		if a.ID == "A1" && a.Status != "entregue" {
			t.Fatalf("Caio enviou sem nota: %+v", a)
		}
		if a.ID == "A2" && a.Status != "pendente" {
			t.Fatalf("A2 sem envio: %+v", a)
		}
	}

	grades, err := f.svc.Grades(ctx, bia, "s1")
	if err != nil {
		t.Fatal(err)
	}
	if len(grades.Items) != 1 || grades.Items[0].Score != "8,0" || grades.Items[0].Title != "Avaliação A1" || grades.Items[0].PeriodID != "2026-4" {
		t.Fatalf("notas da Bia: %+v", grades)
	}
	// Envio sem nota não aparece como nota.
	if g, _ := f.svc.Grades(ctx, caio, "s2"); len(g.Items) != 0 {
		t.Fatalf("nota pendente do Caio: %+v", g)
	}
}

func TestRevokeIsImmediate(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	r := f.link(t, "mae.bia@x.br", "Mãe da Bia", "cls_7a", "s1")
	g := guardianActor(r.Link.GuardianID)
	if _, err := f.svc.Grades(ctx, g, "s1"); err != nil {
		t.Fatal(err)
	}
	v, err := f.svc.RevokeLink(ctx, admin, r.Link.ID)
	if err != nil || v.Status != "revoked" || v.RevokedAt == nil {
		t.Fatalf("revogar: %+v %v", v, err)
	}
	if _, err := f.svc.Grades(ctx, g, "s1"); code(err) != lessonplan.CodeNotFound {
		t.Fatalf("depois de revogar: %v", err)
	}
	if p, _ := f.svc.Portal(ctx, g); len(p.Students) != 0 {
		t.Fatalf("portal depois de revogar: %+v", p)
	}
	if _, err := f.svc.RevokeLink(ctx, admin, r.Link.ID); code(err) != lessonplan.CodeConflict {
		t.Fatalf("revogar de novo: %v", err)
	}
	// Vincular de novo é outro vínculo (o revogado fica no histórico).
	r2 := f.link(t, "mae.bia@x.br", "", "cls_7a", "s1")
	if r2.Link.ID == r.Link.ID {
		t.Fatal("reaproveitou o vínculo revogado")
	}
	view, _ := f.svc.Admin(ctx, admin)
	if len(view.Links) != 2 || view.Links[0].Status != "active" || view.Links[1].Status != "revoked" {
		t.Fatalf("lista: %+v", view.Links)
	}
}

func TestStudentLeavingClassOrAnonymizedLosesAccess(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	g := guardianActor(f.link(t, "mae.bia@x.br", "Mãe da Bia", "cls_7a", "s1").Link.GuardianID)
	st, err := f.mem.FindStudent(ctx, tenant, "s1") // anonimizada (F4-03): o nome muda no cadastro
	if err != nil {
		t.Fatal(err)
	}
	st.Name = "Aluno removido 7F3A"
	if err := f.mem.UpdateStudent(ctx, st); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Grades(ctx, g, "s1"); code(err) != lessonplan.CodeNotFound {
		t.Fatalf("anonimizada: %v", err)
	}
}

func TestReissueInviteOnlyWhilePending(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	r := f.link(t, "mae.bia@x.br", "Mãe da Bia", "cls_7a", "s1")
	if inv, err := f.svc.ReissueInvite(ctx, admin, r.Link.ID); err != nil || inv.Token == "" {
		t.Fatalf("pendente: %v", err)
	}
	r2 := f.link(t, "ativo@x.br", "", "cls_7a", "s1")
	if _, err := f.svc.ReissueInvite(ctx, admin, r2.Link.ID); code(err) != lessonplan.CodeConflict {
		t.Fatalf("ativo: %v", err)
	}
}

// fakeTerms é o ano letivo da escola com um nome próprio no 1º período de
// 2026, para provar que o nome da aba vem da configuração da escola.
type fakeTerms struct{ years []int }

func (f *fakeTerms) ForTenant(_ context.Context, tenantID string, year int) (*term.Term, error) {
	f.years = append(f.years, year)
	t := term.Default(tenantID, year)
	if year == 2026 {
		t.Periods[0].Name = "1º bim (escola)"
	}
	return t, nil
}

func TestGradesAreSplitByPeriod(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	terms := &fakeTerms{}
	f.svc.WithTerms(terms)
	bia := guardianActor(f.link(t, "mae.bia@x.br", "Mãe da Bia", "cls_7a", "s1").Link.GuardianID)

	at := func(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 15, 0, 0, 0, time.UTC) }
	add := func(id, period string, created time.Time, score float64) {
		a := &assessment.Assessment{ID: id, TenantID: tenant, OwnerID: "usr_ana", Title: "Avaliação " + id, Subject: "Ciências",
			ClassIDs: []string{"cls_7a"}, Status: assessment.StatusPublished, Kind: assessment.KindExam, PeriodID: period, CreatedAt: created, UpdatedAt: created}
		if err := f.mem.InsertAssessment(ctx, a); err != nil {
			t.Fatal(err)
		}
		sub := &correction.Submission{ID: "sub_" + id, TenantID: tenant, OwnerID: "usr_ana", AssessmentID: id, ClassID: "cls_7a",
			StudentID: "s1", StudentName: "Bia", Status: correction.StatusGraded, Score: &score, CreatedAt: created, UpdatedAt: created}
		if err := f.mem.InsertSubmission(ctx, sub); err != nil {
			t.Fatal(err)
		}
	}
	add("P2", "2026-2", at(2026, 5, 10), 7)
	add("P2b", "2026-2", at(2026, 6, 1), 6.5)
	// Antiga, sem período gravado: vale a data de criação (10/03 → 1º bimestre).
	add("OLD", "", at(2026, 3, 10), 9)
	// De outro ano: entra como aba própria, com o ano no nome.
	add("Y25", "2025-3", at(2025, 8, 20), 5)

	g, err := f.svc.Grades(ctx, bia, "s1")
	if err != nil {
		t.Fatal(err)
	}
	if g.Current != "2026-4" {
		t.Fatalf("período atual = %q, quero 2026-4 (05/12/2026)", g.Current)
	}
	got := []string{}
	for _, p := range g.Periods {
		got = append(got, fmt.Sprintf("%s|%s|%d", p.ID, p.Name, p.Count))
	}
	want := []string{"2025-3|3º bimestre de 2025|1", "2026-1|1º bim (escola)|1", "2026-2|2º bimestre|2", "2026-3|3º bimestre|0", "2026-4|4º bimestre|1"}
	if strings.Join(got, ";") != strings.Join(want, ";") {
		t.Fatalf("abas:\n got %v\nwant %v", got, want)
	}
	period := map[string]string{}
	for _, it := range g.Items {
		period[it.AssessmentID] = it.PeriodID
	}
	if period["OLD"] != "2026-1" || period["P2"] != "2026-2" || period["P2b"] != "2026-2" || period["Y25"] != "2025-3" || period["A1"] != "2026-4" {
		t.Fatalf("período de cada nota: %v", period)
	}
	// O ano letivo é lido uma vez por ano consultado.
	if len(terms.years) != 2 {
		t.Fatalf("anos lidos: %v", terms.years)
	}
}

func TestGradesWithoutTermsUseDefaultBimesters(t *testing.T) {
	f := newFixture(t)
	bia := guardianActor(f.link(t, "mae.bia@x.br", "Mãe da Bia", "cls_7a", "s1").Link.GuardianID)
	g, err := f.svc.Grades(context.Background(), bia, "s1")
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Periods) != 4 || g.Periods[0].Name != "1º bimestre" || g.Periods[3].Count != 1 || g.Periods[0].Count != 0 {
		t.Fatalf("abas padrão: %+v", g.Periods)
	}
}
