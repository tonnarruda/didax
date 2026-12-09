package mongo_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"

	mongoadapter "github.com/tonnarruda/didax/backend/internal/adapters/mongo"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Testes de integração do repositório. Exigem um MongoDB real.
//
// Pulam com t.Skip quando MONGO_URI não está definida, para que `go test ./...`
// passe numa máquina sem banco (plan.md § Estratégia de testes). O CI define a
// variável e eles rodam.

const (
	tenant = "sch_test"
	other  = "sch_outro"
)

var t0 = time.Date(2026, 5, 20, 14, 0, 0, 0, time.UTC)

// setup conecta, usa um banco isolado por execução e limpa no fim.
func setup(t *testing.T) *mongoadapter.Repo {
	t.Helper()

	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		t.Skip("MONGO_URI não definida: pulando testes de integração do MongoDB")
	}

	ctx := context.Background()
	dbName := "didax_test_" + t.Name()

	// F0-04: todo comando numa coleção de escola precisa filtrar tenant_id.
	guard := &mongoadapter.ViolationRecorder{}
	client, db, err := mongoadapter.Connect(ctx, uri, dbName, mongoadapter.WithTenantGuard(guard.Record))
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	t.Cleanup(func() {
		for _, v := range guard.List() {
			if os.Getenv("TENANT_GUARD_REPORT") != "" {
				fmt.Fprintf(os.Stderr, "TENANT_GUARD %s %s\n", t.Name(), v)
				continue
			}
			t.Errorf("isolamento entre escolas: %s", v)
		}
		if err := db.Drop(context.Background()); err != nil {
			t.Errorf("drop do banco de teste: %v", err)
		}
		if err := client.Disconnect(context.Background()); err != nil {
			t.Errorf("disconnect: %v", err)
		}
	})

	repo := mongoadapter.NewRepo(db)
	if err := repo.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes: %v", err)
	}
	return repo
}

func professor(id string, classes ...string) lessonplan.Actor {
	return lessonplan.Actor{
		UserID: id, Name: id, Role: lessonplan.RoleProfessor,
		TenantID: tenant, ClassIDs: classes,
	}
}

func newPlan(id, owner, title string) *lessonplan.Plan {
	p := &lessonplan.Plan{
		ID: id, TenantID: tenant, OwnerID: owner,
		Status: lessonplan.StatusDraft, Origin: lessonplan.OriginManual,
		Version: 1, Revision: 1, Year: 2026,
		Info: lessonplan.Info{
			Title: title, Subject: "História", Grade: "9º ano",
			ClassIDs: []string{"cls_9a"}, DurationMinutes: 100,
		},
		Content: lessonplan.Content{
			Objectives:   []string{"Identificar as causas"},
			Competencies: []lessonplan.BNCCRef{{Code: "EF09HI03", Description: "Analisar revoluções"}},
			Stages:       []lessonplan.Stage{{Name: "Introdução", DurationMinutes: 20, Description: "x"}},
		},
		CreatedAt: t0, UpdatedAt: t0,
	}
	p.SearchTerms = lessonplan.SearchTerms(p.Info, p.Content, "iluminismo")
	return p
}

// ------------------------------------------------------------- ida e volta ---

