package literacy

import (
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func TestClassifyByMark(t *testing.T) {
	for _, c := range []struct {
		grade     Grade
		correct   int
		wcpm, acc float64
		words     int
		want      ReadingLevel
	}{
		{"EF1", 60, 60, 0.95, 80, LevelFluent}, // PNA: atingir basta
		{"EF1", 60, 59.9, 0.95, 80, LevelDeveloping},
		{"EF2", 65, 65, 0.95, 80, LevelDeveloping}, // CAEd: mais de 65
		{"EF2", 66, 65.1, 0.95, 80, LevelFluent},
		{"EF2", 70, 70, 0.90, 80, LevelDeveloping}, // precisão: acima de 90%
		{"EF3", 70, 90, 0.901, 80, LevelFluent},
		{"EF4", 70, 99.9, 0.99, 80, LevelDeveloping},
		{"EF5", 70, 129, 0.99, 80, LevelDeveloping},
		{"EF5", 70, 130, 0.99, 80, LevelFluent},
		{"EF3", 40, 45, 0.99, 80, LevelDeveloping},
		{"EF3", 40, 44.9, 0.99, 80, LevelBeginner},
		{"EF3", 11, 10, 0.99, 80, LevelPreReader},
		{"EF3", 10, 40, 0.99, 80, LevelPreReader}, // parou na décima palavra
		{"EF3", 8, 95, 1, 8, LevelFluent},         // o texto inteiro tem 8 palavras
	} {
		k, ok := MarkFor(c.grade)
		if got := k.Classify(c.correct, c.wcpm, c.acc, c.words); !ok || got != c.want {
			t.Errorf("%s %v/min %v = %s, quer %s", c.grade, c.wcpm, c.acc, got, c.want)
		}
	}
	for _, g := range []Grade{"EF6", "EF9", "EM1", ""} {
		if _, ok := MarkFor(g); ok {
			t.Errorf("%s não tem referência oficial", g)
		}
	}
}

func measured(g Grade, wcpm, acc float64, score int) (*ReadingAttempt, *ReadingActivity) {
	now := time.Now()
	a := &ReadingActivity{ReadingActivityInput: ReadingActivityInput{Kind: ReadingSimple}, Text: ReadingText{Grade: g, Content: strings.Repeat("O menino foi pescar. ", 20)}}
	at := NewReadingAttempt("rat", "sch", "ra", "al", "Ana", "c", g, now)
	at.Status = ReadingCompleted
	at.Parts = []ReadingPartResult{{Part: PartText, AudioKey: "k", Words: []RecognizedWord{{Text: "o"}, {Text: "medino"}},
		Metrics: &ReadingMetrics{TotalWords: 50, Correct: 48, WCPM: wcpm, Accuracy: acc, Confidence: &ReadingConfidence{Score: score, ReviewBelow: 70, HighFrom: 90}}}}
	return at, a
}

func goodText(l ReadingLevel) DiagnosisText {
	return DiagnosisText{Level: l, Summary: "Lê 70 palavras por minuto.", NextSteps: []string{"Aplaudo a releitura em dupla."}, StudentMessage: "Você leu bem.",
		Difficulties: []DiagnosisPoint{{Text: "Troca n por d.", Words: []string{"Medino"}}}}
}

// A IA não contraria os cortes, não inventa palavra, não sugere transtorno e
// não dá o veredito ao aluno.
func TestApplyDiagnosisChecksTheAI(t *testing.T) {
	now := time.Now()
	for name, c := range map[string]struct {
		change func(*DiagnosisText)
		ok     bool
	}{
		"boa":                {func(*DiagnosisText) {}, true},
		"inconclusiva":       {func(d *DiagnosisText) { d.Level = LevelInconclusive }, true},
		"contraria o corte":  {func(d *DiagnosisText) { d.Level = LevelFluent }, false},
		"sem categoria":      {func(d *DiagnosisText) { d.Level = "" }, false},
		"clínica":            {func(d *DiagnosisText) { d.Summary = "Pode ser Dislexia." }, false},
		"clínica no passo":   {func(d *DiagnosisText) { d.NextSteps = []string{"Investigar déficit de atenção."} }, false},
		"palavra inventada":  {func(d *DiagnosisText) { d.Difficulties[0].Words = []string{"canoa"} }, false},
		"veredito ao aluno":  {func(d *DiagnosisText) { d.StudentMessage = "Você não está apto." }, false},
		"sem próximo passo":  {func(d *DiagnosisText) { d.NextSteps = nil }, false},
		"mensagem em branco": {func(d *DiagnosisText) { d.StudentMessage = " " }, false},
	} {
		at, a := measured("EF3", 70, 0.96, 90)
		if !at.StartDiagnosis("d1", a, now) {
			t.Fatal("deveria pedir a análise")
		}
		out := goodText(LevelDeveloping)
		c.change(&out)
		err := at.ApplyDiagnosis("d1", a, out, now)
		if (err == nil) != c.ok || (err != nil && lessonplan.CodeOf(err) != lessonplan.CodeAIInvalidOutput) {
			t.Errorf("%s: %v", name, err)
		}
		if !c.ok && at.Diagnosis.Status != DiagnosisPending {
			t.Errorf("%s: resposta recusada mudou a leitura", name)
		}
	}
}

func TestDiagnosisNeedsReliableRecording(t *testing.T) {
	now := time.Now()
	at, a := measured("EF3", 95, 0.97, 69)
	if at.StartDiagnosis("d1", a, now) || at.Diagnosis.Level != LevelInconclusive || at.Diagnosis.Verdict() || at.Diagnosis.Apt() {
		t.Fatalf("confiança baixa = %+v", at.Diagnosis)
	}
	if err := at.SetReadingLevel("d1b", LevelBeginner, "p", "ouvi", now); err != nil || at.Diagnosis.Summary != "" || !at.Diagnosis.Verdict() {
		t.Fatalf("%v %+v", err, at.Diagnosis)
	}
	at.Parts[0].Adjusted = true // o professor conferiu
	if !at.StartDiagnosis("d2", a, now) {
		t.Fatal("leitura conferida pelo professor deveria ser analisada")
	}
	if err := at.ApplyDiagnosis("d1", a, goodText(LevelFluent), now); err == nil {
		t.Fatal("aceitou a análise antiga")
	}
	if err := at.Publish("p", now); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("publicou durante a análise: %v", err)
	}
	if err := at.ApplyDiagnosis("d2", a, goodText(LevelFluent), now); err != nil || !at.Diagnosis.Apt() {
		t.Fatalf("%v %+v", err, at.Diagnosis)
	}
	// O professor decide; a mensagem escrita para outra categoria sai.
	if err := at.SetReadingLevel("d3", LevelDeveloping, "p", "", now); err == nil {
		t.Fatal("aceitou sem motivo")
	}
	if err := at.SetReadingLevel("d3", LevelInconclusive, "p", "x", now); err == nil {
		t.Fatal("inconclusivo não é categoria")
	}
	if err := at.SetReadingLevel("d3", LevelDeveloping, "p", "hesitou muito", now); err != nil || at.Diagnosis.Apt() || at.Diagnosis.StudentMessage != "" ||
		at.Adjustments[len(at.Adjustments)-1].Field != "diagnostico" {
		t.Fatalf("%v %+v", err, at.Diagnosis)
	}
}

