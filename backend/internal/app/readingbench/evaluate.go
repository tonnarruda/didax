package readingbench

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

// Word é uma palavra reconhecida.
type Word struct {
	Text       string  `json:"text"`
	Start      float64 `json:"start"`
	End        float64 `json:"end"`
	Confidence float64 `json:"confidence"`
}

// Recognition é a transcrição de uma gravação.
type Recognition struct {
	ID                string   `json:"id"`
	Status            string   `json:"status"` // completed, rejected (qualidade) ou failed
	Issues            []string `json:"issues,omitempty"`
	AudioSeconds      float64  `json:"audio_seconds"`
	ProcessingSeconds float64  `json:"processing_seconds"`
	Words             []Word   `json:"words"`
}

// StatusCompleted é a gravação transcrita.
const StatusCompleted = "completed"

// Run é a saída de um reconhecedor no lote, o mesmo formato no Go e no Python.
type Run struct {
	Model        string        `json:"model"`
	USDPerMinute float64       `json:"usd_per_minute"`
	Recordings   []Recognition `json:"recordings"`
}

// LoadRun lê a saída de um reconhecedor.
func LoadRun(path string) (*Run, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var r Run
	if err := json.Unmarshal(raw, &r); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if r.Model == "" || len(r.Recordings) == 0 {
		return nil, fmt.Errorf("%s: sem modelo ou sem gravações", path)
	}
	return &r, nil
}

// Metas do PRD §13.3, a confirmar com dados reais.
const (
	goalWER      = 0.10
	goalWCPM     = 5.0
	goalErrors   = 0.85
	goalProsody  = 0.80
	minStudents  = 20 // com menos alunos o intervalo não é confiável; provisório
	resamples    = 1000
	intervalTail = 0.025
)

// score é o resultado de uma gravação.
type score struct {
	id, student                        string
	groups                             map[string]string
	spoken, edits                      int
	words, agree                       int
	realErrors, found, hidden, flagged int // flagged: escondidos, mas sinalizados ao professor
	falseErrors                        int
	unionErrors, sameType              int
	humanWCPM, wcpm                    float64
	review, high                       bool
	prosody, machineProsody            float64
	hasProsody                         bool
	audio, processing                  float64
}

func (s score) wcpmError() float64 { return math.Abs(s.wcpm - s.humanWCPM) }

// evaluate mede a gravação pelo mesmo caminho da produção e compara com a pessoa.
func evaluate(rec Recording, truth *Reading, got Recognition, model string, policy literacy.ConfidencePolicy) (score, error) {
	a := &literacy.ReadingActivity{Text: literacy.ReadingText{Content: rec.Reference}}
	a.Kind = literacy.ReadingSimple
	if rec.Timed {
		a.Kind = literacy.ReadingTest
	}
	words := make([]literacy.RecognizedWord, 0, len(got.Words))
	for _, w := range got.Words {
		words = append(words, literacy.RecognizedWord(w))
	}
	t := &literacy.ReadingAttempt{Parts: []literacy.ReadingPartResult{{Part: literacy.PartText, AudioSeconds: got.AudioSeconds}}}
	if err := t.ApplyRecognition(a, literacy.PartText, literacy.Recognition{Model: model, Words: words}, policy, time.Time{}); err != nil {
		return score{}, err
	}
	part := &t.Parts[0]
	m := part.Metrics
	s := score{id: rec.ID, student: rec.Student, groups: rec.Groups, humanWCPM: truth.WCPM(rec.Timed), wcpm: m.WCPM, review: m.NeedsReview,
		audio: got.AudioSeconds, processing: got.ProcessingSeconds}
	s.high = !m.NeedsReview && m.Confidence.Score >= policy.HighFrom
	s.prosody, s.hasProsody = truth.ProsodyScore()
	s.machineProsody = m.Prosody.Score

	var machine []literacy.AlignedWord
	var heard []string
	for _, w := range part.Alignment(a) {
		if w.Ref != "" {
			machine = append(machine, w)
		}
		if w.Read != "" {
			heard = append(heard, literacy.SpokenWord(w.Read))
		}
	}
	var spoken []string
	for _, k := range truth.Marks {
		if k.Op != literacy.OpOmission {
			spoken = append(spoken, literacy.SpokenWord(k.Read))
		}
	}
	s.spoken, s.edits = len(spoken), edits(spoken, heard)

	human := truth.ops()
	ops := make([]literacy.AlignOp, len(machine))
	for i, w := range machine {
		ops[i] = w.Op
	}
	for i := range max(reach(human), reach(ops)) {
		s.words++
		wrong, flaggedWrong := human[i] != literacy.OpCorrect, ops[i] != literacy.OpCorrect
		if wrong == flaggedWrong {
			s.agree++
		}
		if wrong || flaggedWrong {
			s.unionErrors++
			if human[i] == ops[i] {
				s.sameType++
			}
		}
		switch {
		case wrong && flaggedWrong:
			s.realErrors++
			s.found++
		case wrong:
			s.realErrors++
			s.hidden++
			if machine[i].Accent || machine[i].LowRec {
				s.flagged++
			}
		case flaggedWrong:
			s.falseErrors++
		}
	}
	return s, nil
}

