package e2e

// SPEC-004 T-14 (DO-06): o ciclo da IA de ponta a ponta, pela montagem real
// (cmd/api/compose) e pelo adaptador real da Anthropic contra o mock local
// (cmd/mock-anthropic/anthropicmock), como em make run-jwt-mock. Nenhuma chamada
// sai da máquina (NF-11).

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/tonnarruda/didax/backend/cmd/mock-anthropic/anthropicmock"
	"github.com/tonnarruda/didax/backend/config"
	"github.com/tonnarruda/didax/backend/gateway"
)

type aiE2E struct {
	*e2e
	mock *anthropicmock.Server
}

func newAIE2E(t *testing.T) *aiE2E {
	t.Helper()
	mock := anthropicmock.New(nil)
	srv := httptest.NewServer(mock)
	t.Cleanup(srv.Close)
	e := newE2EWithAI(t, config.AI{APIKey: "mock-local", BaseURL: srv.URL, Model: "claude-sonnet-5", Effort: "medium",
		MaxTokens: 8192, Timeout: 30 * time.Second})
	if !e.app.AI.AIEnabled() {
		t.Fatal("IA desligada com o mock")
	}
	return &aiE2E{e2e: e, mock: mock}
}

// raw faz um pedido com corpo e cabeçalhos livres (multipart, SSE, Idempotency-Key).
func (e *aiE2E) raw(method, path, token, school, contentType string, body io.Reader, headers ...string) reply {
	e.t.Helper()
	req, _ := http.NewRequest(method, e.srv.URL+path, body)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set(gateway.SchoolHeader, school)
	req.Header.Set("Content-Type", contentType)
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	out := reply{status: res.StatusCode, raw: string(b)}
	_ = json.Unmarshal(b, &out.body)
	return out
}

// aiSchool cadastra uma escola com a cota dada, aceita admin e coordenador e
// convida dois professores; turma do 6º ano com Matemática (professor 1) e
// Língua Portuguesa (professor 2).
type aiSchool struct {
	schoolE2E
	class, mat, por string
}

func (e *aiE2E) school(credits int) aiSchool {
	e.t.Helper()
	r := e.want(e.do("POST", "/api/v1/backoffice/schools", e.ops, "", fmt.Sprintf(
		`{"name":"Escola IA","teacherSeats":5,"aiMonthlyCredits":%d,"admin":{"name":"Diretora Ana","email":"ana@ia.test"},"coordinator":{"name":"Coord Bia","email":"bia@ia.test"}}`,
		credits)), 201)
	s := aiSchool{schoolE2E: schoolE2E{id: r.str("school", "id"), year: r.str("academicYear", "id")}}
	s.admin = e.accept(r.str("invites", "0", "link"))
	s.coord = e.accept(r.str("invites", "1", "link"))
	for i, who := range []string{"caio", "duda"} {
		inv := e.want(e.do("POST", "/api/v1/schools/current/invites", s.coord, s.id,
			fmt.Sprintf(`{"email":"%s@ia.test","name":"Prof %s","role":"TEACHER"}`, who, who)), 201)
		tok := e.accept(inv.str("link"))
		if i == 0 {
			s.teacher, s.teacherID = tok, e.userID(tok)
		} else {
			s.t2, s.t2ID = tok, e.userID(tok)
		}
	}
	g6 := e.grades["EF2_06"]
	s.mat, s.por = e.subs["MAT"], e.subs["POR"]
	s.class = e.want(e.do("POST", "/api/v1/schools/current/class-groups", s.coord, s.id, fmt.Sprintf(
		`{"academicYearId":%q,"gradeLevelId":%q,"name":"6º A","shift":"MORNING","subjects":[{"subjectId":%q,"teacherUserId":%q},{"subjectId":%q,"teacherUserId":%q}]}`,
		s.year, g6, s.mat, s.teacherID, s.por, s.t2ID)), 201).str("id")
	return s
}

func (e *aiE2E) available(s aiSchool) int {
	e.t.Helper()
	w := e.want(e.do("GET", "/api/v1/ai/wallet", s.teacher, s.id, ""), 200)
	var n int
	_, _ = fmt.Sscanf(w.str("available"), "%d", &n)
	return n
}

func (e *aiE2E) debits(s aiSchool) []string {
	e.t.Helper()
	w := e.want(e.do("GET", "/api/v1/ai/wallet", s.coord, s.id, ""), 200)
	var out []string
	for _, l := range w.body["ledger"].([]any) {
		m := l.(map[string]any)
		if m["kind"] == "DEBIT" {
			out = append(out, fmt.Sprintf("%s:%v", m["action"], m["credits"]))
		}
	}
	return out
}

