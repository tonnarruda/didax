package e2e

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/tonnarruda/didax/backend/cmd/api/compose"
	"github.com/tonnarruda/didax/backend/config"
	"github.com/tonnarruda/didax/backend/services/identity"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

// Roteiros da assinatura (T-13): vagas de professor pela API (AC-52), corte suave
// (AC-53), espelho do status (AC-54) e o outbox com o billing fora do ar (AC-42).

// TestIntegrationSeatsAndSubscription percorre, com 2 vagas: convidar até o
// limite, revogar para liberar, suspender e reativar, subir as vagas e, depois,
// suspender a assinatura e reativá-la.
func TestIntegrationSeatsAndSubscription(t *testing.T) {
	e := newE2E(t)
	r := e.want(e.do("POST", "/api/v1/backoffice/schools", e.ops, "", `{"name":"Escola Vagas","teacherSeats":2,"aiMonthlyCredits":600,"admin":{"name":"Diretora Vera","email":"vera@vagas.test"}}`), 201)
	school, year := r.str("school", "id"), r.str("academicYear", "id")
	admin := e.accept(r.str("invites", "0", "link"))
	invite := func(email string, want int) reply {
		t.Helper()
		return e.want(e.do("POST", "/api/v1/schools/current/invites", admin, school, fmt.Sprintf(`{"email":%q,"name":"Prof Teste","role":"TEACHER"}`, email)), want)
	}
	member := func(userID, status string, want int) {
		t.Helper()
		e.want(e.do("PATCH", "/api/v1/schools/current/members/"+userID, admin, school, fmt.Sprintf(`{"status":%q}`, status)), want)
	}
	seats := func(want string) {
		t.Helper()
		got := e.want(e.do("GET", "/api/v1/schools/current/seats", admin, school, ""), 200)
		if strings.TrimSpace(got.raw) != want {
			t.Fatalf("vagas = %s, quero %s", got.raw, want)
		}
	}

	// AC-52: dois convites; o 3º estoura.
	p1 := invite("p1@vagas.test", 201)
	invite("p2@vagas.test", 201)
	full := invite("p3@vagas.test", 402)
	if full.str("error", "code") != "PAYMENT_REQUIRED" || full.str("error", "message") != "Limite de professores contratados atingido." {
		t.Fatal(full.raw)
	}
	seats(`{"teacherSeats":2,"used":2,"available":0}`)
	// Revogar o convite de p1 libera a vaga; p3 entra e aceita.
	e.want(e.do("DELETE", "/api/v1/schools/current/invites/"+p1.str("inviteId"), admin, school, ""), 204)
	p3 := e.accept(invite("p3@vagas.test", 201).str("link"))
	p3ID := e.userID(p3)
	// Suspende p3, p1 ocupa a vaga livre, e reativar p3 estoura.
	member(p3ID, "SUSPENDED", 200)
	invite("p1@vagas.test", 201)
	member(p3ID, "ACTIVE", 402)
	// O backoffice sobe para 3 vagas: reativa.
	e.want(e.do("PATCH", "/api/v1/backoffice/schools/"+school+"/subscription", e.ops, "", `{"teacherSeats":3}`), 200)
	member(p3ID, "ACTIVE", 200)
	seats(`{"teacherSeats":3,"used":3,"available":0}`)
	// FR-53: reduzir abaixo do ocupado não suspende ninguém.
	e.want(e.do("PATCH", "/api/v1/backoffice/schools/"+school+"/subscription", e.ops, "", `{"teacherSeats":1}`), 200)
	seats(`{"teacherSeats":1,"used":3,"available":0}`)
	if got := e.want(e.do("GET", "/api/v1/schools/current", p3, school, ""), 200); got.str("status") != "ACTIVE" {
		t.Fatal(got.raw)
	}

	// SPEC-004 FR-62: a cota de IA negociada no cadastro aparece na assinatura e muda pelo PATCH.
	if got := e.want(e.do("GET", "/api/v1/backoffice/schools/"+school+"/subscription", e.ops, "", ""), 200); got.str("aiMonthlyCredits") != "600" {
		t.Fatalf("cota no cadastro: %s", got.raw)
	}
	if got := e.want(e.do("PATCH", "/api/v1/backoffice/schools/"+school+"/subscription", e.ops, "", `{"aiMonthlyCredits":720}`), 200); got.str("aiMonthlyCredits") != "720" {
		t.Fatalf("cota pelo PATCH: %s", got.raw)
	}
	e.want(e.do("PATCH", "/api/v1/backoffice/schools/"+school+"/subscription", e.ops, "", `{"aiMonthlyCredits":-1}`), 422)

	// AC-54: suspensa → a escola acompanha.
	sub := "/api/v1/backoffice/schools/" + school + "/subscription"
	member(p3ID, "SUSPENDED", 200)
	e.want(e.do("PATCH", sub, e.ops, "", `{"status":"SUSPENDED","teacherSeats":10}`), 200)
	if got := e.want(e.do("GET", "/api/v1/schools/current", admin, school, ""), 200); got.str("status") != "SUSPENDED" {
		t.Fatalf("AC-54 suspensa: %s", got.raw)
	}
	if list := e.want(e.do("GET", "/api/v1/backoffice/schools?status=SUSPENDED", e.ops, "", ""), 200).items(); len(list) != 1 || list[0].(map[string]any)["id"] != school {
		t.Fatalf("listagem de suspensas: %v", list)
	}
	// AC-53 (corte suave): convites e reativação 402, mesmo com vaga; turmas seguem.
	e.want(e.do("POST", "/api/v1/backoffice/schools/"+school+"/invites", e.ops, "", `{"email":"coord@vagas.test","name":"Coord Nova","role":"COORDINATOR"}`), 402)
	invite("p4@vagas.test", 402)
	member(p3ID, "ACTIVE", 402)
	e.want(e.do("GET", "/api/v1/schools/current/class-groups", admin, school, ""), 200)
	e.want(e.do("POST", "/api/v1/schools/current/class-groups", admin, school, fmt.Sprintf(`{"academicYearId":%q,"gradeLevelId":%q,"name":"Suspensa","shift":"MORNING"}`, year, e.grades["EF1_01"])), 201)
	// Reativada: a escola volta, e a reativação passa.
	e.want(e.do("PATCH", sub, e.ops, "", `{"status":"ACTIVE"}`), 200)
	if got := e.want(e.do("GET", "/api/v1/schools/current", admin, school, ""), 200); got.str("status") != "ACTIVE" {
		t.Fatalf("AC-54 reativada: %s", got.raw)
	}
	member(p3ID, "ACTIVE", 200)
}

