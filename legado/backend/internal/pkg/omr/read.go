package omr

import (
	"bytes"
	"image"
	"image/jpeg"
	"math"
	"sort"
)

// Limites de decisão do preenchimento (0 = papel, 1 = tinta da marca de
// canto), calibrados com o gerador sintético (omrtest):
//   - bolha vazia com a letra cinza impressa: 0,00–0,08;
//   - X leve, rasura apagada e preenchimento parcial: 0,20–0,40;
//   - lápis fraco preenchido: ~0,55; caneta: 0,85–1,00.
//
// Entre os dois limites a questão vai para revisão: na dúvida, não marca.
const (
	BlankMax  = 0.18
	MarkedMin = 0.45
)

// BlurMin é o limite de nitidez: variância do laplaciano (passo de 0,4 mm)
// na região do QR da folha retificada, dividida pelo contraste (papel − tinta)
// ao quadrado e multiplicada por 1.000. Calibração sintética (omrtest, ruído
// 6, desfoque em caixa aplicado 2x): folha nítida 420–500; borrão de ~0,25 mm
// ~150–230; ~0,5 mm ~55–110; ~0,9 mm ~25–55; acima de ~1,2 mm o QR já não é
// lido. A leitura das bolhas segue correta em todos esses níveis: o limite
// marca a foto que merece conferência humana, não a que o leitor erra.
const BlurMin = 40.0

// NormalizedPxPerMM é a resolução da folha retificada (SC-17).
const NormalizedPxPerMM = 5.0

// Read alinha a folha pelas marcas de canto, decide a orientação pelo QR
// (qrCenter em pixels, de FindQR) e lê as bolhas do template.
func Read(im *Image, tpl Template, qrCenter Point) (*Result, error) {
	g := im.Gray
	mask := darkMask(g)
	labels, blobs := components(g, mask)
	cands := markerCandidates(g, labels, blobs)
	// Peças do QR não são marca: com marca de 4 mm, o quadradinho de um padrão
	// de busca (3,3 mm), colado à marca superior esquerda, passava por ela.
	if im.qr != nil {
		kept := cands[:0]
		for _, c := range cands {
			if dist(c.center(), im.qr.center) > im.qr.radius {
				kept = append(kept, c)
			}
		}
		cands = kept
	}
	quads := markerQuads(cands, tpl)
	if len(quads) == 0 {
		return nil, ErrNoMarkers
	}
	// Fica o quadrilátero (e a rotação) em que o QR cai mais perto de onde o
	// template diz, entre os maiores. Ficar com o primeiro que passasse no
	// limite aceitava uma mancha da mesa no lugar de uma marca quando o QR
	// fica longe dela (layout v2, QR à esquerda): a folha saía deslocada e a
	// bolha vizinha era lida com confiança.
	var (
		best    homography
		bestQ   quad
		found   bool
		bestErr = math.Inf(1)
	)
	imgArea := float64(g.Rect.Dx() * g.Rect.Dy())
	for qi, q := range quads {
		if qi >= 20 {
			break
		}
		// A folha tem de estar inteira na foto e ocupar boa parte dela: um
		// quadrilátero pequeno (quadradinhos do QR, traços do cabeçalho) não
		// é o das marcas, mesmo que o QR caia no lugar.
		if q.area < 0.08*imgArea {
			continue
		}
		short := math.Min(dist(q.pts[0], q.pts[1]), dist(q.pts[1], q.pts[2]))
		for s := 0; s < 4; s++ {
			var dst [4]Point
			var blobs [4]blob
			for i := 0; i < 4; i++ {
				dst[i], blobs[i] = q.pts[(i+s)%4], q.blobs[(i+s)%4]
			}
			h, err := solveHomography(tpl.Markers, dst)
			if err != nil {
				continue
			}
			// Cada marca precisa ter o tamanho que a homografia prevê para
			// ela naquele canto. O desvio também entra na escolha: com marca
			// de 4 mm, um traço do cabeçalho (2/3 do tamanho) no lugar de uma
			// marca longe do QR mudava o erro do QR em menos de 0,001.
			sizeOK, sizeErr := true, 0.0
			for i := 0; i < 4; i++ {
				want := tpl.MarkerSize * pxPerMM(h, tpl.Markers[i])
				r := math.Sqrt(float64(blobs[i].area)) / want
				if r < 0.55 || r > 1.8 {
					sizeOK = false
				}
				sizeErr = math.Max(sizeErr, math.Abs(math.Log(r)))
			}
			if !sizeOK {
				continue
			}
			qrErr := dist(h.apply(tpl.QRCenter), qrCenter) / short
			e := qrErr + 0.05*sizeErr
			if qrErr < 0.12 && e < bestErr {
				best, bestQ, bestErr, found = h, q, e, true
			}
		}
	}
	if !found {
		return nil, ErrNoMarkers
	}

	black := 0.0
	for _, b := range bestQ.blobs {
		black += b.meanGray() / 4
	}

	res := &Result{}
	order := []int{}
	byItem := map[int][]Bubble{}
	for _, b := range tpl.Bubbles {
		if _, ok := byItem[b.Item]; !ok {
			order = append(order, b.Item)
		}
		byItem[b.Item] = append(byItem[b.Item], b)
	}
	for _, item := range order {
		bubbles := byItem[item]
		sort.SliceStable(bubbles, func(i, j int) bool { return bubbles[i].Option < bubbles[j].Option })
		res.Items = append(res.Items, readItem(g, best, item, bubbles, black))
	}

	norm, sharp, contrast := normalize(g, best, tpl, black)
	if contrast > 0 {
		res.Sharpness = sharp
	}
	res.Blurry = res.Sharpness < BlurMin
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, norm, &jpeg.Options{Quality: 70}); err == nil {
		res.Normalized = buf.Bytes()
	}
	return res, nil
}

