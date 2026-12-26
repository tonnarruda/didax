package readingbench

import (
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

const text = "O avô pescava no lago."

func put(t *testing.T, dir, name, content string) {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// lote cria n gravações, uma por aluno.
func lote(t *testing.T, n int) *Dataset {
	t.Helper()
	dir := t.TempDir()
	put(t, dir, "textos/a.txt", text)
	rows := "id;audio;texto;aluno;cronometrada;nivel\n"
	for i := range n {
		put(t, dir, fmt.Sprintf("audios/g%d.wav", i), "x")
		rows += fmt.Sprintf("g%d;audios/g%d.wav;textos/a.txt;al%d;nao;n%d\n", i, i, i, i%2)
	}
	put(t, dir, "gravacoes.csv", rows)
	d, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// mark preenche a marcação de um avaliador: ops na ordem do texto, "T:pecava".
func mark(t *testing.T, d *Dataset, rater, id, line string, ops ...string) {
	t.Helper()
	sheet := "ordem;palavra;resultado;lido\n"
	ref := literacy.TokenizeReference(text)
	k := 0
	for _, o := range ops {
		code, read, _ := strings.Cut(o, ":")
		if code == "A" || code == "R" || code == "AC" {
			sheet += ";;" + code + ";" + read + "\n"
			continue
		}
		sheet += fmt.Sprintf("%d;%s;%s;%s\n", k+1, ref[k], code, read)
		k++
	}
	put(t, d.Dir, "marcacoes/"+rater+"/"+id+".csv", sheet)
	p := filepath.Join(d.Dir, "marcacoes", rater, "leituras.csv")
	old, err := os.ReadFile(p)
	if err != nil {
		old = []byte("id;situacao;inicio;fim;entonacao;ritmo;pausas;continuidade;observacao\n")
	}
	put(t, d.Dir, "marcacoes/"+rater+"/leituras.csv", string(old)+id+";"+line+"\n")
}

func read(t *testing.T, d *Dataset, rater string) map[string]*Reading {
	t.Helper()
	r, err := d.Readings(rater)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func heard(id, said string) Recognition {
	r := Recognition{ID: id, Status: StatusCompleted, AudioSeconds: 3, ProcessingSeconds: 1.5}
	for i, w := range strings.Fields(said) {
		r.Words = append(r.Words, Word{Text: w, Start: float64(i) * 0.6, End: float64(i)*0.6 + 0.6, Confidence: 0.95})
	}
	return r
}

func near(t *testing.T, name string, got *float64, want float64) {
	t.Helper()
	if got == nil || math.Abs(*got-want) > 1e-6 {
		t.Errorf("%s = %s, quer %v", name, num(got, 4), want)
	}
}

func TestLoadReportsEveryProblem(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, "gravacoes.csv", "id;audio;texto;aluno;cronometrada\ng1;../fora.wav;a.txt;al1;nao\ng2;x.wav;a.txt;Maria Silva;talvez\n")
	_, err := Load(dir)
	if err == nil {
		t.Fatal("aceitou")
	}
	for _, want := range []string{"dentro da pasta", "nunca o nome", "sim ou nao", "não encontrado"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("falta %q em:\n%v", want, err)
		}
	}
}

func TestPrepareNeverOverwritesAndBlankIsNotCorrect(t *testing.T) {
	d := lote(t, 1)
	if n, err := d.Prepare([]string{"ana", "bia"}); err != nil || n != 4 {
		t.Fatalf("%d %v", n, err)
	}
	put(t, d.Dir, "marcacoes/ana/g0.csv", "trabalho feito")
	if n, err := d.Prepare([]string{"ana", "bia"}); err != nil || n != 0 {
		t.Fatalf("segunda vez = %d %v", n, err)
	}
	if b, _ := os.ReadFile(d.sheet("ana", "g0")); string(b) != "trabalho feito" {
		t.Error("sobrescreveu a marcação")
	}
	if _, err := d.Readings("bia"); err == nil {
		t.Error("planilha em branco passou como preenchida")
	}
	if _, err := d.Prepare([]string{"../x"}); err == nil {
		t.Error("nome de avaliador sai da pasta")
	}
}

func TestReadingsAcceptOldExcelAndRefuseBadMarks(t *testing.T) {
	d := lote(t, 1)
	mark(t, d, "ana", "g0", "ok;0,5;3,5;4;3;3;2;", "C", "T:avo", "C", "R:no", "C", "O")
	latin := "ordem;palavra;resultado;lido\r\n1;O;c;\r\n2;av\xf4;T;av\xf3\r\n3;pescava;C;\r\n4;no;C;\r\n5;lago.;C;\r\n"
	put(t, d.Dir, "marcacoes/ana/g0.csv", latin)
	r := read(t, d, "ana")["g0"]
	if r.Marks[1].Read != "avó" || r.End != 3.5 {
		t.Errorf("marcação = %+v", r)
	}
	if s, ok := r.ProsodyScore(); !ok || math.Abs(s-3.1) > 1e-9 {
		t.Errorf("prosódia = %v", s)
	}
	for name, sheet := range map[string]string{
		"palavra mudada":  strings.Replace(latin, "pescava", "pecava", 1),
		"falta palavra":   strings.Replace(latin, "5;lago.;C;\r\n", "", 1),
		"troca sem lido":  strings.Replace(latin, "3;pescava;C;", "3;pescava;T;", 1),
		"troca por igual": strings.Replace(latin, "3;pescava;C;", "3;pescava;T;Pescava", 1),
		"resultado vazio": strings.Replace(latin, "3;pescava;C;", "3;pescava;;", 1),
	} {
		put(t, d.Dir, "marcacoes/ana/g0.csv", sheet)
		if _, err := d.Readings("ana"); err == nil {
			t.Errorf("%s aceito", name)
		}
	}
}

func TestAgreementAndConsensus(t *testing.T) {
	d := lote(t, 2)
	mark(t, d, "ana", "g0", "ok;0;3;4;3;3;1;", "C", "C", "T:pecava", "C", "C")
	mark(t, d, "bia", "g0", "ok;0,4;6;3;3;3;4;", "C", "C", "C", "R:no", "C", "C")
	mark(t, d, "ana", "g1", "inaudivel;;;;;;;", "C", "C", "C", "C", "C")
	mark(t, d, "bia", "g1", "ok;0;3;;;;;", "C", "C", "C", "C", "O")
	ra, rb := read(t, d, "ana"), read(t, d, "bia")
	a := d.Compare("ana", "bia", ra, rb)
	if a.Recordings != 2 || a.Situation != 1 || a.Words != 5 {
		t.Errorf("concordância = %+v", a)
	}
	near(t, "palavras iguais", a.WordAgree, 0.8)

	n, open, err := d.Consensus("ana", "bia", ra, rb)
	if err != nil || n != 3 || open != 5 { // palavra, repetição, fim, continuidade e situação de g1
		t.Fatalf("consenso = %d %d %v", n, open, err)
	}
	if _, err := d.Readings(FinalRater); err == nil {
		t.Error("consenso com pontos em aberto foi aceito")
	}
	raw, _ := os.ReadFile(d.sheet(FinalRater, "g0"))
	r := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(raw), "\ufeff")))
	r.Comma = ';'
	rows, err := r.ReadAll()
	if err != nil || rows[3][2] != "" || !strings.Contains(rows[3][4], "ana: T pecava / bia: C") || rows[1][2] != "C" {
		t.Errorf("planilha final = %v %v", rows, err)
	}
	if n, _, err := d.Consensus("ana", "bia", ra, rb); err != nil || n != 0 {
		t.Errorf("refazer o consenso mudou %d arquivos, %v", n, err)
	}
	if a, b, err := d.TwoRaters(); err != nil || a != "ana" || b != "bia" {
		t.Errorf("avaliadores = %s %s %v", a, b, err)
	}
}