// DO-06 e os AC da SPEC-004 pelo caminho inteiro.
func TestIntegrationAICycle(t *testing.T) {
	e := newAIE2E(t)
	s := e.school(20)
	brief := func(extra string) string {
		return fmt.Sprintf(`{"classGroupId":%q,"subjectId":%q,"theme":"Frações equivalentes"%s}`, s.class, s.mat, extra)
	}

	// FR-57: a carteira nasce do SchoolCreated com a cota negociada; o professor vê só o disponível (FR-59).
	if w := e.want(e.do("GET", "/api/v1/ai/wallet", s.teacher, s.id, ""), 200); len(w.body) != 2 || w.str("available") != "20" {
		t.Fatalf("carteira do professor: %s", w.raw)
	}

	// FR-67: busca BNCC sem acento, só da série e disciplina.
	skills := e.want(e.do("GET", fmt.Sprintf("/api/v1/ai/bncc-skills?classGroupId=%s&subjectId=%s&q=fracao", s.class, s.mat), s.teacher, s.id, ""), 200).items()
	if len(skills) == 0 || !strings.HasPrefix(skills[0].(map[string]any)["code"].(string), "EF06MA") {
		t.Fatalf("busca: %v", skills)
	}
	code := skills[0].(map[string]any)["code"].(string)

	// AC-69: esclarecer cobra 1; as respostas voltam no gerar.
	cl := e.want(e.do("POST", "/api/v1/ai/lesson-plans/clarify", s.teacher, s.id, brief(`,"preferredSkills":["`+code+`"]`)), 200)
	if cl.str("creditsUsed") != "1" || cl.str("questions", "0", "question") == "" {
		t.Fatalf("esclarecer: %s", cl.raw)
	}
	answer := fmt.Sprintf(`,"preferredSkills":[%q],"clarifications":[{"question":%q,"answer":%q}]`, code,
		cl.str("questions", "0", "question"), cl.str("questions", "0", "options", "0"))

	// AC-59 e AC-70: gerar com progresso, na ordem do schema, e o plano no fim.
	sse := e.raw("POST", "/api/v1/ai/lesson-plans/generate?stream=1", s.teacher, s.id, "application/json", strings.NewReader(brief(answer)))
	var progress []string
	var final map[string]any
	for _, block := range strings.Split(strings.TrimSpace(sse.raw), "\n\n") {
		lines := strings.SplitN(block, "\n", 2)
		data := strings.TrimPrefix(lines[1], "data: ")
		switch strings.TrimPrefix(lines[0], "event: ") {
		case "progress":
			var p map[string]string
			_ = json.Unmarshal([]byte(data), &p)
			progress = append(progress, p["section"])
		case "plan":
			_ = json.Unmarshal([]byte(data), &final)
		}
	}
	if sse.status != 200 || len(progress) != 13 || progress[0] != "title" || progress[12] != "notes" || final == nil || final["creditsUsed"] != 6.0 {
		t.Fatalf("SSE: %d %v %s", sse.status, progress, sse.raw)
	}
	plan := final["plan"].(map[string]any)
	planID := plan["id"].(string)
	for _, c := range plan["bnccSkillCodes"].([]any) {
		if !strings.HasPrefix(c.(string), "EF06") {
			t.Fatalf("habilidade de fora da série no plano: %v", plan["bnccSkillCodes"])
		}
	}
	if plan["wizardInput"].(map[string]any)["clarifications"] == nil {
		t.Fatal("respostas do esclarecimento fora do wizardInput")
	}

	// AC-73: ação de IA só nas etapas, versão + 1; versão velha → 409 sem cobrar.
	tr := e.want(e.do("POST", "/api/v1/ai/lesson-plans/"+planID+"/ai/simplify", s.teacher, s.id, `{"expectedVersion":1,"section":"stages"}`), 200)
	if tr.str("plan", "version") != "2" || tr.str("creditsUsed") != "1" {
		t.Fatalf("ação: %s", tr.raw)
	}
	e.want(e.do("POST", "/api/v1/ai/lesson-plans/"+planID+"/ai/shorten", s.teacher, s.id, `{"expectedVersion":1}`), 409)

	// AC-75: adaptação TEA, depois a mesma sem cobrar.
	ad := e.want(e.do("POST", "/api/v1/ai/lesson-plans/"+planID+"/adaptations", s.teacher, s.id, `{"action":"adapt_asd"}`), 201)
	if !strings.HasSuffix(ad.str("plan", "title"), "(TEA)") || ad.str("plan", "sourcePlanId") != planID {
		t.Fatalf("adaptação: %s", ad.raw)
	}
	if again := e.want(e.do("POST", "/api/v1/ai/lesson-plans/"+planID+"/adaptations", s.teacher, s.id, `{"action":"adapt_asd"}`), 200); again.str("plan", "id") != ad.str("plan", "id") || again.str("creditsUsed") != "0" {
		t.Fatalf("adaptação repetida: %s", again.raw)
	}

	// AC-71: anual em bimestres, custo 7.
	an := e.want(e.do("POST", "/api/v1/ai/lesson-plans/generate", s.teacher, s.id,
		fmt.Sprintf(`{"classGroupId":%q,"subjectId":%q,"kind":"ANNUAL","periodKind":"BIMESTRE"}`, s.class, s.mat)), 201)
	if an.str("creditsUsed") != "7" || len(an.body["plan"].(map[string]any)["annual"].(map[string]any)["periods"].([]any)) != 4 {
		t.Fatalf("anual: %s", an.raw)
	}

	// Saldo e ledger (AC-59, AC-65): 20 - 1 - 6 - 1 - 1 - 7 = 4, cinco débitos.
	if got := e.debits(s); strings.Join(got, ",") != "GENERATE_ANNUAL:7,ADAPT:1,TRANSFORM:1,GENERATE_LESSON:6,CLARIFY:1" || e.available(s) != 4 {
		t.Fatalf("ledger: %v saldo %d", got, e.available(s))
	}

	// AC-76 e AC-68: coordenador vê todos; a professora de Português não vê os planos
	// de Matemática nem gera para Matemática.
	if all := e.want(e.do("GET", "/api/v1/ai/lesson-plans", s.coord, s.id, ""), 200).items(); len(all) != 3 ||
		all[0].(map[string]any)["authorName"] != "Prof caio" {
		t.Fatalf("coordenador: %v", all)
	}
	if mine := e.want(e.do("GET", "/api/v1/ai/lesson-plans", s.t2, s.id, ""), 200).items(); len(mine) != 0 {
		t.Fatalf("professora de Português vê: %v", mine)
	}
	e.want(e.do("GET", "/api/v1/ai/lesson-plans/"+planID, s.t2, s.id, ""), 404)
	e.want(e.do("POST", "/api/v1/ai/lesson-plans/generate", s.t2, s.id, brief("")), 403)

	// AC-60: sem saldo para o custo inteiro → 402, nada muda.
	if r := e.want(e.do("POST", "/api/v1/ai/lesson-plans/generate", s.teacher, s.id, brief("")), 402); r.str("error", "message") != "Créditos de IA insuficientes." {
		t.Fatal(r.raw)
	}

	// FR-61 e AC-67: extras do backoffice; assinatura suspensa bloqueia mesmo com saldo; reativada, libera.
	e.want(e.do("POST", "/api/v1/backoffice/schools/"+s.id+"/ai-wallet/grants", e.ops, "", `{"credits":10,"reason":"piloto"}`), 201)
	sub := "/api/v1/backoffice/schools/" + s.id + "/subscription"
	e.want(e.do("PATCH", sub, e.ops, "", `{"status":"SUSPENDED"}`), 200)
	if r := e.want(e.do("POST", "/api/v1/ai/lesson-plans/generate", s.teacher, s.id, brief("")), 402); r.str("error", "message") != "A assinatura da escola não permite usar a IA." {
		t.Fatal(r.raw)
	}
	e.want(e.do("PATCH", sub, e.ops, "", `{"status":"PAST_DUE"}`), 200)
	e.want(e.do("POST", "/api/v1/ai/lesson-plans/generate", s.teacher, s.id, brief("")), 402) // D-31
	e.want(e.do("PATCH", sub, e.ops, "", `{"status":"ACTIVE"}`), 200)

	// AC-66: Idempotency-Key repetida devolve o mesmo plano, um débito só.
	first := e.raw("POST", "/api/v1/ai/lesson-plans/generate", s.teacher, s.id, "application/json", strings.NewReader(brief("")), "Idempotency-Key", "k-1")
	second := e.raw("POST", "/api/v1/ai/lesson-plans/generate", s.teacher, s.id, "application/json", strings.NewReader(brief("")), "Idempotency-Key", "k-1")
	if first.status != 201 || second.status != 200 || first.str("plan", "id") != second.str("plan", "id") || e.available(s) != 8 {
		t.Fatalf("idempotência: %d %d saldo %d", first.status, second.status, e.available(s))
	}

	// AC-62: falha do modelo (503 e 502) devolve a reserva, com a mensagem da spec.
	for marker, status := range map[string]int{"[mock:503]": 503, "[mock:invalido]": 502, "[mock:recusa]": 502, "[mock:max_tokens]": 502} {
		r := e.want(e.do("POST", "/api/v1/ai/lesson-plans/generate", s.teacher, s.id,
			fmt.Sprintf(`{"classGroupId":%q,"subjectId":%q,"theme":"Frações %s"}`, s.class, s.mat, marker)), status)
		if !strings.HasSuffix(r.str("error", "message"), "Seus créditos não foram debitados.") || e.available(s) != 8 {
			t.Fatalf("%s: %s saldo %d", marker, r.raw, e.available(s))
		}
	}

	// FR-60: o backoffice vê o extrato (6 débitos e a concessão) e o custo do mês, falhas incluídas (BR-47).
	bo := e.want(e.do("GET", "/api/v1/backoffice/schools/"+s.id+"/ai-wallet", e.ops, "", ""), 200)
	if bo.body["monthCostUsd"].(float64) <= 0 || bo.str("unpricedCalls") != "0" || len(bo.body["ledger"].([]any)) != 7 {
		t.Fatalf("backoffice: %s", bo.raw)
	}
	// ok é a chamada ao modelo: 503, recusa e max_tokens falharam; no [mock:invalido] a
	// chamada deu certo e quem recusou foram as guardas (502 sem débito).
	failed, _ := e.db.Collection("ai_calls").CountDocuments(context.Background(), bson.M{"ok": false})
	okCalls, _ := e.db.Collection("ai_calls").CountDocuments(context.Background(), bson.M{"ok": true})
	if failed != 3 || okCalls != 7 { // esclarecer, gerar, ação, adaptação, anual, gerar com chave, inválido (a repetição não chama)
		t.Fatalf("ai_calls: %d com falha, %d ok", failed, okCalls)
	}

	// D-32: cada ação no modelo da main, e tudo caiu no mock.
	models := map[string]map[string]bool{}
	for _, c := range e.mock.Calls() {
		if models[c.Tool] == nil {
			models[c.Tool] = map[string]bool{}
		}
		models[c.Tool][c.Model] = true
	}
	if !models["emitir_perguntas"]["claude-haiku-5-5"] || !models["emitir_plano_anual"]["claude-sonnet-5"] ||
		!models["emitir_plano_de_aula"]["claude-sonnet-5"] || !models["emitir_plano_de_aula"]["claude-haiku-5-5"] {
		t.Fatalf("modelos por ferramenta: %v", models)
	}
}

