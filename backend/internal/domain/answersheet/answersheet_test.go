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
		t.Fatal("a folha deve ser a v2, com 90 questões")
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
	for _, name := range []string{"v1", "v9", ""} {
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
