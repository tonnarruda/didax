package answersheet_test

import (
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/answersheet"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

func TestPageQR(t *testing.T) {
	tok := answersheet.Token([]byte("k"), "sht_1", "n")
	if got, page, ok := answersheet.ParsePageQR(answersheet.QRText(tok)); !ok || page != 0 || got != tok {
		t.Fatalf("folha: %q %d %v", got, page, ok)
	}
	if got, page, ok := answersheet.ParsePageQR(answersheet.PageQRText(tok, 2)); !ok || page != 2 || got != tok {
		t.Fatalf("discursivas: %q %d %v", got, page, ok)
	}
	for _, bad := range []string{"DX1." + tok + ".D0", "DX1." + tok + ".Dx", "DX2." + tok + ".D1", "lixo"} {
		if _, _, ok := answersheet.ParsePageQR(bad); ok {
			t.Fatalf("%q aceito", bad)
		}
	}
}

// Três discursivas por página, na ordem da prova; os quadros cabem entre o
// cabeçalho e as marcas de baixo, sem encostar um no outro.
func TestDiscursivePagesAndBoxes(t *testing.T) {
	asm := &assessment.Assessment{}
	for i := 0; i < 7; i++ {
		typ := question.TypeOpen
		if i == 1 {
			typ = question.TypeMCQ
		}
		asm.Items = append(asm.Items, assessment.AssessmentItem{Type: typ})
	}
	pages := answersheet.DiscursivePages(asm)
	if len(pages) != 2 || len(pages[0]) != 3 || pages[0][1] != 2 || len(pages[1]) != 3 {
		t.Fatalf("páginas = %v", pages)
	}
	boxes := answersheet.DiscBoxes(pages[0])
	for i, b := range boxes {
		if b.Y < 60 || b.Y+b.H > 275 || b.X < 16 || b.X+b.W > 194 {
			t.Fatalf("quadro %d fora da página: %+v", i, b)
		}
		if i > 0 && boxes[i-1].Y+boxes[i-1].H >= b.Y {
			t.Fatalf("quadros %d e %d se tocam", i-1, i)
		}
	}
	if answersheet.DiscursivePages(&assessment.Assessment{Items: []assessment.AssessmentItem{{Type: question.TypeMCQ}}}) != nil {
		t.Fatal("prova só objetiva não tem página de discursivas")
	}
}