func TestDiagnosisCautionsAndNoReference(t *testing.T) {
	now := time.Now()
	at, a := measured("EF5", 135, 0.97, 95)
	a.Text = ReadingText{Grade: "EF2", Content: "O menino foi pescar com o avô no rio de manhã."}
	at.StartDiagnosis("d", a, now)
	if len(at.Diagnosis.Cautions) != 2 {
		t.Fatalf("avisos = %q", at.Diagnosis.Cautions)
	}
	at, a = measured("EF3", 70, 0.8, 74)
	at.StartDiagnosis("d", a, now)
	if len(at.Diagnosis.Cautions) != 1 || !strings.Contains(at.Diagnosis.Cautions[0], "74 de 100") {
		t.Fatalf("confiança média sem aviso: %q", at.Diagnosis.Cautions)
	}
	at.Parts[0].Adjusted = true
	if at.StartDiagnosis("d", a, now); len(at.Diagnosis.Cautions) != 0 {
		t.Fatalf("aviso depois de conferida: %q", at.Diagnosis.Cautions)
	}
	at, a = measured("EF6", 135, 0.97, 95)
	if !at.StartDiagnosis("d", a, now) || at.ExpectedLevel(a) != LevelNoReference || at.Diagnosis.Mark != nil {
		t.Fatalf("6º ano = %+v", at.Diagnosis)
	}
	if err := at.ApplyDiagnosis("d", a, goodText(LevelNoReference), now); err != nil || at.Diagnosis.Verdict() {
		t.Fatalf("%v", err)
	}
	// No teste do 2º ano vale o perfil do CAEd.
	at, a = measured("EF2", 40, 0.97, 95)
	for p, want := range map[ReaderProfile]ReadingLevel{PreReader4: LevelPreReader, PreReader1: LevelPreReader, ReaderBeginner: LevelDeveloping, ReaderFluent: LevelFluent} {
		if at.Profile = p; at.ExpectedLevel(a) != want {
			t.Errorf("%s = %s", p, at.ExpectedLevel(a))
		}
	}
}

func TestReanalysisKeepsDiagnosisInVersion(t *testing.T) {
	now := time.Now()
	at, a := measured("EF3", 95, 0.97, 95)
	at.StartDiagnosis("d", a, now)
	if err := at.ApplyDiagnosis("d", a, goodText(LevelFluent), now); err != nil {
		t.Fatal(err)
	}
	if err := at.Reanalyze("p", "ruído", now); err != nil || at.Diagnosis != nil || at.Versions[0].Diagnosis == nil {
		t.Fatalf("%v", err)
	}
	if !at.CancelReanalysis(now) || at.Diagnosis == nil || !at.Diagnosis.Apt() {
		t.Fatal("a versão restaurada perdeu o diagnóstico")
	}
}
