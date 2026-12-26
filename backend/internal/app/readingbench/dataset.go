// Package readingbench valida o motor da Fluência Leitora contra a marcação de
// especialistas (PRD FL-001 §13; tasks V02 a V05). Mede com a regra da
// produção, para o resultado valer para o que o professor vê.
//
// A pasta do lote tem voz e desempenho de crianças: nunca entra no git.
package readingbench

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"

	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

// FinalRater é a pasta da marcação de consenso, a referência do benchmark.
const FinalRater = "final"

// Dimensions são as dimensões da rubrica de prosódia (V03), notas de 1 a 4.
var Dimensions = []string{"entonacao", "ritmo", "pausas", "continuidade"}

// prosodyWeights são os pesos sugeridos no PRD §5.5, PROVISÓRIOS.
var prosodyWeights = []float64{0.30, 0.25, 0.25, 0.20}

// Recording é uma gravação do lote.
type Recording struct {
	ID, Audio string
	Student   string // código anônimo: gravações do mesmo aluno não são independentes
	Timed     bool   // só os primeiros 60 s contam (teste de fluência)
	Reference string
	Groups    map[string]string
}

// Dataset é o lote de gravações.
type Dataset struct {
	Dir        string
	GroupNames []string
	Recordings []Recording
}

// Mark é uma linha da planilha: uma palavra do texto ou, sem Ref, algo dito a mais.
type Mark struct {
	Ref  string
	Op   literacy.AlignOp
	Read string
}

// Reading é a marcação de uma pessoa para uma gravação.
type Reading struct {
	Unusable   bool // ninguém consegue avaliar: fica fora do benchmark
	Start, End float64
	Prosody    []float64 // na ordem de Dimensions; vazio sem nota
	Marks      []Mark
}