func TestRoundTripPreservesEveryField(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()

	want := newPlan("lp_1", "usr_ana", "Revolução Francesa")
	want.Favorite = true
	want.SourcePlanID = "lp_origem"
	want.Origin = lessonplan.OriginAI
	want.WizardInput = &lessonplan.WizardInput{
		Subject: "História", Grade: "9º ano", Theme: "Revolução Francesa",
		KnowledgeObjects: "Entender as causas", DurationMinutes: 100,
		Methodology: lessonplan.MethodologyFlippedClass,
		Language:    lessonplan.LanguagePTBR,
		Skills:      []lessonplan.BNCCRef{{Code: "EF09HI03", Description: "Revoluções"}},
		Attachments: []lessonplan.Attachment{{Name: "mapa.pdf"}},
		WebSearch:   true,
	}
	want.Shares = []lessonplan.Share{{
		ID: "shr_1", Target: lessonplan.ShareTargetUser, TargetID: "usr_bruno",
		Access: lessonplan.ShareAccessEdit, SharedBy: "usr_ana", CreatedAt: t0,
	}}
	want.Content.Activities = []lessonplan.Activity{
		{Title: "Linha do tempo", Description: "em duplas", DurationMinutes: 20},
	}
	want.Content.Homework = "Ler páginas 40-48"
	want.Content.Notes = "Turma agitada na sexta"

	if err := repo.Insert(ctx, want); err != nil {
		t.Fatalf("Insert: %v", err)
	}

	got, err := repo.FindByID(ctx, tenant, want.ID)
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}

	if got.Info.Title != want.Info.Title || got.Info.DurationMinutes != want.Info.DurationMinutes {
		t.Errorf("info não sobreviveu: %+v", got.Info)
	}
	if len(got.Content.Competencies) != 1 || got.Content.Competencies[0].Code != "EF09HI03" {
		t.Errorf("competências = %+v", got.Content.Competencies)
	}
	if len(got.Content.Activities) != 1 || got.Content.Activities[0].Title != "Linha do tempo" {
		t.Errorf("atividades = %+v", got.Content.Activities)
	}
	if got.WizardInput == nil || got.WizardInput.Methodology != lessonplan.MethodologyFlippedClass {
		t.Errorf("wizard = %+v", got.WizardInput)
	}
	if len(got.Shares) != 1 || got.Shares[0].Access != lessonplan.ShareAccessEdit {
		t.Errorf("compartilhamentos = %+v", got.Shares)
	}
	if !got.Favorite || got.SourcePlanID != "lp_origem" || got.Origin != lessonplan.OriginAI {
		t.Errorf("metadados = %+v", got)
	}
	if got.Content.Homework != want.Content.Homework || got.Content.Notes != want.Content.Notes {
		t.Errorf("textos livres não sobreviveram")
	}
}

func TestFindByIDIsTenantScoped(t *testing.T) {
	// BR-08 — o tenant faz parte do filtro, não é conferido depois.
	repo := setup(t)
	ctx := context.Background()

	p := newPlan("lp_1", "usr_ana", "Plano")
	if err := repo.Insert(ctx, p); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.FindByID(ctx, other, p.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Errorf("outro tenant: quer not_found, veio %v", lessonplan.CodeOf(err))
	}
}

// ------------------------------------------------------------ lock otimista --

func TestUpdateOptimisticLock(t *testing.T) {
	// FR-18, plan.md D4 — a segunda escrita sobre a mesma revisão é rejeitada.
	repo := setup(t)
	ctx := context.Background()

	p := newPlan("lp_1", "usr_ana", "Plano")
	if err := repo.Insert(ctx, p); err != nil {
		t.Fatal(err)
	}

	first := *p
	first.Revision = 2
	first.Info.Title = "primeira"
	if err := repo.Update(ctx, &first, 1); err != nil {
		t.Fatalf("primeira escrita: %v", err)
	}

	second := *p
	second.Revision = 2
	second.Info.Title = "segunda"
	err := repo.Update(ctx, &second, 1) // revisão desatualizada
	if lessonplan.CodeOf(err) != lessonplan.CodeVersionConflict {
		t.Fatalf("segunda escrita: quer version_conflict, veio %v", lessonplan.CodeOf(err))
	}

	got, _ := repo.FindByID(ctx, tenant, p.ID)
	if got.Info.Title != "primeira" {
		t.Errorf("título = %q; a escrita perdida sobrescreveu", got.Info.Title)
	}
}

func TestUpdateMissingPlanIsNotFound(t *testing.T) {
	// O repositório distingue "não existe" de "revisão avançou".
	repo := setup(t)
	ctx := context.Background()

	p := newPlan("lp_fantasma", "usr_ana", "Plano")
	if err := repo.Update(ctx, p, 1); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Errorf("quer not_found, veio %v", lessonplan.CodeOf(err))
	}
}

// ------------------------------------------------------------------ versões --

