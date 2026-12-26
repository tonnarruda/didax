package literacy

import (
	"cmp"
	"slices"
	"time"
)

// Relatório da Fluência Leitora (PRD FL-001 FL-013 a FL-015): só leituras
// aprovadas, pela parte de texto.

// ReadingRecord é uma leitura aprovada com o texto que o aluno leu.
type ReadingRecord struct {
	AttemptID, StudentID, StudentName, ClassID string
	Grade                                      Grade // série do aluno
	ReadAt, PublishedAt                        time.Time
	TextID, TextTitle                          string
	TextGrade                                  Grade
	Difficulty                                 string
	Kind                                       ReadingKind
	Metrics                                    ReadingMetrics
	Profile                                    ReaderProfile
	Comprehension                              *float64
	Rule, Model                                string // regra de medição e reconhecedor
}

// NewReadingRecord devolve false para a leitura não aprovada ou sem medida do texto.
func NewReadingRecord(t *ReadingAttempt, a *ReadingActivity) (ReadingRecord, bool) {
	p, ok := t.PartResult(PartText)
	if t.Status != ReadingPublished || t.PublishedAt == nil || !ok || p.Metrics == nil {
		return ReadingRecord{}, false
	}
	r := ReadingRecord{AttemptID: t.ID, StudentID: t.StudentID, StudentName: t.StudentName, ClassID: t.ClassID, Grade: t.Grade,
		ReadAt: *t.PublishedAt, PublishedAt: *t.PublishedAt, TextID: a.TextID, TextTitle: a.Text.Title, TextGrade: a.Text.Grade,
		Difficulty: a.Text.Difficulty, Kind: a.Kind, Metrics: *p.Metrics, Profile: t.Profile, Comprehension: t.ComprehensionScore()}
	if t.SubmittedAt != nil {
		r.ReadAt = *t.SubmittedAt
	}
	if p.Analysis != nil {
		r.Rule, r.Model = p.Analysis.Version, p.Analysis.Model
	}
	return r, true
}

// instrument diz quais leituras podem ser comparadas: mesmo tipo de avaliação,
// mesma série e mesma dificuldade do texto. Texto sem dificuldade informada só
// se compara com ele mesmo.
func (r ReadingRecord) instrument() string {
	if r.Difficulty == "" {
		return string(r.Kind) + "|texto|" + r.TextID
	}
	return string(r.Kind) + "|" + string(r.TextGrade) + "|" + r.Difficulty
}

// NoComparison é o motivo de não haver início e fim.
type NoComparison string

const (
	OnlyOneReading NoComparison = "uma_leitura"
	OtherTexts     NoComparison = "textos_nao_equivalentes"
)

// ReadingComparison é a primeira e a última leitura equivalentes do período.
type ReadingComparison struct {
	First, Last ReadingRecord
	// SameText: o aluno releu o mesmo texto; parte do ganho pode ser memória.
	SameText bool
	// OtherRule: as duas foram medidas por regra ou reconhecedor diferentes.
	OtherRule bool
}

func (c ReadingComparison) WCPMChange() float64 { return c.Last.Metrics.WCPM - c.First.Metrics.WCPM }
func (c ReadingComparison) AccuracyChange() float64 {
	return c.Last.Metrics.Accuracy - c.First.Metrics.Accuracy
}

func byDate(a, b ReadingRecord) int {
	return cmp.Or(a.ReadAt.Compare(b.ReadAt), cmp.Compare(a.AttemptID, b.AttemptID))
}

