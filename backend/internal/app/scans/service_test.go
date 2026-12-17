package scans_test

import (
	"bytes"
	"context"
	"image/jpeg"
	"strings"
	"testing"
	"time"

	"github.com/go-pdf/fpdf"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/localstore"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/app/classes"
	"github.com/tonnarruda/didax/backend/internal/app/classes/classestest"
	"github.com/tonnarruda/didax/backend/internal/app/corrections"
	"github.com/tonnarruda/didax/backend/internal/app/scans"
	"github.com/tonnarruda/didax/backend/internal/domain/answersheet"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/domain/scan"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/pkg/omr/omrtest"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

var key = bytes.Repeat([]byte{9}, 32)

type env struct {
	svc      *scans.Service
	repo     *memrepo.Repo
	corr     *corrections.Service
	actor    lessonplan.Actor
	asmID    string
	classID  string
	students map[string]string // nome → ID
}

func newEnv(t *testing.T, items []assessment.AssessmentItem) *env {
	t.Helper()
	t.Setenv("BLOB_ENCRYPTION_KEY", "")
	ctx := context.Background()
	repo := memrepo.New()
	store, err := localstore.NewLocalStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	clock := &sys.FixedClock{T: time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	actor := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor, Name: "Ana"}
	cls := classes.New(repo, clock, ids, nil)
	class, err := cls.Create(ctx, classestest.Admin(actor), classes.CreateInput{TeacherID: actor.UserID, Name: "9º A", Grade: "9º ano", Subject: "Matemática"})
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"Úrsula Lima", "Bruno Dias", "Ana Prado"} {
		if class, err = cls.AddStudent(ctx, classestest.Admin(actor), class.ID, classes.AddStudentInput{Name: n}); err != nil {
			t.Fatal(err)
		}
	}
	students := map[string]string{}
	for _, s := range class.Students {
		students[s.Name] = s.ID
	}
	asm, err := assessments.New(repo, &ai.Fake{}, clock, ids, repo).Create(ctx, actor, assessments.CreateInput{
		Title: "Prova de frações", Subject: "Matemática", Grade: "9º ano", ClassIDs: []string{class.ID}, Items: items,
	})
	if err != nil {
		t.Fatal(err)
	}
	corr := corrections.New(repo, &ai.Fake{}, clock, ids, repo, repo, store)
	svc := scans.New(repo, repo, repo, repo, store, corr, clock, ids, key)
	return &env{svc: svc, repo: repo, corr: corr, actor: actor, asmID: asm.ID, classID: class.ID, students: students}
}

func objectiveItems() []assessment.AssessmentItem {
	return []assessment.AssessmentItem{
		{Prompt: "1/2 + 1/4?", Type: question.TypeMCQ, Choices: []string{"1/6", "3/4", "2/6", "1"}, Answer: "3/4", Points: 2},
		{Prompt: "1/2 = 2/4", Type: question.TypeTrueFalse, Answer: "Verdadeiro", Points: 1},
		{Prompt: "Maior?", Type: question.TypeMCQ, Choices: []string{"1/3", "1/2", "1/5", "1/9", "1/7"}, Answer: "1/2", Points: 2},
	}
}

func (e *env) sheets(t *testing.T) map[string]*answersheet.Sheet {
	t.Helper()
	_, _, list, err := e.svc.Sheets(context.Background(), e.actor, e.asmID, e.classID)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]*answersheet.Sheet{}
	for _, s := range list {
		out[s.StudentName] = s
	}
	return out
}

// photo fotografa a folha preenchida: marks mapeia questão → alternativa.
func photo(sh *answersheet.Sheet, marks map[omrtest.Key]omrtest.Mark, rotate int) []byte {
	page := omrtest.Render(answersheet.Template(sh.Items), answersheet.QRText(answersheet.Token(key, sh.ID, sh.Nonce)), marks, 8)
	return omrtest.JPEG(omrtest.Shoot(page, omrtest.Photo{Seed: 7, Rotate: rotate, Perspective: 0.04, Tilt: 2, Fill: 0.85, Background: 70, Noise: 4, Gradient: 0.15, Long: 1800}))
}

