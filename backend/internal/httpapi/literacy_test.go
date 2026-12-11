package httpapi_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	appletramento "github.com/tonnarruda/didax/backend/internal/app/letramento"
	appliteracy "github.com/tonnarruda/didax/backend/internal/app/literacy"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// literacyAPI monta a API com o Letramento ligado na escola sch_a (módulo +
// feature flag) e as rubricas DIDAX semeadas.
func literacyAPI(t *testing.T, flag bool) (*api, *memrepo.Repo) {
	a, repo, _ := literacyAPIWithSvc(t, flag)
	return a, repo
}

func literacyAPIWithSvc(t *testing.T, flag bool) (*api, *memrepo.Repo, *appliteracy.Service) {
	t.Helper()
	var repo *memrepo.Repo
	var svc *appliteracy.Service
	a := newAPIWithDeps(t, nil, func(r *memrepo.Repo, clock *sys.FixedClock, deps *httpapi.Deps) {
		repo = r
		deps.Letramento = appletramento.New(r, r, r, clock)
		lsvc := appliteracy.New(appliteracy.Deps{Rubrics: r, Prompts: r, Activities: r, Classes: r, Notifications: r, AI: &ai.Fake{},
			Submissions: r, Jobs: r, Results: r, Topics: r, Interventions: r, Reading: r, Clock: clock, IDs: &sys.SeqIDGen{}})
		svc = lsvc
		if err := lsvc.SeedDefaults(context.Background()); err != nil {
			t.Fatal(err)
		}
		deps.Literacy = lsvc
	})
	sc, _ := school.New("sch_a", "Escola A", time.Now())
	sc.Modules = school.WithFluency([]school.Module{})
	sc.LiteracyWriting = flag
	if err := repo.InsertSchool(context.Background(), sc); err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertClass(context.Background(), &classroom.Class{ID: "cls_5a", TenantID: "sch_a", Name: "5º A", Grade: "5º ano",
		Teachers: []classroom.Assignment{{TeacherID: "usr_prof", Subject: "Língua Portuguesa"}},
		Students: []classroom.Student{{ID: "usr_al", Name: "Aluna"}}}); err != nil {
		t.Fatal(err)
	}
	return a, repo, svc
}

// SPEC-023 Entrega B pela API: flag desligada barra; ligada, o professor lista
// as rubricas DIDAX, duplica e versiona a cópia.
func TestLiteracyRubricRoutes(t *testing.T) {
	off, _ := literacyAPI(t, false)
	prof := letramentoAs("professor", "usr_prof")
	if rec := off.doAs(http.MethodGet, "/v1/literacy/rubrics", nil, prof); rec.Code != http.StatusForbidden || decode(t, rec)["error"].(map[string]any)["code"] != "literacy_writing_disabled" {
		t.Fatalf("flag desligada = %d %s", rec.Code, rec.Body)
	}

	a, _ := literacyAPI(t, true)
	rec := a.doAs(http.MethodGet, "/v1/literacy/rubrics?grade=EF4&genre=narrativa", nil, prof)
	items, _ := decode(t, rec)["items"].([]any)
	if rec.Code != http.StatusOK || len(items) != 1 {
		t.Fatalf("listar = %d %s", rec.Code, rec.Body)
	}
	didax := items[0].(map[string]any)
	if didax["global"] != true || didax["provisional"] != true {
		t.Fatalf("rubrica DIDAX = %v", didax)
	}
	id := didax["id"].(string)
	if rec := a.doAs(http.MethodPost, "/v1/literacy/rubrics/"+id+"/versions", map[string]any{"name": "x"}, prof); rec.Code != http.StatusForbidden {
		t.Fatalf("versionar DIDAX = %d", rec.Code)
	}
	rec = a.doAs(http.MethodPost, "/v1/literacy/rubrics/"+id+"/duplicate", nil, prof)
	if rec.Code != http.StatusCreated {
		t.Fatalf("duplicar = %d %s", rec.Code, rec.Body)
	}
	cp := decode(t, rec)
	body := map[string]any{"name": "Minha", "stage": cp["stage"], "grades": cp["grades"], "genres": cp["genres"], "criteria": cp["criteria"]}
	rec = a.doAs(http.MethodPost, "/v1/literacy/rubrics/"+cp["id"].(string)+"/versions", body, prof)
	if v := decode(t, rec); rec.Code != http.StatusCreated || v["version"].(float64) != 2 || v["name"] != "Minha" {
		t.Fatalf("versão 2 = %d %v", rec.Code, v)
	}
	if rec := a.doAs(http.MethodGet, "/v1/literacy/rubrics/"+cp["id"].(string), nil, prof); decode(t, rec)["status"] != "retired" {
		t.Fatalf("versão 1 deveria ficar aposentada e legível: %s", rec.Body)
	}
	if rec := a.doAs(http.MethodGet, "/v1/literacy/rubrics", nil, letramentoAs("aluno", "usr_al")); rec.Code != http.StatusForbidden {
		t.Fatalf("aluno lista rubricas = %d", rec.Code)
	}
}

