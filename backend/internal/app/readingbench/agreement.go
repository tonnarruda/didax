package readingbench

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

// Concordância entre dois avaliadores (V02 e V03). Se duas pessoas não
// concordam, não há referência para cobrar da máquina.

// Agreement compara dois avaliadores.
type Agreement struct {
	A, B       string
	Recordings int // avaliadas pelos dois
	Situation  int // discordam se dá para avaliar
	Words      int
	WordAgree  *float64 // mesma marca: certa, trocada ou omitida
	WordKappa  *float64 // idem, descontado o acaso
	WCPMDiff   *float64 // diferença média, em palavras por minuto
	Prosody    []DimensionAgreement
}

// DimensionAgreement é a concordância numa dimensão da rubrica.
type DimensionAgreement struct {
	Name     string
	N        int
	Exact    *float64
	Adjacent *float64 // iguais ou vizinhas
	Kappa    *float64 // ponderado quadrático
}

// Compare mede a concordância.
func (d *Dataset) Compare(nameA, nameB string, a, b map[string]*Reading) Agreement {
	out := Agreement{A: nameA, B: nameB}
	var catsA, catsB []int
	notesA, notesB := make([][]int, len(Dimensions)), make([][]int, len(Dimensions))
	index := map[literacy.AlignOp]int{literacy.OpCorrect: 0, literacy.OpSubstitution: 1, literacy.OpOmission: 2}
	var diff float64
	both := 0
	for _, rec := range d.Recordings {
		x, y := a[rec.ID], b[rec.ID]
		if x == nil || y == nil {
			continue
		}
		out.Recordings++
		if x.Unusable != y.Unusable {
			out.Situation++
		}
		if x.Unusable || y.Unusable {
			continue
		}
		both++
		diff += math.Abs(x.WCPM(rec.Timed) - y.WCPM(rec.Timed))
		ox, oy := x.ops(), y.ops()
		for i := range max(reach(ox), reach(oy)) {
			catsA, catsB = append(catsA, index[ox[i]]), append(catsB, index[oy[i]])
		}
		if len(x.Prosody) > 0 && len(y.Prosody) > 0 {
			for i := range Dimensions {
				notesA[i], notesB[i] = append(notesA[i], int(x.Prosody[i])-1), append(notesB[i], int(y.Prosody[i])-1)
			}
		}
	}
	out.Words = len(catsA)
	out.WordAgree = within(catsA, catsB, 0)
	out.WordKappa = kappa(catsA, catsB, 3, false)
	out.WCPMDiff = ratio(diff, float64(both))
	for i, name := range Dimensions {
		out.Prosody = append(out.Prosody, DimensionAgreement{Name: name, N: len(notesA[i]), Exact: within(notesA[i], notesB[i], 0),
			Adjacent: within(notesA[i], notesB[i], 1), Kappa: kappa(notesA[i], notesB[i], 4, true)})
	}
	return out
}

func within(a, b []int, limit int) *float64 {
	n := 0
	for i := range a {
		if a[i]-b[i] <= limit && b[i]-a[i] <= limit {
			n++
		}
	}
	return ratio(float64(n), float64(len(a)))
}

// kappa de Cohen. nil quando não dá para calcular: sem dados, ou os dois
// usaram sempre a mesma categoria.
func kappa(a, b []int, categories int, quadratic bool) *float64 {
	if len(a) == 0 {
		return nil
	}
	n := float64(len(a))
	joint := make([][]float64, categories)
	pa, pb := make([]float64, categories), make([]float64, categories)
	for i := range joint {
		joint[i] = make([]float64, categories)
	}
	for i := range a {
		joint[a[i]][b[i]] += 1 / n
		pa[a[i]] += 1 / n
		pb[b[i]] += 1 / n
	}
	var observed, expected float64
	for i := range categories {
		for j := range categories {
			w := 1.0
			if i == j {
				w = 0
			} else if quadratic {
				w = float64((i - j) * (i - j))
			}
			observed += w * joint[i][j]
			expected += w * pa[i] * pb[j]
		}
	}
	if expected < 1e-12 {
		return nil
	}
	k := 1 - observed/expected
	return &k
}

