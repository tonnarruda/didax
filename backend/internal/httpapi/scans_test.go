package httpapi_test

import (
	"bytes"
	"context"
	"github.com/tonnarruda/didax/backend/internal/pkg/pdfimages"
	"github.com/tonnarruda/didax/backend/internal/ports"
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

// handwritingStub transcreve cada quadro com um texto fixo por questão.
type handwritingStub struct{ calls int }

func (h *handwritingStub) TranscribeAnswers(_ context.Context, in ports.HandwritingInput) ([]ports.HandwritingAnswer, error) {
	h.calls++
	out := make([]ports.HandwritingAnswer, 0, len(in.Questions))
	for _, q := range in.Questions {
		out = append(out, ports.HandwritingAnswer{ItemIndex: q.ItemIndex, Text: "Engenhos com mão de obra escravizada", State: ports.HandwritingRead})
	}
	return out, nil
}

// PRD correcao-unificada: a prova exportada em PDF sai como o caderno de cada
// aluno (folha de bolhas, prova e página de respostas discursivas com QR). A
// foto da folha corrige a objetiva sem IA; a foto da página de discursivas é
// transcrita e o texto entra na mesma correção, pendente para a correção por
// questão.
func TestCadernoWithDiscursivePage(t *testing.T) {
	key := bytes.Repeat([]byte{4}, 32)
	var svc *scans.Service
	var repo *memrepo.Repo
	var asmID, classID string
	hw := &handwritingStub{}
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
		svc = scans.New(r, r, r, r, store, deps.Corrections, clock, &sys.SeqIDGen{}, key).WithHandwriting(hw, nil)
		deps.Scans = svc
	})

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
		t.Fatalf("caderno: %d %s", rec.Code, rec.Body.String())
	}
	caderno := rec.Body.Bytes()
	total, err := pdfapi.PageCount(bytes.NewReader(caderno), nil)
	if err != nil || total != 3*(1+examPages+1) {
		t.Fatalf("páginas = %d (prova %d): quer folha + prova + discursivas por aluno; %v", total, examPages, err)
	}
	sheets, _ := repo.ListAnswerSheets(context.Background(), "sch_a", asmID)
	if len(sheets) != 3 || sheets[0].Layout != answersheet.LayoutV2 || len(sheets[0].Items) != 1 {
		t.Fatalf("folhas: %+v (só a objetiva tem bolha; sem Área do professor)", sheets[0])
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

	// Lia (a última em ordem alfabética): a folha com "Salvador" e a página
	// de discursivas, fotografadas e enviadas no mesmo lote.
	var lia *answersheet.Sheet
	for _, sh := range sheets {
		if sh.StudentName == "Lia Rocha" {
			lia = sh
		}
	}
	page := omrtest.Render(answersheet.Template(lia.Items), answersheet.QRText(answersheet.Token(key, lia.ID, lia.Nonce)),
		map[omrtest.Key]omrtest.Mark{{Item: 0, Option: 0}: omrtest.Full}, 8)
	sheetPhoto := omrtest.JPEG(omrtest.Shoot(page, omrtest.Photo{Seed: 5, Fill: 0.85, Perspective: 0.03, Background: 60, Noise: 3, Long: 1600}))
	rendered, err := pdfimages.Pages(caderno, 20)
	if err != nil || len(rendered) != total {
		t.Fatalf("render do caderno: %v (%d páginas)", err, len(rendered))
	}
	discPhoto := rendered[total-1].Data
	if rendered[total-1].Err != nil {
		t.Fatal(rendered[total-1].Err)
	}
	batchID := decode(t, a.doAs(http.MethodPost, "/v1/assessments/"+asmID+"/scan-batches", nil, asAna))["id"].(string)
	for name, data := range map[string][]byte{"lia-folha.jpg": sheetPhoto, "lia-discursivas.png": discPhoto} {
		var body bytes.Buffer
		mw := multipart.NewWriter(&body)
		fw, _ := mw.CreateFormFile("file", name)
		_, _ = fw.Write(data)
		_ = mw.Close()
		if rec := a.raw(http.MethodPost, "/v1/scan-batches/"+batchID+"/files", body.Bytes(), mw.FormDataContentType(), asAna); rec.Code != http.StatusAccepted {
			t.Fatalf("envio %s: %d %s", name, rec.Code, rec.Body.String())
		}
	}
	for i := 0; i < 2; i++ {
		if worked, err := svc.ProcessNext(context.Background()); !worked || err != nil {
			t.Fatalf("worker: %v %v", worked, err)
		}
	}
	pages := decode(t, a.doAs(http.MethodGet, "/v1/scan-batches/"+batchID, nil, asAna))["pages"].([]any)
	for _, p := range pages {
		if pm := p.(map[string]any); pm["status"] != "committed" {
			t.Fatalf("página %v: %v (%v)", pm["file_name"], pm["status"], pm["reason"])
		}
	}
	if hw.calls != 1 {
		t.Fatalf("transcrições = %d, quer 1 (só a página de discursivas; a folha não chama IA)", hw.calls)
	}
	list := decode(t, a.doAs(http.MethodGet, "/v1/corrections?assessment_id="+asmID, nil, asAna))["items"].([]any)
	if len(list) != 1 {
		t.Fatalf("correções = %d, quer 1 (as duas páginas na mesma)", len(list))
	}
	sub := list[0].(map[string]any)
	answers := map[float64]string{}
	for _, an := range sub["answers"].([]any) {
		m := an.(map[string]any)
		answers[m["ItemIndex"].(float64)] = m["Text"].(string)
	}
	if sub["status"] != "pending" || answers[0] != "Salvador" || answers[1] != "Engenhos com mão de obra escravizada" {
		t.Fatalf("correção da Lia: %v / %v", sub["status"], answers)
	}
	// A mesma página de novo é duplicata, não segunda correção.
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, _ := mw.CreateFormFile("file", "lia-de-novo.png")
	_, _ = fw.Write(discPhoto)
	_ = mw.Close()
	_ = a.raw(http.MethodPost, "/v1/scan-batches/"+batchID+"/files", body.Bytes(), mw.FormDataContentType(), asAna)
	if worked, err := svc.ProcessNext(context.Background()); !worked || err != nil {
		t.Fatalf("worker: %v %v", worked, err)
	}
	pages = decode(t, a.doAs(http.MethodGet, "/v1/scan-batches/"+batchID, nil, asAna))["pages"].([]any)
	if last := pages[len(pages)-1].(map[string]any); last["status"] != "duplicate" {
		t.Fatalf("página repetida: %v", last["status"])
	}
	// A tela única lista a Lia com a discursiva a revisar.
	roster := decode(t, a.doAs(http.MethodGet, "/v1/assessments/"+asmID+"/correction?class_id="+classID, nil, asAna))
	counts := roster["counts"].(map[string]any)
	if counts["students"] != 3.0 || counts["received"] != 1.0 || counts["review"] != 1.0 || counts["missing"] != 2.0 {
		t.Fatalf("roster: %v", counts)
	}
}
