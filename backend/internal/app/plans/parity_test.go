package plans_test

import (
	"context"
	"crypto/sha1"
	"fmt"
	"io"
	"log/slog"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/analytics"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	mongoadapter "github.com/tonnarruda/didax/backend/internal/adapters/mongo"
	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Testes de paridade entre adaptadores.
//
// Os testes de caso de uso rodam sobre o memrepo, mas produção só sobe com
// MongoDB. Os bugs C1, C2 e A1 do review E2E viviam justamente nessa
// diferença: o memrepo guarda o objeto inteiro, o Mongo não. Aqui cada cenário
// roda nos dois adaptadores e confere uma única propriedade: o plano que o
// serviço devolveu é o mesmo que uma leitura nova do banco devolve.
//
// O Mongo só roda com MONGO_URI definida (como os demais testes de integração).

type planStore interface {
	ports.Repository
	ports.HandoffRepository
}

type parityHarness struct {
	t     *testing.T
	name  string
	mongo bool
	svc   *plans.Service
	ana   lessonplan.Actor
	bruno lessonplan.Actor
	coord lessonplan.Actor
}

// forEachStore roda o cenário no memrepo e, com MONGO_URI, no MongoDB.
func forEachStore(t *testing.T, scenario func(t *testing.T, h *parityHarness)) {
	t.Helper()
	t.Run("memrepo", func(t *testing.T) {
		scenario(t, newParityHarness(t, "memrepo", false, memrepo.New()))
	})
	t.Run("mongo", func(t *testing.T) {
		uri := os.Getenv("MONGO_URI")
		if uri == "" {
			t.Skip("MONGO_URI não definida: paridade com MongoDB não verificada")
		}
		ctx := context.Background()
		// Nome curto e determinístico: o Mongo limita o nome do banco a 63 bytes.
		dbName := fmt.Sprintf("didax_parity_%x", sha1.Sum([]byte(t.Name())))[:40]
		client, db, err := mongoadapter.Connect(ctx, uri, dbName)
		if err != nil {
			t.Fatalf("Connect: %v", err)
		}
		t.Cleanup(func() {
			_ = db.Drop(context.Background())
			_ = client.Disconnect(context.Background())
		})
		repo := mongoadapter.NewRepo(db)
		if err := repo.EnsureIndexes(ctx); err != nil {
			t.Fatalf("EnsureIndexes: %v", err)
		}
		scenario(t, newParityHarness(t, "mongo", true, repo))
	})
}

func newParityHarness(t *testing.T, name string, isMongo bool, store planStore) *parityHarness {
	clock := &sys.FixedClock{T: time.Date(2026, 5, 20, 14, 0, 0, 0, time.UTC)}
	svc := plans.New(store, &ai.Fake{}, analytics.NewRecorder(), clock, &sys.SeqIDGen{}, plans.Options{
		Logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
		Handoffs: store,
	})
	return &parityHarness{
		t: t, name: name, mongo: isMongo, svc: svc,
		ana:   lessonplan.Actor{UserID: "usr_ana", Name: "Prof. Ana", Role: lessonplan.RoleProfessor, TenantID: tenant, ClassIDs: []string{"cls_9a"}},
		bruno: lessonplan.Actor{UserID: "usr_bruno", Name: "Prof. Bruno", Role: lessonplan.RoleProfessor, TenantID: tenant, ClassIDs: []string{"cls_8b"}},
		coord: lessonplan.Actor{UserID: "usr_coord", Name: "Coord. Célia", Role: lessonplan.RoleCoordinator, TenantID: tenant},
	}
}

func (h *parityHarness) ctx() context.Context { return context.Background() }

func (h *parityHarness) create() *lessonplan.Plan {
	h.t.Helper()
	p, err := h.svc.Create(h.ctx(), h.ana, plans.CreateInput{
		Info: lessonplan.Info{
			Title: "Frações", Subject: "Matemática", Grade: "6º ano",
			ClassIDs: []string{"cls_9a"}, DurationMinutes: 50,
		},
		Content: lessonplan.Content{
			Objectives:  []string{"Comparar frações"},
			Syllabus:    "Frações equivalentes",
			Methodology: "Resolução de problemas",
			Homework:    "Lista 3",
			Notes:       "Trazer régua",
			Stages:      []lessonplan.Stage{{Name: "Abertura", DurationMinutes: 10, Description: "Problema inicial"}},
		},
	})
	if err != nil {
		h.t.Fatalf("Create: %v", err)
	}
	return p
}

func (h *parityHarness) must(p *lessonplan.Plan, err error) *lessonplan.Plan {
	h.t.Helper()
	if err != nil {
		h.t.Fatalf("ação falhou: %v", err)
	}
	return p
}

// persisted relê o plano com a mesma identidade de quem agiu por último.
func (h *parityHarness) persisted(actor lessonplan.Actor, id string) *lessonplan.Plan {
	h.t.Helper()
	p, err := h.svc.Get(h.ctx(), actor, id)
	if err != nil {
		h.t.Fatalf("Get: %v", err)
	}
	return p
}

// view é a projeção comparável do plano: ignora diferenças de representação
// (nil x slice vazio, fuso) e mantém tudo o que o usuário enxerga.
type view struct {
	Status, PreArchive, PreTrash      string
	AwaitingReview, Favorite          bool
	ReviewComment, ReviewedBy         string
	ReviewDueAt                       string
	Archived, Trashed, PurgeScheduled bool
	Shares                            []string
	Title, Syllabus, Methodology      string
	Homework, Notes                   string
	Objectives, ClassIDs              []string
	Stages                            int
	Version, Revision                 int
}

func viewOf(p *lessonplan.Plan) view {
	shares := []string{}
	for _, s := range p.Shares {
		shares = append(shares, string(s.Target)+":"+s.TargetID+":"+string(s.Access))
	}
	due := ""
	if p.ReviewDueAt != nil {
		due = p.ReviewDueAt.UTC().Format(time.RFC3339)
	}
	return view{
		Status: string(p.Status), PreArchive: string(p.PreArchiveStatus), PreTrash: string(p.PreTrashStatus),
		AwaitingReview: p.AwaitingReview, Favorite: p.Favorite,
		ReviewComment: p.ReviewComment, ReviewedBy: p.ReviewedBy, ReviewDueAt: due,
		Archived: p.ArchivedAt != nil, Trashed: p.TrashedAt != nil, PurgeScheduled: p.PurgeAfter != nil,
		Shares: shares,
		Title:  p.Info.Title, Syllabus: p.Content.Syllabus, Methodology: p.Content.Methodology,
		Homework: p.Content.Homework, Notes: p.Content.Notes,
		Objectives: orEmpty(p.Content.Objectives), ClassIDs: orEmpty(p.Info.ClassIDs),
		Stages:  len(p.Content.Stages),
		Version: p.Version, Revision: p.Revision,
	}
}

func orEmpty(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// gap descreve uma divergência conhecida do Mongo, com o ID do achado do review.
// Enquanto o bug existir, o subteste do Mongo é pulado com o motivo. Quando o
// bug for corrigido, o teste FALHA pedindo para remover o gap: assim a marcação
// não sobrevive à correção.
type gap struct{ id, why string }

// assertPersisted confere que a leitura do banco é igual ao que a ação devolveu.
func (h *parityHarness) assertPersisted(step string, returned *lessonplan.Plan, actor lessonplan.Actor, known *gap) {
	h.t.Helper()
	got, want := viewOf(h.persisted(actor, returned.ID)), viewOf(returned)
	diff := diffViews(want, got)

	switch {
	case known != nil && h.mongo && diff != "":
		h.t.Skipf("lacuna conhecida %s (%s) em %q: %s", known.id, known.why, step, diff)
	case known != nil && h.mongo && diff == "":
		h.t.Fatalf("%q: a lacuna %s não se reproduz mais no Mongo; remova o gap deste passo", step, known.id)
	case diff != "":
		h.t.Fatalf("%s: %q não persistiu como devolvido: %s", h.name, step, diff)
	}
}

func diffViews(want, got view) string {
	var out []string
	wv, gv := reflect.ValueOf(want), reflect.ValueOf(got)
	for i := 0; i < wv.NumField(); i++ {
		if !reflect.DeepEqual(wv.Field(i).Interface(), gv.Field(i).Interface()) {
			out = append(out, fmt.Sprintf("%s: devolvido=%v gravado=%v",
				wv.Type().Field(i).Name, wv.Field(i).Interface(), gv.Field(i).Interface()))
		}
	}
	return strings.Join(out, "; ")
}

// C2 — $set com omitempty no Mongo não grava campo que volta a vazio.
var gapC2 = &gap{id: "C2", why: "Repo.Update usa $set de struct com omitempty; corrigir na Fase 2.1"}

// ----------------------------------------------------------------- cenários ---

func TestParityCreateAndEdit(t *testing.T) {
	forEachStore(t, func(t *testing.T, h *parityHarness) {
		p := h.create()
		h.assertPersisted("criar", p, h.ana, nil)

		title, syllabus := "Frações equivalentes", "Comparação e simplificação"
		p = h.must(h.svc.Update(h.ctx(), h.ana, p.ID, plans.UpdateInput{
			ExpectedVersion: p.Version,
			Patch: lessonplan.Patch{
				Info:    &lessonplan.InfoPatch{Title: &title},
				Content: &lessonplan.ContentPatch{Syllabus: &syllabus},
			},
		}))
		h.assertPersisted("editar texto", p, h.ana, nil)
	})
}

func TestParityClearingContentFields(t *testing.T) {
	// Professor apaga a tarefa de casa, as observações e todos os objetivos.
	forEachStore(t, func(t *testing.T, h *parityHarness) {
		p := h.create()
		empty, none := "", []string{}
		p = h.must(h.svc.Update(h.ctx(), h.ana, p.ID, plans.UpdateInput{
			ExpectedVersion: p.Version,
			Patch: lessonplan.Patch{Content: &lessonplan.ContentPatch{
				Homework: &empty, Notes: &empty, Objectives: &none,
			}},
		}))
		if p.Content.Homework != "" || len(p.Content.Objectives) != 0 {
			t.Fatalf("o serviço não esvaziou os campos: %+v", p.Content)
		}
		// Persiste no Mongo: o subdocumento `content` vai inteiro no $set, então
		// o omitempty dos campos internos não deixa valor antigo para trás.
		h.assertPersisted("esvaziar campos", p, h.ana, nil)
	})
}

func TestParityReviewCycle(t *testing.T) {
	// Enviar → devolver → reenviar → aprovar.
	forEachStore(t, func(t *testing.T, h *parityHarness) {
		p := h.create()

		p = h.must(h.svc.SubmitForReview(h.ctx(), h.ana, p.ID))
		if !p.AwaitingReview {
			t.Fatal("enviar não marcou AwaitingReview")
		}
		h.assertPersisted("enviar para aprovação", p, h.ana, nil)

		due := time.Date(2026, 5, 25, 12, 0, 0, 0, time.UTC)
		p = h.must(h.svc.ReturnForRevision(h.ctx(), h.coord, p.ID, plans.ReviewInput{
			Comment: "inclua a habilidade da BNCC", DueAt: &due,
		}))
		if p.AwaitingReview {
			t.Fatal("devolver não limpou AwaitingReview")
		}
		h.assertPersisted("devolver com comentário", p, h.coord, gapC2)
	})
}

func TestParityResubmitAndApprove(t *testing.T) {
	// Separado do ciclo acima para que a lacuna da devolução não esconda o
	// resto: aqui o plano é reenviado e aprovado sem comentário.
	forEachStore(t, func(t *testing.T, h *parityHarness) {
		p := h.create()
		p = h.must(h.svc.SubmitForReview(h.ctx(), h.ana, p.ID))
		p = h.must(h.svc.ApproveWithReview(h.ctx(), h.coord, p.ID, plans.ReviewInput{}))
		if p.Status != lessonplan.StatusPublished {
			t.Fatalf("aprovar: status %s", p.Status)
		}
		h.assertPersisted("aprovar", p, h.coord, gapC2)
	})
}

func TestParityShareAndRevoke(t *testing.T) {
	forEachStore(t, func(t *testing.T, h *parityHarness) {
		p := h.create()
		share, err := h.svc.Share(h.ctx(), h.ana, p.ID, plans.ShareInput{
			Target: lessonplan.ShareTargetUser, TargetID: h.bruno.UserID, Access: lessonplan.ShareAccessView,
		})
		if err != nil {
			t.Fatalf("Share: %v", err)
		}
		shared := h.persisted(h.ana, p.ID)
		if len(shared.Shares) != 1 {
			t.Fatalf("%s: compartilhamento não persistiu: %d", h.name, len(shared.Shares))
		}
		if _, err := h.svc.Get(h.ctx(), h.bruno, p.ID); err != nil {
			t.Fatalf("Bruno deveria ver o plano compartilhado: %v", err)
		}

		if err := h.svc.Unshare(h.ctx(), h.ana, p.ID, share.ID); err != nil {
			t.Fatalf("Unshare: %v", err)
		}
		_, err = h.svc.Get(h.ctx(), h.bruno, p.ID)
		revoked := lessonplan.CodeOf(err) == lessonplan.CodeNotFound
		switch {
		case !revoked && h.mongo:
			t.Skipf("lacuna conhecida %s (%s): Bruno ainda vê o plano depois de revogado", gapC2.id, gapC2.why)
		case revoked && h.mongo:
			// Se passou no Mongo, o C2 foi corrigido: o teste segue valendo
			// normalmente, sem marcação a remover.
		case !revoked:
			t.Fatalf("%s: Bruno ainda vê o plano depois de revogado (err=%v)", h.name, err)
		}
	})
}

func TestParityFavorite(t *testing.T) {
	forEachStore(t, func(t *testing.T, h *parityHarness) {
		p := h.create()
		p = h.must(h.svc.SetFavorite(h.ctx(), h.ana, p.ID, true))
		h.assertPersisted("favoritar", p, h.ana, nil)
		p = h.must(h.svc.SetFavorite(h.ctx(), h.ana, p.ID, false))
		h.assertPersisted("desfavoritar", p, h.ana, nil)
	})
}

func TestParityArchiveAndTrashRoundTrip(t *testing.T) {
	forEachStore(t, func(t *testing.T, h *parityHarness) {
		p := h.create()
		p = h.must(h.svc.Archive(h.ctx(), h.ana, p.ID))
		h.assertPersisted("arquivar", p, h.ana, nil)
		p = h.must(h.svc.Unarchive(h.ctx(), h.ana, p.ID))
		h.assertPersisted("desarquivar", p, h.ana, gapC2)
	})
}

func TestParityTrashAndRestore(t *testing.T) {
	forEachStore(t, func(t *testing.T, h *parityHarness) {
		p := h.create()
		p = h.must(h.svc.Trash(h.ctx(), h.ana, p.ID))
		h.assertPersisted("mover para a lixeira", p, h.ana, nil)
		p = h.must(h.svc.Restore(h.ctx(), h.ana, p.ID))
		h.assertPersisted("restaurar da lixeira", p, h.ana, gapC2)
	})
}