func TestKappaKnownValues(t *testing.T) {
	near(t, "kappa simples", kappa([]int{0, 0, 1, 1}, []int{0, 1, 1, 1}, 2, false), 0.5)
	near(t, "kappa oposto", kappa([]int{0, 3}, []int{3, 0}, 4, true), -1)
	if kappa([]int{1, 1}, []int{1, 1}, 4, true) != nil {
		t.Error("sem variação não há kappa")
	}
	near(t, "spearman com empate", spearman([]float64{1, 2, 2, 3}, []float64{10, 20, 20, 30}), 1)
	near(t, "spearman inverso", spearman([]float64{1, 2, 3}, []float64{3, 2, 1}), -1)
}

func evaluateOne(t *testing.T, said string, ops ...string) ModelResult {
	t.Helper()
	d := lote(t, 1)
	mark(t, d, FinalRater, "g0", "ok;0;3;;;;;", ops...)
	rep, err := d.Evaluate(read(t, d, FinalRater), []*Run{{Model: "m", Recordings: []Recognition{heard("g0", said)}}}, literacy.DefaultConfidencePolicy)
	if err != nil {
		t.Fatal(err)
	}
	return rep.Models[0]
}

func TestEvaluateFindsHiddenAndFalseErrors(t *testing.T) {
	// Leu "pecava"; o modelo consertou para "pescava" e trocou "lago" por "largo".
	s := evaluateOne(t, "o avô pescava no largo", "C", "C", "T:pecava", "C", "C").Overall
	near(t, "escondidos", s.Hidden, 1)
	near(t, "sinalizados", s.HiddenFlagged, 0)
	near(t, "falsos", s.FalseErrors, 0.25)
	near(t, "acordo", s.WordAgree, 0.6)
	near(t, "transcrição", s.WER, 0.4)
	near(t, "tipo", s.ErrorType, 0)
	near(t, "palavras/min", s.WCPMError, 0) // 4 e 4: os erros se compensam

	// Troca só de acento: a produção conta como certa, mas pede revisão.
	s = evaluateOne(t, "o avó pescava no lago", "C", "T:avó", "C", "C", "C").Overall
	near(t, "acento escondido", s.Hidden, 1)
	near(t, "acento sinalizado", s.HiddenFlagged, 1)
	near(t, "transcrição com acento", s.WER, 0)
	near(t, "revisão", s.Review, 1)

	// O tipo de erro conta: pular não é trocar. O fim não lido não é erro.
	s = evaluateOne(t, "o avô pecava", "C", "C", "O", "O", "O").Overall
	near(t, "palavras até onde leu", s.WordAgree, 1) // certa ou errada, sem ver o tipo
	near(t, "tipo diferente", s.ErrorType, 0)
}