func (e *env) drain(t *testing.T) {
	t.Helper()
	for i := 0; i < 50; i++ {
		worked, err := e.svc.ProcessNext(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if !worked {
			return
		}
	}
	t.Fatal("a fila não esvaziou")
}

func (e *env) submissions(t *testing.T, studentID string) []*correction.Submission {
	t.Helper()
	subs, err := e.repo.ListSubmissions(context.Background(), "sch_a", "", ports.CorrectionFilter{AssessmentID: e.asmID, StudentID: studentID})
	if err != nil {
		t.Fatal(err)
	}
	return subs
}

// SC-01, SC-02, SC-03: uma folha por aluno, em ordem alfabética, reaproveitada
// no segundo download; o PDF sai com uma página por aluno.
func TestSheetsAreStableAndSorted(t *testing.T) {
	e := newEnv(t, objectiveItems())
	ctx := context.Background()
	_, _, first, err := e.svc.Sheets(ctx, e.actor, e.asmID, e.classID)
	if err != nil {
		t.Fatal(err)
	}
	names := []string{first[0].StudentName, first[1].StudentName, first[2].StudentName}
	if names[0] != "Ana Prado" || names[1] != "Bruno Dias" || names[2] != "Úrsula Lima" {
		t.Fatalf("ordem = %v", names)
	}
	_, _, second, err := e.svc.Sheets(ctx, e.actor, e.asmID, e.classID)
	if err != nil {
		t.Fatal(err)
	}
	for i := range first {
		if first[i].ID != second[i].ID || first[i].TokenHash != second[i].TokenHash {
			t.Fatalf("reimprimir trocou a folha de %s", first[i].StudentName)
		}
	}
	if len(first[0].Items) != 3 || first[0].Items[2].Choices != 5 {
		t.Fatalf("itens = %+v", first[0].Items)
	}
	out, err := e.svc.SheetsPDF(ctx, e.actor, e.asmID, e.classID)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(out.Body, []byte("%PDF")) || bytes.Count(out.Body, []byte("/Type /Page\n")) != 3 {
		t.Fatalf("PDF sem 3 páginas (%d bytes)", len(out.Body))
	}
	other := lessonplan.Actor{UserID: "usr_bia", TenantID: "sch_a", Role: lessonplan.RoleProfessor}
	if _, err := e.svc.SheetsPDF(ctx, other, e.asmID, e.classID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("outra professora: err = %v", err)
	}
}

// SC-13 a SC-20: foto de cabeça para baixo identifica o aluno, lê as bolhas e
// lança a nota concluída (prova só objetiva).
func TestUploadReadsAndCommits(t *testing.T) {
	e := newEnv(t, objectiveItems())
	sh := e.sheets(t)["Bruno Dias"]
	marks := map[omrtest.Key]omrtest.Mark{{Item: 0, Option: 1}: omrtest.Full, {Item: 1, Option: 1}: omrtest.Full, {Item: 2, Option: 1}: omrtest.Pencil}
	v, err := e.svc.Upload(context.Background(), e.actor, e.asmID, []scans.UploadFile{{Name: "bruno.jpg", Data: photo(sh, marks, 180)}})
	if err != nil {
		t.Fatal(err)
	}
	if v.Counts[scan.StatusQueued] != 1 {
		t.Fatalf("contagens = %v", v.Counts)
	}
	e.drain(t)
	v, _ = e.svc.Batch(context.Background(), e.actor, v.Batch.ID)
	p := v.Pages[0]
	if p.Status != scan.StatusCommitted || p.StudentID != e.students["Bruno Dias"] || !p.Normalized {
		t.Fatalf("página = %+v (motivo %s %s)", p.Status, p.Reason, p.LastError)
	}
	subs := e.submissions(t, e.students["Bruno Dias"])
	if len(subs) != 1 || subs[0].Status != correction.StatusGraded || subs[0].Score == nil || *subs[0].Score != 8 {
		// Q1 certa (2) + Q2 "Falso" errada (0) + Q3 certa a lápis (2) = 4 de 5 → 8,0.
		t.Logf("leitura: %+v", p.Answers)
		t.Fatalf("submissão = %+v", subs)
	}
	if subs[0].Origin != correction.OriginImport || len(subs[0].Attachments) != 1 {
		t.Fatalf("origem/anexo = %s %+v", subs[0].Origin, subs[0].Attachments)
	}
	img, ct, err := e.svc.PageImage(context.Background(), e.actor, p.ID)
	if err != nil || ct != "image/jpeg" {
		t.Fatalf("imagem: %s %v", ct, err)
	}
	if cfg, err := jpeg.DecodeConfig(bytes.NewReader(img)); err != nil || cfg.Width != 1050 {
		t.Fatalf("imagem normalizada: %+v %v", cfg, err)
	}
}

// SC-15, SC-21: X leve vai para revisão; o professor decide e a nota sai.
func TestAmbiguousGoesToReview(t *testing.T) {
	e := newEnv(t, objectiveItems())
	sh := e.sheets(t)["Ana Prado"]
	marks := map[omrtest.Key]omrtest.Mark{{Item: 0, Option: 1}: omrtest.Full, {Item: 1, Option: 0}: omrtest.X, {Item: 2, Option: 0}: omrtest.Full, {Item: 2, Option: 3}: omrtest.Full}
	v, err := e.svc.Upload(context.Background(), e.actor, e.asmID, []scans.UploadFile{{Name: "ana.jpg", Data: photo(sh, marks, 0)}})
	if err != nil {
		t.Fatal(err)
	}
	e.drain(t)
	p, _ := e.svc.Page(context.Background(), e.actor, v.Pages[0].ID)
	if p.Status != scan.StatusNeedsReview || p.Reason != scan.ReasonPendingItems || p.Pending() != 2 {
		t.Fatalf("página = %s %s pendentes %d", p.Status, p.Reason, p.Pending())
	}
	if p.Answers[1].State != scan.StateAmbiguous || p.Answers[2].State != scan.StateMultiple {
		t.Fatalf("estados = %s %s", p.Answers[1].State, p.Answers[2].State)
	}
	if len(e.submissions(t, e.students["Ana Prado"])) != 0 {
		t.Fatal("pendência não pode lançar nota")
	}
	vTrue := 0
	// Revisão parcial: segue em revisão.
	p, err = e.svc.Review(context.Background(), e.actor, p.ID, map[int]scan.Decision{1: {Choice: &vTrue}})
	if err != nil || p.Status != scan.StatusNeedsReview {
		t.Fatalf("revisão parcial: %s %v", p.Status, err)
	}
	bad := 7
	if _, err := e.svc.Review(context.Background(), e.actor, p.ID, map[int]scan.Decision{2: {Choice: &bad}}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("alternativa inexistente: %v", err)
	}
	p, err = e.svc.Review(context.Background(), e.actor, p.ID, map[int]scan.Decision{2: {}})
	if err != nil || p.Status != scan.StatusCommitted || p.ReviewedBy != "usr_ana" {
		t.Fatalf("revisão completa: %+v %v", p, err)
	}
	subs := e.submissions(t, e.students["Ana Prado"])
	// Q1 certa (2) + Q2 V certa (1) + Q3 em branco (0) = 3 de 5 → 6,0.
	if len(subs) != 1 || *subs[0].Score != 6 {
		t.Fatalf("nota = %+v", subs)
	}
}

// SC-22: a mesma folha duas vezes (e aluno que já respondeu) não duplica nota.
func TestDuplicateSheetDoesNotGradeTwice(t *testing.T) {
	e := newEnv(t, objectiveItems())
	sh := e.sheets(t)["Úrsula Lima"]
	marks := map[omrtest.Key]omrtest.Mark{{Item: 0, Option: 1}: omrtest.Full, {Item: 1, Option: 0}: omrtest.Full, {Item: 2, Option: 1}: omrtest.Full}
	data := photo(sh, marks, 90)
	v, err := e.svc.Upload(context.Background(), e.actor, e.asmID, []scans.UploadFile{{Name: "a.jpg", Data: data}, {Name: "b.jpg", Data: data}})
	if err != nil {
		t.Fatal(err)
	}
	e.drain(t)
	v, _ = e.svc.Batch(context.Background(), e.actor, v.Batch.ID)
	if v.Counts[scan.StatusCommitted] != 1 || v.Counts[scan.StatusDuplicate] != 1 {
		t.Fatalf("contagens = %v", v.Counts)
	}
	if n := len(e.submissions(t, e.students["Úrsula Lima"])); n != 1 {
		t.Fatalf("submissões = %d", n)
	}
}

// SC-05, SC-13: prova alterada depois da impressão, folha de outra avaliação,
// aluno removido, foto sem QR e HEIC.
func TestRejections(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t, objectiveItems())
	all := e.sheets(t)
	marks := map[omrtest.Key]omrtest.Mark{{Item: 0, Option: 1}: omrtest.Full}

	// Folha desta prova enviada no lote de outra avaliação.
	other, err := assessments.New(e.repo, &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, e.repo).Create(ctx, e.actor, assessments.CreateInput{
		Title: "Outra", Subject: "Matemática", Grade: "9º ano", ClassIDs: []string{e.classID}, Items: objectiveItems(),
	})
	if err != nil {
		t.Fatal(err)
	}
	v, err := e.svc.Upload(ctx, e.actor, other.ID, []scans.UploadFile{{Name: "x.jpg", Data: photo(all["Ana Prado"], marks, 0)}})
	if err != nil {
		t.Fatal(err)
	}
	e.drain(t)
	if p, _ := e.svc.Page(ctx, e.actor, v.Pages[0].ID); p.Status != scan.StatusFailed || p.Reason != scan.ReasonWrongAssessment {
		t.Fatalf("outra avaliação: %s %s", p.Status, p.Reason)
	}

	// Aluno removido da turma depois da impressão.
	{
		// SPEC-025: quem tira o aluno da turma é a gestão, encerrando a matrícula.
		cs := classes.New(e.repo, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, nil)
		adm := lessonplan.Actor{UserID: "usr_adm", Name: "Adm", Role: lessonplan.RoleAdmin, TenantID: e.actor.TenantID}
		enr, err := cs.ActiveEnrollmentIn(ctx, adm, e.classID, e.students["Bruno Dias"])
		if err != nil {
			t.Fatal(err)
		}
		if _, err := cs.EndEnrollment(ctx, adm, enr.ID, student.ReasonCorrection); err != nil {
			t.Fatal(err)
		}
	}
	// Prova alterada depois da impressão (nova questão objetiva).
	asm, _ := e.repo.FindAssessmentByID(ctx, "sch_a", e.asmID)
	asm.Items = append(asm.Items, assessment.AssessmentItem{Prompt: "Nova", Type: question.TypeTrueFalse, Answer: "Falso", Points: 1})
	if err := e.repo.UpdateAssessment(ctx, asm); err != nil {
		t.Fatal(err)
	}
	heic := append([]byte{0, 0, 0, 0x18}, []byte("ftypheic0000")...)
	v, err = e.svc.Upload(ctx, e.actor, e.asmID, []scans.UploadFile{
		{Name: "ursula.jpg", Data: photo(all["Úrsula Lima"], marks, 0)},
		{Name: "branco.jpg", Data: omrtest.JPEG(omrtest.Shoot(omrtest.Render(answersheet.Template(all["Ana Prado"].Items), "", nil, 8), omrtest.Photo{Seed: 1, Fill: 0.8, Long: 1600}))},
		{Name: "foto.heic", Data: heic},
	})
	if err != nil {
		t.Fatal(err)
	}
	e.drain(t)
	v, _ = e.svc.Batch(ctx, e.actor, v.Batch.ID)
	want := []string{scan.ReasonLayoutChanged, scan.ReasonInvalidQR, scan.ReasonUnsupported}
	for i, p := range v.Pages {
		if p.Status != scan.StatusFailed || p.Reason != want[i] {
			t.Fatalf("página %d (%s): %s %s, quer %s", i, p.FileName, p.Status, p.Reason, want[i])
		}
	}
	// A folha reimpressa depois da mudança ganha QR novo; a antiga segue recusada.
	fresh := e.sheets(t)["Úrsula Lima"]
	if fresh.TokenHash == all["Úrsula Lima"].TokenHash || len(fresh.Items) != 4 {
		t.Fatal("reimpressão depois da mudança deveria trocar o token")
	}
	if _, ok := e.sheets(t)["Bruno Dias"]; ok {
		t.Fatal("aluno removido não ganha folha")
	}
}

