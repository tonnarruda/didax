package answersheet_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/answersheet"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

// SC-03: token imprevisível sem a chave, estável para reimprimir, sem dado pessoal.
func TestTokenAndQR(t *testing.T) {
	k1, k2 := bytes.Repeat([]byte{1}, 32), bytes.Repeat([]byte{2}, 32)
	a := answersheet.Token(k1, "sht_1", "n1")
	if a != answersheet.Token(k1, "sht_1", "n1") {
		t.Fatal("token deve ser reprodutível")
	}
	for _, other := range []string{answersheet.Token(k2, "sht_1", "n1"), answersheet.Token(k1, "sht_2", "n1"), answersheet.Token(k1, "sht_1", "n2")} {
		if other == a {
			t.Fatal("chave, folha ou nonce diferentes devem mudar o token")
		}
	}
	qr := answersheet.QRText(a)
	if !strings.HasPrefix(qr, "DX1.") || len(qr) != 4+22 || strings.Contains(qr, "sht_1") {
		t.Fatalf("QR = %q", qr)
	}
	if got, ok := answersheet.ParseQR(" " + qr + "\n"); !ok || got != a {
		t.Fatalf("ParseQR = %q %v", got, ok)
	}
	for _, bad := range []string{"", "DX2." + a, "DX1.curto", "https://didax.com.br", "DX1." + a + "x"} {
		if _, ok := answersheet.ParseQR(bad); ok {
			t.Fatalf("ParseQR aceitou %q", bad)
		}
	}
	if answersheet.HashToken(a) == a || len(answersheet.HashToken(a)) != 64 {
		t.Fatal("hash do token")
	}
}

// SC-04: só objetivas, na ordem; limites de alternativas e de questões.
func TestItemsFor(t *testing.T) {
	asm := &assessment.Assessment{Items: []assessment.AssessmentItem{
		{Type: question.TypeOpen},
		{Type: question.TypeMCQ, Choices: []string{"a", "b", "c"}},
		{Type: question.TypeTrueFalse},
	}}
	items, err := answersheet.ItemsFor(asm)
	if err != nil {
		t.Fatal(err)
	}
	want := []answersheet.Item{{ItemIndex: 1, Type: question.TypeMCQ, Choices: 3}, {ItemIndex: 2, Type: question.TypeTrueFalse, Choices: 2}}
	if !answersheet.SameItems(items, want) {
		t.Fatalf("itens = %+v", items)
	}
	if got := answersheet.OpenItems(asm); len(got) != 1 || got[0] != 1 {
		t.Fatalf("discursivas = %v", got)
	}
	asm.Items[1].Choices = []string{"a", "b", "c", "d", "e", "f"}
	if _, err := answersheet.ItemsFor(asm); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("6 alternativas: %v", err)
	}
	if _, err := answersheet.ItemsFor(&assessment.Assessment{Items: []assessment.AssessmentItem{{Type: question.TypeOpen}}}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("só discursiva: %v", err)
	}
	many := &assessment.Assessment{}
	for i := 0; i < answersheet.MaxItems+1; i++ {
		many.Items = append(many.Items, assessment.AssessmentItem{Type: question.TypeTrueFalse})
	}
	if _, err := answersheet.ItemsFor(many); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("76 questões: %v", err)
	}
}

// SC-04: a grade cabe na página e não encosta no QR, no cabeçalho nem nas
// marcas; só a v2 existe.
func TestLayoutFitsPage(t *testing.T) {
	l := answersheet.V2
	if answersheet.DefaultLayout != answersheet.LayoutV2 || answersheet.MaxItems != l.MaxItems() || l.MaxItems() != 90 {
		t.Fatal("a folha sem linha de nota deve ser a v2, com 90 questões")
	}
	var items []answersheet.Item
	for i := 0; i < l.MaxItems(); i++ {
		items = append(items, answersheet.Item{ItemIndex: i, Type: question.TypeMCQ, Choices: answersheet.MaxChoices})
	}
	tpl := l.Template(items)
	if len(tpl.Bubbles) != l.MaxItems()*answersheet.MaxChoices {
		t.Fatalf("bolhas = %d", len(tpl.Bubbles))
	}
	for _, b := range tpl.Bubbles {
		if b.Center.Y-b.R < l.GridTop+7.5 || b.Center.Y+b.R > 279 || b.Center.X+b.R > 192 || b.Center.X-b.R < 18 {
			t.Fatalf("bolha fora da área útil: %+v", b)
		}
	}
	if l.GridTop < l.QRY+l.QRSize+4 || l.GridBottom() > 266 {
		t.Fatalf("moldura encosta no QR ou no rodapé: %.1f–%.1f", l.GridTop, l.GridBottom())
	}
	if l.RowH < 2*l.BubbleR+1.5 || l.BubbleStep < 2*l.BubbleR+1.5 {
		t.Fatal("bolhas próximas demais")
	}
	for _, name := range []string{"v1", "v4", ""} {
		if _, ok := answersheet.LayoutByName(name); ok {
			t.Fatalf("versão %q aceita", name)
		}
	}
}

// A coluna 1 enche até 30 questões, depois a 2 e a 3: só as usadas aparecem.
func TestColumnsFillInOrder(t *testing.T) {
	l := answersheet.V2
	for _, c := range []struct{ n, col, row int }{{0, 0, 0}, {29, 0, 29}, {30, 1, 0}, {33, 1, 3}, {60, 2, 0}, {89, 2, 29}} {
		if s := l.SlotFor(c.n); s.Col != c.col || s.Row != c.row {
			t.Fatalf("questão %d: coluna %d linha %d, quer %d/%d", c.n+1, s.Col, s.Row, c.col, c.row)
		}
	}
}