// pxPerMM estima a escala local da homografia em volta de p.
func pxPerMM(h homography, p Point) float64 {
	a := h.apply(p)
	return (dist(a, h.apply(Point{p.X + 1, p.Y})) + dist(a, h.apply(Point{p.X, p.Y + 1}))) / 2
}

func sampleBilinear(g *image.Gray, p Point) (float64, bool) {
	w, h := g.Rect.Dx(), g.Rect.Dy()
	if p.X < 0 || p.Y < 0 || p.X > float64(w-1) || p.Y > float64(h-1) {
		return 0, false
	}
	x0, y0 := int(p.X), int(p.Y)
	x1, y1 := x0+1, y0+1
	if x1 >= w {
		x1 = w - 1
	}
	if y1 >= h {
		y1 = h - 1
	}
	fx, fy := p.X-float64(x0), p.Y-float64(y0)
	v00 := float64(g.Pix[y0*g.Stride+x0])
	v10 := float64(g.Pix[y0*g.Stride+x1])
	v01 := float64(g.Pix[y1*g.Stride+x0])
	v11 := float64(g.Pix[y1*g.Stride+x1])
	return (v00*(1-fx)+v10*fx)*(1-fy) + (v01*(1-fx)+v11*fx)*fy, true
}

// measure devolve o preenchimento de uma bolha: escuro médio no miolo (65%
// do raio), entre o branco local (percentil 90 de um anel em volta) e o preto
// das marcas. ok = false se a bolha cai fora da imagem.
func measure(g *image.Gray, h homography, b Bubble, black float64) (float64, bool) {
	step := 0.5 / math.Max(1, pxPerMM(h, b.Center)) // ~2 amostras por pixel
	if step > 0.2 {
		step = 0.2
	}
	inner := b.R * 0.65
	var ring []float64
	for r := b.R * 1.3; r <= b.R*1.8; r += 0.3 {
		n := int(2 * math.Pi * r / 0.3)
		for i := 0; i < n; i++ {
			a := 2 * math.Pi * float64(i) / float64(n)
			v, ok := sampleBilinear(g, h.apply(Point{b.Center.X + r*math.Cos(a), b.Center.Y + r*math.Sin(a)}))
			if !ok {
				return 0, false
			}
			ring = append(ring, v)
		}
	}
	sort.Float64s(ring)
	white := ring[int(float64(len(ring)-1)*0.9)]
	span := white - black
	if span < 20 {
		span = 20
	}
	var sum float64
	n := 0
	for dy := -inner; dy <= inner; dy += step {
		for dx := -inner; dx <= inner; dx += step {
			if dx*dx+dy*dy > inner*inner {
				continue
			}
			v, ok := sampleBilinear(g, h.apply(Point{b.Center.X + dx, b.Center.Y + dy}))
			if !ok {
				return 0, false
			}
			d := (white - v) / span
			if d < 0 {
				d = 0
			}
			if d > 1 {
				d = 1
			}
			sum += d
			n++
		}
	}
	if n == 0 {
		return 0, false
	}
	return sum / float64(n), true
}