// SC-11: PDF de scanner com várias páginas fora de ordem e uma capa sem folha
// (renderizada pelo PDFium, cai em "QR não encontrado").
func TestPDFPagesAreIndependent(t *testing.T) {
	e := newEnv(t, objectiveItems())
	all := e.sheets(t)
	pdf := fpdf.New("P", "mm", "A4", "")
	for i, name := range []string{"Úrsula Lima", "Ana Prado"} {
		marks := map[omrtest.Key]omrtest.Mark{{Item: 0, Option: 1}: omrtest.Full, {Item: 1, Option: i}: omrtest.Full, {Item: 2, Option: 1}: omrtest.Full}
		pdf.AddPage()
		img := photo(all[name], marks, 0)
		pdf.RegisterImageOptionsReader(name, fpdf.ImageOptions{ImageType: "JPG"}, bytes.NewReader(img))
		pdf.ImageOptions(name, 0, 0, 210, 0, false, fpdf.ImageOptions{ImageType: "JPG"}, 0, "")
	}
	pdf.AddPage()
	pdf.SetFont("Helvetica", "", 12)
	pdf.Text(20, 20, "capa sem imagem")
	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		t.Fatal(err)
	}
	v, err := e.svc.Upload(context.Background(), e.actor, e.asmID, []scans.UploadFile{{Name: "turma.pdf", Data: buf.Bytes()}})
	if err != nil {
		t.Fatal(err)
	}
	e.drain(t)
	v, _ = e.svc.Batch(context.Background(), e.actor, v.Batch.ID)
	if len(v.Pages) != 3 || v.Counts[scan.StatusCommitted] != 2 || v.Pages[2].Reason != scan.ReasonInvalidQR {
		for _, p := range v.Pages {
			t.Logf("pág %d: %s %s %s", p.PageNumber, p.Status, p.Reason, p.LastError)
		}
		t.Fatalf("contagens = %v", v.Counts)
	}
	if *e.submissions(t, e.students["Úrsula Lima"])[0].Score != 10 || *e.submissions(t, e.students["Ana Prado"])[0].Score != 8 {
		t.Fatal("notas por página erradas")
	}
}

