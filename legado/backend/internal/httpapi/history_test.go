package httpapi_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/httpapi"
)

func adminHeaders() map[string]string {
	return map[string]string{
		httpapi.HeaderUser:   "usr_dir",
		httpapi.HeaderName:   "Dir. Davi",
		httpapi.HeaderRole:   "administrador",
		httpapi.HeaderTenant: "sch_a",
	}
}

// F0-06: nota, publicação, fechamento, reabertura e calendário entram no
// histórico com quem fez, o que mudou (antes e depois) e a origem; direção e
// coordenação leem, professor não.
func TestSchoolHistory(t *testing.T) {
	a := newAPI(t) // 2026-05-20: 2º bimestre no padrão
	classID := decode(t, a.do(http.MethodPost, "/v1/classes", map[string]any{"name": "6º A", "grade": "6º ano", "subject": "Geografia"}))["id"].(string)
	a.do(http.MethodPost, "/v1/classes/"+classID+"/students", map[string]any{"name": "Ana Souza"})
	ana := decode(t, a.do(http.MethodGet, "/v1/classes/"+classID, nil))["students"].([]any)[0].(map[string]any)["id"].(string)
	asmID := decode(t, a.do(http.MethodPost, "/v1/assessments", map[string]any{"title": "Prova de relevo", "subject": "Geografia", "grade": "6º ano",
		"kind": "prova", "class_ids": []string{classID}, "items": []map[string]any{{"prompt": "x", "type": "open", "points": 10}}}))["id"].(string)
	if rec := a.do(http.MethodPost, "/v1/assessments/"+asmID+"/publish", nil); rec.Code != http.StatusOK {
		t.Fatalf("publicar = %d", rec.Code)
	}
	sub := decode(t, a.do(http.MethodPost, "/v1/corrections", map[string]any{"assessment_id": asmID, "class_id": classID, "student_id": ana, "student_name": "Ana Souza"}))["id"].(string)
	grade := func(points float64) {
		if rec := a.do(http.MethodPost, "/v1/corrections/"+sub+"/grade", map[string]any{"open_points": []map[string]any{{"item_index": 0, "points": points}}, "feedback": "ok"}); rec.Code != http.StatusOK {
			t.Fatalf("corrigir com %v = %d %s", points, rec.Code, rec.Body)
		}
	}
	grade(8)
	grade(8) // mesma nota: não entra no histórico
	grade(9)
	if rec := a.do(http.MethodPost, "/v1/classes/"+classID+"/gradebook/close", map[string]any{"period_id": "2026-2"}); rec.Code != http.StatusOK {
		t.Fatalf("fechar = %d %s", rec.Code, rec.Body)
	}
	if rec := a.doAs(http.MethodPost, "/v1/classes/"+classID+"/gradebook/reopen", map[string]any{"period_id": "2026-2", "reason": "Nota da Ana lançada errada"}, coordHeaders()); rec.Code != http.StatusOK {
		t.Fatalf("reabrir = %d", rec.Code)
	}
	terms := map[string]any{"min_grade": 7, "min_attendance": 75, "periods": []map[string]any{
		{"name": "1º bimestre", "start": "2026-02-02", "end": "2026-04-30"},
		{"name": "2º bimestre", "start": "2026-05-01", "end": "2026-07-10"},
		{"name": "3º bimestre", "start": "2026-08-01", "end": "2026-09-30"},
		{"name": "4º bimestre", "start": "2026-10-01", "end": "2026-12-15"},
	}}
	if rec := a.doAs(http.MethodPut, "/v1/terms/2026", terms, coordHeaders()); rec.Code != http.StatusOK {
		t.Fatalf("calendário = %d %s", rec.Code, rec.Body)
	}

	if rec := a.do(http.MethodGet, "/v1/school-history", nil); rec.Code != http.StatusForbidden {
		t.Fatalf("professor lendo o histórico = %d, quer 403", rec.Code)
	}
	adminRec := a.doAs(http.MethodGet, "/v1/school-history", nil, adminHeaders())
	if adminRec.Code != http.StatusOK {
		t.Fatalf("direção lendo = %d %s", adminRec.Code, adminRec.Body)
	}
	items := decode(t, adminRec)["items"].([]any)
	byAction := map[string][]map[string]any{}
	// O cadastro e a matrícula do aluno no preparo (SPEC-025) também entram
	// no histórico; aqui contam só as ações do roteiro.
	total := len(items)
	kept := items[:0]
	for _, x := range items {
		a := x.(map[string]any)["action"].(string)
		if strings.HasPrefix(a, "aluno.") || strings.HasPrefix(a, "matricula.") {
			continue
		}
		kept = append(kept, x)
	}
	items = kept
	for _, x := range items {
		e := x.(map[string]any)
		byAction[e["action"].(string)] = append(byAction[e["action"].(string)], e)
	}
	count := func(action string) int { return len(byAction[action]) }
	if len(items) != 6 || count("avaliacao.publicar") != 1 || count("nota.lancar") != 1 || count("nota.alterar") != 1 ||
		count("periodo.fechar") != 1 || count("periodo.reabrir") != 1 || count("calendario.alterar") != 1 {
		t.Fatalf("quer 6 entradas (publicar, lançar, alterar, fechar, reabrir, calendário): %v", byAction)
	}
	changes := func(e map[string]any) map[string][2]string {
		out := map[string][2]string{}
		for _, c := range e["changes"].([]any) {
			m := c.(map[string]any)
			out[m["field"].(string)] = [2]string{m["before"].(string), m["after"].(string)}
		}
		return out
	}
	set := byAction["nota.lancar"][0]
	if c := changes(set); c["Nota"] != [2]string{"", "8"} || c["Situação"] != [2]string{"pendente", "corrigida"} ||
		set["actor_name"] != "Prof. Ana" || set["target_label"] != "Prova de relevo · Ana Souza" || set["origin"] != "app" ||
		set["class_ids"].([]any)[0] != classID || set["request_id"] == "" {
		t.Fatalf("lançamento = %v", set)
	}
	if c := changes(byAction["nota.alterar"][0]); c["Nota"] != [2]string{"8", "9"} || c["Questão 1"] != [2]string{"8", "9"} {
		t.Fatalf("alteração = %v", c)
	}
	if r := byAction["periodo.reabrir"][0]; r["reason"] != "Nota da Ana lançada errada" || r["actor_role"] != "coordenador" || r["target_label"] != "6º A · Geografia · 2º bimestre" {
		t.Fatalf("reabertura = %v", r)
	}
	if c := changes(byAction["calendario.alterar"][0]); c["Média mínima"] != [2]string{"6", "7"} || len(byAction["calendario.alterar"][0]["class_ids"].([]any)) != 0 {
		t.Fatalf("calendário = %v", byAction["calendario.alterar"][0])
	}
	if c := changes(byAction["avaliacao.publicar"][0]); c["Situação"] != [2]string{"rascunho", "publicada"} {
		t.Fatalf("publicação = %v", c)
	}

	// Coordenação lê (hoje, a escola toda: o vínculo com turmas é a F1-01b).
	if got := decode(t, a.doAs(http.MethodGet, "/v1/school-history", nil, coordHeaders()))["items"].([]any); len(got) != total {
		t.Fatalf("coordenação = %d entradas", len(got))
	}
	// Filtros: tipo, turma e janela.
	if got := decode(t, a.doAs(http.MethodGet, "/v1/school-history?group=nota", nil, adminHeaders()))["items"].([]any); len(got) != 2 {
		t.Fatalf("só notas = %d", len(got))
	}
	if got := decode(t, a.doAs(http.MethodGet, "/v1/school-history?class_id=outra", nil, adminHeaders()))["items"].([]any); len(got) != 1 {
		t.Fatalf("outra turma: só o calendário, que é da escola toda; veio %d", len(got))
	}
	for _, bad := range []string{"group=senha", "days=5"} {
		if rec := a.doAs(http.MethodGet, "/v1/school-history?"+bad, nil, adminHeaders()); rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("%s = %d, quer 422", bad, rec.Code)
		}
	}
	// Outra escola não vê nada.
	other := adminHeaders()
	other[httpapi.HeaderTenant] = "sch_b"
	if got := decode(t, a.doAs(http.MethodGet, "/v1/school-history", nil, other))["items"].([]any); len(got) != 0 {
		t.Fatalf("escola B vendo histórico da A: %v", got)
	}
}