// AC-72: o PDF do livro vai ao modelo e não é gravado; .exe renomeado e PDF grande → 422.
// AC-80: código de outra série citado pelo modelo sai do plano e volta em bnccRemoved.
func TestIntegrationAIBookUpload(t *testing.T) {
	e := newAIE2E(t)
	s := e.school(30)
	send := func(data []byte) reply {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		// O tema cita uma habilidade do 9º ano: o modelo a repete e o servidor a tira (AC-80, BR-50).
		_ = mw.WriteField("payload", fmt.Sprintf(`{"classGroupId":%q,"subjectId":%q,"base":"BOOK","theme":"Capítulo 3, revisar EF09MA01"}`, s.class, s.mat))
		w, _ := mw.CreateFormFile("bookFile", "livro.pdf")
		_, _ = w.Write(data)
		_ = mw.Close()
		return e.raw("POST", "/api/v1/ai/lesson-plans/generate", s.teacher, s.id, mw.FormDataContentType(), &buf)
	}
	pdf := append([]byte("%PDF-1.7\n"), bytes.Repeat([]byte("livro "), 1<<17)...)
	r := e.want(send(pdf), 201)
	if r.str("plan", "wizardInput", "bookFile", "contentType") != "application/pdf" {
		t.Fatalf("wizardInput: %s", r.raw)
	}
	if r.str("bnccRemoved") != `["EF09MA01"]` || strings.Contains(r.str("plan", "bnccSkillCodes"), "EF09") ||
		!strings.Contains(r.str("plan", "bnccSkillCodes"), "EF06MA") {
		t.Fatalf("BNCC de outra série: removidos %s, plano %s", r.str("bnccRemoved"), r.str("plan", "bnccSkillCodes"))
	}
	stored, err := e.db.Collection("ai_lesson_plans").FindOne(context.Background(), bson.M{}).Raw()
	if err != nil || bytes.Contains(stored, []byte("livro livro livro")) {
		t.Fatalf("bytes do livro gravados (err %v)", err)
	}
	e.want(send(append([]byte("MZ\x90\x00"), make([]byte, 100)...)), 422)
	e.want(send(append([]byte("%PDF-1.7\n"), make([]byte, 13<<20)...)), 422)
	if e.available(s) != 24 {
		t.Fatalf("saldo = %d, quero 24 (só o 1º cobrou)", e.available(s))
	}
}
