package omr_test

import (
	"errors"
	"image"
	"math/rand"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/pkg/omr"
	"github.com/tonnarruda/didax/backend/internal/pkg/omr/omrtest"
)

const qrText = "DX1.q8Zr3YtWb1x7ePz0mN4kLg"

// sheet gera a foto em JPEG e passa por Decode, como no envio real.
func shoot(t *testing.T, tpl omr.Template, marks map[omrtest.Key]omrtest.Mark, qr string, p omrtest.Photo) *omr.Image {
	t.Helper()
	page := omrtest.Render(tpl, qr, marks, 8)
	photo := omrtest.Shoot(page, p)
	im, err := omr.Decode(omrtest.JPEG(photo))
	if err != nil {
		t.Fatal(err)
	}
	return im
}

func readSheet(t *testing.T, im *omr.Image, tpl omr.Template) *omr.Result {
	t.Helper()
	text, c, err := im.FindQR()
	if err != nil {
		t.Fatalf("FindQR: %v", err)
	}
	if text != qrText {
		t.Fatalf("QR = %q", text)
	}
	res, err := omr.Read(im, tpl, c)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	return res
}

func baseMarks() map[omrtest.Key]omrtest.Mark {
	return map[omrtest.Key]omrtest.Mark{
		{Item: 0, Option: 0}: omrtest.Full,
		{Item: 1, Option: 3}: omrtest.Full,
		{Item: 2, Option: 1}: omrtest.Pencil,
		// 3 em branco
		{Item: 4, Option: 2}: omrtest.X,
		{Item: 5, Option: 0}: omrtest.Full, {Item: 5, Option: 4}: omrtest.Full,
		{Item: 6, Option: 1}: omrtest.Erased, {Item: 6, Option: 3}: omrtest.Full,
		{Item: 7, Option: 2}:  omrtest.Partial,
		{Item: 30, Option: 4}: omrtest.Full,
		{Item: 59, Option: 1}: omrtest.Full,
	}
}

type want struct {
	state  omr.State
	choice int
}

func baseWant() map[int]want {
	return map[int]want{
		0: {omr.StateRecognized, 0}, 1: {omr.StateRecognized, 3}, 2: {omr.StateRecognized, 1},
		3: {omr.StateBlank, -1}, 4: {omr.StateAmbiguous, -1}, 5: {omr.StateMultiple, -1},
		6: {omr.StateAmbiguous, -1}, 7: {omr.StateAmbiguous, -1},
		30: {omr.StateRecognized, 4}, 59: {omr.StateRecognized, 1}, 58: {omr.StateBlank, -1},
	}
}

func checkWant(t *testing.T, res *omr.Result, w map[int]want) {
	t.Helper()
	for _, it := range res.Items {
		exp, ok := w[it.Item]
		if !ok {
			exp = want{omr.StateBlank, -1}
		}
		if it.State != exp.state || it.Choice != exp.choice {
			t.Errorf("questão %d: %s/%d, quer %s/%d (fills %v)", it.Item, it.State, it.Choice, exp.state, exp.choice, it.Fills)
		}
	}
}

