package httpapi_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	appcredits "github.com/tonnarruda/didax/backend/internal/app/credits"
	appidentity "github.com/tonnarruda/didax/backend/internal/app/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/credits"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/edjwt"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

type boCreditsHarness struct {
	handler  http.Handler
	repo     *memrepo.Repo
	credits  *appcredits.Service
	clock    *sys.FixedClock
	password string
	appToken string
}

func newBOCreditsHarness(t *testing.T) *boCreditsHarness {
	t.Helper()
	return newBOCreditsHarnessWith(t, false)
}

// newBOCreditsHarnessWith liga o teto por professor (CR-18) quando teacherCaps.
func newBOCreditsHarnessWith(t *testing.T, teacherCaps bool) *boCreditsHarness {
	t.Helper()
	priv, pub, err := edjwt.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	clock := &sys.FixedClock{T: time.Date(2026, 11, 20, 15, 0, 0, 0, time.UTC)}
	repo := memrepo.New()
	ids := &sys.SeqIDGen{}
	appSigner := appidentity.NewSigner(priv, "didax", "didax-api", 15*time.Minute, clock, ids)
	idsvc := appidentity.New(appidentity.Deps{
		Users: repo, Sessions: repo, Invites: repo, Schools: repo, Signer: appSigner,
		Hasher: appidentity.NewHasher(appidentity.MinCost), Clock: clock, IDs: ids,
	})
	creditsSvc := appcredits.New(repo, repo, repo, clock, ids, nil).WithUsers(repo).WithWeights(repo)
	if teacherCaps {
		creditsSvc.WithTeacherCaps(repo)
	}
	svc := backoffice.New(backoffice.Deps{
		Users: repo, Schools: repo, Classes: repo, Invites: repo, Identity: idsvc, Clock: clock, IDs: ids,
		Operators: repo, Audit: repo, Sessions: repo, Usage: repo, Credits: creditsSvc, Topups: repo,
		Auth: &backoffice.OperatorAuth{
			Signer: appidentity.NewSigner(priv, "didax", backoffice.OperatorAudience, backoffice.OperatorTokenTTL, clock, ids),
			Public: pub, Hasher: appidentity.NewHasher(appidentity.MinCost),
		},
	})
	_, password, err := svc.CreateOperator(context.Background(), "ops@didax.com.br", "Ops")
	if err != nil {
		t.Fatal(err)
	}
	appTok, _, _, _ := appSigner.Issue("usr_c", "C", "coordenador", "sch_cred", nil)
	auth := httpapi.NewJWTAuth(pub, "didax", "didax-api", clock, idsvc)
	srv := httpapi.NewServer(httpapi.Deps{Identity: idsvc, Backoffice: svc, Credits: creditsSvc}, auth, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	return &boCreditsHarness{handler: srv.Handler(), repo: repo, credits: creditsSvc, clock: clock, password: password, appToken: appTok}
}

func (h *boCreditsHarness) login(t *testing.T) string {
	t.Helper()
	rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/auth/login", map[string]string{"email": "ops@didax.com.br", "password": h.password}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("login = %d %s", rec.Code, rec.Body)
	}
	tok, _ := decodeMap(t, rec)["access_token"].(string)
	return "Bearer " + tok
}

