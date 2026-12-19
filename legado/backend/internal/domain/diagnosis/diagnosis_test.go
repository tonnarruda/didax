package diagnosis

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/correction"
)

func TestClassify(t *testing.T) {
	c := DefaultCriteria()
	for _, tc := range []struct {
		name                   string
		percent                float64
		questions, assessments int
		status                 Status
		confidence             Confidence
	}{
		{"uma questão errada", 0, 1, 1, StatusInsufficient, ConfidenceLow},
		// D2 literal chamaria isto de hipótese; a regra adotada não sinaliza
		// sem evidência suficiente, qualquer que seja o acerto.
		{"tudo errado em 2 questões de 2 avaliações", 0, 2, 2, StatusInsufficient, ConfidenceLow},
		{"3 questões numa avaliação só", 0, 3, 1, StatusInsufficient, ConfidenceLow},
		{"mínimo exato, abaixo de 50%", 49.9, 3, 2, StatusDifficulty, ConfidenceMedium},
		{"50% exatos é hipótese", 50, 3, 2, StatusHypothesis, ConfidenceMedium},
		{"69,9% é hipótese", 69.9, 3, 2, StatusHypothesis, ConfidenceMedium},
		{"70% exatos é adequado", 70, 3, 2, StatusAdequate, ConfidenceMedium},
		{"6 questões em 3 avaliações: confiança alta", 20, 6, 3, StatusDifficulty, ConfidenceHigh},
		{"6 questões em 2 avaliações: média", 20, 6, 2, StatusDifficulty, ConfidenceMedium},
		{"adequado também tem confiança", 95, 8, 4, StatusAdequate, ConfidenceHigh},
	} {
		s, conf := c.Classify(tc.percent, tc.questions, tc.assessments)
		if s != tc.status || conf != tc.confidence {
			t.Errorf("%s: %s/%s, quer %s/%s", tc.name, s, conf, tc.status, tc.confidence)
		}
	}
}

func fact(student, asm string, item int, code string, points, max float64) correction.SkillFact {
	return correction.SkillFact{StudentID: student, AssessmentID: asm, ItemIndex: item, QuestionID: fmt.Sprintf("q_%s_%d", asm, item),
		SkillCode: code, Points: points, Max: max}
}

func TestSummarize(t *testing.T) {
	facts := []correction.SkillFact{
		// EF01: 3 questões em 2 avaliações; a de peso 2 pesa o dobro:
		// (0 + 0 + 1) / (2 + 1 + 1) = 25% → dificuldade.
		fact("ana", "asm_1", 0, "EF01", 0, 2),
		fact("ana", "asm_1", 1, "EF01", 0, 1),
		fact("ana", "asm_2", 0, "EF01", 1, 1),
		// EF02: 2 questões só; mesmo zerada, evidência insuficiente.
		fact("ana", "asm_1", 1, "EF02", 0, 1),
		fact("ana", "asm_2", 0, "EF02", 0, 1),
		// EF03: 3 de 4 = 75% → adequado.
		fact("ana", "asm_1", 2, "EF03", 1, 1),
		fact("ana", "asm_2", 1, "EF03", 1, 1),
		fact("ana", "asm_3", 0, "EF03", 1, 2),
	}
	got := Summarize(facts, DefaultCriteria())
	codes := []string{}
	for _, r := range got {
		codes = append(codes, fmt.Sprintf("%s %s %s %.1f%% %dq/%da", r.SkillCode, r.Status, r.Confidence, r.Percent, r.Questions, r.Assessments))
	}
	want := []string{
		"EF01 difficulty medium 25.0% 3q/2a",
		"EF02 insufficient_evidence low 0.0% 2q/2a",
		"EF03 adequate medium 75.0% 3q/3a",
	}
	if !reflect.DeepEqual(codes, want) {
		t.Fatalf("Summarize:\n %q\nquer\n %q", codes, want)
	}
	wantEv := []Evidence{
		{AssessmentID: "asm_1", QuestionID: "q_asm_1_0", ItemIndex: 0, Points: 0, Max: 2, Students: 1},
		{AssessmentID: "asm_1", QuestionID: "q_asm_1_1", ItemIndex: 1, Points: 0, Max: 1, Students: 1},
		{AssessmentID: "asm_2", QuestionID: "q_asm_2_0", ItemIndex: 0, Points: 1, Max: 1, Students: 1},
	}
	if !reflect.DeepEqual(got[0].Evidence, wantEv) {
		t.Fatalf("evidências de EF01:\n %+v\nquer\n %+v", got[0].Evidence, wantEv)
	}
}