// edits é a distância de edição entre duas sequências de palavras.
func edits(a, b []string) int {
	prev, cur := make([]int, len(b)+1), make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			c := 1
			if a[i-1] == b[j-1] {
				c = 0
			}
			cur[j] = min(prev[j-1]+c, prev[j]+1, cur[j-1]+1)
		}
		prev, cur = cur, prev
	}
	return prev[len(b)]
}

func ratio(a, b float64) *float64 {
	if b == 0 {
		return nil
	}
	v := a / b
	return &v
}

func sum(rows []score, f func(score) float64) (t float64) {
	for _, r := range rows {
		t += f(r)
	}
	return t
}

func count(rows []score, f func(score) bool) float64 {
	return sum(rows, func(s score) float64 {
		if f(s) {
			return 1
		}
		return 0
	})
}

func wer(rows []score) *float64 {
	return ratio(sum(rows, func(s score) float64 { return float64(s.edits) }), sum(rows, func(s score) float64 { return float64(s.spoken) }))
}
func wcpmMAE(rows []score) *float64 { return ratio(sum(rows, score.wcpmError), float64(len(rows))) }
func errorType(rows []score) *float64 {
	return ratio(sum(rows, func(s score) float64 { return float64(s.sameType) }), sum(rows, func(s score) float64 { return float64(s.unionErrors) }))
}
func hiddenRate(rows []score) *float64 {
	return ratio(sum(rows, func(s score) float64 { return float64(s.hidden) }), sum(rows, func(s score) float64 { return float64(s.realErrors) }))
}
func falseRate(rows []score) *float64 {
	return ratio(sum(rows, func(s score) float64 { return float64(s.falseErrors) }), sum(rows, func(s score) float64 { return float64(s.words - s.realErrors) }))
}

// prosodyCorrelation é a correlação de postos (Spearman).
func prosodyCorrelation(rows []score) *float64 {
	var a, b []float64
	for _, r := range rows {
		if r.hasProsody {
			a, b = append(a, r.prosody), append(b, r.machineProsody)
		}
	}
	return spearman(a, b)
}

func spearman(a, b []float64) *float64 {
	if len(a) < 3 {
		return nil
	}
	ra, rb := ranks(a), ranks(b)
	mean := float64(len(a)+1) / 2
	var cov, va, vb float64
	for i := range ra {
		x, y := ra[i]-mean, rb[i]-mean
		cov, va, vb = cov+x*y, va+x*x, vb+y*y
	}
	return ratio(cov, math.Sqrt(va*vb))
}

func ranks(v []float64) []float64 {
	order := make([]int, len(v))
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(i, j int) int { return cmp.Compare(v[i], v[j]) })
	out := make([]float64, len(v))
	for i := 0; i < len(order); {
		j := i
		for j < len(order) && v[order[j]] == v[order[i]] {
			j++
		}
		for k := i; k < j; k++ {
			out[order[k]] = float64(i+j+1) / 2 // empate: posição média
		}
		i = j
	}
	return out
}

// Verdict é a situação de uma meta.
type Verdict string

const (
	Met          Verdict = "atingida"
	Missed       Verdict = "não atingida"
	Inconclusive Verdict = "inconclusiva"
)

// Goal é uma meta com o valor e o intervalo de 95%.
type Goal struct {
	Name, Target string
	Value        *float64
	Low, High    float64
	Verdict      Verdict
	Why          string
	Percent      bool
}