func TestInsertVersionIsIdempotent(t *testing.T) {
	// data-model.md § Concorrência — reexecutar a inserção é seguro.
	repo := setup(t)
	ctx := context.Background()

	p := newPlan("lp_1", "usr_ana", "Plano")
	if err := repo.Insert(ctx, p); err != nil {
		t.Fatal(err)
	}

	v := lessonplan.NewVersion("lpv_1", p, 1, lessonplan.ReasonCreated, professor("usr_ana"), t0)
	if err := repo.InsertVersion(ctx, v); err != nil {
		t.Fatalf("primeira inserção: %v", err)
	}
	if err := repo.InsertVersion(ctx, v); err != ports.ErrVersionExists {
		t.Errorf("segunda inserção: quer ErrVersionExists, veio %v", err)
	}

	versions, err := repo.ListVersions(ctx, tenant, p.ID)
	if err != nil {
		t.Fatalf("ListVersions: %v", err)
	}
	if len(versions) != 1 {
		t.Errorf("len(versions) = %d, quer 1 — a inserção duplicada não deve gerar segundo snapshot", len(versions))
	}
}

func TestVersionsAreOrderedNewestFirst(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()

	p := newPlan("lp_1", "usr_ana", "Plano")
	if err := repo.Insert(ctx, p); err != nil {
		t.Fatal(err)
	}
	for n := 1; n <= 3; n++ {
		v := lessonplan.NewVersion("lpv", p, n, lessonplan.ReasonUpdated, professor("usr_ana"), t0)
		if err := repo.InsertVersion(ctx, v); err != nil {
			t.Fatalf("InsertVersion(%d): %v", n, err)
		}
	}

	versions, err := repo.ListVersions(ctx, tenant, p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(versions) != 3 || versions[0].Number != 3 || versions[2].Number != 1 {
		t.Errorf("ordem errada: %d itens, primeiro = %d", len(versions), versions[0].Number)
	}

	v2, err := repo.FindVersion(ctx, tenant, p.ID, 2)
	if err != nil || v2.Number != 2 {
		t.Errorf("FindVersion(2) = %+v, err = %v", v2, err)
	}
	if _, err := repo.FindVersion(ctx, tenant, p.ID, 99); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Errorf("versão inexistente: quer not_found, veio %v", lessonplan.CodeOf(err))
	}
}

