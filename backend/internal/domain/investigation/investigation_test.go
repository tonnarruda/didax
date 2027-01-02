package investigation

import (
	"fmt"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

var t0 = time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)

const (
	target = "EF06MA03"
	pre1   = "EF05MA08"
	pre2   = "EF05MA07"
)

func kit(t *testing.T, prereqs ...string) *Kit {
	t.Helper()
	k := &Kit{ID: "kit_1", TenantID: "sch_a", OwnerID: "usr_p", SkillCode: target, Subject: "Matemática", Prerequisites: prereqs, Status: KitDraft}
	add := func(code string, d question.Difficulty, n int) {
		for i := 1; i <= n; i++ {
			if err := k.Add(Question{ID: fmt.Sprintf("%s-%s-%d", code, d, i), SkillCode: code, Difficulty: d, Prompt: "?", Choices: []string{"a", "b", "c", "d"}, Answer: 1}, t0); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, d := range levels {
		add(target, d, PerDifficulty)
	}
	for _, p := range prereqs {
		add(p, question.DifficultyMedium, PerPrerequisite)
	}
	return k
}

func start(t *testing.T, prereqs ...string) *Investigation {
	t.Helper()
	k := kit(t, prereqs...)
	for _, q := range k.Questions {
		if err := k.SetReviewed(q.ID, true, t0); err != nil {
			t.Fatal(err)
		}
	}
	if err := k.Release(t0); err != nil {
		t.Fatal(err)
	}
	x, err := New("inv_1", k, "cls_1", "stu_1", "", "usr_p", "Prof.", nil, t0)
	if err != nil {
		t.Fatal(err)
	}
	return x
}

// play responde na ordem ("c" certo, "e" errado) e devolve o caminho.
func play(t *testing.T, x *Investigation, answers string) []string {
	t.Helper()
	path := []string{}
	for i, a := range answers {
		q := x.Next()
		if q == nil {
			t.Fatalf("acabou na resposta %d de %q: %v", i+1, answers, path)
		}
		path = append(path, q.SkillCode+" "+string(q.Difficulty))
		choice := 0
		if a == 'c' {
			choice = q.Answer
		}
		if ok, err := x.Respond(q.ID, choice, t0); err != nil || !ok {
			t.Fatal(err)
		}
	}
	return path
}

func TestRuleConclusions(t *testing.T) {
	for _, c := range []struct {
		name, answers string
		prereqs       []string
		want          diagnosis.Conclusion
		prereq        string
		end           EndReason
		asked         int
	}{
		{"acerta tudo", "ccc", nil, diagnosis.ConclusionNotConfirmed, "", EndEnough, 3},
		{"dois erros em fácil, sem pré-requisito", "eee", nil, diagnosis.ConclusionConfirmed, "", EndEnough, 3},
		{"erra a habilidade e o pré-requisito", "eeeee", []string{pre1}, diagnosis.ConclusionPrerequisite, pre1, EndEnough, 5},
		{"erra a habilidade, sabe o pré-requisito", "eeecc", []string{pre1}, diagnosis.ConclusionConfirmed, "", EndEnough, 5},
		// Pergunta um de cada; volta ao que errou.
		{"a causa é o segundo pré-requisito", "eee" + "ce" + "e", []string{pre1, pre2}, diagnosis.ConclusionPrerequisite, pre2, EndEnough, 6},
		{"um erro em cada pré-requisito não basta sem o terceiro", "eee" + "ee" + "c", []string{pre1, pre2}, diagnosis.ConclusionConfirmed, "", EndEnough, 6},
		{"oscila até o limite", "eceec", nil, diagnosis.ConclusionInconclusive, "", EndLimit, 5},
	} {
		t.Run(c.name, func(t *testing.T) {
			x := start(t, c.prereqs...)
			path := play(t, x, c.answers)
			if x.Status != StatusDone || x.Conclusion != c.want || x.PrerequisiteCode != c.prereq || x.EndReason != c.end || len(x.Answers) != c.asked {
				t.Fatalf("%s %q %s em %d, caminho %v", x.Conclusion, x.PrerequisiteCode, x.EndReason, len(x.Answers), path)
			}
			if x.RuleVersion != RuleVersion || x.FinishedAt == nil {
				t.Fatalf("encerramento sem registro: %+v", x)
			}
		})
	}
}

// Respostas diferentes levam a questões diferentes, e a dificuldade sobe e desce.
func TestNextQuestionDependsOnTheAnswer(t *testing.T) {
	a, b := start(t), start(t)
	if a.Next().ID != b.Next().ID || a.Next().Difficulty != question.DifficultyMedium {
		t.Fatal("o começo é igual e na dificuldade média")
	}
	play(t, a, "c")
	play(t, b, "e")
	if a.Next().Difficulty != question.DifficultyHard || b.Next().Difficulty != question.DifficultyEasy {
		t.Fatalf("depois do acerto %s, depois do erro %s", a.Next().Difficulty, b.Next().Difficulty)
	}
}

// Qualquer sequência de respostas termina dentro do limite, sem repetir
// questão, e só conclui com o mínimo de evidência.
func TestEveryPathEndsWithinTheLimit(t *testing.T) {
	for n := 0; n < 1<<MaxQuestions; n++ {
		x := start(t, pre1, pre2)
		seen := map[string]bool{}
		for i := 0; x.Next() != nil; i++ {
			if i >= MaxQuestions {
				t.Fatalf("caminho %b passou do limite", n)
			}
			q := x.Next()
			if seen[q.ID] {
				t.Fatalf("questão repetida no caminho %b", n)
			}
			seen[q.ID] = true
			choice := 0
			if n>>i&1 == 1 {
				choice = q.Answer
			}
			if _, err := x.Respond(q.ID, choice, t0); err != nil {
				t.Fatal(err)
			}
		}
		f := x.Finding()
		if f == nil || f.Questions > MaxTarget || (f.Conclusive() && f.Questions < MinTarget) {
			t.Fatalf("caminho %b: %+v", n, f)
		}
	}
}

func TestAnswerIsIdempotentAndOrdered(t *testing.T) {
	x := start(t)
	q := x.Next()
	if _, err := x.Respond(q.ID, 0, t0); err != nil {
		t.Fatal(err)
	}
	// O app mandou de novo depois da queda, até com outra alternativa: vale a primeira.
	if changed, err := x.Respond(q.ID, q.Answer, t0); err != nil || changed || len(x.Answers) != 1 || x.Answers[0].Correct {
		t.Fatalf("repetição: %v %v %+v", changed, err, x.Answers)
	}
	if _, err := x.Respond(target+"-hard-1", 0, t0); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("questão fora da vez: %v", err)
	}
	if _, err := x.Respond(x.Next().ID, 9, t0); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("alternativa inexistente: %v", err)
	}
}