// SPEC-018 CR-03, CR-10, CR-13, CR-14, CR-15: jornada do operador nos créditos.
func TestBackofficeCreditsJourney(t *testing.T) {
	h := newBOCreditsHarness(t)
	auth := h.login(t)
	ctx := context.Background()
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools", schoolPayload("sch_cred", "Escola Cred", 7), nil, auth); rec.Code != http.StatusCreated {
		t.Fatalf("criar escola = %d %s", rec.Code, rec.Body)
	}
	if err := h.repo.InsertUser(ctx, &domainid.User{ID: "usr_p", Username: "p", Name: "Prof P", Role: lessonplan.RoleProfessor, TenantID: "sch_cred", Status: domainid.StatusActive, CreatedAt: h.clock.Now()}); err != nil {
		t.Fatal(err)
	}

	// Sem token de operador: nada.
	if rec := doJSON(h.handler, http.MethodGet, "/v1/backoffice/schools/sch_cred/credits", nil, nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("sem token = %d", rec.Code)
	}
	if rec := doJSON(h.handler, http.MethodGet, "/v1/backoffice/credits", nil, nil, "Bearer "+h.appToken); rec.Code != http.StatusUnauthorized {
		t.Fatalf("token de escola = %d", rec.Code)
	}

	// Escola nova: sombra e sem franquia até o backoffice informar.
	rec := doJSON(h.handler, http.MethodGet, "/v1/backoffice/schools/sch_cred/credits", nil, nil, auth)
	bal := decodeMap(t, rec)["balance"].(map[string]any)
	if rec.Code != http.StatusOK || bal["mode"] != "sombra" || bal["allowance"] != 0.0 {
		t.Fatalf("créditos iniciais = %d %v", rec.Code, bal)
	}

	// CR-03: franquia mensal contratada; vale já no mês corrente e sobrevive
	// ao recarregar a aba (antes voltava para 100).
	rec = doJSON(h.handler, http.MethodPatch, "/v1/backoffice/schools/sch_cred/credits", map[string]any{"credits_monthly": 10, "credits_mode": "ativo"}, nil, auth)
	if m := decodeMap(t, rec); rec.Code != http.StatusOK || m["credits_mode"] != "ativo" || m["credits_monthly"] != 10.0 {
		t.Fatalf("configurar = %d %s", rec.Code, rec.Body)
	}
	rec = doJSON(h.handler, http.MethodGet, "/v1/backoffice/schools/sch_cred/credits", nil, nil, auth)
	bal = decodeMap(t, rec)["balance"].(map[string]any)
	if bal["allowance"] != 10.0 || bal["mode"] != "ativo" || bal["available"] != 10.0 {
		t.Fatalf("recarregar depois de configurar = %v", bal)
	}
	for _, bad := range []map[string]any{
		{"credits_monthly": 10, "credits_mode": "livre"},
		{"credits_monthly": -1, "credits_mode": "ativo"},
		{"credits_per_teacher": 150, "credits_mode": "ativo"}, // cliente antigo: não zera por omissão
	} {
		if rec := doJSON(h.handler, http.MethodPatch, "/v1/backoffice/schools/sch_cred/credits", bad, nil, auth); rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("configuração inválida %v = %d", bad, rec.Code)
		}
	}
	if b, _ := h.credits.Balance(ctx, "sch_cred"); b.Allowance != 10 || b.Mode != "ativo" {
		t.Fatalf("saldo depois das recusas = %+v", b)
	}
	// Segunda mudança no mesmo mês também vale já (o resto da jornada usa 100).
	if rec := doJSON(h.handler, http.MethodPatch, "/v1/backoffice/schools/sch_cred/credits", map[string]any{"credits_monthly": 100, "credits_mode": "ativo"}, nil, auth); rec.Code != http.StatusOK {
		t.Fatalf("reconfigurar = %d %s", rec.Code, rec.Body)
	}
	if b, _ := h.credits.Balance(ctx, "sch_cred"); b.Allowance != 100 {
		t.Fatalf("saldo depois de reconfigurar = %+v", b)
	}

	// CR-10: liberação por pacote, com validação.
	for _, bad := range []map[string]any{
		{"package": "XL", "reason": "pacote_vendido"},
		{"package": "M", "reason": "brinde"},
		{"credits": 0, "reason": "cortesia"},
	} {
		if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools/sch_cred/credits/grants", bad, nil, auth); rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("liberação inválida %v = %d", bad, rec.Code)
		}
	}
	rec = doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools/sch_cred/credits/grants", map[string]any{"package": "m", "reason": "pacote_vendido", "note": "NF 123"}, nil, auth)
	if rec.Code != http.StatusCreated {
		t.Fatalf("liberar = %d %s", rec.Code, rec.Body)
	}
	grant := decodeMap(t, rec)
	grantID := grant["id"].(string)
	if grant["credits"] != 1500.0 || grant["remaining"] != 1500.0 {
		t.Fatalf("pacote = %v", grant)
	}

	// CR-10: ajuste com motivo, sem deixar o pacote negativo.
	adjust := "/v1/backoffice/schools/sch_cred/credits/grants/" + grantID + "/adjust"
	if rec := doJSON(h.handler, http.MethodPost, adjust, map[string]any{"credits": 2000, "note": "engano"}, nil, auth); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("ajuste acima do saldo = %d", rec.Code)
	}
	if rec := doJSON(h.handler, http.MethodPost, adjust, map[string]any{"credits": 500, "note": " "}, nil, auth); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("ajuste sem motivo = %d", rec.Code)
	}
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools/sch_cred/credits/grants/grt_nao/adjust", map[string]any{"credits": 1, "note": "x"}, nil, auth); rec.Code != http.StatusNotFound {
		t.Fatalf("pacote inexistente = %d", rec.Code)
	}
	rec = doJSON(h.handler, http.MethodPost, adjust, map[string]any{"credits": 500, "note": "liberado em dobro"}, nil, auth)
	if rec.Code != http.StatusOK || decodeMap(t, rec)["remaining"] != 1000.0 {
		t.Fatalf("ajuste = %d %s", rec.Code, rec.Body)
	}

	// Uso: 13 planos (78 de 100) e 2 perguntas (80): entra na lista de 80%.
	for i := 0; i < 13; i++ {
		if _, err := h.credits.Reserve(ctx, appcredits.ReserveInput{TenantID: "sch_cred", UserID: "usr_p", Feature: usage.FeaturePlanGenerate, Key: "k" + string(rune('a'+i))}); err != nil {
			t.Fatal(err)
		}
	}
	for _, k := range []string{"q1", "q2"} {
		if _, err := h.credits.Reserve(ctx, appcredits.ReserveInput{TenantID: "sch_cred", UserID: "usr_p", Feature: usage.FeaturePlanClarify, Key: k}); err != nil {
			t.Fatal(err)
		}
	}

	// CR-13: extrato e pacotes na aba da escola.
	rec = doJSON(h.handler, http.MethodGet, "/v1/backoffice/schools/sch_cred/credits", nil, nil, auth)
	body := decodeMap(t, rec)
	kinds := map[string]int{}
	for _, e := range body["entries"].([]any) {
		kinds[e.(map[string]any)["kind"].(string)]++
	}
	if kinds["grant"] != 1 || kinds["adjust"] != 1 || kinds["debit"] != 15 {
		t.Fatalf("extrato = %v", kinds)
	}
	if u := body["by_user"].([]any); len(u) != 1 || u[0].(map[string]any)["name"] != "Prof P" || u[0].(map[string]any)["credits"] != 80.0 {
		t.Fatalf("por usuário = %v", u)
	}

	// Aporte sugerido: sem aporte, falta tudo o que está comprometido (US$ 9,18).
	if a := decodeMap(t, doJSON(h.handler, http.MethodGet, "/v1/backoffice/credits", nil, nil, auth))["anthropic"].(map[string]any); a["suggested_topup_micro_usd"] != 9.18e6 || a["below_committed"] != true {
		t.Fatalf("aporte sugerido sem saldo = %v (comprometido %v)", a["suggested_topup_micro_usd"], a["committed_unspent_micro_usd"])
	}

	// CR-14: aporte e saldo da Anthropic contra o comprometido.
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/credits/topups", map[string]any{"amount_usd": 0.5}, nil, auth); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("aporte abaixo de US$ 1 = %d", rec.Code)
	}
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/credits/topups", map[string]any{"amount_usd": 25, "note": "cartão"}, nil, auth); rec.Code != http.StatusCreated {
		t.Fatalf("aporte = %d %s", rec.Code, rec.Body)
	}
	// Gasto real de 10 planos: US$ 0,06 cada.
	for i := 0; i < 10; i++ {
		_ = h.repo.RecordAICall(ctx, ports.AICall{TenantID: "sch_cred", UserID: "usr_p", Feature: usage.FeaturePlanGenerate, Model: "claude-sonnet-5", OK: true, At: h.clock.Now(), CostMicroUSD: 60_000, Priced: true})
	}
	rec = doJSON(h.handler, http.MethodGet, "/v1/backoffice/credits", nil, nil, auth)
	ov := decodeMap(t, rec)
	a := ov["anthropic"].(map[string]any)
	// Comprometido não gasto: 20 da franquia + 1000 do pacote = 1020 × US$ 0,009 = US$ 9,18.
	if a["purchased_micro_usd"] != 25e6 || a["spent_micro_usd"] != 600_000.0 || a["available_micro_usd"] != 24.4e6 ||
		a["committed_unspent_micro_usd"] != 9.18e6 || a["below_committed"] != false || a["suggested_topup_micro_usd"] != 0.0 {
		t.Fatalf("anthropic = %v", a)
	}
	above := ov["above_80"].([]any)
	if len(above) != 1 || above[0].(map[string]any)["school_id"] != "sch_cred" || above[0].(map[string]any)["percent"] != 80.0 {
		t.Fatalf("acima de 80%% = %v", above)
	}

	// CR-15: 78 créditos de plano custaram US$ 0,60: US$ 0,0077 por crédito (folga).
	rec = doJSON(h.handler, http.MethodGet, "/v1/backoffice/credits/calibration?months=1", nil, nil, auth)
	items := decodeMap(t, rec)["items"].([]any)
	var row map[string]any
	for _, it := range items {
		if it.(map[string]any)["feature"] == "plano_gerar" {
			row = it.(map[string]any)
		}
	}
	if row == nil || row["credits"] != 78.0 || row["cost_micro_usd"] != 600_000.0 || row["micro_usd_per_credit"] != 7692.0 || row["flag"] != "" || row["weight"] != 6.0 {
		t.Fatalf("calibração = %v", items)
	}

	// Auditoria: configurar, liberar, ajustar e aporte.
	rec = doJSON(h.handler, http.MethodGet, "/v1/backoffice/audit", nil, nil, auth)
	audit := rec.Body.String()
	for _, want := range []string{"creditos.configurar", "franquia mensal 0 → 10", "modo sombra → ativo", "creditos.liberar", "pacote M: 1500 créditos (pacote_vendido)", "creditos.ajustar", "−500 créditos: liberado em dobro", "anthropic.aporte", "US$ 25.00"} {
		if !strings.Contains(audit, want) {
			t.Errorf("auditoria sem %q", want)
		}
	}
}

