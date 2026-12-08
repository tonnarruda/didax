package answersheet_test

import (
	"math/rand"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/answersheet"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/pkg/omr"
	"github.com/tonnarruda/didax/backend/internal/pkg/omr/omrtest"
)

// Leitura da v2 (bolhas de 4,4 mm, linhas de 6,6 mm) nas mesmas condições do
// teste de taxa do OMR: perspectiva, inclinação, rotação, mesa clara ou escura,
// ruído e luz desigual. Nenhuma questão pode sair lida com a alternativa
// errada, e nenhuma marca clara (caneta, lápis ou em branco) pode se perder.
func TestV2ReadRate(t *testing.T) {
	const n = 90
	var items []answersheet.Item
	for i := 0; i < n; i++ {
		items = append(items, answersheet.Item{ItemIndex: i, Type: question.TypeMCQ, Choices: 5})
	}
	tpl := answersheet.V2.Template(items)
	r := rand.New(rand.NewSource(7))
	sheets := 20
	if testing.Short() {
		sheets = 5
	}
	var total, wrong, ambiguous, missed int
	for s := 0; s < sheets; s++ {
		marks := map[omrtest.Key]omrtest.Mark{}
		kind, answer := map[int]omrtest.Mark{}, map[int]int{}
		for i := 0; i < n; i++ {
			answer[i] = r.Intn(5)
			switch x := r.Float64(); {
			case x < 0.70:
				kind[i] = omrtest.Full
			case x < 0.80:
				kind[i] = omrtest.None
			case x < 0.88:
				kind[i] = omrtest.Pencil
			case x < 0.92:
				kind[i] = omrtest.X
			case x < 0.96:
				kind[i] = omrtest.Erased
			default:
				kind[i] = omrtest.Partial
			}
			if kind[i] != omrtest.None {
				marks[omrtest.Key{Item: i, Option: answer[i]}] = kind[i]
			}
		}
		page := omrtest.Render(tpl, "DX1.AAAAAAAAAAAAAAAAAAAAAA", marks, 8)
		ph := omrtest.Photo{
			Seed: int64(s), Background: uint8(20 + r.Intn(180)), Noise: 3 + r.Float64()*6,
			Perspective: r.Float64() * 0.06, Tilt: r.Float64()*10 - 5, Rotate: []int{0, 0, 90, 180, 270}[r.Intn(5)],
			Gradient: r.Float64() * 0.3, Fill: 0.65 + r.Float64()*0.3,
		}
		photo := omrtest.Shoot(page, ph)
		before := wrong
		im := omr.FromImage(photo)
		_, center, err := im.FindQR()
		if err != nil {
			t.Fatalf("folha %d: QR: %v", s, err)
		}
		res, err := omr.Read(im, tpl, center)
		if err != nil {
			t.Fatalf("folha %d: %v", s, err)
		}
		for _, it := range res.Items {
			total++
			k := kind[it.Item]
			clear := k == omrtest.Full || k == omrtest.Pencil || k == omrtest.None
			switch {
			case it.State == omr.StateRecognized && (k == omrtest.None || it.Choice != answer[it.Item]):
				wrong++
				t.Errorf("folha %d, questão %d: lida %d, marcada %d (%v)", s, it.Item+1, it.Choice, answer[it.Item], k)
			case it.State == omr.StateAmbiguous:
				ambiguous++
				if clear {
					missed++
				}
			case clear && k != omrtest.None && it.State != omr.StateRecognized:
				missed++
			case k == omrtest.None && it.State != omr.StateBlank:
				missed++
			}
		}
		if wrong > before {
			t.Logf("folha %d com erro: foto %+v", s, ph)
		}
	}
	t.Logf("v2: %d questões, %d erradas, %d para revisão, %d marcas claras perdidas", total, wrong, ambiguous, missed)
	if wrong > 0 || missed > 0 {
		t.Fatalf("v2 leu errado %d e perdeu %d marcas claras", wrong, missed)
	}
}