func TestTeacherCloseKeepsAnswers(t *testing.T) {
	x := start(t)
	play(t, x, "ce")
	if err := x.Close(t0); err != nil {
		t.Fatal(err)
	}
	if x.Conclusion != diagnosis.ConclusionInconclusive || x.EndReason != EndTeacher || len(x.Answers) != 2 {
		t.Fatalf("%+v", x)
	}
	if err := x.Close(t0); err == nil {
		t.Fatal("encerrou duas vezes")
	}
	if _, err := x.Respond("outra", 0, t0); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("resposta depois do fim: %v", err)
	}
}

func TestKitReleaseNeedsFullAndReviewedStock(t *testing.T) {
	k := kit(t, pre1)
	if err := k.Release(t0); err == nil {
		t.Fatal("liberou sem revisão")
	}
	for _, q := range k.Questions {
		_ = k.SetReviewed(q.ID, true, t0)
	}
	removed := k.Questions[0].Question
	if err := k.Remove(removed.ID, t0); err != nil {
		t.Fatal(err)
	}
	if err := k.Release(t0); err == nil {
		t.Fatal("liberou com questão faltando")
	}
	if _, err := New("i", k, "c", "s", "", "u", "n", nil, t0); err == nil {
		t.Fatal("iniciou com o conjunto em rascunho")
	}
	if err := k.Add(Question{ID: "x", SkillCode: "EF09MA01", Choices: []string{"a", "b", "c"}}, t0); err == nil {
		t.Fatal("aceitou questão de outra habilidade")
	}
	if err := k.Add(Question{ID: "x", SkillCode: target, Choices: []string{"v", "f"}}, t0); err == nil {
		t.Fatal("aceitou verdadeiro ou falso")
	}
	_ = k.Add(removed, t0)
	_ = k.SetReviewed(removed.ID, true, t0)
	if err := k.Release(t0); err != nil {
		t.Fatal(err)
	}
	if err := k.Remove(removed.ID, t0); err == nil {
		t.Fatal("mudou o conjunto liberado")
	}
	// A questão que o aluno já viu vai para o fim.
	x, err := New("i", k, "c", "s", "", "u", "n", map[string]bool{target + "-medium-1": true}, t0)
	if err != nil || x.Next().ID != target+"-medium-2" {
		t.Fatalf("%v %v", x.Next(), err)
	}
}