// TestIntegrationAC42BillingDown: o banco recusa a gravação da assinatura no
// cadastro; a escola é criada com o SchoolCreated pendente; o despachante entrega
// quando o banco volta; a reentrega depois de um reinício não cria outra.
func TestIntegrationAC42BillingDown(t *testing.T) {
	e := newE2E(t)
	ctx := context.Background()
	// "Billing fora do ar" de verdade: um validador que recusa toda escrita em bill_subscriptions.
	setValidator := func(v bson.M) {
		t.Helper()
		if err := e.db.RunCommand(ctx, bson.D{{Key: "collMod", Value: "bill_subscriptions"}, {Key: "validator", Value: v}, {Key: "validationAction", Value: "error"}}).Err(); err != nil {
			t.Fatal(err)
		}
	}
	setValidator(bson.M{"$expr": false})

	r := e.want(e.do("POST", "/api/v1/backoffice/schools", e.ops, "", `{"name":"Escola Outbox","teacherSeats":6,"aiMonthlyCredits":600,"admin":{"name":"Diretora Olga","email":"olga@outbox.test"}}`), 201)
	school := r.str("school", "id")
	sub := "/api/v1/backoffice/schools/" + school + "/subscription"
	e.want(e.do("GET", sub, e.ops, "", ""), 404)
	schoolOID, _ := bson.ObjectIDFromHex(school)
	pending := func() (n int64, attempts int32) {
		t.Helper()
		var doc struct {
			Outbox []struct {
				Pending  bool  `bson:"pending"`
				Attempts int32 `bson:"attempts"`
			} `bson:"outbox"`
		}
		if err := e.db.Collection("sch_schools").FindOne(ctx, bson.M{"_id": schoolOID}).Decode(&doc); err != nil {
			t.Fatal(err)
		}
		for _, ev := range doc.Outbox {
			if ev.Pending {
				n++
				attempts = ev.Attempts
			}
		}
		return n, attempts
	}
	if n, attempts := pending(); n != 1 || attempts != 1 {
		t.Fatalf("pendentes = %d, tentativas = %d", n, attempts)
	}

	// O banco volta: a próxima rodada do despachante entrega.
	setValidator(bson.M{})
	if res, err := e.app.Dispatcher.RunOnce(ctx); err != nil || res.Published != 1 {
		t.Fatalf("rodada: %+v %v", res, err)
	}
	if got := e.want(e.do("GET", sub, e.ops, "", ""), 200); got.str("teacherSeats") != "6" || got.str("status") != "ACTIVE" {
		t.Fatal(got.raw)
	}
	if n, _ := pending(); n != 0 {
		t.Fatalf("ainda pendente: %d", n)
	}

	// Reinício que perdeu a marcação: o evento volta a pendente e outro processo
	// (bus novo, nada lembrado) o publica de novo.
	if _, err := e.db.Collection("sch_schools").UpdateOne(ctx, bson.M{"_id": schoolOID},
		bson.M{"$set": bson.M{"outbox.0.pending": true}, "$unset": bson.M{"outbox.0.publishedAt": ""}}); err != nil {
		t.Fatal(err)
	}
	restarted := compose.New(e.db, sys.SystemClock{}, identity.Config{AccessTTL: time.Minute, BcryptCost: 4}, config.AI{}, time.Hour)
	if res, err := restarted.Dispatcher.RunOnce(ctx); err != nil || res.Published != 1 {
		t.Fatalf("reentrega: %+v %v", res, err)
	}
	if n, err := e.db.Collection("bill_subscriptions").CountDocuments(ctx, bson.M{"schoolId": schoolOID}); err != nil || n != 1 {
		t.Fatalf("%d assinaturas depois da reentrega", n)
	}
}