// O saldo da Anthropic parte da última conferência com o Console: saldo lido
// + aportes depois dele − gasto das chamadas feitas depois dele, pela hora de
// cada chamada (não pelo dia). Gasto anterior à conferência já está no saldo lido.
func TestBackofficeAnthropicBalanceCheck(t *testing.T) {
	h := newBOCreditsHarness(t)
	auth := h.login(t)
	ctx := context.Background()
	call := func(cost int64) {
		_ = h.repo.RecordAICall(ctx, ports.AICall{TenantID: "sch_cred", Feature: usage.FeaturePlanGenerate, Model: "claude-sonnet-5", OK: true, At: h.clock.Now(), CostMicroUSD: cost, Priced: true})
	}
	anthropic := func() map[string]any {
		t.Helper()
		rec := doJSON(h.handler, http.MethodGet, "/v1/backoffice/credits", nil, nil, auth)
		if rec.Code != http.StatusOK {
			t.Fatalf("créditos = %d %s", rec.Code, rec.Body)
		}
		return decodeMap(t, rec)["anthropic"].(map[string]any)
	}

	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/credits/topups", map[string]any{"amount_usd": 11}, nil, auth); rec.Code != http.StatusCreated {
		t.Fatalf("aporte = %d %s", rec.Code, rec.Body)
	}
	// Gasto no mesmo dia, antes da conferência: já está no saldo do Console.
	h.clock.Advance(20 * time.Minute)
	call(500_000)

	// Validação: saldo ausente ou negativo.
	for _, body := range []map[string]any{{}, {"balance_usd": -1}} {
		if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/credits/balance-checks", body, nil, auth); rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("conferência %v = %d", body, rec.Code)
		}
	}
	h.clock.Advance(time.Minute)
	rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/credits/balance-checks", map[string]any{"balance_usd": 10.09, "note": "Console"}, nil, auth)
	if rec.Code != http.StatusCreated || decodeMap(t, rec)["kind"] != "conferencia" {
		t.Fatalf("conferência = %d %s", rec.Code, rec.Body)
	}
	if a := anthropic(); a["available_micro_usd"] != 10.09e6 || a["spent_micro_usd"] != 0.0 {
		t.Fatalf("logo após a conferência = %v", a)
	}

	// Duas chamadas depois da conferência e um aporte novo.
	h.clock.Advance(time.Minute)
	call(60_000)
	call(40_000)
	h.clock.Advance(time.Minute)
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/credits/topups", map[string]any{"amount_usd": 5}, nil, auth); rec.Code != http.StatusCreated {
		t.Fatalf("aporte = %d", rec.Code)
	}
	a := anthropic()
	// 10,09 + 5 − 0,10 = 14,99. Comprado continua somando só os aportes.
	if a["available_micro_usd"] != 14.99e6 || a["spent_micro_usd"] != 100_000.0 || a["spent_calls"] != 2.0 ||
		a["purchased_after_check"] != 5e6 || a["purchased_micro_usd"] != 16e6 {
		t.Fatalf("saldo = %v", a)
	}
	if c := a["check"].(map[string]any); c["amount_micro_usd"] != 10.09e6 {
		t.Fatalf("conferência = %v", c)
	}
	if kinds := a["topups"].([]any); len(kinds) != 3 || kinds[1].(map[string]any)["kind"] != "conferencia" || kinds[0].(map[string]any)["kind"] != "aporte" {
		t.Fatalf("lançamentos = %v", kinds)
	}

	// Uma conferência nova substitui a anterior.
	h.clock.Advance(time.Minute)
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/credits/balance-checks", map[string]any{"balance_usd": 14.5}, nil, auth); rec.Code != http.StatusCreated {
		t.Fatalf("conferência = %d", rec.Code)
	}
	if a := anthropic(); a["available_micro_usd"] != 14.5e6 {
		t.Fatalf("nova conferência = %v", a)
	}

	audit := doJSON(h.handler, http.MethodGet, "/v1/backoffice/audit", nil, nil, auth).Body.String()
	if !strings.Contains(audit, "anthropic.conferencia") || !strings.Contains(audit, "saldo no Console US$ 10.09") {
		t.Errorf("auditoria sem a conferência: %s", audit)
	}
}