func readItem(g *image.Gray, h homography, item int, bubbles []Bubble, black float64) ItemResult {
	out := ItemResult{Item: item, Choice: -1, Fills: make([]float64, len(bubbles))}
	for i, b := range bubbles {
		f, ok := measure(g, h, b, black)
		if !ok {
			out.State = StateUnreadable
			out.Fills = make([]float64, len(bubbles))
			return out
		}
		out.Fills[i] = math.Round(f*1000) / 1000
	}
	out.State, out.Choice, out.Confidence = Classify(out.Fills)
	return out
}

// Classify decide o estado de uma questão pelos preenchimentos medidos.
func Classify(fills []float64) (State, int, float64) {
	marked, mid := 0, 0
	choice := -1
	maxEmpty := 0.0
	minMarked := 1.0
	for i, f := range fills {
		switch {
		case f >= MarkedMin:
			marked++
			choice = i
			minMarked = math.Min(minMarked, f)
		case f <= BlankMax:
			maxEmpty = math.Max(maxEmpty, f)
		default:
			mid++
		}
	}
	conf := func(margin float64) float64 {
		c := 0.5 + margin/0.4
		if c > 1 {
			c = 1
		}
		if c < 0 {
			c = 0
		}
		return math.Round(c*100) / 100
	}
	switch {
	case marked >= 2:
		return StateMultiple, -1, conf(minMarked - MarkedMin)
	case mid > 0:
		return StateAmbiguous, -1, 0
	case marked == 1:
		return StateRecognized, choice, conf(math.Min(minMarked-MarkedMin, BlankMax-maxEmpty))
	default:
		return StateBlank, -1, conf(BlankMax - maxEmpty)
	}
}

// normalize retifica a folha a NormalizedPxPerMM e mede a nitidez na região
// do QR (conteúdo fixo, com muitas bordas, igual em toda folha).
func normalize(g *image.Gray, h homography, tpl Template, black float64) (*image.Gray, float64, float64) {
	W := int(tpl.Width * NormalizedPxPerMM)
	H := int(tpl.Height * NormalizedPxPerMM)
	out := image.NewGray(image.Rect(0, 0, W, H))
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			v, ok := sampleBilinear(g, h.apply(Point{(float64(x) + 0.5) / NormalizedPxPerMM, (float64(y) + 0.5) / NormalizedPxPerMM}))
			if !ok {
				v = 255
			}
			out.Pix[y*out.Stride+x] = uint8(v + 0.5)
		}
	}
	half := tpl.QRSize / 2
	x0 := int((tpl.QRCenter.X - half) * NormalizedPxPerMM)
	x1 := int((tpl.QRCenter.X + half) * NormalizedPxPerMM)
	y0 := int((tpl.QRCenter.Y - half) * NormalizedPxPerMM)
	y1 := int((tpl.QRCenter.Y + half) * NormalizedPxPerMM)
	const k = 2 // passo do laplaciano: 0,4 mm, acima do ruído de pixel
	if x0 < k {
		x0 = k
	}
	if y0 < k {
		y0 = k
	}
	if x1 > W-k {
		x1 = W - k
	}
	if y1 > H-k {
		y1 = H - k
	}
	var vals []float64
	var hi []float64
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			c := float64(out.Pix[y*out.Stride+x])
			hi = append(hi, c)
			l := float64(out.Pix[(y-k)*out.Stride+x]) + float64(out.Pix[(y+k)*out.Stride+x]) +
				float64(out.Pix[y*out.Stride+x-k]) + float64(out.Pix[y*out.Stride+x+k]) - 4*c
			vals = append(vals, l)
		}
	}
	if len(vals) == 0 {
		return out, 0, 0
	}
	sort.Float64s(hi)
	white := hi[int(float64(len(hi)-1)*0.95)]
	contrast := white - black
	if contrast < 20 {
		contrast = 20
	}
	var mean, sq float64
	for _, v := range vals {
		mean += v
	}
	mean /= float64(len(vals))
	for _, v := range vals {
		sq += (v - mean) * (v - mean)
	}
	variance := sq / float64(len(vals))
	return out, math.Round(variance/(contrast*contrast)*1000*10) / 10, contrast
}