func TestDeletePlanKeepsVersions(t *testing.T) {
	// BR-04 — o histórico sobrevive à purga do plano.
	repo := setup(t)
	ctx := context.Background()

	p := newPlan("lp_1", "usr_ana", "Plano")
	if err := repo.Insert(ctx, p); err != nil {
		t.Fatal(err)
	}
	v := lessonplan.NewVersion("lpv_1", p, 1, lessonplan.ReasonCreated, professor("usr_ana"), t0)
	if err := repo.InsertVersion(ctx, v); err != nil {
		t.Fatal(err)
	}

	if err := repo.Delete(ctx, tenant, p.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := repo.FindByID(ctx, tenant, p.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Errorf("plano apagado ainda encontrado")
	}

	versions, err := repo.ListVersions(ctx, tenant, p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(versions) != 1 {
		t.Errorf("BR-04: len(versions) = %d, quer 1", len(versions))
	}
}

// -------------------------------------------------------------------- purga --

func TestFindPurgeable(t *testing.T) {
	// FR-25 — só planos na lixeira com prazo vencido são devolvidos.
	repo := setup(t)
	ctx := context.Background()

	fresh := newPlan("lp_ativo", "usr_ana", "Ativo")

	recent := newPlan("lp_recente", "usr_ana", "Recente")
	if err := recent.Trash(t0, 30*24*time.Hour); err != nil {
		t.Fatal(err)
	}

	expired := newPlan("lp_vencido", "usr_ana", "Vencido")
	if err := expired.Trash(t0.Add(-40*24*time.Hour), 30*24*time.Hour); err != nil {
		t.Fatal(err)
	}

	for _, p := range []*lessonplan.Plan{fresh, recent, expired} {
		if err := repo.Insert(ctx, p); err != nil {
			t.Fatal(err)
		}
	}

	due, err := repo.FindPurgeable(ctx, t0, 10)
	if err != nil {
		t.Fatalf("FindPurgeable: %v", err)
	}
	if len(due) != 1 || due[0].ID != "lp_vencido" {
		ids := make([]string, len(due))
		for i, p := range due {
			ids[i] = p.ID
		}
		t.Errorf("purgáveis = %v, quer [lp_vencido]", ids)
	}
}

// ---------------------------------------------------------------- listagem ---

func TestListVisibilityForProfessor(t *testing.T) {
	// PM-02 — professor vê os próprios planos e os compartilhados com ele.
	repo := setup(t)
	ctx := context.Background()

	own := newPlan("lp_ana", "usr_ana", "Da Ana")

	sharedUser := newPlan("lp_user", "usr_carla", "Compartilhado com Bruno")
	sharedUser.Shares = []lessonplan.Share{{
		ID: "shr_1", Target: lessonplan.ShareTargetUser, TargetID: "usr_bruno",
		Access: lessonplan.ShareAccessView, CreatedAt: t0,
	}}

	sharedClass := newPlan("lp_class", "usr_carla", "Compartilhado com turma")
	sharedClass.Shares = []lessonplan.Share{{
		ID: "shr_2", Target: lessonplan.ShareTargetClass, TargetID: "cls_8b",
		Access: lessonplan.ShareAccessView, CreatedAt: t0,
	}}

	sharedSchool := newPlan("lp_school", "usr_carla", "Compartilhado com escola")
	sharedSchool.Shares = []lessonplan.Share{{
		ID: "shr_3", Target: lessonplan.ShareTargetSchool, TargetID: tenant,
		Access: lessonplan.ShareAccessView, CreatedAt: t0,
	}}

	invisible := newPlan("lp_carla", "usr_carla", "Só da Carla")

	for _, p := range []*lessonplan.Plan{own, sharedUser, sharedClass, sharedSchool, invisible} {
		if err := repo.Insert(ctx, p); err != nil {
			t.Fatal(err)
		}
	}

	// Bruno está em cls_8b; não é dono de nada.
	bruno := professor("usr_bruno", "cls_8b")
	page, err := repo.List(ctx, bruno, lessonplan.Query{}.Normalize())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	got := map[string]bool{}
	for _, p := range page.Items {
		got[p.ID] = true
	}
	for _, want := range []string{"lp_user", "lp_class", "lp_school"} {
		if !got[want] {
			t.Errorf("Bruno deveria ver %s", want)
		}
	}
	if got["lp_carla"] || got["lp_ana"] {
		t.Errorf("Bruno viu plano que não deveria: %v", got)
	}
}

func TestListVisibilityForCoordinator(t *testing.T) {
	// PM-03 — coordenador vê todo o tenant, e nada de outro tenant.
	repo := setup(t)
	ctx := context.Background()

	mine := newPlan("lp_1", "usr_ana", "Do tenant")
	foreign := newPlan("lp_2", "usr_ana", "De outra escola")
	foreign.TenantID = other
	// Rascunho não enviado fica fora da visão da coordenação (ver
	// TestCoordinationDraftVisibilityMatchesCan); aqui o assunto é o tenant.
	mine.Status, foreign.Status = lessonplan.StatusPublished, lessonplan.StatusPublished

	for _, p := range []*lessonplan.Plan{mine, foreign} {
		if err := repo.Insert(ctx, p); err != nil {
			t.Fatal(err)
		}
	}

	coord := lessonplan.Actor{
		UserID: "usr_coord", Role: lessonplan.RoleCoordinator, TenantID: tenant,
	}
	page, err := repo.List(ctx, coord, lessonplan.Query{}.Normalize())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(page.Items) != 1 || page.Items[0].ID != "lp_1" {
		t.Errorf("coordenador viu %d itens", len(page.Items))
	}
}

func TestListVisibilityForStudent(t *testing.T) {
	// Aluno vê só plano publicado de turma em que está matriculado — mesma
	// regra de Plan.Can(CapView). Antes, o aluno caía no caminho do
	// coordenador e listava rascunhos e lixeira do tenant inteiro.
	repo := setup(t)
	ctx := context.Background()

	published := newPlan("lp_pub", "usr_ana", "Publicado da turma")
	published.Status = lessonplan.StatusPublished

	draft := newPlan("lp_draft", "usr_ana", "Rascunho secreto")

	trashed := newPlan("lp_trash", "usr_ana", "Na lixeira")
	trashed.Status = lessonplan.StatusTrashed

	otherClass := newPlan("lp_outra", "usr_ana", "Publicado de outra turma")
	otherClass.Status = lessonplan.StatusPublished
	otherClass.Info.ClassIDs = []string{"cls_9b"}

	foreign := newPlan("lp_fora", "usr_ana", "Publicado de outra escola")
	foreign.Status = lessonplan.StatusPublished
	foreign.TenantID = other

	for _, p := range []*lessonplan.Plan{published, draft, trashed, otherClass, foreign} {
		if err := repo.Insert(ctx, p); err != nil {
			t.Fatal(err)
		}
	}

	student := lessonplan.Actor{
		UserID: "stu_bia", Role: lessonplan.RoleStudent, TenantID: tenant,
		ClassIDs: []string{"cls_9a"},
	}

	// Com Normalize (rota /v1/lesson-plans) e sem (biblioteca e homes chamam
	// List com Query crua, sem filtro de status).
	for _, q := range []lessonplan.Query{lessonplan.Query{}.Normalize(), {Limit: 50}} {
		page, err := repo.List(ctx, student, q)
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if len(page.Items) != 1 || page.Items[0].ID != "lp_pub" {
			ids := make([]string, 0, len(page.Items))
			for _, p := range page.Items {
				ids = append(ids, p.ID)
			}
			t.Errorf("aluno viu %v; queria só [lp_pub] (query %+v)", ids, q)
		}
		if page.Total != 1 {
			t.Errorf("total = %d; queria 1", page.Total)
		}
	}

	// Aluno sem turma não vê nada (e o filtro $in não pode quebrar com nil).
	noClass := student
	noClass.ClassIDs = nil
	page, err := repo.List(ctx, noClass, lessonplan.Query{}.Normalize())
	if err != nil {
		t.Fatalf("List sem turma: %v", err)
	}
	if len(page.Items) != 0 {
		t.Errorf("aluno sem turma viu %d itens", len(page.Items))
	}

	// Papel desconhecido não herda a visão de tenant do coordenador.
	unknown := lessonplan.Actor{UserID: "usr_x", Role: "visitante", TenantID: tenant}
	page, err = repo.List(ctx, unknown, lessonplan.Query{}.Normalize())
	if err != nil {
		t.Fatalf("List papel desconhecido: %v", err)
	}
	if len(page.Items) != 0 {
		t.Errorf("papel desconhecido viu %d itens", len(page.Items))
	}
}

func TestListFilters(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()

	hist := newPlan("lp_hist", "usr_ana", "Revolução Francesa")

	mat := newPlan("lp_mat", "usr_ana", "Frações")
	mat.Info.Subject = "Matemática"
	mat.Info.Grade = "7º ano"
	mat.Info.ClassIDs = []string{"cls_7a"}
	mat.Favorite = true
	mat.Content.Skills = []lessonplan.BNCCRef{{Code: "EF07MA05", Description: "Frações"}}
	mat.SearchTerms = lessonplan.SearchTerms(mat.Info, mat.Content, "")

	archived := newPlan("lp_arq", "usr_ana", "Arquivado")
	if err := archived.Archive(t0); err != nil {
		t.Fatal(err)
	}

	for _, p := range []*lessonplan.Plan{hist, mat, archived} {
		if err := repo.Insert(ctx, p); err != nil {
			t.Fatal(err)
		}
	}

	ana := professor("usr_ana", "cls_9a")
	cases := []struct {
		name  string
		query lessonplan.Query
		want  []string
	}{
		{"padrão esconde arquivado", lessonplan.Query{}, []string{"lp_hist", "lp_mat"}},
		{"disciplina", lessonplan.Query{Subject: "Matemática"}, []string{"lp_mat"}},
		{"disciplina minúscula", lessonplan.Query{Subject: "matemática"}, []string{"lp_mat"}},
		{"série", lessonplan.Query{Grade: "7º ano"}, []string{"lp_mat"}},
		{"turma", lessonplan.Query{ClassID: "cls_7a"}, []string{"lp_mat"}},
		{"ano letivo", lessonplan.Query{Year: 2026}, []string{"lp_hist", "lp_mat"}},
		{"favoritos", lessonplan.Query{FavoriteOnly: true}, []string{"lp_mat"}},
		{"busca prosa", lessonplan.Query{Text: "revolução"}, []string{"lp_hist"}},
		{"busca código BNCC", lessonplan.Query{Text: "EF07MA05"}, []string{"lp_mat"}},
		{"busca sem resultado", lessonplan.Query{Text: "fotossíntese"}, nil},
		{
			"status explícito",
			lessonplan.Query{Statuses: []lessonplan.Status{lessonplan.StatusArchived}},
			[]string{"lp_arq"},
		},
	}

	for _, c := range cases {
		page, err := repo.List(ctx, ana, c.query.Normalize())
		if err != nil {
			t.Fatalf("%s: List: %v", c.name, err)
		}
		got := map[string]bool{}
		for _, p := range page.Items {
			got[p.ID] = true
		}
		if len(got) != len(c.want) {
			t.Errorf("%s: %d itens, quer %d", c.name, len(got), len(c.want))
			continue
		}
		for _, id := range c.want {
			if !got[id] {
				t.Errorf("%s: falta %s", c.name, id)
			}
		}
	}
}

func TestListPaginationIsTotalOrdered(t *testing.T) {
	// FR-21 — o cursor não perde nem repete item, mesmo com updated_at igual.
	repo := setup(t)
	ctx := context.Background()

	// Mesmo updated_at de propósito: o desempate por _id é o que faz a ordenação
	// ser total.
	for i := 0; i < 5; i++ {
		p := newPlan("lp_"+string(rune('a'+i)), "usr_ana", "Plano")
		if err := repo.Insert(ctx, p); err != nil {
			t.Fatal(err)
		}
	}

	ana := professor("usr_ana", "cls_9a")
	seen := map[string]bool{}
	var cursor *lessonplan.Cursor

	for page := 0; page < 10; page++ {
		res, err := repo.List(ctx, ana, lessonplan.Query{Limit: 2, Cursor: cursor}.Normalize())
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if res.Total != 5 {
			t.Errorf("total = %d, quer 5", res.Total)
		}
		for _, p := range res.Items {
			if seen[p.ID] {
				t.Errorf("plano %s repetido entre páginas", p.ID)
			}
			seen[p.ID] = true
		}
		if res.NextCursor == "" {
			break
		}
		c, err := lessonplan.DecodeCursor(res.NextCursor)
		if err != nil {
			t.Fatalf("DecodeCursor: %v", err)
		}
		cursor = c
	}
	if len(seen) != 5 {
		t.Errorf("paginação devolveu %d de 5", len(seen))
	}
}

func TestListSharedOnlyExcludesOwn(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()

	own := newPlan("lp_own", "usr_bruno", "Do Bruno")
	shared := newPlan("lp_shared", "usr_ana", "Compartilhado")
	shared.Shares = []lessonplan.Share{{
		ID: "shr_1", Target: lessonplan.ShareTargetUser, TargetID: "usr_bruno",
		Access: lessonplan.ShareAccessView, CreatedAt: t0,
	}}

	for _, p := range []*lessonplan.Plan{own, shared} {
		if err := repo.Insert(ctx, p); err != nil {
			t.Fatal(err)
		}
	}

	page, err := repo.List(ctx, professor("usr_bruno"),
		lessonplan.Query{SharedOnly: true}.Normalize())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(page.Items) != 1 || page.Items[0].ID != "lp_shared" {
		t.Errorf("compartilhados comigo = %d itens", len(page.Items))
	}
}

func TestSearchFilterIsNotRegexInjectable(t *testing.T) {
	// O filtro de disciplina vira regex ancorada; metacaracteres do usuário não
	// podem virar padrão.
	repo := setup(t)
	ctx := context.Background()

	p := newPlan("lp_1", "usr_ana", "Plano")
	p.Info.Subject = "História"
	p.SearchTerms = lessonplan.SearchTerms(p.Info, p.Content, "")
	if err := repo.Insert(ctx, p); err != nil {
		t.Fatal(err)
	}

	ana := professor("usr_ana", "cls_9a")
	page, err := repo.List(ctx, ana, lessonplan.Query{Subject: ".*"}.Normalize())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(page.Items) != 0 {
		t.Errorf("\".*\" casou %d planos; deveria ser tratado como texto literal", len(page.Items))
	}
}

func TestEnsureIndexesIsIdempotent(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	// setup já criou uma vez; criar de novo não deve falhar.
	if err := repo.EnsureIndexes(ctx); err != nil {
		t.Errorf("EnsureIndexes na segunda chamada: %v", err)
	}
}

func TestUniqueIndexOnVersionNumber(t *testing.T) {
	// BR-09 — a unicidade de (plan_id, number) é garantida pelo banco, não só
	// pelo código.
	repo := setup(t)
	ctx := context.Background()

	p := newPlan("lp_1", "usr_ana", "Plano")
	if err := repo.Insert(ctx, p); err != nil {
		t.Fatal(err)
	}

	a := lessonplan.NewVersion("lpv_a", p, 1, lessonplan.ReasonCreated, professor("usr_ana"), t0)
	if err := repo.InsertVersion(ctx, a); err != nil {
		t.Fatal(err)
	}

	// Outro snapshot, mesmo número, conteúdo diferente.
	b := lessonplan.NewVersion("lpv_b", p, 1, lessonplan.ReasonUpdated, professor("usr_bruno"), t0)
	b.Info.Title = "conteúdo divergente"
	if err := repo.InsertVersion(ctx, b); err != ports.ErrVersionExists {
		t.Errorf("quer ErrVersionExists, veio %v", err)
	}

	got, err := repo.FindVersion(ctx, tenant, p.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got.Info.Title == "conteúdo divergente" {
		t.Error("o snapshot original foi sobrescrito")
	}
}

// Guarda de sanidade: o documento gravado usa os nomes de campo de
// data-model.md. Se alguém renomear uma tag bson, este teste falha antes de a
// migração virar problema em produção.
func TestDocumentShapeMatchesDataModel(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()

	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		t.Skip("MONGO_URI não definida")
	}

	p := newPlan("lp_1", "usr_ana", "Plano")
	if err := repo.Insert(ctx, p); err != nil {
		t.Fatal(err)
	}

	client, db, err := mongoadapter.Connect(ctx, uri, "didax_test_"+t.Name())
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer func() { _ = client.Disconnect(context.Background()) }()

	var raw bson.M
	if err := db.Collection(mongoadapter.CollPlans).FindOne(ctx, bson.M{"_id": "lp_1"}).Decode(&raw); err != nil {
		t.Fatalf("leitura crua: %v", err)
	}

	for _, field := range []string{
		"tenant_id", "owner_id", "status", "origin", "version", "revision",
		"favorite", "year", "info", "content", "search_terms",
		"created_at", "updated_at",
	} {
		if _, ok := raw[field]; !ok {
			t.Errorf("documento sem o campo %q previsto em data-model.md", field)
		}
	}
}

func TestListAwaitingReviewFilter(t *testing.T) {
	// Fila de aprovação do coordenador (M2): só rascunhos enviados.
	repo := setup(t)
	ctx := context.Background()
	waiting := newPlan("lp_fila", "usr_ana", "Enviado")
	waiting.AwaitingReview = true
	other := newPlan("lp_rasc", "usr_ana", "Rascunho comum")
	for _, p := range []*lessonplan.Plan{waiting, other} {
		if err := repo.Insert(ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	coord := lessonplan.Actor{UserID: "usr_coord", Role: lessonplan.RoleCoordinator, TenantID: tenant}
	page, err := repo.List(ctx, coord, lessonplan.Query{AwaitingReview: true}.Normalize())
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || page.Items[0].ID != "lp_fila" {
		t.Fatalf("fila = %d itens; quer só lp_fila", len(page.Items))
	}
}

// FR-38..FR-46: plano anual e base livro sobrevivem à ida e volta, inclusive
// no snapshot de versão; o PDF do livro nunca é gravado; o filtro por tipo
// trata plano antigo (sem o campo) como aula.
func TestAnnualPlanRoundTripAndKindFilter(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()

	annual := newPlan("lp_anual", "usr_ana", "Plano anual de História")
	annual.Kind = lessonplan.KindAnnual
	annual.Content.Stages = nil
	annual.Content.Annual = &lessonplan.Annual{
		PeriodKind: lessonplan.PeriodTrimester, LessonsPerWeek: 3,
		Periods: []lessonplan.AnnualPeriod{{
			Name: "1º trimestre", Start: "2026-02-01", End: "2026-05-10", Assessment: []string{"Seminário"},
			Units: []lessonplan.AnnualUnit{{
				Title: "Brasil Colônia", Contents: []string{"Capitanias"}, Lessons: 18, Methodology: "Fontes primárias",
				Skills: []lessonplan.BNCCRef{{Code: "EF07HI09", Description: "Colonização"}},
			}},
		}},
	}
	annual.WizardInput = &lessonplan.WizardInput{
		Subject: "História", Grade: "7º ano", Kind: lessonplan.KindAnnual, Base: lessonplan.BaseBook,
		BookTitle: "História Sempre", BookSummary: "Cap. 1 Colônia", BookFileName: "historia.pdf",
		BookFile:   &lessonplan.BookFile{ContentType: "application/pdf", Data: []byte("%PDF-segredo")},
		PeriodKind: lessonplan.PeriodTrimester, LessonsPerWeek: 3,
	}
	if err := repo.Insert(ctx, annual); err != nil {
		t.Fatal(err)
	}
	old := newPlan("lp_antigo", "usr_ana", "Plano antigo") // Kind vazio, como antes do FR-38
	if err := repo.Insert(ctx, old); err != nil {
		t.Fatal(err)
	}

	got, err := repo.FindByID(ctx, tenant, "lp_anual")
	if err != nil {
		t.Fatal(err)
	}
	if got.Kind != lessonplan.KindAnnual || got.Content.Annual == nil {
		t.Fatalf("plano anual = %+v", got)
	}
	if d := lessonplan.DiffSnapshots(annual.Snapshot(), got.Snapshot()); len(d) != 0 {
		t.Fatalf("ida e volta mudou o plano: %+v", d)
	}
	w := got.WizardInput
	if w.Base != lessonplan.BaseBook || w.BookFileName != "historia.pdf" || w.BookSummary != "Cap. 1 Colônia" ||
		w.PeriodKind != lessonplan.PeriodTrimester || w.LessonsPerWeek != 3 || w.Kind != lessonplan.KindAnnual {
		t.Fatalf("wizard = %+v", w)
	}
	if w.BookFile != nil {
		t.Fatal("o PDF do livro foi gravado")
	}
	if gotOld, _ := repo.FindByID(ctx, tenant, "lp_antigo"); gotOld.Kind != lessonplan.KindLesson {
		t.Fatalf("plano antigo deveria ler como aula, veio %q", gotOld.Kind)
	}

	// Versão guarda a divisão anual.
	v := lessonplan.NewVersion("lpv_a1", annual, 1, lessonplan.ReasonCreated, professor("usr_ana"), t0)
	if err := repo.InsertVersion(ctx, v); err != nil {
		t.Fatal(err)
	}
	gv, err := repo.FindVersion(ctx, tenant, "lp_anual", 1)
	if err != nil || gv.Content.Annual == nil || gv.Content.Annual.Periods[0].Units[0].Lessons != 18 {
		t.Fatalf("versão = %+v %v", gv, err)
	}

	ana := professor("usr_ana")
	for kind, want := range map[lessonplan.Kind]string{lessonplan.KindAnnual: "lp_anual", lessonplan.KindLesson: "lp_antigo"} {
		page, err := repo.List(ctx, ana, lessonplan.Query{Kind: kind}.Normalize())
		if err != nil || len(page.Items) != 1 || page.Items[0].ID != want {
			t.Fatalf("kind=%s = %+v %v", kind, page, err)
		}
	}
}