// CR-13: extrato mensal da escola para enviar a ela: cabeçalho com o
// cadastro, mês válido, nada em dinheiro; sem operador, 401.
func TestBackofficeSchoolStatement(t *testing.T) {
	h := newBOCreditsHarness(t)
	auth := h.login(t)
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools", schoolPayload("sch_ext", "Escola Extrato", 8), nil, auth); rec.Code != http.StatusCreated {
		t.Fatalf("criar escola = %d %s", rec.Code, rec.Body)
	}
	url := "/v1/backoffice/schools/sch_ext/credits/statement"
	if rec := doJSON(h.handler, http.MethodGet, url, nil, nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("sem token = %d", rec.Code)
	}
	rec := doJSON(h.handler, http.MethodGet, url, nil, nil, auth)
	if rec.Code != http.StatusOK {
		t.Fatalf("extrato = %d %s", rec.Code, rec.Body)
	}
	body := decodeMap(t, rec)
	sch, _ := body["school"].(map[string]any)
	if sch["name"] != "Escola Extrato" || sch["cnpj"] == "" || body["current"] != true || body["summary"] == nil {
		t.Fatalf("extrato = %s", rec.Body)
	}
	if strings.Contains(rec.Body.String(), "usd") {
		t.Fatalf("extrato da escola traz valor em dinheiro: %s", rec.Body)
	}
	// O mesmo extrato em PDF, como anexo para baixar direto.
	pdf := doJSON(h.handler, http.MethodGet, url+"/pdf", nil, nil, auth)
	if pdf.Code != http.StatusOK || pdf.Header().Get("Content-Type") != "application/pdf" ||
		!strings.HasPrefix(pdf.Body.String(), "%PDF") ||
		!strings.Contains(pdf.Header().Get("Content-Disposition"), `attachment; filename="extrato-creditos-ia-sch_ext-`) {
		t.Fatalf("PDF = %d %v", pdf.Code, pdf.Header())
	}
	if rec := doJSON(h.handler, http.MethodGet, url+"/pdf", nil, nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("PDF sem token = %d", rec.Code)
	}
	if rec := doJSON(h.handler, http.MethodGet, url+"?period=2099-01", nil, nil, auth); rec.Code != http.StatusUnprocessableEntity && rec.Code != http.StatusBadRequest {
		t.Fatalf("mês futuro = %d", rec.Code)
	}
	if rec := doJSON(h.handler, http.MethodGet, "/v1/backoffice/schools/sch_nao_existe/credits/statement", nil, nil, auth); rec.Code != http.StatusNotFound {
		t.Fatalf("escola inexistente = %d", rec.Code)
	}
}