// goal só dá a meta como atingida ou não quando o intervalo inteiro concorda:
// o número de poucos alunos pode ser sorte.
func goal(name, target string, percent, lowerIsBetter bool, limit float64, rows []score, f func([]score) *float64) Goal {
	g := Goal{Name: name, Target: target, Percent: percent, Value: f(rows), Verdict: Inconclusive}
	if g.Value == nil {
		g.Why = "sem dados"
		return g
	}
	byStudent := map[string][]score{}
	var students []string
	for _, r := range rows {
		if byStudent[r.student] == nil {
			students = append(students, r.student)
		}
		byStudent[r.student] = append(byStudent[r.student], r)
	}
	// Sorteia alunos, não gravações: as do mesmo aluno se parecem. Semente fixa,
	// para o relatório ser reproduzível.
	rng := rand.New(rand.NewPCG(1, 2))
	var values []float64
	for range resamples {
		var sample []score
		for range students {
			sample = append(sample, byStudent[students[rng.IntN(len(students))]]...)
		}
		if v := f(sample); v != nil {
			values = append(values, *v)
		}
	}
	if len(values) == 0 {
		g.Why = "sem dados"
		return g
	}
	slices.Sort(values)
	at := func(q float64) float64 { return values[int(q*float64(len(values)-1))] }
	g.Low, g.High = at(intervalTail), at(1-intervalTail)
	if len(students) < minStudents {
		g.Why = fmt.Sprintf("alunos: %d; mínimo: %d", len(students), minStudents)
		return g
	}
	good := func(v float64) bool {
		if lowerIsBetter {
			return v <= limit
		}
		return v >= limit
	}
	switch {
	case good(g.Low) && good(g.High):
		g.Verdict = Met
	case !good(g.Low) && !good(g.High):
		g.Verdict = Missed
	default:
		g.Why = "o intervalo passa pela meta: faltam gravações para decidir"
	}
	return g
}

// Summary são os números de um conjunto de gravações.
type Summary struct {
	Recordings, Students        int
	WER, WCPMError, ErrorType   *float64
	Precision, Recall           *float64
	Hidden, HiddenFlagged       *float64
	FalseErrors, WordAgree      *float64
	Prosody                     *float64
	Review, High, WrongAccepted *float64
	Speed                       *float64
}

func summarize(rows []score) Summary {
	f := func(g func(score) int) float64 { return sum(rows, func(s score) float64 { return float64(g(s)) }) }
	found, hidden := f(func(s score) int { return s.found }), f(func(s score) int { return s.hidden })
	falseErrors := f(func(s score) int { return s.falseErrors })
	n := float64(len(rows))
	high := count(rows, func(s score) bool { return s.high })
	students := map[string]bool{}
	for _, r := range rows {
		students[r.student] = true
	}
	return Summary{Recordings: len(rows), Students: len(students), WER: wer(rows), WCPMError: wcpmMAE(rows), ErrorType: errorType(rows),
		Precision: ratio(found, found+falseErrors), Recall: ratio(found, found+hidden), Hidden: hiddenRate(rows),
		HiddenFlagged: ratio(f(func(s score) int { return s.flagged }), hidden), FalseErrors: falseRate(rows),
		WordAgree: ratio(f(func(s score) int { return s.agree }), f(func(s score) int { return s.words })), Prosody: prosodyCorrelation(rows),
		Review: ratio(count(rows, func(s score) bool { return s.review }), n), High: ratio(high, n),
		WrongAccepted: ratio(count(rows, func(s score) bool { return s.high && s.wcpmError() > goalWCPM }), high),
		Speed:         ratio(sum(rows, func(s score) float64 { return s.processing }), sum(rows, func(s score) float64 { return s.audio }))}
}

// GroupResult é o resultado de um recorte (nível, sotaque, ruído...).
type GroupResult struct {
	Name, Value string
	Summary     Summary
}

// ModelResult é o resultado de um modelo.
type ModelResult struct {
	Model        string
	NotAnalyzed  []string // gravações avaliáveis que o modelo não transcreveu
	Overall      Summary
	Goals        []Goal
	Groups       []GroupResult
	Worst        []WorstCase
	USDPerMinute float64
	USDPerItem   *float64
}

// WorstCase aponta gravações para ouvir de novo, sem expor o que foi dito.
type WorstCase struct {
	ID                     string
	HumanWCPM, MachineWCPM float64
	Hidden, False          int
}