func TestScenarios(t *testing.T) {
	tpl := omrtest.LayoutV1(60, 5)
	cases := map[string]omrtest.Photo{
		"reta":           {Seed: 1, Background: 60, Noise: 4},
		"inclinada":      {Seed: 2, Background: 40, Noise: 6, Perspective: 0.06, Tilt: 6, Gradient: 0.25},
		"de cabeça":      {Seed: 3, Background: 80, Noise: 5, Perspective: 0.04, Rotate: 180},
		"deitada":        {Seed: 4, Background: 30, Noise: 5, Perspective: 0.04, Rotate: 90, Tilt: -4},
		"deitada 270":    {Seed: 5, Background: 100, Noise: 5, Perspective: 0.05, Rotate: 270},
		"pequena e suja": {Seed: 6, Background: 50, Noise: 9, Perspective: 0.05, Fill: 0.65, Gradient: 0.35},
		"desfoque leve":  {Seed: 7, Background: 60, Noise: 4, Blur: 1},
		"mesa clara":     {Seed: 8, Background: 200, Noise: 5, Perspective: 0.03},
	}
	for name, p := range cases {
		t.Run(name, func(t *testing.T) {
			im := shoot(t, tpl, baseMarks(), qrText, p)
			res := readSheet(t, im, tpl)
			checkWant(t, res, baseWant())
			if res.Blurry {
				t.Errorf("não deveria estar borrada (nitidez %.1f)", res.Sharpness)
			}
			if len(res.Normalized) == 0 {
				t.Error("sem imagem normalizada")
			}
			t.Logf("nitidez %.1f", res.Sharpness)
		})
	}
}

func TestNormalizedSize(t *testing.T) {
	tpl := omrtest.LayoutV1(10, 4)
	im := shoot(t, tpl, nil, qrText, omrtest.Photo{Seed: 1, Background: 60})
	res := readSheet(t, im, tpl)
	n, err := omr.Decode(res.Normalized)
	if err != nil {
		t.Fatal(err)
	}
	if w, h := n.Bounds(); w != 1050 || h != 1485 {
		t.Fatalf("normalizada %dx%d", w, h)
	}
	if len(res.Normalized) > 400_000 {
		t.Fatalf("normalizada grande demais: %d bytes", len(res.Normalized))
	}
}

func TestStrongBlurIsFlagged(t *testing.T) {
	tpl := omrtest.LayoutV1(20, 5)
	im := shoot(t, tpl, baseMarks(), qrText, omrtest.Photo{Seed: 9, Background: 60, Noise: 4, Blur: 4})
	text, c, err := im.FindQR()
	if err != nil {
		// QR ilegível por desfoque também barra a página: aceitável.
		t.Skipf("QR não lido com desfoque forte: %v", err)
	}
	_ = text
	res, err := omr.Read(im, tpl, c)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Blurry {
		t.Fatalf("desfoque forte deveria ser Blurry (nitidez %.1f)", res.Sharpness)
	}
}

func TestNoMarkers(t *testing.T) {
	tpl := omrtest.LayoutV1(10, 4)
	// Folha sem as marcas de canto: template de render com marcas fora da página.
	noMarks := tpl
	noMarks.Markers = [4]omr.Point{{X: -50, Y: -50}, {X: -50, Y: -50}, {X: -50, Y: -50}, {X: -50, Y: -50}}
	page := omrtest.Render(noMarks, qrText, nil, 8)
	im, err := omr.Decode(omrtest.JPEG(omrtest.Shoot(page, omrtest.Photo{Seed: 1, Background: 60})))
	if err != nil {
		t.Fatal(err)
	}
	_, c, err := im.FindQR()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := omr.Read(im, tpl, c); !errors.Is(err, omr.ErrNoMarkers) {
		t.Fatalf("err = %v, quer ErrNoMarkers", err)
	}
}

func TestNoQR(t *testing.T) {
	tpl := omrtest.LayoutV1(10, 4)
	im := shoot(t, tpl, nil, "", omrtest.Photo{Seed: 1, Background: 60})
	if _, _, err := im.FindQR(); !errors.Is(err, omr.ErrNoQR) {
		t.Fatalf("err = %v, quer ErrNoQR", err)
	}
}

func TestDecodeRejectsHEICAndGarbage(t *testing.T) {
	heic := append([]byte{0, 0, 0, 0x18}, []byte("ftypheic\x00\x00\x00\x00")...)
	for _, data := range [][]byte{heic, []byte("not an image"), {0xFF, 0xD8, 0xFF, 0x00}} {
		if _, err := omr.Decode(data); !errors.Is(err, omr.ErrUnsupportedImage) {
			t.Fatalf("err = %v", err)
		}
	}
}