func TestEvaluateComparesModelsOnTheSameRecordings(t *testing.T) {
	d := lote(t, 3)
	for i := range 3 {
		line := "ok;0;3;;;;;"
		if i == 2 {
			line = "inaudivel;;;;;;;"
		}
		mark(t, d, FinalRater, fmt.Sprintf("g%d", i), line, "C", "C", "C", "C", "C")
	}
	good, bad := "o avô pescava no lago", "a a a a a"
	picky := &Run{Model: "exigente", USDPerMinute: 0.6, Recordings: []Recognition{heard("g0", good), {ID: "g1", Status: "rejected"}, {ID: "g2", Status: "failed"}}}
	other := &Run{Model: "outro", Recordings: []Recognition{heard("g0", good), heard("g1", bad), heard("g2", bad)}}
	rep, err := d.Evaluate(read(t, d, FinalRater), []*Run{picky, other}, literacy.DefaultConfidencePolicy)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Compared != 1 || rep.Unusable != 1 || len(rep.Models[0].NotAnalyzed) != 1 || len(rep.Models[1].NotAnalyzed) != 0 {
		t.Errorf("relatório = %+v", rep)
	}
	near(t, "outro na base comum", rep.Models[1].Overall.WER, 0)
	near(t, "custo", rep.Models[0].USDPerItem, 0.03)
	md := rep.Markdown()
	for _, want := range []string{"inconclusiva (alunos: 1; mínimo: 20)", "1 (g1)", "nivel: n0"} {
		if !strings.Contains(md, want) {
			t.Errorf("falta %q em\n%s", want, md)
		}
	}
	if strings.Contains(md, "pescava") {
		t.Error("o relatório expõe o que foi lido")
	}
	other.Recordings = other.Recordings[:1]
	if _, err := d.Evaluate(read(t, d, FinalRater), []*Run{other}, literacy.DefaultConfidencePolicy); err == nil {
		t.Error("lote incompleto aceito")
	}
}

func TestGoalNeedsTheWholeInterval(t *testing.T) {
	rows := func(students int, wrong func(i int) int) (out []score) {
		for i := range students {
			out = append(out, score{student: fmt.Sprint(i), spoken: 100, edits: wrong(i)})
		}
		return out
	}
	verdict := func(r []score) Verdict { return goal("t", "", true, true, goalWER, r, wer).Verdict }
	if v := verdict(rows(40, func(int) int { return 5 })); v != Met {
		t.Errorf("5%% = %s", v)
	}
	if v := verdict(rows(40, func(int) int { return 20 })); v != Missed {
		t.Errorf("20%% = %s", v)
	}
	// Média de 9,5%, mas muito desigual entre alunos: a média sozinha enganaria.
	if v := verdict(rows(40, func(i int) int { return i % 2 * 19 })); v != Inconclusive {
		t.Errorf("desigual = %s", v)
	}
	if v := verdict(rows(5, func(int) int { return 0 })); v != Inconclusive {
		t.Errorf("5 alunos = %s", v)
	}
}

func TestTimedReadingCountsOnlySixtySeconds(t *testing.T) {
	d := lote(t, 1)
	d.Recordings[0].Timed = true
	mark(t, d, FinalRater, "g0", "ok;0;80;;;;;", "C", "C", "C", "O", "O")
	got := heard("g0", "o avô pescava no lago")
	got.Words[3].Start, got.Words[3].End, got.Words[4].Start, got.Words[4].End = 70, 71, 72, 73
	rep, err := d.Evaluate(read(t, d, FinalRater), []*Run{{Model: "m", Recordings: []Recognition{got}}}, literacy.DefaultConfidencePolicy)
	if err != nil {
		t.Fatal(err)
	}
	near(t, "transcrição até 60 s", rep.Models[0].Overall.WER, 0)
	if w := rep.Models[0].Worst[0]; w.HumanWCPM != 3 {
		t.Errorf("palavras/min = %v", w.HumanWCPM)
	}
}
