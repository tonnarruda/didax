package httpapi_test

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"

	pdfapi "github.com/pdfcpu/pdfcpu/pkg/api"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/localstore"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/app/classes"
	"github.com/tonnarruda/didax/backend/internal/app/classes/classestest"
	"github.com/tonnarruda/didax/backend/internal/app/scans"
	"github.com/tonnarruda/didax/backend/internal/domain/answersheet"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/omr/omrtest"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

var asAna = map[string]string{
	httpapi.HeaderUser: "usr_ana", httpapi.HeaderName: "Prof. Ana",
	httpapi.HeaderRole: "professor", httpapi.HeaderTenant: "sch_a",
}

// SPEC-021: folhas, lote, envio, leitura, imagem e revisão pela API.
func TestAnswerSheetFlow(t *testing.T) {
	key := bytes.Repeat([]byte{3}, 32)
	var svc *scans.Service
	var repo *memrepo.Repo
	var asmID, classID string
	a := newAPIWithDeps(t, nil, func(r *memrepo.Repo, clock *sys.FixedClock, deps *httpapi.Deps) {
		repo = r
		ctx := context.Background()
		actor := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor}
		cls := classes.New(r, clock, &sys.SeqIDGen{}, nil)
		class, err := cls.Create(ctx, classestest.Admin(actor), classes.CreateInput{TeacherID: actor.UserID, Name: "7º B", Grade: "7º ano", Subject: "Ciências"})
		if err != nil {
			t.Fatal(err)
		}
		if class, err = cls.AddStudent(ctx, classestest.Admin(actor), class.ID, classes.AddStudentInput{Name: "Lia Rocha"}); err != nil {
			t.Fatal(err)
		}
		asm, err := assessments.New(r, &ai.Fake{}, clock, &sys.SeqIDGen{}, r).Create(ctx, actor, assessments.CreateInput{
			Title: "Células", Subject: "Ciências", Grade: "7º ano", ClassIDs: []string{class.ID},
			Items: []assessment.AssessmentItem{
				{Prompt: "Organela da respiração?", Type: question.TypeMCQ, Choices: []string{"Ribossomo", "Mitocôndria", "Vacúolo"}, Answer: "Mitocôndria", Points: 1},
				{Prompt: "Célula animal tem parede celular", Type: question.TypeTrueFalse, Answer: "Falso", Points: 1},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		asmID, classID = asm.ID, class.ID
		store, err := localstore.NewLocalStorage(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		svc = scans.New(r, r, r, r, store, deps.Corrections, clock, &sys.SeqIDGen{}, key)
		deps.Scans = svc
	})

	rec := a.doAs(http.MethodGet, "/v1/assessments/"+asmID+"/answer-sheets.pdf?class_id="+classID, nil, asAna)
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/pdf" || !bytes.HasPrefix(rec.Body.Bytes(), []byte("%PDF")) {
		t.Fatalf("pdf: %d %s", rec.Code, rec.Header().Get("Content-Type"))
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, "folhas-celulas") {
		t.Fatalf("nome do arquivo: %s", cd)
	}
	if rec := a.doAs(http.MethodGet, "/v1/assessments/"+asmID+"/answer-sheets.pdf", nil, asBia); rec.Code != http.StatusNotFound {
		t.Fatalf("outra professora: %d", rec.Code)
	}
	if rec := a.doAs(http.MethodGet, "/v1/assessments/"+asmID+"/answer-sheets.pdf", nil, asStudent); rec.Code != http.StatusForbidden {
		t.Fatalf("aluno: %d", rec.Code)
	}

	rec = a.doAs(http.MethodPost, "/v1/assessments/"+asmID+"/scan-batches", nil, asAna)
	if rec.Code != http.StatusCreated {
		t.Fatalf("lote: %d %s", rec.Code, rec.Body.String())
	}
	batchID := decode(t, rec)["id"].(string)

	sheets, err := repo.ListAnswerSheets(context.Background(), "sch_a", asmID)
	if err != nil || len(sheets) != 1 {
		t.Fatalf("folhas: %v %v", sheets, err)
	}
	sh := sheets[0]
	page := omrtest.Render(answersheet.Template(sh.Items), answersheet.QRText(answersheet.Token(key, sh.ID, sh.Nonce)),
		map[omrtest.Key]omrtest.Mark{{Item: 0, Option: 1}: omrtest.Full, {Item: 1, Option: 1}: omrtest.X}, 8)
	photo := omrtest.JPEG(omrtest.Shoot(page, omrtest.Photo{Seed: 3, Fill: 0.85, Perspective: 0.03, Background: 60, Noise: 3, Long: 1600}))

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, _ := mw.CreateFormFile("file", "lia.jpg")
	_, _ = fw.Write(photo)
	_ = mw.Close()
	rec = a.raw(http.MethodPost, "/v1/scan-batches/"+batchID+"/files", body.Bytes(), mw.FormDataContentType(), asAna)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("envio: %d %s", rec.Code, rec.Body.String())
	}
	if worked, err := svc.ProcessNext(context.Background()); !worked || err != nil {
		t.Fatalf("worker: %v %v", worked, err)
	}

	rec = a.doAs(http.MethodGet, "/v1/scan-batches/"+batchID, nil, asAna)
	got := decode(t, rec)
	pages := got["pages"].([]any)
	p := pages[0].(map[string]any)
	if p["status"] != "needs_review" || p["student_name"] != "Lia Rocha" || p["pending"].(float64) != 1 {
		t.Fatalf("página: %v", p)
	}
	if got["counts"].(map[string]any)["needs_review"].(float64) != 1 {
		t.Fatalf("contagens: %v", got["counts"])
	}
	pageID := p["id"].(string)
	if rec := a.doAs(http.MethodGet, "/v1/scan-pages/"+pageID+"/image", nil, asAna); rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/jpeg" {
		t.Fatalf("imagem: %d", rec.Code)
	}
	if rec := a.doAs(http.MethodGet, "/v1/scan-pages/"+pageID+"/image", nil, asBia); rec.Code != http.StatusNotFound {
		t.Fatalf("imagem de outra professora: %d", rec.Code)
	}

	rec = a.doAs(http.MethodPost, "/v1/scan-pages/"+pageID+"/review", map[string]any{"answers": []map[string]any{{"item_index": 1, "choice": 1}}}, asAna)
	if rec.Code != http.StatusOK || decode(t, rec)["status"] != "committed" {
		t.Fatalf("revisão: %d %s", rec.Code, rec.Body.String())
	}
	rec = a.doAs(http.MethodGet, "/v1/corrections?assessment_id="+asmID, nil, asAna)
	items := decode(t, rec)["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["score"].(float64) != 10 || items[0].(map[string]any)["origin"] != "import" {
		t.Fatalf("correção lançada: %v", items)
	}
	rec = a.doAs(http.MethodGet, "/v1/assessments/"+asmID+"/scan-batches", nil, asAna)
	if list := decode(t, rec)["items"].([]any); len(list) != 1 || list[0].(map[string]any)["total"].(float64) != 1 {
		t.Fatalf("lotes: %v", list)
	}
}