func TestDecodeDownscales(t *testing.T) {
	big := image.NewGray(image.Rect(0, 0, 4000, 3000))
	im, err := omr.Decode(omrtest.JPEG(big))
	if err != nil {
		t.Fatal(err)
	}
	if w, h := im.Bounds(); w != 2000 || h != 1500 {
		t.Fatalf("%dx%d", w, h)
	}
}

func TestClassify(t *testing.T) {
	cases := []struct {
		fills  []float64
		state  omr.State
		choice int
	}{
		{[]float64{0.9, 0.02, 0.05}, omr.StateRecognized, 0},
		{[]float64{0.02, 0.03}, omr.StateBlank, -1},
		{[]float64{0.9, 0.8, 0}, omr.StateMultiple, -1},
		{[]float64{0.9, 0.3, 0}, omr.StateAmbiguous, -1},
		{[]float64{0.3, 0.05}, omr.StateAmbiguous, -1},
	}
	for _, c := range cases {
		s, ch, _ := omr.Classify(c.fills)
		if s != c.state || ch != c.choice {
			t.Errorf("%v: %s/%d", c.fills, s, ch)
		}
	}
}

// TestRate: folhas aleatórias de 60 questões. Nenhuma leitura pode sair
// "recognized" com a alternativa errada, e as marcas claras (caneta e em
// branco) têm de ser todas lidas.
func TestRate(t *testing.T) {
	tpl := omrtest.LayoutV1(60, 5)
	r := rand.New(rand.NewSource(42))
	sheets := 20
	if testing.Short() {
		sheets = 6
	}
	var total, wrong, ambiguous, missedClear int
	var readTime time.Duration
	for s := 0; s < sheets; s++ {
		marks := map[omrtest.Key]omrtest.Mark{}
		kind := map[int]omrtest.Mark{}
		answer := map[int]int{}
		for i := 0; i < 60; i++ {
			opt := r.Intn(5)
			answer[i] = opt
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
				marks[omrtest.Key{Item: i, Option: opt}] = kind[i]
			}
		}
		p := omrtest.Photo{
			Seed: int64(s), Background: uint8(20 + r.Intn(180)), Noise: 3 + r.Float64()*6,
			Perspective: r.Float64() * 0.06, Tilt: r.Float64()*10 - 5, Rotate: []int{0, 0, 90, 180, 270}[r.Intn(5)],
			Gradient: r.Float64() * 0.3, Fill: 0.65 + r.Float64()*0.3,
		}
		im := shoot(t, tpl, marks, qrText, p)
		start := time.Now()
		res := readSheet(t, im, tpl)
		readTime += time.Since(start)
		for _, it := range res.Items {
			total++
			k := kind[it.Item]
			if it.State == omr.StateRecognized && (k == omrtest.None || it.Choice != answer[it.Item]) {
				wrong++
				t.Errorf("folha %d questão %d: leu %d (%v), marcado %d tipo %d", s, it.Item, it.Choice, it.Fills, answer[it.Item], k)
			}
			if it.State == omr.StateAmbiguous {
				ambiguous++
			}
			if (k == omrtest.Full || k == omrtest.Pencil) && (it.State != omr.StateRecognized || it.Choice != answer[it.Item]) {
				missedClear++
				t.Errorf("folha %d questão %d: marca clara (tipo %d) lida como %s (%v)", s, it.Item, k, it.State, it.Fills)
			}
			if k == omrtest.None && it.State != omr.StateBlank {
				missedClear++
				t.Errorf("folha %d questão %d: em branco lida como %s (%v)", s, it.Item, it.State, it.Fills)
			}
		}
	}
	t.Logf("%d folhas, %d questões: %d erradas, %d em revisão (ambiguous), %d marcas claras perdidas; Read médio %v",
		sheets, total, wrong, ambiguous, missedClear, readTime/time.Duration(sheets))
}