// SPEC-023 Entrega C pela API: criar, aprovar, gerar com IA e copiar.
func TestLiteracyPromptRoutes(t *testing.T) {
	a, _ := literacyAPI(t, true)
	prof := letramentoAs("professor", "usr_prof")
	body := map[string]any{"title": "Meu bairro", "grade": "EF5", "genre": "relato", "rubric_id": "rub_didax_ei_narrativo", "min_words": 80, "max_words": 150}
	rec := a.doAs(http.MethodPost, "/v1/literacy/writing/prompts", body, prof)
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar = %d %s", rec.Code, rec.Body)
	}
	p := decode(t, rec)
	id := p["id"].(string)
	if rec := a.doAs(http.MethodPost, "/v1/literacy/writing/prompts/"+id+"/approve", nil, prof); decode(t, rec)["status"] != "approved" {
		t.Fatalf("aprovar = %d %s", rec.Code, rec.Body)
	}
	body["title"], body["expected_version"] = "Meu bairro e a feira", 1
	if rec := a.doAs(http.MethodPut, "/v1/literacy/writing/prompts/"+id, body, prof); rec.Code != http.StatusConflict {
		t.Fatalf("editar com versão velha = %d, quer 409", rec.Code)
	}
	rec = a.doAs(http.MethodPost, "/v1/literacy/writing/prompts/generate", map[string]any{"grade": "EF7", "genre": "texto_opiniao", "theme": "Celular na escola"}, prof)
	if g := decode(t, rec); rec.Code != http.StatusCreated || g["origin"] != "ai" || g["status"] != "draft" || g["genre"] != "texto_opiniao" {
		t.Fatalf("gerar = %d %v", rec.Code, g)
	}
	rec = a.doAs(http.MethodGet, "/v1/literacy/writing/prompts?genre=relato", nil, prof)
	if items := decode(t, rec)["items"].([]any); len(items) != 1 {
		t.Fatalf("filtro por gênero = %v", items)
	}
	if rec := a.doAs(http.MethodPost, "/v1/literacy/writing/prompts/"+id+"/copy", nil, letramentoAs("professor", "usr_outro")); rec.Code != http.StatusNotFound {
		t.Fatalf("copiar proposta não compartilhada de outro professor = %d, quer 404", rec.Code)
	}
	if rec := a.doAs(http.MethodPost, "/v1/literacy/writing/prompts/generate", map[string]any{"grade": "EF7", "genre": "texto_opiniao"}, letramentoAs("coordenador", "usr_c")); rec.Code != http.StatusForbidden {
		t.Fatalf("coordenação gera = %d", rec.Code)
	}
}

// Tema ENEM gerado por IA pela API: devolve o rascunho sem salvar; aluno e
// coordenação não geram.
func TestLiteracyEnemTopicGenerateRoute(t *testing.T) {
	a, _ := literacyAPI(t, true)
	prof := letramentoAs("professor", "usr_prof")
	before := len(decode(t, a.doAs(http.MethodGet, "/v1/literacy/enem/topics", nil, prof))["items"].([]any))
	rec := a.doAs(http.MethodPost, "/v1/literacy/enem/topics/generate", map[string]any{"grades": []string{"EM3"}, "idea": "fake news", "difficulty": "media"}, prof)
	g := decode(t, rec)
	if rec.Code != http.StatusOK || g["theme"] == "" || g["difficulty"] != "media" || len(g["grades"].([]any)) != 1 || len(g["motivating_texts"].([]any)) != 1 {
		t.Fatalf("gerar tema = %d %v", rec.Code, g)
	}
	if after := len(decode(t, a.doAs(http.MethodGet, "/v1/literacy/enem/topics", nil, prof))["items"].([]any)); after != before {
		t.Fatalf("gerar salvou o tema: antes %d, depois %d", before, after)
	}
	for _, who := range []string{"coordenador", "aluno"} {
		if rec := a.doAs(http.MethodPost, "/v1/literacy/enem/topics/generate", map[string]any{}, letramentoAs(who, "usr_x")); rec.Code != http.StatusForbidden {
			t.Fatalf("%s gera tema = %d", who, rec.Code)
		}
	}
}