// RN-P2-05: prova com discursiva gera a folha v3; linha de nota em branco não
// vira zero: a página vai para revisão e nada é lançado. Na revisão, a nota
// dada pelo professor entra pré-preenchida e a correção fica pendente.
func TestGradeRowBlankGoesToReview(t *testing.T) {
	items := append(objectiveItems(), assessment.AssessmentItem{Prompt: "Explique", Type: question.TypeOpen, Points: 5})
	e := newEnv(t, items)
	sh := e.sheets(t)["Ana Prado"]
	if sh.Layout != answersheet.LayoutV3 || len(answersheet.GradeRows(sh.Items)) != 1 {
		t.Fatalf("folha = %s %+v", sh.Layout, sh.Items)
	}
	marks := map[omrtest.Key]omrtest.Mark{{Item: 0, Option: 1}: omrtest.Full, {Item: 1, Option: 0}: omrtest.Full, {Item: 2, Option: 1}: omrtest.Full}
	v, err := e.svc.Upload(context.Background(), e.actor, e.asmID, []scans.UploadFile{{Name: "a.jpg", Data: photo(sh, marks, 270)}})
	if err != nil {
		t.Fatal(err)
	}
	e.drain(t)
	v, _ = e.svc.Batch(context.Background(), e.actor, v.Batch.ID)
	p := v.Pages[0]
	if p.Status != scan.StatusNeedsReview || p.Reason != scan.ReasonPendingItems || p.Pending() != 1 {
		t.Fatalf("página = %s %s pendentes %d", p.Status, p.Reason, p.Pending())
	}
	if a := p.Answers[3]; !a.GradeRow() || a.State != scan.StateBlank || a.Resolved() || a.Max != 5 {
		t.Fatalf("linha de nota = %+v", a)
	}
	if len(e.submissions(t, e.students["Ana Prado"])) != 0 {
		t.Fatal("linha em branco não pode lançar nota")
	}
	over := 5.5
	if _, err := e.svc.Review(context.Background(), e.actor, p.ID, map[int]scan.Decision{3: {Points: &over}}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("nota acima do máximo: %v", err)
	}
	if _, err := e.svc.Review(context.Background(), e.actor, p.ID, map[int]scan.Decision{3: {}}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("nota ausente: %v", err)
	}
	pts := 2.5
	p, err = e.svc.Review(context.Background(), e.actor, p.ID, map[int]scan.Decision{3: {Points: &pts}})
	if err != nil || p.Status != scan.StatusCommitted {
		t.Fatalf("revisão: %s %v", p.Status, err)
	}
	subs := e.submissions(t, e.students["Ana Prado"])
	if len(subs) != 1 || subs[0].Status != correction.StatusPending || *subs[0].Score != 7.5 {
		t.Fatalf("submissão = %+v", subs)
	}
	if it := subs[0].ItemScores[3]; it.Points != 2.5 || it.Source != correction.SourceSheet {
		t.Fatalf("discursiva = %+v", it)
	}
	// "Corrigir pelo gabarito" zeraria a nota da folha (o texto está no papel):
	// fica bloqueado, com o motivo na tela.
	if _, err := e.corr.AutoGrade(context.Background(), e.actor, subs[0].ID); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("corrigir pelo gabarito: %v", err)
	}
	if msg := e.corr.AutoGradeBlocks(context.Background(), e.actor, subs)[subs[0].ID]; !strings.Contains(msg, "folha de respostas") {
		t.Fatalf("motivo = %q", msg)
	}
	if again := e.submissions(t, e.students["Ana Prado"]); again[0].ItemScores[3].Points != 2.5 {
		t.Fatal("a nota da folha mudou")
	}
}