var validID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`)

var fixedColumns = []string{"id", "audio", "texto", "aluno", "cronometrada"}

// Load lê gravacoes.csv e os textos.
func Load(dir string) (*Dataset, error) {
	header, rows, err := readCSV(filepath.Join(dir, "gravacoes.csv"), fixedColumns)
	if err != nil {
		return nil, err
	}
	d := &Dataset{Dir: dir}
	for _, h := range header {
		if h != "" && !slices.Contains(fixedColumns, h) {
			d.GroupNames = append(d.GroupNames, h)
		}
	}
	seen := map[string]bool{}
	var errs []error
	for i, r := range rows {
		bad := func(format string, a ...any) {
			errs = append(errs, fmt.Errorf("gravacoes.csv, linha %d: "+format, append([]any{i + 2}, a...)...))
		}
		rec := Recording{ID: r["id"], Audio: r["audio"], Student: r["aluno"], Groups: map[string]string{}}
		if !validID.MatchString(rec.ID) || rec.ID == "leituras" {
			bad("id %q inválido: use letras, números, - e _", rec.ID)
			continue
		}
		if seen[strings.ToLower(rec.ID)] {
			bad("id %q repetido", rec.ID)
		}
		seen[strings.ToLower(rec.ID)] = true
		if !validID.MatchString(rec.Student) {
			bad("aluno %q inválido: use um código, nunca o nome", rec.Student)
		}
		switch strings.ToLower(r["cronometrada"]) {
		case "sim":
			rec.Timed = true
		case "nao", "não", "":
		default:
			bad("cronometrada deve ser sim ou nao")
		}
		if !filepath.IsLocal(rec.Audio) || !filepath.IsLocal(r["texto"]) {
			bad("audio e texto devem ser caminhos dentro da pasta do lote")
			continue
		}
		if st, err := os.Stat(filepath.Join(dir, rec.Audio)); err != nil || st.IsDir() {
			bad("áudio %q não encontrado", rec.Audio)
		}
		text, err := os.ReadFile(filepath.Join(dir, r["texto"]))
		if err != nil {
			bad("texto %q não encontrado", r["texto"])
			continue
		}
		rec.Reference = strings.TrimSpace(strings.TrimPrefix(decodeText(text), "\ufeff"))
		if len(literacy.TokenizeReference(rec.Reference)) == 0 {
			bad("texto %q vazio", r["texto"])
		}
		for _, g := range d.GroupNames {
			if r[g] != "" {
				rec.Groups[g] = r[g]
			}
		}
		d.Recordings = append(d.Recordings, rec)
	}
	if len(rows) == 0 {
		errs = append(errs, errors.New("gravacoes.csv sem gravações"))
	}
	return d, errors.Join(errs...)
}

func (d *Dataset) sheet(rater, name string) string {
	return filepath.Join(d.Dir, "marcacoes", rater, name+".csv")
}

var (
	sheetHeader   = []string{"ordem", "palavra", "resultado", "lido"}
	readingHeader = append(append([]string{"id", "situacao", "inicio", "fim"}, Dimensions...), "observacao")
)

// Prepare cria as planilhas em branco de cada avaliador. Nunca sobrescreve.
func (d *Dataset) Prepare(raters []string) (created int, err error) {
	for _, rater := range raters {
		if !validID.MatchString(rater) || rater == FinalRater {
			return created, fmt.Errorf("avaliador %q inválido: use letras, números, - e _, diferente de %q", rater, FinalRater)
		}
		index := [][]string{readingHeader}
		for _, r := range d.Recordings {
			index = append(index, append([]string{r.ID}, make([]string, len(readingHeader)-1)...))
			rows := [][]string{sheetHeader}
			for i, w := range literacy.TokenizeReference(r.Reference) {
				rows = append(rows, []string{strconv.Itoa(i + 1), w, "", ""})
			}
			if err := writeNew(d.sheet(rater, r.ID), rows, &created); err != nil {
				return created, err
			}
		}
		if err := writeNew(d.sheet(rater, "leituras"), index, &created); err != nil {
			return created, err
		}
	}
	return created, nil
}

// Raters lista quem tem marcação no lote, sem o consenso.
func (d *Dataset) Raters() ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(d.Dir, "marcacoes"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() && e.Name() != FinalRater {
			out = append(out, e.Name())
		}
	}
	return out, err
}

// Readings lê e valida a marcação de um avaliador. O erro traz todos os
// problemas de uma vez, com arquivo e linha.
func (d *Dataset) Readings(rater string) (map[string]*Reading, error) {
	_, rows, err := readCSV(d.sheet(rater, "leituras"), readingHeader[:len(readingHeader)-1])
	if err != nil {
		return nil, err
	}
	index := map[string]map[string]string{}
	var errs []error
	for _, r := range rows {
		if index[r["id"]] != nil {
			errs = append(errs, fmt.Errorf("%s/leituras.csv: id %q repetido", rater, r["id"]))
		}
		index[r["id"]] = r
	}
	out := map[string]*Reading{}
	for _, rec := range d.Recordings {
		r, ok := index[rec.ID]
		if !ok {
			errs = append(errs, fmt.Errorf("%s/leituras.csv: falta a gravação %s", rater, rec.ID))
			continue
		}
		reading, err := d.reading(rater, rec, r)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		out[rec.ID] = reading
	}
	return out, errors.Join(errs...)
}

func (d *Dataset) reading(rater string, rec Recording, r map[string]string) (*Reading, error) {
	where := rater + "/leituras.csv, " + rec.ID
	switch strings.ToLower(r["situacao"]) {
	case "inaudivel", "inaudível":
		return &Reading{Unusable: true}, nil
	case "ok":
	default:
		return nil, fmt.Errorf("%s: situacao deve ser ok ou inaudivel", where)
	}
	out := &Reading{}
	var errs []error
	number := func(field string) float64 {
		v, err := strconv.ParseFloat(strings.Replace(r[field], ",", ".", 1), 64)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %s deve ser um número", where, field))
		}
		return v
	}
	out.Start, out.End = number("inicio"), number("fim")
	if len(errs) == 0 && (out.Start < 0 || out.End-out.Start < 1 || out.End > 600) {
		errs = append(errs, fmt.Errorf("%s: fim deve vir pelo menos 1 segundo depois do inicio", where))
	}
	filled := 0
	for _, dim := range Dimensions {
		if r[dim] != "" {
			filled++
		}
	}
	if filled > 0 {
		for _, dim := range Dimensions {
			v := number(dim)
			// O consenso guarda a média das notas; o avaliador dá nota inteira.
			if v < 1 || v > 4 || (rater != FinalRater && v != float64(int(v))) {
				errs = append(errs, fmt.Errorf("%s: %s deve ser 1, 2, 3 ou 4 (preencha as quatro ou nenhuma)", where, dim))
			}
			out.Prosody = append(out.Prosody, v)
		}
	}
	marks, err := d.marks(rater, rec)
	out.Marks = marks
	return out, errors.Join(append(errs, err)...)
}

var opCodes = map[string]literacy.AlignOp{
	"c": literacy.OpCorrect, "t": literacy.OpSubstitution, "o": literacy.OpOmission,
	"a": literacy.OpInsertion, "r": literacy.OpRepetition, "ac": literacy.OpSelfCorrection,
}

func codeOf(op literacy.AlignOp) string {
	for c, o := range opCodes {
		if o == op {
			return strings.ToUpper(c)
		}
	}
	return ""
}

func (d *Dataset) marks(rater string, rec Recording) ([]Mark, error) {
	name := rater + "/" + rec.ID + ".csv"
	_, rows, err := readCSV(d.sheet(rater, rec.ID), sheetHeader)
	if err != nil {
		return nil, err
	}
	ref := literacy.TokenizeReference(rec.Reference)
	var out []Mark
	var errs []error
	next := 0
	for i, r := range rows {
		bad := func(msg string) { errs = append(errs, fmt.Errorf("%s, linha %d: %s", name, i+2, msg)) }
		op, ok := opCodes[strings.ToLower(r["resultado"])]
		extra := r["palavra"] == ""
		switch {
		case !ok:
			bad("resultado deve ser C, T ou O; em linha acrescentada, A, R ou AC")
		case extra && (op == literacy.OpCorrect || op == literacy.OpSubstitution || op == literacy.OpOmission):
			bad("linha sem palavra do texto só aceita A, R ou AC")
		case !extra && op != literacy.OpCorrect && op != literacy.OpSubstitution && op != literacy.OpOmission:
			bad("palavra do texto só aceita C, T ou O")
		case r["lido"] == "" && op != literacy.OpCorrect && op != literacy.OpOmission:
			bad("escreva em lido o que o aluno disse")
		case r["lido"] != "" && op == literacy.OpOmission:
			bad("palavra omitida não tem lido")
		case op == literacy.OpSubstitution && literacy.SpokenWord(r["lido"]) == literacy.SpokenWord(r["palavra"]):
			bad("troca com a mesma palavra do texto")
		}
		m := Mark{Ref: r["palavra"], Op: op, Read: r["lido"]}
		if !extra {
			if next >= len(ref) || ref[next] != m.Ref {
				return nil, fmt.Errorf("%s, linha %d: a coluna palavra foi alterada ou está fora da ordem do texto", name, i+2)
			}
			next++
			if op == literacy.OpCorrect {
				m.Read = m.Ref
			}
		}
		out = append(out, m)
	}
	if next != len(ref) {
		errs = append(errs, fmt.Errorf("%s: faltam palavras do texto (%d de %d)", name, next, len(ref)))
	}
	return out, errors.Join(errs...)
}

// words são as marcas só das palavras do texto, na ordem dele.
func (r *Reading) words() []Mark {
	var out []Mark
	for _, m := range r.Marks {
		if m.Ref != "" {
			out = append(out, m)
		}
	}
	return out
}

// reach é quantas palavras do texto foram alcançadas: a leitura parou ali.
func reach(ops []literacy.AlignOp) int {
	n := len(ops)
	for n > 0 && ops[n-1] == literacy.OpOmission {
		n--
	}
	return n
}

func (r *Reading) ops() []literacy.AlignOp {
	var out []literacy.AlignOp
	for _, m := range r.words() {
		out = append(out, m.Op)
	}
	return out
}

// WCPM são as palavras corretas por minuto segundo a pessoa.
func (r *Reading) WCPM(timed bool) float64 {
	correct := 0
	for _, op := range r.ops() {
		if op == literacy.OpCorrect {
			correct++
		}
	}
	seconds := r.End - r.Start
	if timed {
		seconds = min(seconds, literacy.TestPartSeconds)
	}
	return float64(correct) / (seconds / 60)
}

// ProsodyScore é a nota ponderada, de 1 a 4; ok falso sem nota.
func (r *Reading) ProsodyScore() (score float64, ok bool) {
	for i, v := range r.Prosody {
		score += v * prosodyWeights[i]
	}
	return score, len(r.Prosody) > 0
}

// ----------------------------------------------------------- planilhas ----

// decodeText aceita UTF-8 e a codificação antiga do Excel em português.
func decodeText(b []byte) string {
	if utf8.Valid(b) {
		return string(b)
	}
	out, err := charmap.Windows1252.NewDecoder().Bytes(b)
	if err != nil {
		return string(b)
	}
	return string(out)
}

// readCSV devolve as linhas por nome de coluna. Aceita ; ou , e pula linha vazia.
func readCSV(path string, required []string) (header []string, rows []map[string]string, err error) {
	name := filepath.Join(filepath.Base(filepath.Dir(path)), filepath.Base(path))
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: não foi possível ler: %w", name, err)
	}
	text := strings.TrimPrefix(decodeText(raw), "\ufeff")
	r := csv.NewReader(strings.NewReader(text))
	r.FieldsPerRecord = -1
	if first, _, _ := strings.Cut(text, "\n"); strings.Contains(first, ";") {
		r.Comma = ';'
	}
	all, err := r.ReadAll()
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", name, err)
	}
	if len(all) == 0 {
		return nil, nil, fmt.Errorf("%s: arquivo vazio", name)
	}
	for _, h := range all[0] {
		header = append(header, strings.ToLower(strings.TrimSpace(h)))
	}
	for _, c := range required {
		if !slices.Contains(header, c) {
			return nil, nil, fmt.Errorf("%s: falta a coluna %s", name, c)
		}
	}
	for _, line := range all[1:] {
		row := map[string]string{}
		empty := true
		for i, h := range header {
			if i < len(line) {
				row[h] = strings.TrimSpace(line[i])
				empty = empty && row[h] == ""
			}
		}
		if !empty {
			rows = append(rows, row)
		}
	}
	return header, rows, nil
}

// writeNew grava uma planilha que abre direto no Excel em português; se o
// arquivo já existe, não toca nele.
func writeNew(path string, rows [][]string, created *int) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	var buf bytes.Buffer
	buf.WriteString("\ufeff")
	w := csv.NewWriter(&buf)
	w.Comma = ';'
	if err := w.WriteAll(rows); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = f.Write(buf.Bytes())
	if err = errors.Join(err, f.Close()); err == nil {
		*created++
	}
	return err
}
