package scans_test

import (
	"context"
	"fmt"
	"slices"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/app/scans"
	"github.com/tonnarruda/didax/backend/internal/domain/answersheet"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/domain/scan"
	"github.com/tonnarruda/didax/backend/internal/pkg/omr/omrtest"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// eightMCQ: 8 questões de 5 alternativas com o gabarito em posições
// diferentes, para que trocar a ordem troque a resposta certa da linha.
func eightMCQ() []assessment.AssessmentItem {
	out := make([]assessment.AssessmentItem, 8)
	for i := range out {
		choices := make([]string, 5)
		for c := range choices {
			choices[c] = fmt.Sprintf("q%d-%c", i+1, 'A'+c)
		}
		out[i] = assessment.AssessmentItem{Prompt: fmt.Sprintf("Questão %d", i+1), Type: question.TypeMCQ,
			Choices: choices, Answer: choices[(i*3)%5], Points: 1}
	}
	return out
}

func correctOption(it assessment.AssessmentItem) int {
	return slices.Index(it.Choices, it.Answer)
}

func (e *env) setShuffle(t *testing.T, on bool) *assessment.Assessment {
	t.Helper()
	asm, err := e.repo.FindAssessmentByID(context.Background(), "sch_a", e.asmID)
	if err != nil {
		t.Fatal(err)
	}
	asm.ShuffleItems = on
	if err := e.repo.UpdateAssessment(context.Background(), asm); err != nil {
		t.Fatal(err)
	}
	return asm
}

func (e *env) readOne(t *testing.T, name string, data []byte) *scan.Page {
	t.Helper()
	v, err := e.svc.Upload(context.Background(), e.actor, e.asmID, []scans.UploadFile{{Name: name, Data: data}})
	if err != nil {
		t.Fatal(err)
	}
	e.drain(t)
	p, err := e.svc.Page(context.Background(), e.actor, v.Pages[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// Embaralhar (17/12/2026), fim a fim no leitor: a folha do aluno sai na
// ordem dele; marcar em cada linha o gabarito da questão daquela linha dá
// nota máxima. Falsificação: marcar pelo número original (ignorando o
// embaralhamento) não pode dar nota máxima.
func TestShuffledSheetGradesByOriginalIndex(t *testing.T) {
	e := newEnv(t, eightMCQ())
	asm := e.setShuffle(t, true)
	all := e.sheets(t)

	bruno := all["Bruno Dias"]
	order := asm.ItemOrder(e.students["Bruno Dias"])
	if assessment.IsIdentity(order) {
		t.Fatalf("ordem do Bruno não embaralhou: %v", order)
	}
	var rows []int
	for _, it := range bruno.Items {
		rows = append(rows, it.ItemIndex)
	}
	if !slices.Equal(rows, order) {
		t.Fatalf("linhas da folha = %v, quer a ordem do aluno %v", rows, order)
	}
	if ana := all["Ana Prado"]; answersheet.SameItems(ana.Items, bruno.Items) {
		t.Fatal("Ana e Bruno com a mesma ordem: escolha outros IDs no teste")
	}

	right := map[omrtest.Key]omrtest.Mark{}
	for _, it := range bruno.Items {
		right[omrtest.Key{Item: it.ItemIndex, Option: correctOption(asm.Items[it.ItemIndex])}] = omrtest.Full
	}
	p := e.readOne(t, "bruno.jpg", photo(bruno, right, 0))
	if p.Status != scan.StatusCommitted {
		t.Fatalf("página = %s %s %s", p.Status, p.Reason, p.LastError)
	}
	for k, a := range p.Answers {
		if a.ItemIndex != order[k] || a.ShownNumber() != k+1 {
			t.Fatalf("resposta %d: questão %d número %d, quer questão %d número %d", k, a.ItemIndex, a.ShownNumber(), order[k], k+1)
		}
	}
	subs := e.submissions(t, e.students["Bruno Dias"])
	if len(subs) != 1 || subs[0].Status != correction.StatusGraded || subs[0].Score == nil || *subs[0].Score != 10 {
		t.Fatalf("nota do Bruno = %+v, quer 10", subs)
	}

	// Falsificação: a Ana marca na linha k o gabarito da questão k da prova
	// original, como se a folha não estivesse embaralhada.
	ana := all["Ana Prado"]
	wrong := map[omrtest.Key]omrtest.Mark{}
	for k, it := range ana.Items {
		wrong[omrtest.Key{Item: it.ItemIndex, Option: correctOption(asm.Items[k])}] = omrtest.Full
	}
	if p := e.readOne(t, "ana.jpg", photo(ana, wrong, 0)); p.Status != scan.StatusCommitted {
		t.Fatalf("página da Ana = %s %s %s", p.Status, p.Reason, p.LastError)
	}
	subs = e.submissions(t, e.students["Ana Prado"])
	if len(subs) != 1 || subs[0].Score == nil || *subs[0].Score >= 10 {
		t.Fatalf("marcar pelo número original deu %+v: o embaralhamento não está sendo considerado", subs)
	}
}

// SC-05: ligar o embaralhamento depois de imprimir muda a ordem; a folha
// impressa antes é recusada (layout_changed) e a reimpressão ganha QR novo.
func TestShuffleToggleInvalidatesPrintedSheet(t *testing.T) {
	e := newEnv(t, eightMCQ())
	before := e.sheets(t)["Bruno Dias"]
	asm := e.setShuffle(t, true)
	marks := map[omrtest.Key]omrtest.Mark{{Item: 0, Option: correctOption(asm.Items[0])}: omrtest.Full}
	if p := e.readOne(t, "velha.jpg", photo(before, marks, 0)); p.Status != scan.StatusFailed || p.Reason != scan.ReasonLayoutChanged {
		t.Fatalf("folha impressa antes de embaralhar: %s %s", p.Status, p.Reason)
	}
	after := e.sheets(t)["Bruno Dias"]
	if after.TokenHash == before.TokenHash || answersheet.SameItems(after.Items, before.Items) {
		t.Fatal("reimpressão depois de embaralhar deveria trocar o QR e a ordem")
	}
	// Reimprimir sem mudar nada mantém a folha (mesma ordem, mesmo QR).
	if again := e.sheets(t)["Bruno Dias"]; again.TokenHash != after.TokenHash || !answersheet.SameItems(again.Items, after.Items) {
		t.Fatal("reimpressão estável não pode trocar o QR")
	}
	// Desligar volta à ordem original e invalida de novo.
	e.setShuffle(t, false)
	if off := e.sheets(t)["Bruno Dias"]; off.TokenHash == after.TokenHash {
		t.Fatal("desligar o embaralhamento deveria trocar o QR")
	}
}

// Prova só discursiva não tem bolha para comparar: a troca de ordem das
// discursivas também troca o QR (DiscItems).
func TestShuffleToggleOpenOnlyChangesToken(t *testing.T) {
	items := make([]assessment.AssessmentItem, 5)
	for i := range items {
		items[i] = assessment.AssessmentItem{Prompt: fmt.Sprintf("Explique %d", i+1), Type: question.TypeOpen, Points: 2}
	}
	e := newEnv(t, items)
	before := e.sheets(t)["Bruno Dias"]
	if len(before.Items) != 0 || !slices.Equal(before.DiscItems, []int{0, 1, 2, 3, 4}) {
		t.Fatalf("folha só discursiva: %+v", before)
	}
	e.setShuffle(t, true)
	after := e.sheets(t)["Bruno Dias"]
	if after.TokenHash == before.TokenHash || slices.Equal(after.DiscItems, before.DiscItems) {
		t.Fatalf("embaralhar a prova só discursiva deveria trocar o QR: %v → %v", before.DiscItems, after.DiscItems)
	}
}

// handwritingRecorder guarda as questões que a página mandou transcrever.
type handwritingRecorder struct{ asked []int }

func (h *handwritingRecorder) TranscribeAnswers(_ context.Context, in ports.HandwritingInput) ([]ports.HandwritingAnswer, error) {
	out := make([]ports.HandwritingAnswer, 0, len(in.Questions))
	for _, q := range in.Questions {
		h.asked = append(h.asked, q.ItemIndex)
		out = append(out, ports.HandwritingAnswer{ItemIndex: q.ItemIndex, Text: "resposta", State: ports.HandwritingRead})
	}
	return out, nil
}

// A página D1 de discursivas da prova embaralhada traz as discursivas na
// ordem do aluno: o leitor manda transcrever os quadros dessa ordem e cada
// resposta leva o número que o aluno viu.
func TestShuffledDiscPageUsesStudentOrder(t *testing.T) {
	items := []assessment.AssessmentItem{{Prompt: "1/2 = 2/4", Type: question.TypeTrueFalse, Answer: "Verdadeiro", Points: 1}}
	for i := 0; i < 5; i++ {
		items = append(items, assessment.AssessmentItem{Prompt: fmt.Sprintf("Explique %d", i+1), Type: question.TypeOpen, Points: 2})
	}
	e := newEnv(t, items)
	hw := &handwritingRecorder{}
	e.svc.WithHandwriting(hw, nil)
	asm := e.setShuffle(t, true)
	sh := e.sheets(t)["Bruno Dias"]
	stu := e.students["Bruno Dias"]
	pages := answersheet.DiscursivePagesForStudent(asm, stu)
	if slices.Equal(pages[0], answersheet.DiscursivePages(asm)[0]) {
		t.Fatalf("D1 do Bruno igual à ordem original %v: escolha outro aluno no teste", pages[0])
	}
	if !slices.Equal(sh.DiscItems, slices.Concat(pages...)) {
		t.Fatalf("folha guardou %v, quer %v", sh.DiscItems, pages)
	}
	tok := answersheet.Token(key, sh.ID, sh.Nonce)
	page := omrtest.Render(answersheet.DiscTemplate(), answersheet.PageQRText(tok, 1), nil, 8)
	data := omrtest.JPEG(omrtest.Shoot(page, omrtest.Photo{Seed: 3, Fill: 0.85, Background: 70, Noise: 3, Long: 1800}))
	p := e.readOne(t, "d1.jpg", data)
	if p.DiscPage != 1 || p.Status == scan.StatusFailed {
		t.Fatalf("página D1 = %s %s %s", p.Status, p.Reason, p.LastError)
	}
	if !slices.Equal(hw.asked, pages[0]) {
		t.Fatalf("quadros transcritos = %v, quer a ordem do aluno %v", hw.asked, pages[0])
	}
	numbers := assessment.Numbers(asm.ItemOrder(stu))
	for k, a := range p.Answers {
		if a.ItemIndex != pages[0][k] || a.ShownNumber() != numbers[a.ItemIndex] {
			t.Fatalf("quadro %d: questão %d número %d, quer questão %d número %d", k+1, a.ItemIndex, a.ShownNumber(), pages[0][k], numbers[pages[0][k]])
		}
	}
	// Desligar depois de imprimir: a D1 antiga é recusada.
	e.setShuffle(t, false)
	if p := e.readOne(t, "d1-velha.jpg", data); p.Status != scan.StatusFailed || p.Reason != scan.ReasonLayoutChanged {
		t.Fatalf("D1 impressa antes de desligar: %s %s", p.Status, p.Reason)
	}
}