// PRD correcao-impressa-sem-ia: a prova exportada em PDF com a folha de cada
// aluno na frente (P1) e a linha de nota do professor na leitura e na revisão
// pela API (P2).
func TestExamWithSheetsAndGradeRows(t *testing.T) {
	key := bytes.Repeat([]byte{4}, 32)
	var svc *scans.Service
	var repo *memrepo.Repo
	var asmID, classID string
	a := newAPIWithDeps(t, nil, func(r *memrepo.Repo, clock *sys.FixedClock, deps *httpapi.Deps) {
		repo = r
		ctx := context.Background()
		actor := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor}
		cls := classes.New(r, clock, &sys.SeqIDGen{}, nil)
		class, err := cls.Create(ctx, classestest.Admin(actor), classes.CreateInput{TeacherID: actor.UserID, Name: "8º C", Grade: "8º ano", Subject: "História"})
		if err != nil {
			t.Fatal(err)
		}
		for _, n := range []string{"Lia Rocha", "Caio Melo", "Bia Nunes"} {
			if class, err = cls.AddStudent(ctx, classestest.Admin(actor), class.ID, classes.AddStudentInput{Name: n}); err != nil {
				t.Fatal(err)
			}
		}
		asm, err := assessments.New(r, &ai.Fake{}, clock, &sys.SeqIDGen{}, r).Create(ctx, actor, assessments.CreateInput{
			Title: "Brasil Colônia", Subject: "História", Grade: "8º ano", ClassIDs: []string{class.ID},
			Items: []assessment.AssessmentItem{
				{Prompt: "Capital em 1549?", Type: question.TypeMCQ, Choices: []string{"Salvador", "Rio", "Recife"}, Answer: "Salvador", Points: 1},
				{Prompt: "Explique o ciclo do açúcar.", Type: question.TypeOpen, Points: 3, Answer: "Engenhos e mão de obra escravizada"},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		asmID, classID = asm.ID, class.ID
		store, err := localstore.NewLocalStorage(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		svc = scans.New(r, r, r, r, store, deps.Corrections, clock, &sys.SeqIDGen{}, key)
		deps.Scans = svc
	})

	// P1: prova sozinha × prova com as folhas.
	exam := a.doAs(http.MethodGet, "/v1/assessments/"+asmID+"/export?format=pdf", nil, asAna)
	if exam.Code != http.StatusOK {
		t.Fatalf("prova: %d", exam.Code)
	}
	examPages, err := pdfapi.PageCount(bytes.NewReader(exam.Body.Bytes()), nil)
	if err != nil {
		t.Fatal(err)
	}
	rec := a.doAs(http.MethodGet, "/v1/assessments/"+asmID+"/export?format=pdf&with_sheets=1&class_id="+classID, nil, asAna)
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/pdf" {
		t.Fatalf("prova com folhas: %d %s", rec.Code, rec.Body.String())
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, "prova-com-folhas-brasil-colonia") {
		t.Fatalf("nome do arquivo: %s", cd)
	}
	total, err := pdfapi.PageCount(bytes.NewReader(rec.Body.Bytes()), nil)
	if err != nil || total != 3*(1+examPages) {
		t.Fatalf("páginas = %d (prova %d) %v", total, examPages, err)
	}
	sheets, _ := repo.ListAnswerSheets(context.Background(), "sch_a", asmID)
	if len(sheets) != 3 || sheets[0].Layout != answersheet.LayoutV3 {
		t.Fatalf("folhas: %+v", sheets)
	}
	// Baixar de novo reaproveita as folhas e o QR (RN-P1-03).
	_ = a.doAs(http.MethodGet, "/v1/assessments/"+asmID+"/export?format=pdf&with_sheets=1&class_id="+classID, nil, asAna)
	again, _ := repo.ListAnswerSheets(context.Background(), "sch_a", asmID)
	for i := range again {
		if again[i].TokenHash != sheets[i].TokenHash {
			t.Fatal("reexportar trocou o QR")
		}
	}
	if rec := a.doAs(http.MethodGet, "/v1/assessments/"+asmID+"/export?format=pdf&with_sheets=1&class_id="+classID, nil, asBia); rec.Code != http.StatusNotFound {
		t.Fatalf("outra professora: %d", rec.Code)
	}
	if rec := a.doAs(http.MethodGet, "/v1/assessments/"+asmID+"/export?format=docx&with_sheets=1&class_id="+classID, nil, asAna); rec.Code != http.StatusOK ||
		rec.Header().Get("Content-Type") == "application/pdf" {
		t.Fatalf("docx ignora a folha: %d %s", rec.Code, rec.Header().Get("Content-Type"))
	}

	// P2: Lia com a nota em branco vai para revisão; a revisão aceita a nota.
	var lia *answersheet.Sheet
	for _, sh := range sheets {
		if sh.StudentName == "Lia Rocha" {
			lia = sh
		}
	}
	page := omrtest.Render(answersheet.Template(lia.Items), answersheet.QRText(answersheet.Token(key, lia.ID, lia.Nonce)),
		map[omrtest.Key]omrtest.Mark{{Item: 0, Option: 0}: omrtest.Full}, 8)
	photo := omrtest.JPEG(omrtest.Shoot(page, omrtest.Photo{Seed: 5, Fill: 0.85, Perspective: 0.03, Background: 60, Noise: 3, Long: 1600}))
	batchID := decode(t, a.doAs(http.MethodPost, "/v1/assessments/"+asmID+"/scan-batches", nil, asAna))["id"].(string)
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, _ := mw.CreateFormFile("file", "lia.jpg")
	_, _ = fw.Write(photo)
	_ = mw.Close()
	if rec := a.raw(http.MethodPost, "/v1/scan-batches/"+batchID+"/files", body.Bytes(), mw.FormDataContentType(), asAna); rec.Code != http.StatusAccepted {
		t.Fatalf("envio: %d", rec.Code)
	}
	if worked, err := svc.ProcessNext(context.Background()); !worked || err != nil {
		t.Fatalf("worker: %v %v", worked, err)
	}
	p := decode(t, a.doAs(http.MethodGet, "/v1/scan-batches/"+batchID, nil, asAna))["pages"].([]any)[0].(map[string]any)
	row := p["answers"].([]any)[1].(map[string]any)
	if p["status"] != "needs_review" || row["grade_row"] != true || row["max"].(float64) != 3 || row["points"] != nil || row["state"] != "blank" {
		t.Fatalf("linha de nota: %v / %v", p["status"], row)
	}
	pageID := p["id"].(string)
	if rec := a.doAs(http.MethodPost, "/v1/scan-pages/"+pageID+"/review", map[string]any{"answers": []map[string]any{{"item_index": 1, "points": 4}}}, asAna); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("nota acima do máximo: %d", rec.Code)
	}
	rec = a.doAs(http.MethodPost, "/v1/scan-pages/"+pageID+"/review", map[string]any{"answers": []map[string]any{{"item_index": 1, "points": 2.5}}}, asAna)
	if rec.Code != http.StatusOK || decode(t, rec)["status"] != "committed" {
		t.Fatalf("revisão: %d %s", rec.Code, rec.Body.String())
	}
	item := decode(t, a.doAs(http.MethodGet, "/v1/corrections?assessment_id="+asmID, nil, asAna))["items"].([]any)[0].(map[string]any)
	if item["status"] != "pending" || item["score"].(float64) != 8.8 {
		t.Fatalf("correção: %v", item)
	}
}
