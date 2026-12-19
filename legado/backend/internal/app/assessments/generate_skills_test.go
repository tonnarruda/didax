package assessments_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/bncc"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Toda questão de prova gerada sai com habilidade BNCC da lista oficial do
// recorte, como sugestão para o professor confirmar (F1-17).

// pickingAI faz como o modelo: escolhe o primeiro código da lista oferecida.
type pickingAI struct{ got *ports.QuestionGeneration }

func (a pickingAI) GenerateQuestions(_ context.Context, in ports.QuestionGeneration) ([]question.Input, error) {
	*a.got = in
	out := make([]question.Input, in.Count)
	for i := range out {
		out[i] = question.Input{Prompt: "1/2 = 2/4?", Type: question.TypeTrueFalse, Answer: "true"}
		if len(in.AllowedSkills) > 0 {
			out[i].SkillCodes = []string{in.AllowedSkills[0].Code}
		}
	}
	return out, nil
}

func generateWithCatalog(t *testing.T, subject, grade string) (*ports.QuestionGeneration, []string, []string) {
	return generateWith(t, assessments.GenerateInput{Theme: "frações equivalentes", Subject: subject, Grade: grade, Count: 2})
}

func generateWith(t *testing.T, input assessments.GenerateInput) (*ports.QuestionGeneration, []string, []string) {
	t.Helper()
	cat, err := bncc.Load("../../../data/bncc.json")
	if err != nil {
		t.Fatalf("carregar bncc.json: %v", err)
	}
	var got ports.QuestionGeneration
	repo := memrepo.New()
	svc := assessments.New(repo, pickingAI{&got}, &sys.FixedClock{T: time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)}, &sys.SeqIDGen{}, repo).
		SetCatalog(cat)
	actor := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	created, err := svc.Generate(context.Background(), actor, input)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	var confirmed, suggested []string
	for _, item := range created.Items {
		confirmed = append(confirmed, item.SkillCodes...)
		suggested = append(suggested, item.SuggestedSkillCodes...)
	}
	return &got, confirmed, suggested
}

// QA IA-PROFESSOR A-19 (decisão do Ton, 2026-12-16): a questão que pode ter
// BNCC sai com BNCC. Código que a IA tirou da lista oficial da série entra
// confirmado; antes nascia só sugestão (F1-17) e a prova saía sem BNCC.
func TestGeneratedAssessmentConfirmsOfficialSkillForEveryQuestion(t *testing.T) {
	got, confirmed, suggested := generateWithCatalog(t, "Matemática", "5º ano")
	if len(got.AllowedSkills) == 0 || got.AllowedSkills[0].Code != "EF05MA04" {
		t.Fatalf("lista oferecida à IA: %+v, quer o recorte com EF05MA04 primeiro", got.AllowedSkills)
	}
	if len(confirmed) != 2 || confirmed[0] != "EF05MA04" {
		t.Fatalf("confirmadas = %v, quer uma por questão", confirmed)
	}
	if len(suggested) != 0 {
		t.Fatalf("sugestões = %v: código da lista oficial entra confirmado", suggested)
	}
}

func TestGeneratedAssessmentWithoutBNCCHasNoCode(t *testing.T) {
	got, confirmed, suggested := generateWithCatalog(t, "Inglês", "3º ano")
	if len(got.AllowedSkills) != 0 || len(confirmed)+len(suggested) != 0 {
		t.Fatalf("Inglês 3º ano: lista %v, códigos %v %v; quer nada (a BNCC não tem)", got.AllowedSkills, confirmed, suggested)
	}
}

func TestGeneratedAssessmentSendsRubricAndBindsChosenSkill(t *testing.T) {
	got, confirmed, suggested := generateWith(t, assessments.GenerateInput{
		Theme: "frações", Subject: "Matemática", Grade: "5º ano", Count: 2,
		SkillCodes: []string{"EF05MA03"}, Rubric: "  Cálculo correto (1), justificativa (1)  ",
	})
	if got.Rubric != "Cálculo correto (1), justificativa (1)" {
		t.Fatalf("rubrica no briefing da IA: %q", got.Rubric)
	}
	if len(got.AllowedSkills) != 1 || got.AllowedSkills[0].Code != "EF05MA03" || got.AllowedSkills[0].Description == "" {
		t.Fatalf("lista com a escolha do professor: %+v", got.AllowedSkills)
	}
	// O código pedido no briefing nasce confirmado (F1-17), não sugestão.
	if len(confirmed) != 2 || len(suggested) != 0 {
		t.Fatalf("confirmadas %v, sugeridas %v; quer EF05MA03 confirmada nas duas", confirmed, suggested)
	}
}