// RN-P2-01 a P2-04: discursiva com nota até 10 e múltipla de 0,5 ganha linha
// de nota depois das objetivas, até 10 linhas; as demais ficam no rodapé.
func TestGradeRows(t *testing.T) {
	asm := &assessment.Assessment{Items: []assessment.AssessmentItem{
		{Type: question.TypeMCQ, Choices: []string{"a", "b"}},
		{Type: question.TypeOpen, Points: 2.5},
		{Type: question.TypeOpen, Points: 1.25},
		{Type: question.TypeOpen, Points: 12},
		{Type: question.TypeOpen, Points: 10},
	}}
	items, err := answersheet.ItemsFor(asm)
	if err != nil {
		t.Fatal(err)
	}
	want := []answersheet.Item{
		{ItemIndex: 0, Type: question.TypeMCQ, Choices: 2},
		{ItemIndex: 1, Type: question.TypeOpen, Choices: 3, Points: 2.5},
		{ItemIndex: 4, Type: question.TypeOpen, Choices: 11, Points: 10},
	}
	if !answersheet.SameItems(items, want) {
		t.Fatalf("itens = %+v", items)
	}
	if answersheet.LayoutFor(items).Name != answersheet.LayoutV3 {
		t.Fatal("folha com linha de nota deve ser v3")
	}
	if got := answersheet.FooterOpenItems(asm, items); len(got) != 2 || got[0] != 3 || got[1] != 4 {
		t.Fatalf("rodapé = %v", got)
	}
	for _, c := range []struct {
		p  float64
		ok bool
	}{{0.5, true}, {1, true}, {9.5, true}, {10, true}, {0, false}, {-1, false}, {1.25, false}, {10.5, false}} {
		if answersheet.GradeRowEligible(c.p) != c.ok {
			t.Fatalf("elegível(%v) != %v", c.p, c.ok)
		}
	}
	// Só discursiva elegível: a folha sai só com a Área do professor.
	only := &assessment.Assessment{Items: []assessment.AssessmentItem{{Type: question.TypeOpen, Points: 4}}}
	if items, err := answersheet.ItemsFor(only); err != nil || len(answersheet.GradeRows(items)) != 1 {
		t.Fatalf("só discursiva: %+v %v", items, err)
	}
	// Mais de 10 discursivas: só as 10 primeiras ganham linha.
	many := &assessment.Assessment{}
	for i := 0; i < 12; i++ {
		many.Items = append(many.Items, assessment.AssessmentItem{Type: question.TypeOpen, Points: 2})
	}
	items, _ = answersheet.ItemsFor(many)
	if rows := answersheet.GradeRows(items); len(rows) != answersheet.MaxGradeRows || rows[9].ItemIndex != 9 {
		t.Fatalf("linhas = %+v", rows)
	}
	if got := answersheet.FooterOpenItems(many, items); len(got) != 2 || got[0] != 11 {
		t.Fatalf("rodapé = %v", got)
	}
	// Objetivas acima do que cabe na v3: a folha fica v2, sem Área do professor.
	long := &assessment.Assessment{Items: []assessment.AssessmentItem{{Type: question.TypeOpen, Points: 2}}}
	for i := 0; i < answersheet.V3.MaxItems()+1; i++ {
		long.Items = append(long.Items, assessment.AssessmentItem{Type: question.TypeTrueFalse})
	}
	items, _ = answersheet.ItemsFor(long)
	if len(answersheet.GradeRows(items)) != 0 || answersheet.LayoutFor(items).Name != answersheet.LayoutV2 {
		t.Fatal("prova longa deve cair na v2")
	}
	// A nota máxima muda a folha (SC-05).
	asm.Items[1].Points = 2
	changed, _ := answersheet.ItemsFor(asm)
	if answersheet.SameItems(changed, items) || answersheet.SameItems(changed, want) {
		t.Fatal("mudar a nota máxima deve mudar a folha")
	}
	if exp, _ := answersheet.ExpectedItems(asm, answersheet.LayoutV2); len(exp) != 1 {
		t.Fatalf("v2 espera só as objetivas: %+v", exp)
	}
}

// A Área do professor da v3 cabe na página, abaixo das colunas e acima do
// rodapé, sem encostar nas margens; as bolhas não se tocam.
func TestLayoutV3Fits(t *testing.T) {
	l := answersheet.V3
	g := l.Grade
	if g == nil || l.MaxItems() != 66 {
		t.Fatal("v3 com 66 objetivas e Área do professor")
	}
	if g.Top < l.GridBottom()+4 || g.Bottom() > 266 {
		t.Fatalf("Área do professor %.1f–%.1f, colunas até %.1f", g.Top, g.Bottom(), l.GridBottom())
	}
	var items []answersheet.Item
	for i := 0; i < answersheet.MaxGradeRows; i++ {
		items = append(items, answersheet.Item{ItemIndex: i, Type: question.TypeOpen, Choices: 11, Points: 10})
	}
	tpl := l.Template(items)
	if len(tpl.Bubbles) != answersheet.MaxGradeRows*12 {
		t.Fatalf("bolhas = %d", len(tpl.Bubbles))
	}
	for _, b := range tpl.Bubbles {
		if b.Center.Y-b.R < g.Top+7.5 || b.Center.Y+b.R > g.Bottom() || b.Center.X+b.R > 192 || b.Center.X-b.R < 18 {
			t.Fatalf("bolha fora da Área do professor: %+v", b)
		}
	}
	if g.BubbleStep < 2*l.BubbleR+1.5 || g.RowH < 2*l.BubbleR+1.5 {
		t.Fatal("bolhas próximas demais")
	}
	if _, ok := answersheet.LayoutByName(answersheet.LayoutV3); !ok {
		t.Fatal("v3 desconhecida")
	}
}