// Num grupo, a evidência conta questões distintas, não respostas: 30 alunos
// numa mesma questão continuam sendo uma questão.
func TestSummarizeGroupCountsQuestionsNotAnswers(t *testing.T) {
	var facts []correction.SkillFact
	for s := range 30 {
		facts = append(facts, fact(fmt.Sprintf("stu_%02d", s), "asm_1", 0, "EF01", 0, 1))
	}
	got := Summarize(facts, DefaultCriteria())
	if len(got) != 1 || got[0].Status != StatusInsufficient || got[0].Questions != 1 || got[0].Students != 30 {
		t.Fatalf("turma inteira errou uma questão: %+v", got)
	}
	if ev := got[0].Evidence; len(ev) != 1 || ev[0].Students != 30 || ev[0].Max != 30 {
		t.Fatalf("evidência do grupo: %+v", ev)
	}
}

// Falsificação (aceite da F2-02): uma única resposta errada nunca vira
// "dificuldade identificada", nem hipótese, com qualquer peso de questão e
// com os critérios mais frouxos que a validação aceita.
func TestSingleWrongAnswerNeverFlags(t *testing.T) {
	loosest := Criteria{MinQuestions: 2, MinAssessments: 1, DifficultyBelow: 100, HypothesisBelow: 100, HighQuestions: 2, HighAssessments: 1}
	if err := loosest.Validate(); err != nil {
		t.Fatalf("critérios frouxos deveriam ser válidos: %v", err)
	}
	for _, c := range []Criteria{DefaultCriteria(), loosest} {
		for _, max := range []float64{0.5, 1, 2, 10} {
			got := Summarize([]correction.SkillFact{fact("ana", "asm_1", 0, "EF01", 0, max)}, c)
			if len(got) != 1 || got[0].Status != StatusInsufficient {
				t.Fatalf("uma resposta errada (peso %v, %+v) virou %+v", max, c, got)
			}
		}
	}
}

func TestSummarizeOrderAndEmpty(t *testing.T) {
	if got := Summarize(nil, DefaultCriteria()); len(got) != 0 {
		t.Fatalf("sem fatos: %+v", got)
	}
	var facts []correction.SkillFact
	add := func(code string, points ...float64) {
		for i, p := range points {
			facts = append(facts, fact("ana", fmt.Sprintf("asm_%d", i), 0, code, p, 1))
		}
	}
	add("A_ADEQ", 1, 1, 1)
	add("B_HIP", 1, 1, 0)
	add("C_DIF2", 0, 0, 1)
	add("D_DIF1", 0, 0, 0)
	add("E_INS", 0)
	var order []string
	for _, r := range Summarize(facts, DefaultCriteria()) {
		order = append(order, r.SkillCode)
	}
	if want := []string{"D_DIF1", "C_DIF2", "B_HIP", "E_INS", "A_ADEQ"}; !reflect.DeepEqual(order, want) {
		t.Fatalf("ordem %v, quer %v", order, want)
	}
}

// Questão sem ponto possível (peso zero) não é evidência.
func TestZeroMaxIsNoEvidence(t *testing.T) {
	got := Summarize([]correction.SkillFact{
		fact("ana", "asm_1", 0, "EF01", 0, 0), fact("ana", "asm_2", 0, "EF01", 0, 0), fact("ana", "asm_3", 0, "EF01", 0, 0),
	}, DefaultCriteria())
	if got[0].Status != StatusInsufficient {
		t.Fatalf("peso zero: %+v", got[0])
	}
}

func TestCriteriaValidate(t *testing.T) {
	if err := DefaultCriteria().Validate(); err != nil {
		t.Fatalf("padrão inválido: %v", err)
	}
	if !(Criteria{}).IsZero() || (Criteria{}).OrDefault() != DefaultCriteria() {
		t.Fatal("critério zerado deve virar o padrão")
	}
	bad := map[string]func(*Criteria){
		"uma questão basta":                 func(c *Criteria) { c.MinQuestions = 1 },
		"mais avaliações que questões":      func(c *Criteria) { c.MinAssessments = 4 },
		"corte de dificuldade zero":         func(c *Criteria) { c.DifficultyBelow = 0 },
		"hipótese abaixo da dificuldade":    func(c *Criteria) { c.HypothesisBelow = 40 },
		"hipótese acima de 100":             func(c *Criteria) { c.HypothesisBelow = 101 },
		"confiança alta abaixo do mínimo":   func(c *Criteria) { c.HighQuestions = 2 },
		"avaliações altas abaixo do mínimo": func(c *Criteria) { c.HighAssessments = 1 },
	}
	for name, mut := range bad {
		c := DefaultCriteria()
		mut(&c)
		if err := c.Validate(); err == nil {
			t.Errorf("%s: deveria ser inválido (%+v)", name, c)
		}
	}
}