// SPEC-023 Entrega D pela API: publicar direto para a turma; a aluna da turma
// vê; o professor de fora não publica na turma.
func TestLiteracyActivityRoutes(t *testing.T) {
	a, _ := literacyAPI(t, true)
	prof := letramentoAs("professor", "usr_prof")
	rec := a.doAs(http.MethodPost, "/v1/literacy/writing/prompts", map[string]any{"title": "Meu bairro", "grade": "EF5", "genre": "relato", "rubric_id": "rub_didax_ei_narrativo"}, prof)
	id := decode(t, rec)["id"].(string)
	a.doAs(http.MethodPost, "/v1/literacy/writing/prompts/"+id+"/approve", nil, prof)
	if rec := a.doAs(http.MethodPost, "/v1/literacy/activities", map[string]any{"prompt_id": id, "class_ids": []string{"cls_5a"}}, letramentoAs("professor", "usr_outro")); rec.Code != http.StatusNotFound {
		t.Fatalf("professor sem acesso à proposta = %d", rec.Code)
	}
	rec = a.doAs(http.MethodPost, "/v1/literacy/activities", map[string]any{"prompt_id": id, "class_ids": []string{"cls_5a"}, "publish": true, "modes": []string{"digital", "handwritten"}}, prof)
	act := decode(t, rec)
	if rec.Code != http.StatusCreated || act["status"] != "published" || act["rubric_version"].(float64) != 1 {
		t.Fatalf("publicar = %d %v", rec.Code, act)
	}
	rec = a.doAs(http.MethodGet, "/v1/literacy/activities", nil, letramentoAs("aluno", "usr_al"))
	if items := decode(t, rec)["items"].([]any); rec.Code != http.StatusOK || len(items) != 1 {
		t.Fatalf("aluna lista = %d %s", rec.Code, rec.Body)
	}
	if rec := a.doAs(http.MethodGet, "/v1/literacy/activities/"+act["id"].(string), nil, letramentoAs("aluno", "usr_outra")); rec.Code != http.StatusNotFound {
		t.Fatalf("aluna de fora lê = %d", rec.Code)
	}
}

