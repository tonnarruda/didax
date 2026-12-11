package literacy

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

const studentText = "Era uma vez um menino que morava perto do rio. Ele gostava de “pescar” com o avô todo domingo."

func evalFor(r *Rubric, level, quote string) Evaluation {
	ev := Evaluation{Strengths: []string{"bom começo"}}
	for _, c := range r.Criteria {
		ev.Criteria = append(ev.Criteria, CriterionResult{Key: c.Key, LevelCode: level, Confidence: 0.9,
			Evidence: []Evidence{{Quote: quote, Comment: "x"}}})
	}
	return ev
}

// AV-05: a resposta da IA só entra se casar com a rubrica e com o texto.
func TestBuildEvaluation(t *testing.T) {
	r := twoCriteria()
	if _, err := BuildEvaluation(r, studentText, evalFor(r, LevelAdequado, "Ele gostava de \"pescar\"  com o avô")); err != nil {
		t.Fatalf("citação literal (aspas e espaços normalizados) recusada: %v", err)
	}
	cases := map[string]func(ev *Evaluation){
		"citação inventada": func(ev *Evaluation) { ev.Criteria[0].Evidence[0].Quote = "o menino era muito feliz" },
		"critério faltando": func(ev *Evaluation) { ev.Criteria = ev.Criteria[:1] },
		"critério a mais": func(ev *Evaluation) {
			ev.Criteria = append(ev.Criteria, CriterionResult{Key: "z", LevelCode: LevelInicial})
		},
		"nível inexistente":     func(ev *Evaluation) { ev.Criteria[1].LevelCode = "otimo" },
		"confiança fora de 0-1": func(ev *Evaluation) { ev.Criteria[0].Confidence = 1.4 },
		"critério repetido":     func(ev *Evaluation) { ev.Criteria[1].Key = ev.Criteria[0].Key },
	}
	for name, mut := range cases {
		ev := evalFor(r, LevelAdequado, "menino que morava")
		mut(&ev)
		_, err := BuildEvaluation(r, studentText, ev)
		if _, ok := err.(*InvalidEvaluation); !ok {
			t.Errorf("%s: erro = %v, quer InvalidEvaluation", name, err)
		}
	}
}

func newResult(t *testing.T) (*AssessmentResult, *Rubric) {
	t.Helper()
	r := twoCriteria()
	r.RubricID, r.Version = "rub", 1
	ev, err := BuildEvaluation(r, studentText, evalFor(r, LevelEmDesenvolvimento, "menino que morava"))
	if err != nil {
		t.Fatal(err)
	}
	sub := &Submission{ID: "sub", TenantID: "sch", ActivityID: "act", StudentID: "al"}
	a, err := NewAssessment("as1", sub, &Version{ID: "v1", Number: 1}, r, ev, ModelMetadata{Model: "fake"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	return a, r
}

func TestAssessmentReviewPublishRevise(t *testing.T) {
	now := time.Now()
	a, r := newResult(t)
	if a.Score != 3.3 || a.ReviewStatus != ReviewPending || a.NeedsAttention {
		t.Fatalf("resultado inicial = %v %s %v", a.Score, a.ReviewStatus, a.NeedsAttention)
	}
	fb := "Ótimo começo."
	if err := a.Review(r, ReviewInput{Criteria: []CriterionEdit{{Key: "a", LevelCode: LevelAvancado, Feedback: &fb, KeepEvidence: []int{}}}}, "prof", now); err != nil {
		t.Fatal(err)
	}
	if a.Score != 7.8 || a.Final.Criteria[0].Feedback != fb || len(a.Final.Criteria[0].Evidence) != 0 {
		t.Fatalf("depois da revisão = %v %+v", a.Score, a.Final.Criteria[0])
	}
	if a.AI.Criteria[0].LevelCode != LevelEmDesenvolvimento || len(a.AI.Criteria[0].Evidence) != 1 {
		t.Fatal("a resposta original da IA foi alterada")
	}
	if got := a.ChangedFromAI(); len(got) != 1 || got[0] != "a" {
		t.Fatalf("critérios alterados = %v", got)
	}
	if err := a.Review(r, ReviewInput{Criteria: []CriterionEdit{{Key: "a", LevelCode: "otimo"}}}, "prof", now); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("nível inexistente na revisão = %v", err)
	}
	if err := a.Publish("prof", now); err != nil {
		t.Fatal(err)
	}
	if err := a.Review(r, ReviewInput{}, "prof", now); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("revisar publicada sem motivo = %v", err)
	}
	if err := a.Revise(r, ReviewInput{Criteria: []CriterionEdit{{Key: "b", LevelCode: LevelAvancado}}}, "", "prof", now); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("revisão sem motivo = %v", err)
	}
	if err := a.Revise(r, ReviewInput{Criteria: []CriterionEdit{{Key: "b", LevelCode: LevelAvancado}}}, "erro de digitação", "prof", now); err != nil {
		t.Fatal(err)
	}
	if len(a.Revisions) != 1 || a.Revisions[0].ScoreBefore != 7.8 || a.Score != 10 || a.Revisions[0].ChangedCriteria[0] != "b" {
		t.Fatalf("revisão registrada = %+v nota %v", a.Revisions, a.Score)
	}
}

func TestAssessmentAttention(t *testing.T) {
	r := twoCriteria()
	r.RubricID, r.Version = "rub", 1
	ev := evalFor(r, LevelAdequado, "menino que morava")
	ev.Criteria[0].Confidence = 0.4
	ev.Criteria[1].Insufficient = true
	ev.OffTopic = true
	built, _ := BuildEvaluation(r, studentText, ev)
	a, _ := NewAssessment("as", &Submission{NeedsReview: true}, &Version{}, r, built, ModelMetadata{}, time.Now())
	if !a.NeedsAttention || len(a.AttentionReasons) != 4 {
		t.Fatalf("atenção = %v %v", a.NeedsAttention, a.AttentionReasons)
	}
}

// OB-03: concordância só conta publicadas; critério mudado pelo professor
// não concorda.
func TestAgreement(t *testing.T) {
	now := time.Now()
	same, _ := newResult(t)
	_ = same.Publish("prof", now)
	edited, r := newResult(t)
	_ = edited.Review(r, ReviewInput{Criteria: []CriterionEdit{{Key: "a", LevelCode: LevelAvancado}}}, "prof", now)
	_ = edited.Publish("prof", now)
	pending, _ := newResult(t)

	st := Agreement([]*AssessmentResult{same, edited, pending, nil})
	n := len(same.Final.Criteria)
	if st.Results != 2 || st.Revised != 1 || st.Criteria != 2*n || st.Agreed != 2*n-1 {
		t.Fatalf("concordância = %+v", st)
	}
	if a := st.ByCriterion["a"]; a.Total != 2 || a.Agreed != 1 {
		t.Fatalf("critério a = %+v", a)
	}
	if Agreement(nil).Rate != 0 {
		t.Fatal("sem dados deveria dar 0")
	}
}