// F0-06: a origem separa a nota do professor da correção pelo gabarito e da
// sugestão da IA, que fica pendente e entra como "sugerir", não "lançar".
func TestSchoolHistoryAutoGradeOrigin(t *testing.T) {
	a := newAPI(t)
	classID := decode(t, a.do(http.MethodPost, "/v1/classes", map[string]any{"name": "9º A"}))["id"].(string)
	a.do(http.MethodPost, "/v1/classes/"+classID+"/students", map[string]any{"name": "Bia"})
	stu := decode(t, a.do(http.MethodGet, "/v1/classes/"+classID, nil))["students"].([]any)[0].(map[string]any)["id"].(string)
	newExam := func(title string, items []map[string]any) string {
		id := decode(t, a.do(http.MethodPost, "/v1/assessments", map[string]any{"title": title, "subject": "História", "grade": "9º ano",
			"class_ids": []string{classID}, "items": items}))["id"].(string)
		a.do(http.MethodPost, "/v1/assessments/"+id+"/publish", nil)
		return id
	}
	mcq := map[string]any{"prompt": "Ano?", "type": "mcq", "choices": []string{"1822", "1889"}, "answer": "1822", "points": 4, "difficulty": "easy"}
	open := map[string]any{"prompt": "Explique.", "type": "open", "answer": "Crise colonial.", "points": 6, "difficulty": "easy"}
	objective := newExam("Só objetiva", []map[string]any{mcq})
	mixed := newExam("Mista", []map[string]any{mcq, open})
	submit := func(asm string) string {
		return decode(t, a.do(http.MethodPost, "/v1/corrections", map[string]any{"assessment_id": asm, "class_id": classID, "student_id": stu, "student_name": "Bia",
			"answers": []map[string]any{{"item_index": 0, "text": "1822"}, {"item_index": 1, "text": "Crise colonial."}}}))["id"].(string)
	}
	for _, sub := range []string{submit(objective), submit(mixed)} {
		if rec := a.do(http.MethodPost, "/v1/corrections/"+sub+"/auto-grade", nil); rec.Code != http.StatusOK {
			t.Fatalf("auto-grade = %d %s", rec.Code, rec.Body)
		}
	}
	items := decode(t, a.doAs(http.MethodGet, "/v1/school-history?group=nota", nil, adminHeaders()))["items"].([]any)
	got := map[string]string{}
	for _, x := range items {
		e := x.(map[string]any)
		got[e["target_label"].(string)] = e["action"].(string) + "/" + e["origin"].(string)
	}
	if got["Só objetiva · Bia"] != "nota.lancar/gabarito" || got["Mista · Bia"] != "nota.sugerir/ia" || len(got) != 2 {
		t.Fatalf("origens = %v", got)
	}
}