// RN-P2-02/03/06/07: a nota pintada na folha (inteiro + "+½") é lida e
// lançada com a origem "folha". Padrão: pendente e pré-preenchida; com
// SHEET_GRADES_FINAL, concluída.
func TestGradeRowReadFromSheet(t *testing.T) {
	for _, final := range []bool{false, true} {
		items := append(objectiveItems(), assessment.AssessmentItem{Prompt: "Explique", Type: question.TypeOpen, Points: 5})
		e := newEnv(t, items)
		e.svc.WithGradesFinal(final)
		sh := e.sheets(t)["Ana Prado"]
		marks := map[omrtest.Key]omrtest.Mark{
			{Item: 0, Option: 1}: omrtest.Full, {Item: 1, Option: 0}: omrtest.Full, {Item: 2, Option: 1}: omrtest.Full,
			{Item: 3, Option: 3}: omrtest.Full, {Item: answersheet.HalfItemBase + 3, Option: 0}: omrtest.Full,
		}
		if _, err := e.svc.Upload(context.Background(), e.actor, e.asmID, []scans.UploadFile{{Name: "a.jpg", Data: photo(sh, marks, 90)}}); err != nil {
			t.Fatal(err)
		}
		e.drain(t)
		subs := e.submissions(t, e.students["Ana Prado"])
		want := correction.StatusPending
		if final {
			want = correction.StatusGraded
		}
		if len(subs) != 1 || subs[0].Status != want || *subs[0].Score != 8.5 {
			t.Fatalf("final=%v: submissão = %+v", final, subs)
		}
		if it := subs[0].ItemScores[3]; it.Points != 3.5 || it.Source != correction.SourceSheet {
			t.Fatalf("discursiva = %+v", it)
		}
	}
}