// Desativar professor no backoffice zera a liberação de IA dele: a auditoria
// diz quanto voltou e a coordenação pode dar a outro professor.
func TestBackofficeDisableTeacherReleasesCredits(t *testing.T) {
	h := newBOCreditsHarnessWith(t, true)
	auth := h.login(t)
	ctx := context.Background()
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools", schoolPayload("sch_cred", "Escola Cred", 7), nil, auth); rec.Code != http.StatusCreated {
		t.Fatalf("criar escola = %d %s", rec.Code, rec.Body)
	}
	if rec := doJSON(h.handler, http.MethodPatch, "/v1/backoffice/schools/sch_cred/credits", map[string]any{"credits_monthly": 100, "credits_mode": "ativo"}, nil, auth); rec.Code != http.StatusOK {
		t.Fatalf("franquia = %d %s", rec.Code, rec.Body)
	}
	for _, id := range []string{"usr_a", "usr_b"} {
		if err := h.repo.InsertUser(ctx, &domainid.User{ID: id, Username: id, Name: id, Role: lessonplan.RoleProfessor, TenantID: "sch_cred", Status: domainid.StatusActive, CreatedAt: h.clock.Now()}); err != nil {
			t.Fatal(err)
		}
	}
	if err := h.credits.SetAllocations(ctx, "sch_cred", "usr_c", map[string]int{"usr_a": 60, "usr_b": 40}); err != nil {
		t.Fatal(err)
	}
	if err := h.credits.SetAllocations(ctx, "sch_cred", "usr_c", map[string]int{"usr_a": 100}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("sem saldo = %v", err)
	}

	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/users/usr_b/disable", nil, nil, auth); rec.Code != http.StatusOK {
		t.Fatalf("desativar = %d %s", rec.Code, rec.Body)
	}
	entries, _ := h.repo.ListAudit(ctx, ports.AuditFilter{SchoolID: "sch_cred"})
	found := false
	for _, e := range entries {
		if e.Action == operator.ActionUserDisable && strings.Contains(e.Detail, "40 créditos de IA por mês liberados para a escola") {
			found = true
		}
	}
	if !found {
		t.Fatalf("auditoria sem os créditos liberados: %+v", entries)
	}
	if err := h.credits.SetAllocations(ctx, "sch_cred", "usr_c", map[string]int{"usr_a": 100}); err != nil {
		t.Fatalf("dar os 40 do desativado a outro professor = %v", err)
	}
	// Reativar não devolve os 40: o professor volta a aguardar liberação.
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/users/usr_b/enable", nil, nil, auth); rec.Code != http.StatusOK {
		t.Fatalf("reativar = %d %s", rec.Code, rec.Body)
	}
	if st, _ := h.credits.TeacherStatus(ctx, "sch_cred", "usr_b"); st.Source != credits.CapSourcePending {
		t.Fatalf("reativado = %+v", st)
	}
}

