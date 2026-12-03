package httpapi_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// F1-02 parte 2: chamada, fechamento e boletim por disciplina. A Ana (Ciências)
// e o Beto (Matemática) dividem a 7º A e não esbarram um no outro.
func TestGradebookPerSubject(t *testing.T) {
	var repo *memrepo.Repo
	a := newAPIWithDeps(t, nil, func(r *memrepo.Repo, _ *sys.FixedClock, _ *httpapi.Deps) { repo = r }) // 2026-05-20: 2º bimestre
	classID := decode(t, a.do(http.MethodPost, "/v1/classes", map[string]any{"name": "7º A", "grade": "7º ano", "subject": "Ciências"}))["id"].(string)
	a.do(http.MethodPost, "/v1/classes/"+classID+"/students", map[string]any{"name": "Lucas"})
	c, _ := repo.FindClassByID(context.Background(), "sch_a", classID)
	if err := c.Assign("usr_beto", "Matemática", time.Now()); err != nil {
		t.Fatal(err)
	}
	_ = repo.UpdateClass(context.Background(), c)
	ana := map[string]string{httpapi.HeaderUser: "usr_ana", httpapi.HeaderName: "Prof. Ana", httpapi.HeaderRole: "professor", httpapi.HeaderTenant: "sch_a"}
	beto := map[string]string{httpapi.HeaderUser: "usr_beto", httpapi.HeaderName: "Prof. Beto", httpapi.HeaderRole: "professor", httpapi.HeaderTenant: "sch_a"}
	lucas := decode(t, a.doAs(http.MethodGet, "/v1/classes/"+classID, nil, ana))["students"].([]any)[0].(map[string]any)["id"].(string)

	exam := func(who map[string]string, title, subject string) (asmID, subID string) {
		rec := a.doAs(http.MethodPost, "/v1/assessments", map[string]any{"title": title, "subject": subject, "grade": "7º ano", "kind": "prova",
			"class_ids": []string{classID}, "items": []map[string]any{{"prompt": "x", "type": "open", "points": 10}}}, who)
		asmID = decode(t, rec)["id"].(string)
		a.doAs(http.MethodPost, "/v1/assessments/"+asmID+"/publish", nil, who)
		subID = decode(t, a.doAs(http.MethodPost, "/v1/corrections", map[string]any{"assessment_id": asmID, "class_id": classID, "student_id": lucas, "student_name": "Lucas"}, who))["id"].(string)
		return asmID, subID
	}
	grade := func(who map[string]string, sub string, pts float64) int {
		return a.doAs(http.MethodPost, "/v1/corrections/"+sub+"/grade", map[string]any{"open_points": []map[string]any{{"item_index": 0, "points": pts}}, "feedback": "ok"}, who).Code
	}
	_, subCien := exam(ana, "Prova de células", "Ciências")
	_, subMat := exam(beto, "Prova de frações", "Matemática")
	if code := grade(ana, subCien, 8); code != http.StatusOK {
		t.Fatalf("nota de Ciências = %d", code)
	}

	// Chamada: cada um a sua, no mesmo dia, sem sobrescrever.
	call := func(who map[string]string, subject string, present bool) int {
		body := map[string]any{"date": "2026-05-12", "marks": []map[string]any{{"student_id": lucas, "present": present}}}
		if subject != "" {
			body["subject"] = subject
		}
		return a.doAs(http.MethodPut, "/v1/classes/"+classID+"/attendance", body, who).Code
	}
	if call(ana, "", true) != http.StatusOK || call(beto, "", false) != http.StatusOK {
		t.Fatal("cada professor faz a chamada da própria disciplina sem informar qual")
	}
	if code := call(ana, "Matemática", true); code != http.StatusForbidden {
		t.Fatalf("Ana fazendo a chamada de Matemática = %d, quer 403", code)
	}
	for subject, present := range map[string]bool{"Ciências": true, "Matemática": false} {
		items := decode(t, a.doAs(http.MethodGet, "/v1/classes/"+classID+"/attendance?subject="+subject, nil, ana))["items"].([]any)
		if len(items) != 1 || items[0].(map[string]any)["marks"].([]any)[0].(map[string]any)["present"] != present {
			t.Fatalf("chamada de %s = %v", subject, items)
		}
	}

	// Boletim de cada disciplina, com a disciplina padrão de cada professor.
	gb := func(who map[string]string, subject string) map[string]any {
		path := "/v1/classes/" + classID + "/gradebook?period_id=2026-2"
		if subject != "" {
			path += "&subject=" + subject
		}
		return decode(t, a.doAs(http.MethodGet, path, nil, who))
	}
	if g := gb(beto, ""); g["subject"] != "Matemática" || len(g["assessments"].([]any)) != 1 || g["pending"].(float64) != 1 {
		t.Fatalf("boletim do Beto = %v", g)
	}
	if g := gb(ana, ""); g["subject"] != "Ciências" || len(g["assessments"].([]any)) != 1 || g["sessions_total"].(float64) != 1 {
		t.Fatalf("boletim da Ana = %v", g)
	}

	// Fechamento: a Ana fecha Ciências mesmo com Matemática pendente.
	closeSubj := func(who map[string]string, subject string) int {
		return a.doAs(http.MethodPost, "/v1/classes/"+classID+"/gradebook/close", map[string]any{"period_id": "2026-2", "subject": subject}, who).Code
	}
	if code := closeSubj(ana, "Matemática"); code != http.StatusForbidden {
		t.Fatalf("Ana fechando Matemática = %d, quer 403", code)
	}
	if code := closeSubj(ana, "Ciências"); code != http.StatusOK {
		t.Fatalf("Ana fechando Ciências com Matemática pendente = %d", code)
	}
	if code := closeSubj(beto, "Matemática"); code != http.StatusConflict {
		t.Fatalf("Beto fechando com correção pendente = %d, quer 409", code)
	}
	// Travas: só a disciplina fechada congela.
	if code := grade(ana, subCien, 9); code != http.StatusConflict {
		t.Fatalf("nota em Ciências fechada = %d, quer 409", code)
	}
	if code := grade(beto, subMat, 7); code != http.StatusOK {
		t.Fatalf("nota em Matemática aberta = %d", code)
	}
	if call(ana, "", false) != http.StatusConflict || call(beto, "", true) != http.StatusOK {
		t.Fatal("chamada: Ciências fechada trava, Matemática aberta não")
	}

	// Boletim do aluno: uma linha por disciplina; só Ciências fechada.
	lucasHdr := map[string]string{httpapi.HeaderUser: lucas, httpapi.HeaderName: "Lucas", httpapi.HeaderRole: "aluno", httpapi.HeaderTenant: "sch_a"}
	card := decode(t, a.doAs(http.MethodGet, "/v1/aluno/boletim", nil, lucasHdr))["subjects"].([]any)
	got := map[string]string{}
	for _, x := range card {
		row := x.(map[string]any)
		got[row["subject"].(string)] = row["cells"].([]any)[1].(map[string]any)["status"].(string)
	}
	if len(got) != 2 || got["Ciências"] != "closed" || got["Matemática"] != "open" {
		t.Fatalf("boletim do aluno = %v", got)
	}

	// Reabertura da coordenação, só de Ciências.
	if rec := a.doAs(http.MethodPost, "/v1/classes/"+classID+"/gradebook/reopen", map[string]any{"period_id": "2026-2", "subject": "Ciências", "reason": "Nota do Lucas revista"}, coordHeaders()); rec.Code != http.StatusOK {
		t.Fatalf("reabrir Ciências = %d %s", rec.Code, rec.Body)
	}
	if code := grade(ana, subCien, 9); code != http.StatusOK {
		t.Fatalf("nota depois de reabrir = %d", code)
	}

	// Avaliação da administração com disciplina que a turma não tem: fora, com aviso.
	dir := map[string]string{httpapi.HeaderUser: "usr_dir", httpapi.HeaderName: "Dir.", httpapi.HeaderRole: "administrador", httpapi.HeaderTenant: "sch_a"}
	exam(dir, "Prova de artes", "Artes")
	g := gb(dir, "Ciências")
	un := g["unassigned"].([]any)
	if len(un) != 1 || un[0].(map[string]any)["title"] != "Prova de artes" || len(g["subjects"].([]any)) != 2 {
		t.Fatalf("avaliação sem disciplina = %v (disciplinas %v)", un, g["subjects"])
	}
	if rec := a.doAs(http.MethodGet, "/v1/classes/"+classID+"/gradebook?period_id=2026-2", nil, dir); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("administração sem escolher a disciplina numa turma de duas = %d, quer 422", rec.Code)
	}
}