// RN-P2-03/05: duas notas, "+½" sozinha e nota acima do máximo vão para revisão.
func TestGradeRowDoubtGoesToReview(t *testing.T) {
	items := append(objectiveItems(), assessment.AssessmentItem{Prompt: "Explique", Type: question.TypeOpen, Points: 2})
	cases := []struct {
		name  string
		marks map[omrtest.Key]omrtest.Mark
		state string
	}{
		{"duas notas", map[omrtest.Key]omrtest.Mark{{Item: 3, Option: 1}: omrtest.Full, {Item: 3, Option: 2}: omrtest.Full}, scan.StateMultiple},
		{"meio sozinho", map[omrtest.Key]omrtest.Mark{{Item: answersheet.HalfItemBase + 3, Option: 0}: omrtest.Full}, scan.StateAmbiguous},
		{"acima do máximo", map[omrtest.Key]omrtest.Mark{{Item: 3, Option: 2}: omrtest.Full, {Item: answersheet.HalfItemBase + 3, Option: 0}: omrtest.Full}, scan.StateOverMax},
	}
	for _, c := range cases {
		e := newEnv(t, items)
		sh := e.sheets(t)["Ana Prado"]
		c.marks[omrtest.Key{Item: 0, Option: 1}] = omrtest.Full
		v, err := e.svc.Upload(context.Background(), e.actor, e.asmID, []scans.UploadFile{{Name: "a.jpg", Data: photo(sh, c.marks, 0)}})
		if err != nil {
			t.Fatal(err)
		}
		e.drain(t)
		v, _ = e.svc.Batch(context.Background(), e.actor, v.Batch.ID)
		p := v.Pages[0]
		if p.Status != scan.StatusNeedsReview || p.Answers[3].State != c.state || p.Answers[3].Resolved() {
			t.Fatalf("%s: %s %+v", c.name, p.Status, p.Answers[3])
		}
	}
}