// SPEC-024 T-11 / EX-01: o CSV do extrato traz as mesmas linhas da tela, com
// `;` e BOM para o Excel em português abrir com acentos.
func TestBackofficeSchoolStatementCSV(t *testing.T) {
	h := newBOCreditsHarness(t)
	auth := h.login(t)
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools", schoolPayload("sch_csv", "Escola Ação", 9), nil, auth); rec.Code != http.StatusCreated {
		t.Fatalf("criar escola = %d %s", rec.Code, rec.Body)
	}
	ctx := context.Background()
	for i, user := range []string{"usr_p", "usr_q", "usr_p"} {
		if _, err := h.credits.Reserve(ctx, appcredits.ReserveInput{TenantID: "sch_csv", UserID: user, Feature: usage.FeaturePlanGenerate, Key: fmt.Sprintf("csv%d", i)}); err != nil {
			t.Fatal(err)
		}
	}
	url := "/v1/backoffice/schools/sch_csv/credits/statement"
	screen := decodeMap(t, doJSON(h.handler, http.MethodGet, url, nil, nil, auth))
	want := len(screen["entries"].([]any))
	if want < 3 {
		t.Fatalf("tela com %d linhas, quer ao menos 3", want)
	}

	rec := doJSON(h.handler, http.MethodGet, url+".csv", nil, nil, auth)
	if rec.Code != http.StatusOK {
		t.Fatalf("CSV = %d %s", rec.Code, rec.Body)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/csv; charset=utf-8" {
		t.Errorf("Content-Type = %q", ct)
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.HasPrefix(cd, `attachment; filename="extrato-sch_csv-2026-11.csv"`) {
		t.Errorf("Content-Disposition = %q", cd)
	}
	raw := rec.Body.String()
	if !strings.HasPrefix(raw, "\xEF\xBB\xBF") {
		t.Fatal("CSV sem BOM UTF-8")
	}
	lines := strings.Split(strings.TrimRight(strings.TrimPrefix(raw, "\xEF\xBB\xBF"), "\n"), "\n")
	if lines[0] != "data;tipo;pessoa;funcionalidade;creditos;origem;motivo;observacao" {
		t.Fatalf("cabeçalho = %q", lines[0])
	}
	if got := len(lines) - 1; got != want {
		t.Fatalf("CSV com %d linhas, tela com %d", got, want)
	}
	// Filtro por pessoa: só os usos dela (2 de usr_p), nome do arquivo com o id.
	rec = doJSON(h.handler, http.MethodGet, url+".csv?pessoa=usr_p", nil, nil, auth)
	body := strings.TrimRight(strings.TrimPrefix(rec.Body.String(), "\xEF\xBB\xBF"), "\n")
	if rec.Code != http.StatusOK || len(strings.Split(body, "\n"))-1 != 2 || strings.Contains(body, "usr_q") {
		t.Fatalf("CSV de usr_p = %d %q", rec.Code, body)
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, `extrato-sch_csv-2026-11-usr_p.csv`) {
		t.Errorf("Content-Disposition filtrado = %q", cd)
	}
	if rec := doJSON(h.handler, http.MethodGet, url+".csv?pessoa=a%22b", nil, nil, auth); rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("pessoa com aspas = %d, quer 422", rec.Code)
	}
	if rec := doJSON(h.handler, http.MethodGet, url+".csv?period=2099-01", nil, nil, auth); rec.Code != http.StatusUnprocessableEntity && rec.Code != http.StatusBadRequest {
		t.Errorf("mês futuro = %d", rec.Code)
	}
	if rec := doJSON(h.handler, http.MethodGet, "/v1/backoffice/schools/sch_nao_existe/credits/statement.csv", nil, nil, auth); rec.Code != http.StatusNotFound {
		t.Errorf("escola inexistente = %d", rec.Code)
	}
}