// Report é a comparação dos modelos.
type Report struct {
	Recordings int
	Unusable   int // os especialistas também não conseguiram avaliar
	Compared   int // analisadas por todos os modelos: a base da comparação
	Policy     literacy.ConfidencePolicy
	Models     []ModelResult
}

// Evaluate compara os modelos com o consenso dos especialistas, só nas
// gravações que todos transcreveram: um modelo que recusa os áudios difíceis
// não pode parecer melhor por isso.
func (d *Dataset) Evaluate(truth map[string]*Reading, runs []*Run, policy literacy.ConfidencePolicy) (*Report, error) {
	if len(runs) == 0 {
		return nil, errors.New("informe a saída de pelo menos um modelo")
	}
	rep := &Report{Recordings: len(d.Recordings), Policy: policy}
	byID := make([]map[string]Recognition, len(runs))
	for i, run := range runs {
		byID[i] = map[string]Recognition{}
		for _, r := range run.Recordings {
			if _, dup := byID[i][r.ID]; dup {
				return nil, fmt.Errorf("%s: gravação %s repetida", run.Model, r.ID)
			}
			byID[i][r.ID] = r
		}
		rep.Models = append(rep.Models, ModelResult{Model: run.Model, USDPerMinute: run.USDPerMinute})
	}
	var common []Recording
	for _, rec := range d.Recordings {
		t := truth[rec.ID]
		if t == nil {
			return nil, fmt.Errorf("%s sem marcação de consenso", rec.ID)
		}
		if t.Unusable {
			rep.Unusable++
			continue
		}
		all := true
		for i := range runs {
			got, ok := byID[i][rec.ID]
			if !ok {
				return nil, fmt.Errorf("%s: falta a gravação %s; transcreva o lote inteiro", runs[i].Model, rec.ID)
			}
			if got.Status != StatusCompleted {
				rep.Models[i].NotAnalyzed = append(rep.Models[i].NotAnalyzed, rec.ID)
				all = false
			}
		}
		if all {
			common = append(common, rec)
		}
	}
	rep.Compared = len(common)
	for i, run := range runs {
		var rows []score
		for _, rec := range common {
			s, err := evaluate(rec, truth[rec.ID], byID[i][rec.ID], run.Model, policy)
			if err != nil {
				return nil, fmt.Errorf("%s, %s: %w", run.Model, rec.ID, err)
			}
			rows = append(rows, s)
		}
		m := &rep.Models[i]
		m.Overall = summarize(rows)
		m.Goals = []Goal{
			goal("Erro de transcrição", "até 10%", true, true, goalWER, rows, wer),
			goal("Erro médio de palavras por minuto", "até 5", false, true, goalWCPM, rows, wcpmMAE),
			goal("Concordância no tipo de erro", "pelo menos 85%", true, false, goalErrors, rows, errorType),
			goal("Correlação da prosódia", "pelo menos 0,80", false, false, goalProsody, rows, prosodyCorrelation),
		}
		for _, name := range d.GroupNames {
			values := map[string][]score{}
			for _, r := range rows {
				if v := r.groups[name]; v != "" {
					values[v] = append(values[v], r)
				}
			}
			for v, list := range values {
				m.Groups = append(m.Groups, GroupResult{Name: name, Value: v, Summary: summarize(list)})
			}
		}
		slices.SortFunc(m.Groups, func(a, b GroupResult) int {
			return cmp.Or(cmp.Compare(slices.Index(d.GroupNames, a.Name), slices.Index(d.GroupNames, b.Name)), cmp.Compare(a.Value, b.Value))
		})
		slices.SortStableFunc(rows, func(a, b score) int { return cmp.Compare(b.wcpmError(), a.wcpmError()) })
		for _, r := range rows[:min(10, len(rows))] {
			m.Worst = append(m.Worst, WorstCase{ID: r.id, HumanWCPM: r.humanWCPM, MachineWCPM: r.wcpm, Hidden: r.hidden, False: r.falseErrors})
		}
		if run.USDPerMinute > 0 {
			if avg := ratio(sum(rows, func(s score) float64 { return s.audio }), float64(len(rows))); avg != nil {
				v := *avg / 60 * run.USDPerMinute
				m.USDPerItem = &v
			}
		}
	}
	return rep, nil
}