// Consensus cria as planilhas finais: preenche o que os dois marcaram igual e
// deixa em branco, com as duas versões ao lado, o que eles precisam decidir
// juntos. Nunca sobrescreve.
func (d *Dataset) Consensus(nameA, nameB string, a, b map[string]*Reading) (created, open int, err error) {
	index := [][]string{append(append([]string{}, readingHeader...), "divergencia")}
	for _, rec := range d.Recordings {
		x, y := a[rec.ID], b[rec.ID]
		if x == nil || y == nil {
			return created, open, fmt.Errorf("falta a marcação de %s", rec.ID)
		}
		row := map[string]string{"id": rec.ID}
		var notes []string
		differ := func(what, va, vb string) {
			notes = append(notes, fmt.Sprintf("%s: %s=%s, %s=%s", what, nameA, va, nameB, vb))
			open++
		}
		situation := func(r *Reading) string {
			if r.Unusable {
				return "inaudivel"
			}
			return "ok"
		}
		if x.Unusable != y.Unusable {
			differ("situacao", situation(x), situation(y))
		} else {
			row["situacao"] = situation(x)
		}
		if !x.Unusable && !y.Unusable {
			for _, f := range []struct {
				name string
				a, b float64
			}{{"inicio", x.Start, y.Start}, {"fim", x.End, y.End}} {
				if math.Abs(f.a-f.b) <= 1 {
					row[f.name] = decimal((f.a + f.b) / 2)
				} else {
					differ(f.name, decimal(f.a), decimal(f.b))
				}
			}
			for i, dim := range Dimensions {
				if len(x.Prosody) == 0 || len(y.Prosody) == 0 {
					break
				}
				if math.Abs(x.Prosody[i]-y.Prosody[i]) <= 1 {
					row[dim] = decimal((x.Prosody[i] + y.Prosody[i]) / 2)
				} else {
					differ(dim, decimal(x.Prosody[i]), decimal(y.Prosody[i]))
				}
			}
		}
		line := []string{}
		for _, h := range readingHeader {
			line = append(line, row[h])
		}
		index = append(index, append(line, strings.Join(notes, "; ")))
		rows, n := mergeMarks(rec, x, y, nameA, nameB)
		open += n
		if err := writeNew(d.sheet(FinalRater, rec.ID), rows, &created); err != nil {
			return created, open, err
		}
	}
	return created, open, writeNew(d.sheet(FinalRater, "leituras"), index, &created)
}

func decimal(v float64) string {
	return strings.Replace(strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64), ".", ",", 1)
}

func mergeMarks(rec Recording, x, y *Reading, nameA, nameB string) (rows [][]string, open int) {
	rows = [][]string{append(append([]string{}, sheetHeader...), "divergencia")}
	ref := literacy.TokenizeReference(rec.Reference)
	if x.Unusable || y.Unusable {
		// Quem ouviu a gravação serve de ponto de partida; o consenso decide.
		if x.Unusable {
			x = y
		}
		if x.Unusable {
			for i, w := range ref {
				rows = append(rows, []string{strconv.Itoa(i + 1), w, "", "", ""})
			}
			return rows, 0
		}
		y = x
	}
	extrasA, wordsA := splitMarks(x)
	extrasB, wordsB := splitMarks(y)
	for i := 0; i <= len(ref); i++ {
		if sameMarks(extrasA[i], extrasB[i]) {
			for _, m := range extrasA[i] {
				rows = append(rows, []string{"", "", codeOf(m.Op), m.Read, ""})
			}
		} else {
			for _, side := range []struct {
				name  string
				marks []Mark
			}{{nameA, extrasA[i]}, {nameB, extrasB[i]}} {
				for _, m := range side.marks {
					open++
					rows = append(rows, []string{"", "", "", m.Read, "só " + side.name + ": " + codeOf(m.Op) + ". Preencha o resultado ou apague a linha"})
				}
			}
		}
		if i == len(ref) {
			break
		}
		a, b := wordsA[i], wordsB[i]
		order := strconv.Itoa(i + 1)
		if sameMarks([]Mark{a}, []Mark{b}) {
			read := a.Read
			if a.Op == literacy.OpCorrect {
				read = ""
			}
			rows = append(rows, []string{order, a.Ref, codeOf(a.Op), read, ""})
			continue
		}
		open++
		describe := func(m Mark) string {
			if m.Op == literacy.OpSubstitution {
				return "T " + m.Read
			}
			return codeOf(m.Op)
		}
		rows = append(rows, []string{order, a.Ref, "", "", nameA + ": " + describe(a) + " / " + nameB + ": " + describe(b)})
	}
	return rows, open
}

// splitMarks separa as palavras do texto do que foi dito a mais antes de cada uma.
func splitMarks(r *Reading) (extras map[int][]Mark, words []Mark) {
	extras = map[int][]Mark{}
	for _, m := range r.Marks {
		if m.Ref == "" {
			extras[len(words)] = append(extras[len(words)], m)
		} else {
			words = append(words, m)
		}
	}
	return extras, words
}

func sameMarks(a, b []Mark) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Op != b[i].Op || literacy.SpokenWord(a[i].Read) != literacy.SpokenWord(b[i].Read) {
			return false
		}
	}
	return true
}

// TwoRaters acha os dois avaliadores do lote.
func (d *Dataset) TwoRaters() (a, b string, err error) {
	raters, err := d.Raters()
	if err != nil {
		return "", "", err
	}
	if len(raters) != 2 {
		return "", "", errors.New("a pasta marcacoes precisa ter exatamente dois avaliadores; achei: " + strings.Join(raters, ", "))
	}
	return raters[0], raters[1], nil
}
