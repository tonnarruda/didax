package httpapi_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/localstore"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/corrections"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func TestStudentClassRosterOmitsEmail(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodPost, "/v1/classes", map[string]any{"name": "9º A", "grade": "9º ano"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST class = %d, corpo: %s", rec.Code, rec.Body)
	}
	classID := decode(t, rec)["id"].(string)

	rec = a.do(http.MethodPost, "/v1/classes/"+classID+"/students", map[string]any{
		"name": "Maria Silva", "email": "maria@escola.didax",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST student = %d, corpo: %s", rec.Code, rec.Body)
	}
	profStudents := decode(t, rec)["students"].([]any)
	if len(profStudents) != 1 {
		t.Fatalf("students = %d", len(profStudents))
	}
	profStu := profStudents[0].(map[string]any)
	// SPEC-025 RN-42: o professor vê nome e código, sem e-mail; a gestão vê.
	if _, has := profStu["email"]; has {
		t.Fatalf("professor não deveria ver o e-mail, got %#v", profStu["email"])
	}
	adm := decode(t, a.doAs(http.MethodGet, "/v1/classes/"+classID, nil, adminHeaders()))["students"].([]any)[0].(map[string]any)
	if adm["email"] != "maria@escola.didax" {
		t.Fatalf("administração deveria ver o e-mail, got %#v", adm["email"])
	}
	studentID := profStu["id"].(string)

	student := map[string]string{
		httpapi.HeaderUser: studentID, httpapi.HeaderName: "Maria Silva",
		httpapi.HeaderRole: "aluno", httpapi.HeaderTenant: "sch_a",
	}
	rec = a.doAs(http.MethodGet, "/v1/classes/"+classID, nil, student)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET class aluno = %d, corpo: %s", rec.Code, rec.Body)
	}
	got := decode(t, rec)["students"].([]any)
	if len(got) != 1 {
		t.Fatalf("roster aluno = %d", len(got))
	}
	if _, ok := got[0].(map[string]any)["email"]; ok {
		t.Fatalf("aluno não deve receber e-mail no roster: %#v", got[0])
	}

	// T-10 / MT-06: GET /v1/classes/{id}/students por papel.
	roster := func(h map[string]string) (int, []any) {
		rec := a.doAs(http.MethodGet, "/v1/classes/"+classID+"/students", nil, h)
		if rec.Code != http.StatusOK {
			return rec.Code, nil
		}
		return rec.Code, decode(t, rec)["items"].([]any)
	}
	code, items := roster(map[string]string{httpapi.HeaderUser: "usr_ana", httpapi.HeaderName: "Prof. Ana",
		httpapi.HeaderRole: "professor", httpapi.HeaderTenant: "sch_a"})
	if code != http.StatusOK || len(items) != 1 {
		t.Fatalf("lista do professor = %d %v", code, items)
	}
	pi := items[0].(map[string]any)
	if _, has := pi["email"]; has || pi["name"] != "Maria Silva" || pi["access"] != nil {
		t.Fatalf("professor recebeu e-mail ou acesso: %v", pi)
	}
	code, items = roster(adminHeaders())
	if code != http.StatusOK || len(items) != 1 || items[0].(map[string]any)["email"] != "maria@escola.didax" ||
		items[0].(map[string]any)["access"] != "none" || items[0].(map[string]any)["enrollment_id"] == "" {
		t.Fatalf("lista da gestão = %d %v", code, items)
	}
	if code, _ := roster(student); code != http.StatusNotFound {
		t.Fatalf("aluno na lista = %d; quer 404", code)
	}
	if code, _ := roster(map[string]string{httpapi.HeaderUser: "usr_bruno", httpapi.HeaderName: "Bruno",
		httpapi.HeaderRole: "professor", httpapi.HeaderTenant: "sch_a"}); code != http.StatusNotFound && code != http.StatusForbidden {
		t.Fatalf("professor de fora = %d", code)
	}
}

func TestScanAttachmentDownloadUsesAttachmentDisposition(t *testing.T) {
	store, err := localstore.NewLocalStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	var svc *corrections.Service
	a := newAPIWithDeps(t, nil, func(repo *memrepo.Repo, clock *sys.FixedClock, deps *httpapi.Deps) {
		svc = corrections.New(repo, nil, clock, &sys.SeqIDGen{}, repo, repo, store)
		deps.Corrections = svc
	})
	classRec := a.do(http.MethodPost, "/v1/classes", map[string]any{"name": "9º A"})
	if classRec.Code != http.StatusCreated {
		t.Fatalf("POST class = %d", classRec.Code)
	}
	classID := decode(t, classRec)["id"].(string)

	studentRec := a.do(http.MethodPost, "/v1/classes/"+classID+"/students", map[string]any{"name": "Maria"})
	if studentRec.Code != http.StatusCreated {
		t.Fatalf("POST student = %d", studentRec.Code)
	}
	studentID := decode(t, studentRec)["students"].([]any)[0].(map[string]any)["id"].(string)

	asmRec := a.do(http.MethodPost, "/v1/assessments", map[string]any{
		"title": "Prova", "subject": "História", "grade": "9º ano", "class_ids": []string{classID},
		"items": []map[string]any{
			{"prompt": "2+2?", "type": "open", "answer": "4", "points": 1, "difficulty": "easy"},
		},
	})
	if asmRec.Code != http.StatusCreated {
		t.Fatalf("POST assessment = %d, corpo: %s", asmRec.Code, asmRec.Body)
	}
	assessmentID := decode(t, asmRec)["id"].(string)

	// A foto da folha lida pelo worker do caderno vira anexo da correção.
	ctx := context.Background()
	key := "sch_a/" + assessmentID + "/" + studentID + "-scan"
	if err := store.Put(ctx, key, []byte{0xff, 0xd8, 0xff, 0xd9}, "image/jpeg"); err != nil {
		t.Fatal(err)
	}
	sub, err := svc.CreateFromSheet(ctx, lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor, Name: "Prof. Ana"}, corrections.SheetInput{
		AssessmentID: assessmentID, ClassID: classID, StudentID: studentID, StudentName: "Maria",
		Attachment: correction.Attachment{Name: "prova.jpg", ContentType: "image/jpeg", StorageKey: key},
	})
	if err != nil {
		t.Fatalf("CreateFromSheet = %v", err)
	}
	subID := sub.ID

	rec := a.do(http.MethodGet, "/v1/corrections/"+subID+"/attachments/0", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET attachment = %d, corpo: %s", rec.Code, rec.Body)
	}
	cd := rec.Header().Get("Content-Disposition")
	if !strings.Contains(cd, "attachment") || strings.Contains(cd, "inline") {
		t.Fatalf("Content-Disposition = %q", cd)
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("nosniff ausente")
	}
}