// SPEC-023 E-I pela API: a aluna escreve e envia; a fila corrige; o professor
// vê a correção completa e publica; a aluna vê só a parte publicada, sem nota
// (5º ano) e sem a resposta original da IA (RV-06).
func TestLiteracySubmissionRoutes(t *testing.T) {
	a, _, svc := literacyAPIWithSvc(t, true)
	prof, aluna := letramentoAs("professor", "usr_prof"), letramentoAs("aluno", "usr_al")
	rec := a.doAs(http.MethodPost, "/v1/literacy/writing/prompts", map[string]any{"title": "Meu bairro", "grade": "EF5", "genre": "relato", "rubric_id": "rub_didax_ei_narrativo"}, prof)
	pid := decode(t, rec)["id"].(string)
	a.doAs(http.MethodPost, "/v1/literacy/writing/prompts/"+pid+"/approve", nil, prof)
	rec = a.doAs(http.MethodPost, "/v1/literacy/activities", map[string]any{"prompt_id": pid, "class_ids": []string{"cls_5a"}, "publish": true, "max_rewrites": 1}, prof)
	aid := decode(t, rec)["id"].(string)

	rec = a.doAs(http.MethodPost, "/v1/literacy/writing/submissions", map[string]any{"activity_id": aid}, aluna)
	sub := decode(t, rec)
	sid := sub["id"].(string)
	text := "Era uma vez um menino que morava perto do rio. Ele gostava de pescar com o avô todo domingo de manhã, quando o sol ainda estava baixo."
	if rec := a.doAs(http.MethodPut, "/v1/literacy/writing/submissions/"+sid+"/draft", map[string]any{"content": text, "expected_version": 0}, aluna); rec.Code != http.StatusOK {
		t.Fatalf("rascunho = %d %s", rec.Code, rec.Body)
	}
	if rec := a.doAs(http.MethodPut, "/v1/literacy/writing/submissions/"+sid+"/draft", map[string]any{"content": "outra aba", "expected_version": 0}, aluna); rec.Code != http.StatusConflict {
		t.Fatalf("salvamento concorrente = %d", rec.Code)
	}
	if rec := a.doAs(http.MethodPost, "/v1/literacy/writing/submissions/"+sid+"/submit", nil, aluna); rec.Code != http.StatusOK {
		t.Fatalf("enviar = %d %s", rec.Code, rec.Body)
	}
	// D-18: enviar não chama a IA; a correção é ação do professor.
	if worked, err := svc.ProcessNext(context.Background()); err != nil || worked {
		t.Fatalf("o envio pôs a correção na fila sozinho (%v, %v)", worked, err)
	}
	if rec := a.doAs(http.MethodPost, "/v1/literacy/writing/submissions/correct", map[string]any{"ids": []string{sid}}, aluna); rec.Code != http.StatusForbidden {
		t.Fatalf("aluno pede correção = %d", rec.Code)
	}
	// "Esperando você": a entregue aparece para o professor, com a ação de pedir a correção.
	waiting := func() []any {
		return decode(t, a.doAs(http.MethodGet, "/v1/literacy/writing/submissions/waiting", nil, prof))["items"].([]any)
	}
	if w := waiting(); len(w) != 1 || w[0].(map[string]any)["action"] != "correct" || w[0].(map[string]any)["activity_title"] == "" || w[0].(map[string]any)["enem"] != false {
		t.Fatalf("esperando você = %v", w)
	}
	if rec := a.doAs(http.MethodGet, "/v1/literacy/writing/submissions/waiting", nil, aluna); rec.Code != http.StatusForbidden {
		t.Fatalf("aluno vê a lista do professor = %d", rec.Code)
	}
	rec = a.doAs(http.MethodPost, "/v1/literacy/writing/submissions/correct", map[string]any{"ids": []string{sid}}, prof)
	if q := decode(t, rec)["queued"].([]any); rec.Code != http.StatusOK || len(q) != 1 {
		t.Fatalf("corrigir com IA = %d %s", rec.Code, rec.Body)
	}
	// A fila cobra ao enfileirar: a resposta avisa o app para recarregar o saldo.
	if rec.Header().Get("X-Didax-Credits-Changed") != "1" {
		t.Fatal("corrigir com IA sem o aviso de saldo alterado")
	}
	if w := waiting(); len(w) != 1 || w[0].(map[string]any)["action"] != "queued" {
		t.Fatalf("depois do pedido, a redação deveria aparecer como na fila: %v", w)
	}
	for {
		worked, err := svc.ProcessNext(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if !worked {
			break
		}
	}
	rec = a.doAs(http.MethodGet, "/v1/literacy/assessments/pending", nil, prof)
	items := decode(t, rec)["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("pendentes = %s", rec.Body)
	}
	res := items[0].(map[string]any)["result"].(map[string]any)
	if res["ai_output"] == nil || res["score"] == nil {
		t.Fatalf("o professor vê tudo: %v", res)
	}
	rid := res["id"].(string)
	if rec := a.doAs(http.MethodGet, "/v1/literacy/assessments/"+rid, nil, aluna); rec.Code != http.StatusNotFound {
		t.Fatalf("aluna lê pendente = %d", rec.Code)
	}
	if rec := a.doAs(http.MethodPost, "/v1/literacy/assessments/"+rid+"/publish", nil, prof); rec.Code != http.StatusOK {
		t.Fatalf("publicar = %d %s", rec.Code, rec.Body)
	}
	rec = a.doAs(http.MethodGet, "/v1/literacy/writing/submissions/"+sid, nil, aluna)
	view := decode(t, rec)
	results := view["results"].([]any)
	if len(results) != 1 {
		t.Fatalf("aluna vê %d correções", len(results))
	}
	mine := results[0].(map[string]any)
	if mine["ai_output"] != nil || mine["score"] != nil || mine["attention_reasons"] != nil {
		t.Fatalf("aluna do 5º ano vê o que não devia: %v", mine)
	}
	crit := mine["final"].(map[string]any)["criteria"].([]any)[0].(map[string]any)
	if crit["confidence"] != nil || crit["justification"] != nil {
		t.Fatalf("critério para a aluna = %v", crit)
	}
	if rec := a.doAs(http.MethodPost, "/v1/literacy/writing/submissions/"+sid+"/rewrite", nil, aluna); rec.Code != http.StatusOK || decode(t, rec)["rewriting"] != true {
		t.Fatalf("reescrever = %d %s", rec.Code, rec.Body)
	}
}

// EN-09 pela API: no 9º ano a correção ENEM chega ao aluno sem pontos nem
// total; o professor vê tudo, com o aviso de estimativa.
func TestLiteracyEnemNinthGradeHidesScore(t *testing.T) {
	a, repo, svc := literacyAPIWithSvc(t, true)
	if err := repo.InsertClass(context.Background(), &classroom.Class{ID: "cls_9a", TenantID: "sch_a", Name: "9º A", Grade: "9º ano",
		Teachers: []classroom.Assignment{{TeacherID: "usr_prof", Subject: "Língua Portuguesa"}},
		Students: []classroom.Student{{ID: "usr_nove", Name: "Nove"}}}); err != nil {
		t.Fatal(err)
	}
	prof, aluno := letramentoAs("professor", "usr_prof"), letramentoAs("aluno", "usr_nove")
	rec := a.doAs(http.MethodPost, "/v1/literacy/enem/topics/top_didax_telas/use", map[string]any{"grade": "EF9"}, prof)
	if rec.Code != http.StatusCreated {
		t.Fatalf("usar tema = %d %s", rec.Code, rec.Body)
	}
	pid := decode(t, rec)["id"].(string)
	a.doAs(http.MethodPost, "/v1/literacy/writing/prompts/"+pid+"/approve", nil, prof)
	rec = a.doAs(http.MethodPost, "/v1/literacy/activities", map[string]any{"prompt_id": pid, "class_ids": []string{"cls_9a"}, "publish": true}, prof)
	if act := decode(t, rec); act["enem_mode"] != "formativo" {
		t.Fatalf("modo = %v", act["enem_mode"])
	}
	aid := decode(t, a.doAs(http.MethodGet, "/v1/literacy/activities", nil, prof))["items"].([]any)[0].(map[string]any)["id"].(string)
	sid := decode(t, a.doAs(http.MethodPost, "/v1/literacy/writing/submissions", map[string]any{"activity_id": aid}, aluno))["id"].(string)
	text := "As telas fazem parte da vida dos jovens, mas o uso sem limite atrapalha o sono e os estudos. Por isso, a escola e a família precisam combinar regras."
	a.doAs(http.MethodPut, "/v1/literacy/writing/submissions/"+sid+"/draft", map[string]any{"content": text, "expected_version": 0}, aluno)
	a.doAs(http.MethodPost, "/v1/literacy/writing/submissions/"+sid+"/submit", nil, aluno)
	// A correção do ENEM fica na aba Redação ENEM: a lista diz que a redação é ENEM.
	w := decode(t, a.doAs(http.MethodGet, "/v1/literacy/writing/submissions/waiting", nil, prof))["items"].([]any)
	if len(w) != 1 || w[0].(map[string]any)["enem"] != true {
		t.Fatalf("redação ENEM na lista do professor = %v", w)
	}
	a.doAs(http.MethodPost, "/v1/literacy/writing/submissions/correct", map[string]any{"ids": []string{sid}}, prof)
	for {
		worked, err := svc.ProcessNext(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if !worked {
			break
		}
	}
	pending := decode(t, a.doAs(http.MethodGet, "/v1/literacy/assessments/pending", nil, prof))["items"].([]any)
	res := pending[0].(map[string]any)["result"].(map[string]any)
	if res["enem_total"] == nil || res["enem_mode"] != "formativo" {
		t.Fatalf("professor = %v", res)
	}
	mySub := func() map[string]any {
		return decode(t, a.doAs(http.MethodGet, "/v1/literacy/writing/submissions", nil, aluno))["items"].([]any)[0].(map[string]any)
	}
	if st, _ := mySub()["result_status"].(string); st != "" {
		t.Fatalf("aluno vê correção pendente: %q", st)
	}
	a.doAs(http.MethodPost, "/v1/literacy/assessments/"+res["id"].(string)+"/publish", nil, prof)
	if st := mySub()["result_status"]; st != "published" {
		t.Fatalf("aluno não vê a correção publicada: %v", st)
	}
	view := decode(t, a.doAs(http.MethodGet, "/v1/literacy/writing/submissions/"+sid, nil, aluno))
	mine := view["results"].([]any)[0].(map[string]any)
	crit := mine["final"].(map[string]any)["criteria"].([]any)[0].(map[string]any)
	if mine["enem_total"] != nil || mine["score"] != nil || crit["points"] != nil || crit["level_label"] != "Nível 1" {
		t.Fatalf("aluno do 9º ano vê pontuação: %v / %v", mine, crit)
	}
	pr := decode(t, a.doAs(http.MethodGet, "/v1/literacy/enem/students/me/progress", nil, aluno))
	pt := pr["points"].([]any)[0].(map[string]any)
	if pt["total"] != nil || pt["competency"] != nil || pr["disclaimer"] != nil || pr["mode"] != "formativo" {
		t.Fatalf("evolução do 9º ano = %v", pr)
	}
	// Visão ENEM da turma: o professor vê a última redação com pontos; o aluno não entra.
	rec = a.doAs(http.MethodGet, "/v1/literacy/enem/classes/cls_9a/progress", nil, prof)
	ce := decode(t, rec)
	if rec.Code != http.StatusOK || ce["mode"] != "formativo" || ce["essays"].(float64) != 1 {
		t.Fatalf("turma ENEM = %d %v", rec.Code, ce)
	}
	row := ce["students"].([]any)[0].(map[string]any)
	if row["name"] != "Nove" || row["last"].(map[string]any)["total"] == nil || row["previous"] != nil || row["weakest"] == nil {
		t.Fatalf("linha do aluno = %v", row)
	}
	if rec := a.doAs(http.MethodGet, "/v1/literacy/enem/classes/cls_9a/progress", nil, aluno); rec.Code != http.StatusForbidden {
		t.Fatalf("aluno na visão da turma = %d", rec.Code)
	}
	if rec := a.doAs(http.MethodGet, "/v1/literacy/enem/classes/cls_9a/progress", nil, letramentoAs("coordenador", "usr_coord")); rec.Code != http.StatusOK {
		t.Fatalf("coordenação na visão da turma = %d %s", rec.Code, rec.Body)
	}
	if rec := a.doAs(http.MethodGet, "/v1/literacy/enem/classes/cls_9a/progress", nil, letramentoAs("professor", "usr_outro")); rec.Code != http.StatusNotFound {
		t.Fatalf("professor de fora = %d", rec.Code)
	}
}

// SPEC-023 Fase 4 pela API: o aluno vê a própria evolução sem recomendações
// nem intervenções; o professor aceita uma recomendação e muda a situação;
// a coordenação vê a escola.
func TestLiteracyProgressRoutes(t *testing.T) {
	a, _ := literacyAPI(t, true)
	prof := letramentoAs("professor", "usr_prof")
	aluna := letramentoAs("aluno", "usr_al")

	rec := a.doAs(http.MethodGet, "/v1/literacy/students/me/progress", nil, aluna)
	me := decode(t, rec)
	if rec.Code != http.StatusOK || me["student_id"] != "usr_al" {
		t.Fatalf("minha evolução = %d %s", rec.Code, rec.Body)
	}
	for _, k := range []string{"recommendations", "interventions", "difficulties", "needs_attention"} {
		if _, ok := me[k]; ok {
			t.Fatalf("aluno recebeu %q", k)
		}
	}
	body := map[string]any{"student_id": "usr_al", "recommendation": map[string]any{"skill": "Usar conectivos", "activity": "Reescrever com conectivos", "goal": "3 conectivos"}}
	if rec := a.doAs(http.MethodPost, "/v1/literacy/interventions", body, aluna); rec.Code != http.StatusForbidden {
		t.Fatalf("aluno cria intervenção = %d", rec.Code)
	}
	rec = a.doAs(http.MethodPost, "/v1/literacy/interventions", body, prof)
	iv := decode(t, rec)
	if rec.Code != http.StatusCreated || iv["status"] != "planejada" || iv["class_id"] != "cls_5a" {
		t.Fatalf("criar intervenção = %d %s", rec.Code, rec.Body)
	}
	rec = a.doAs(http.MethodPatch, "/v1/literacy/interventions/"+iv["id"].(string), map[string]any{"status": "em_andamento", "note": "começou"}, prof)
	if v := decode(t, rec); rec.Code != http.StatusOK || v["status"] != "em_andamento" || len(v["history"].([]any)) != 2 {
		t.Fatalf("mudar situação = %d %s", rec.Code, rec.Body)
	}
	rec = a.doAs(http.MethodGet, "/v1/literacy/students/usr_al/progress", nil, prof)
	if p := decode(t, rec); rec.Code != http.StatusOK || len(p["interventions"].([]any)) != 1 {
		t.Fatalf("perfil do professor = %d %s", rec.Code, rec.Body)
	}
	rec = a.doAs(http.MethodGet, "/v1/literacy/classes/cls_5a/interventions", nil, prof)
	if items := decode(t, rec)["items"].([]any); rec.Code != http.StatusOK || len(items) != 1 || items[0].(map[string]any)["student_names"].([]any)[0] != "Aluna" {
		t.Fatalf("intervenções da turma = %d %s", rec.Code, rec.Body)
	}
	rec = a.doAs(http.MethodGet, "/v1/literacy/interventions/"+iv["id"].(string), nil, prof)
	if v := decode(t, rec); rec.Code != http.StatusOK || v["class_name"] == "" || len(v["student_names"].([]any)) != 1 {
		t.Fatalf("uma intervenção = %d %s", rec.Code, rec.Body)
	}
	if rec := a.doAs(http.MethodPost, "/v1/literacy/interventions/"+iv["id"].(string)+"/conclude", map[string]any{"student_ids": []string{"usr_al"}}, aluna); rec.Code != http.StatusForbidden {
		t.Fatalf("aluna conclui = %d", rec.Code)
	}
	rec = a.doAs(http.MethodGet, "/v1/literacy/interventions?status=em_andamento", nil, prof)
	if items := decode(t, rec)["items"].([]any); rec.Code != http.StatusOK || len(items) != 1 || items[0].(map[string]any)["class_name"] == "" {
		t.Fatalf("lista geral = %d %s", rec.Code, rec.Body)
	}
	rec = a.doAs(http.MethodGet, "/v1/literacy/classes/cls_5a/progress", nil, prof)
	if ind := decode(t, rec); rec.Code != http.StatusOK || ind["students"].(float64) != 1 || ind["participating"].(float64) != 0 {
		t.Fatalf("indicadores = %d %s", rec.Code, rec.Body)
	}
	if rec := a.doAs(http.MethodGet, "/v1/literacy/classes/cls_5a/progress", nil, letramentoAs("professor", "usr_outro")); rec.Code != http.StatusNotFound {
		t.Fatalf("professor de fora vê a turma = %d", rec.Code)
	}
	rec = a.doAs(http.MethodGet, "/v1/literacy/overview", nil, letramentoAs("coordenador", "usr_c"))
	if items := decode(t, rec)["items"].([]any); rec.Code != http.StatusOK || len(items) != 1 {
		t.Fatalf("visão da escola = %d %s", rec.Code, rec.Body)
	}
}

// A lista de leituras do aluno traz a situação da tentativa dele (my_attempt);
// a do professor não traz.
func TestLiteracyReadingListShowsMyAttempt(t *testing.T) {
	a, _ := literacyAPI(t, true)
	prof, aluna := letramentoAs("professor", "usr_prof"), letramentoAs("aluno", "usr_al")
	rec := a.doAs(http.MethodPost, "/v1/literacy/reading/activities", map[string]any{"text_id": "rtx_didax_biblioteca", "kind": "leitura", "class_ids": []string{"cls_5a"}, "publish": true}, prof)
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar leitura = %d %s", rec.Code, rec.Body)
	}
	aid := decode(t, rec)["id"].(string)
	first := func(who map[string]string) map[string]any {
		return decode(t, a.doAs(http.MethodGet, "/v1/literacy/reading/activities", nil, who))["items"].([]any)[0].(map[string]any)
	}
	if _, ok := first(aluna)["my_attempt"]; ok {
		t.Fatal("leitura nova já veio com tentativa")
	}
	if rec := a.doAs(http.MethodPost, "/v1/literacy/reading/attempts", map[string]any{"activity_id": aid}, aluna); rec.Code >= 300 {
		t.Fatalf("abrir tentativa = %d %s", rec.Code, rec.Body)
	}
	mine, ok := first(aluna)["my_attempt"].(map[string]any)
	if !ok || mine["status"] != "in_progress" {
		t.Fatalf("my_attempt = %v", first(aluna)["my_attempt"])
	}
	if _, ok := first(prof)["my_attempt"]; ok {
		t.Fatal("professor recebeu my_attempt")
	}
}