// CompareReadings acha o início e o fim nas leituras de um aluno. Com mais de um
// grupo equivalente, vale o que cobre mais tempo; no empate, o mais recente.
func CompareReadings(list []ReadingRecord) (*ReadingComparison, NoComparison) {
	if len(list) < 2 {
		return nil, OnlyOneReading
	}
	groups := map[string][]ReadingRecord{}
	for _, r := range slices.SortedFunc(slices.Values(list), byDate) {
		groups[r.instrument()] = append(groups[r.instrument()], r)
	}
	var best *ReadingComparison
	span := func(c *ReadingComparison) time.Duration { return c.Last.ReadAt.Sub(c.First.ReadAt) }
	for _, g := range groups {
		if len(g) < 2 {
			continue
		}
		f, l := g[0], g[len(g)-1]
		c := &ReadingComparison{First: f, Last: l, SameText: f.TextID == l.TextID, OtherRule: f.Rule != l.Rule || f.Model != l.Model}
		if best == nil || span(c) > span(best) || (span(c) == span(best) && byDate(c.Last, best.Last) > 0) {
			best = c
		}
	}
	if best == nil {
		return nil, OtherTexts
	}
	return best, ""
}

// StudentReadings são as leituras de um aluno no período, em ordem.
type StudentReadings struct {
	StudentID, Name string
	Readings        []ReadingRecord
	Comparison      *ReadingComparison
	Why             NoComparison // quando não há comparação
}

// Last é a leitura mais recente.
func (s StudentReadings) Last() ReadingRecord { return s.Readings[len(s.Readings)-1] }

// GroupByStudent agrupa por aluno, em ordem de nome.
func GroupByStudent(list []ReadingRecord) []StudentReadings {
	byID := map[string][]ReadingRecord{}
	for _, r := range slices.SortedFunc(slices.Values(list), byDate) {
		byID[r.StudentID] = append(byID[r.StudentID], r)
	}
	out := make([]StudentReadings, 0, len(byID))
	for id, rs := range byID {
		s := StudentReadings{StudentID: id, Name: rs[len(rs)-1].StudentName, Readings: rs}
		s.Comparison, s.Why = CompareReadings(rs)
		out = append(out, s)
	}
	slices.SortFunc(out, func(a, b StudentReadings) int {
		return cmp.Or(cmp.Compare(fold(a.Name), fold(b.Name)), cmp.Compare(a.StudentID, b.StudentID))
	})
	return out
}

// ReadingSummary consolida um grupo de alunos. As médias usam a última leitura
// de cada um: quem leu mais vezes não pesa mais.
type ReadingSummary struct {
	Students, Readings int
	WCPM, Accuracy     float64
	Prosody            map[string]int // alunos por expressividade
	// Compared são os alunos com início e fim equivalentes; as variações são a
	// média deles.
	Compared, SameText, OtherRule int
	WCPMChange, AccuracyChange    float64
	ProsodyUp, ProsodyDown        int
}

var prosodyRank = map[string]int{"baixa": 1, "media": 2, "boa": 3}

// SummarizeReadings calcula o consolidado.
func SummarizeReadings(list []StudentReadings) ReadingSummary {
	s := ReadingSummary{Prosody: map[string]int{}}
	for _, st := range list {
		last := st.Last().Metrics
		s.Students++
		s.Readings += len(st.Readings)
		s.WCPM += last.WCPM
		s.Accuracy += last.Accuracy
		s.Prosody[last.Prosody.Label]++
		c := st.Comparison
		if c == nil {
			continue
		}
		s.Compared++
		s.WCPMChange += c.WCPMChange()
		s.AccuracyChange += c.AccuracyChange()
		if c.SameText {
			s.SameText++
		}
		if c.OtherRule {
			s.OtherRule++
		}
		from, to := prosodyRank[c.First.Metrics.Prosody.Label], prosodyRank[c.Last.Metrics.Prosody.Label]
		switch {
		case from == 0 || to == 0:
		case to > from:
			s.ProsodyUp++
		case to < from:
			s.ProsodyDown++
		}
	}
	if s.Students > 0 {
		s.WCPM /= float64(s.Students)
		s.Accuracy /= float64(s.Students)
	}
	if s.Compared > 0 {
		s.WCPMChange /= float64(s.Compared)
		s.AccuracyChange /= float64(s.Compared)
	}
	return s
}
