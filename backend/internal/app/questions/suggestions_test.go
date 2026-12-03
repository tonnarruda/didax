package questions_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/app/questions"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

// F1-17: habilidade sugerida pela IA só vira habilidade da questão quando o
// professor aceita; a escolhida no briefing já nasce confirmada.
func TestGeneratedSkillsAreSuggestionsUntilAccepted(t *testing.T) {
	svc, _, actor := bnccFixture(t)
	ctx := context.Background()

	// O professor pediu EF05MA03: a IA devolve EF05MA03 (pedida) e nada mais real.
	got, err := svc.Generate(ctx, actor, questions.GenerateInput{Theme: "Frações", Subject: "Matemática", Grade: "5º ano", Count: 1,
		SkillCodes: []string{"EF05MA03"}})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got[0].SkillCodes, []string{"EF05MA03"}) || len(got[0].SuggestedSkillCodes) != 0 {
		t.Fatalf("pedida no briefing: confirmadas %v, sugeridas %v", got[0].SkillCodes, got[0].SuggestedSkillCodes)
	}

	// Sem briefing: vira sugestão, e a questão aparece como "sem habilidade".
	got, err = svc.Generate(ctx, actor, questions.GenerateInput{Theme: "Frações", Subject: "Matemática", Grade: "5º ano", Count: 1})
	if err != nil {
		t.Fatal(err)
	}
	id := got[0].ID
	missing, err := svc.List(ctx, actor, questions.ListFilter{MissingSkills: true})
	if err != nil || len(missing) != 1 || missing[0].ID != id {
		t.Fatalf("questão só com sugestão tem que contar como sem habilidade: %+v, %v", missing, err)
	}

	// Aceitar: a tela manda a habilidade em skill_codes e a tira das sugestões.
	confirmed, none := []string{"EF05MA03"}, []string{}
	accepted, err := svc.Update(ctx, actor, id, questions.UpdateInput{SkillCodes: &confirmed, SuggestedSkillCodes: &none})
	if err != nil || !reflect.DeepEqual(accepted.SkillCodes, confirmed) || len(accepted.SuggestedSkillCodes) != 0 {
		t.Fatalf("aceitar: %+v, %v", accepted, err)
	}

	// Aceitar só mandando skill_codes também tira a sugestão (não fica nos dois lugares).
	got, _ = svc.Generate(ctx, actor, questions.GenerateInput{Theme: "Frações", Subject: "Matemática", Grade: "5º ano", Count: 1})
	only, err := svc.Update(ctx, actor, got[0].ID, questions.UpdateInput{SkillCodes: &confirmed})
	if err != nil || len(only.SuggestedSkillCodes) != 0 {
		t.Fatalf("sugestão aceita continuou como sugestão: %+v, %v", only.SuggestedSkillCodes, err)
	}

	// Descartar: tira das sugestões sem confirmar.
	got, _ = svc.Generate(ctx, actor, questions.GenerateInput{Theme: "Frações", Subject: "Matemática", Grade: "5º ano", Count: 1})
	dismissed, err := svc.Update(ctx, actor, got[0].ID, questions.UpdateInput{SuggestedSkillCodes: &none})
	if err != nil || len(dismissed.SkillCodes) != 0 || len(dismissed.SuggestedSkillCodes) != 0 {
		t.Fatalf("descartar: %+v, %v", dismissed, err)
	}
}

func TestPendingSuggestions(t *testing.T) {
	got := question.PendingSuggestions([]string{"A", "B", "A", "C"}, []string{"B"})
	if !reflect.DeepEqual(got, []string{"A", "C"}) {
		t.Fatalf("PendingSuggestions = %v", got)
	}
	conf, sug := question.SplitAISkills([]string{"A", "B"}, []string{"B"})
	if !reflect.DeepEqual(conf, []string{"B"}) || !reflect.DeepEqual(sug, []string{"A"}) {
		t.Fatalf("SplitAISkills = %v / %v", conf, sug)
	}
}