// RN-P2-08: folha v2 já gerada (antes da Área do professor) continua valendo:
// reimprimir não troca o QR e a leitura deixa a discursiva pendente.
func TestV2SheetKeptForOpenItems(t *testing.T) {
	items := append(objectiveItems(), assessment.AssessmentItem{Prompt: "Explique", Type: question.TypeOpen, Points: 5})
	e := newEnv(t, items)
	sh := e.sheets(t)["Ana Prado"]
	v2Items, _ := answersheet.ObjectiveOnlyItems(&assessment.Assessment{Items: items})
	sh.Layout, sh.Items = answersheet.LayoutV2, v2Items
	if err := e.repo.UpdateAnswerSheet(context.Background(), sh); err != nil {
		t.Fatal(err)
	}
	again := e.sheets(t)["Ana Prado"]
	if again.Layout != answersheet.LayoutV2 || again.TokenHash != sh.TokenHash {
		t.Fatalf("v2 trocada: %s", again.Layout)
	}
	marks := map[omrtest.Key]omrtest.Mark{{Item: 0, Option: 1}: omrtest.Full, {Item: 1, Option: 0}: omrtest.Full, {Item: 2, Option: 1}: omrtest.Full}
	if _, err := e.svc.Upload(context.Background(), e.actor, e.asmID, []scans.UploadFile{{Name: "a.jpg", Data: photo(again, marks, 0)}}); err != nil {
		t.Fatal(err)
	}
	e.drain(t)
	subs := e.submissions(t, e.students["Ana Prado"])
	if len(subs) != 1 || subs[0].Status != correction.StatusPending || *subs[0].Score != 5 {
		t.Fatalf("submissão = %+v", subs)
	}
	// Folha não chama IA: a discursiva sem linha de nota fica com o professor.
	if it := subs[0].ItemScores[3]; it.Source != correction.SourceTeacher || it.Points != 0 {
		t.Fatalf("discursiva da folha v2 = %+v", it)
	}
}

