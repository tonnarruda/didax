package httpapi_test

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// O ciclo da investigação pela API: o professor gera, revisa, libera e inicia;
// o aluno responde, e nada do que ele recebe revela gabarito, acerto,
// habilidade, dificuldade ou conclusão.
func TestInvestigationCycle(t *testing.T) {
	outside := map[string]bool{} // alunos sem conta no Didax
	a := newAPIWithDeps(t, nil, func(_ *memrepo.Repo, _ *sys.FixedClock, deps *httpapi.Deps) {
		deps.Investigations.WithStudentAccess(func(_ context.Context, ids []string) (map[string]bool, error) {
			out := map[string]bool{}
			for _, id := range ids {
				out[id] = !outside[id]
			}
			return out, nil
		})
	})
	classID := decode(t, a.do(http.MethodPost, "/v1/classes", map[string]any{"name": "7º A", "grade": "7º ano", "subject": "Ciências"}))["id"].(string)
	students := []string{}
	for _, n := range []string{"Lucas", "Marina"} {
		st := decode(t, a.do(http.MethodPost, "/v1/classes/"+classID+"/students", map[string]any{"name": n}))
		list := st["students"].([]any)
		for _, x := range list {
			if m := x.(map[string]any); m["name"] == n {
				students = append(students, m["id"].(string))
			}
		}
	}
	h := func(user, role string) map[string]string {
		return map[string]string{httpapi.HeaderUser: user, httpapi.HeaderName: "X", httpapi.HeaderRole: role, httpapi.HeaderTenant: "sch_a"}
	}
	must := func(want int, method, path string, body any, who map[string]string) map[string]any {
		t.Helper()
		rec := a.doAs(method, path, body, who)
		if rec.Code != want {
			t.Fatalf("%s %s = %d %s, quer %d", method, path, rec.Code, rec.Body, want)
		}
		if rec.Body.Len() == 0 {
			return nil
		}
		return decode(t, rec)
	}
	prof := anaHeaders()
	kit := must(201, "POST", "/v1/radar/kits", map[string]any{"skill_code": "EF07CI02", "subject": "Ciências", "grade": "7º ano"}, prof)
	path := "/v1/radar/kits/" + kit["id"].(string)
	if kit["missing"].(float64) != 9 {
		t.Fatalf("faltam %v, quer 9", kit["missing"])
	}
	must(422, "POST", path+"/release", nil, prof)
	kit = must(200, "POST", path+"/generate", nil, prof)
	if kit["missing"].(float64) != 0 || kit["unreviewed"].(float64) != 9 {
		t.Fatalf("depois de gerar = %v faltando, %v sem revisão", kit["missing"], kit["unreviewed"])
	}
	must(422, "POST", path+"/release", nil, prof)
	ids := []string{}
	for _, q := range kit["questions"].([]any) {
		ids = append(ids, q.(map[string]any)["id"].(string))
	}
	must(200, "PATCH", path, map[string]any{"reviewed": ids}, prof)
	start := map[string]any{"kit_id": kit["id"], "class_id": classID, "student_ids": students}
	must(422, "POST", "/v1/radar/investigations", start, prof)
	must(200, "POST", path+"/release", nil, prof)
	must(422, "PATCH", path, map[string]any{"remove": ids[:1]}, prof)

	// Só o professor inicia; aluno e responsável nem veem.
	for _, who := range []map[string]string{coordHeaders(), directorHeaders(), h(students[0], "aluno"), h("usr_resp", "responsavel")} {
		must(403, "POST", "/v1/radar/investigations", start, who)
	}
	must(404, "POST", "/v1/radar/investigations", start, h("usr_outro", "professor"))
	// Sem conta, o aluno nunca veria a atividade: fica de fora e o professor sabe.
	outside[students[0]] = true
	alone := must(201, "POST", "/v1/radar/investigations", map[string]any{"kit_id": kit["id"], "class_id": classID, "student_ids": students[:1]}, prof)
	if sk := alone["skipped"].([]any); len(alone["items"].([]any)) != 0 || len(sk) != 1 || sk[0].(map[string]any)["reason"] != "no_access" {
		t.Fatalf("aluno sem conta = %v", alone)
	}
	delete(outside, students[0])
	got := must(201, "POST", "/v1/radar/investigations", start, prof)
	if len(got["items"].([]any)) != 2 {
		t.Fatalf("iniciadas = %v", got)
	}
	again := must(201, "POST", "/v1/radar/investigations", start, prof)
	if len(again["items"].([]any)) != 0 || len(again["skipped"].([]any)) != 2 {
		t.Fatalf("segunda vez = %v", again)
	}

	// Lucas acerta tudo; Marina erra tudo. Os caminhos se separam.
	answer := func(student string, right bool) (string, []string) {
		me := h(student, "aluno")
		list := must(200, "GET", "/v1/my-activities", nil, me)["items"].([]any)
		if len(list) != 1 {
			t.Fatalf("atividades = %v", list)
		}
		id := list[0].(map[string]any)["id"].(string)
		asked := []string{}
		for range 9 {
			rec := a.doAs("GET", "/v1/my-activities/"+id, nil, me)
			for _, leak := range []string{"answer\"", "correct", "skill", "difficulty", "medium", "conclusion", "investig", "prerequisite"} {
				if strings.Contains(rec.Body.String(), leak) {
					t.Fatalf("a resposta ao aluno tem %q: %s", leak, rec.Body)
				}
			}
			q, _ := decode(t, rec)["question"].(map[string]any)
			if q == nil {
				return id, asked
			}
			asked = append(asked, q["id"].(string))
			choice := 1
			if right {
				choice = 0
			}
			body := map[string]any{"question_id": q["id"], "choice": choice}
			first := must(200, "POST", "/v1/my-activities/"+id+"/answers", body, me)
			// A conexão caiu e o app mandou de novo, com outra resposta: vale a primeira.
			body["choice"] = 1 - choice
			second := must(200, "POST", "/v1/my-activities/"+id+"/answers", body, me)
			if fmt.Sprint(first) != fmt.Sprint(second) {
				t.Fatalf("repetir mudou a atividade: %v → %v", first, second)
			}
		}
		t.Fatal("a atividade não acabou")
		return "", nil
	}
	lucas, askedL := answer(students[0], true)
	marina, askedM := answer(students[1], false)
	if strings.Join(askedL, ",") == strings.Join(askedM, ",") {
		t.Fatalf("respostas diferentes, mesmas questões: %v", askedL)
	}
	must(404, "GET", "/v1/my-activities/"+lucas, nil, h(students[1], "aluno"))
	must(403, "GET", "/v1/radar/investigations/"+marina, nil, h(students[1], "aluno"))

	for id, want := range map[string]string{lucas: "not_confirmed", marina: "confirmed"} {
		for _, who := range []map[string]string{prof, coordHeaders(), directorHeaders()} {
			d := must(200, "GET", "/v1/radar/investigations/"+id, nil, who)
			if d["conclusion"] != want || len(d["answers"].([]any)) != 3 || d["can_close"] != false {
				t.Fatalf("%s = %v", id, d)
			}
		}
	}
	must(409, "POST", "/v1/radar/investigations/"+lucas+"/close", nil, prof)
	must(200, "GET", "/v1/radar/effect", nil, directorHeaders())
}