// SC-23: reprocessar e descartar só página aberta.
func TestReprocessAndDiscard(t *testing.T) {
	e := newEnv(t, objectiveItems())
	sh := e.sheets(t)["Ana Prado"]
	marks := map[omrtest.Key]omrtest.Mark{{Item: 0, Option: 1}: omrtest.X}
	v, err := e.svc.Upload(context.Background(), e.actor, e.asmID, []scans.UploadFile{{Name: "a.jpg", Data: photo(sh, marks, 0)}})
	if err != nil {
		t.Fatal(err)
	}
	e.drain(t)
	id := v.Pages[0].ID
	p, err := e.svc.Reprocess(context.Background(), e.actor, id)
	if err != nil || p.Status != scan.StatusQueued {
		t.Fatalf("reprocessar: %v", err)
	}
	e.drain(t)
	p, _ = e.svc.Page(context.Background(), e.actor, id)
	if p.Status != scan.StatusNeedsReview || !p.Normalized {
		t.Fatalf("a folha normalizada deveria ser lida de novo: %s %s %s", p.Status, p.Reason, p.LastError)
	}
	p, err = e.svc.Discard(context.Background(), e.actor, id)
	if err != nil || p.Status != scan.StatusDiscarded {
		t.Fatalf("descartar: %v", err)
	}
	if _, _, err := e.svc.PageImage(context.Background(), e.actor, id); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("imagem descartada ainda servida: %v", err)
	}
	if _, err := e.svc.Reprocess(context.Background(), e.actor, id); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("reprocessar descartada: %v", err)
	}
}

// SC-03: sem chave, as folhas ficam indisponíveis.
func TestNoKeyMeansUnavailable(t *testing.T) {
	e := newEnv(t, objectiveItems())
	svc := scans.New(e.repo, e.repo, e.repo, e.repo, nil, e.corr, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, nil)
	if _, err := svc.SheetsPDF(context.Background(), e.actor, e.asmID, e.classID); lessonplan.CodeOf(err) != lessonplan.CodeInternal {
		t.Fatalf("err = %v", err)
	}
}

// Só a v2 existe (08/12/2026): folha v1 gravada é refeita em v2 no próximo
// download (QR novo) e a foto de uma v1 impressa é recusada com motivo próprio.
func TestOldV1SheetIsReplaced(t *testing.T) {
	e := newEnv(t, objectiveItems())
	ctx := context.Background()
	sh := e.sheets(t)["Ana Prado"]
	if sh.Layout != answersheet.LayoutV2 {
		t.Fatalf("folha nova deve ser v2: %s", sh.Layout)
	}
	// Simula uma folha v1 impressa antes da mudança.
	old := *sh
	old.Layout = "v1"
	if err := e.repo.UpdateAnswerSheet(ctx, &old); err != nil {
		t.Fatal(err)
	}
	marks := map[omrtest.Key]omrtest.Mark{{Item: 0, Option: 1}: omrtest.Full}
	v, err := e.svc.Upload(ctx, e.actor, e.asmID, []scans.UploadFile{{Name: "antiga.jpg", Data: photo(&old, marks, 0)}})
	if err != nil {
		t.Fatal(err)
	}
	e.drain(t)
	if p, _ := e.svc.Page(ctx, e.actor, v.Pages[0].ID); p.Status != scan.StatusFailed || p.Reason != scan.ReasonOldSheet {
		t.Fatalf("folha v1: %s %s", p.Status, p.Reason)
	}
	fresh := e.sheets(t)["Ana Prado"]
	if fresh.Layout != answersheet.LayoutV2 || fresh.TokenHash == old.TokenHash || fresh.ID != old.ID {
		t.Fatalf("download depois da v1: %+v", fresh)
	}
}
