package assessments_test

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/bncc"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// F1-15: códigos BNCC das questões da avaliação conferidos no catálogo.

type inventingAI struct{}

func (inventingAI) GenerateQuestions(_ context.Context, in ports.QuestionGeneration) ([]question.Input, error) {
	out := make([]question.Input, in.Count)
	for i := range out {
		out[i] = question.Input{Prompt: "1/2 = 2/4?", Type: question.TypeTrueFalse, Answer: "true",
			SkillCodes: []string{"ef05ma03", "EF99XX99"}}
	}
	return out, nil
}

func bnccAssessments(t *testing.T) (*assessments.Service, *memrepo.Repo, lessonplan.Actor) {
	t.Helper()
	repo := memrepo.New()
	svc := assessments.New(repo, inventingAI{}, &sys.FixedClock{T: time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)}, &sys.SeqIDGen{}, repo).
		SetCatalog(bncc.New([]bncc.Skill{{Code: "EF05MA03"}, {Code: "EF05MA04"}}))
	return svc, repo, lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
}

func itemWith(codes ...string) assessment.AssessmentItem {
	return assessment.AssessmentItem{Prompt: "1/2 = 2/4?", Type: question.TypeTrueFalse, Answer: "true", Points: 1, SkillCodes: codes}
}

func TestCreateAssessmentChecksItemSkillCodes(t *testing.T) {
	svc, _, actor := bnccAssessments(t)
	ctx := context.Background()
	_, err := svc.Create(ctx, actor, assessments.CreateInput{Title: "Frações", Items: []assessment.AssessmentItem{itemWith("EF05MA03"), itemWith("EF05MA99")}})
	if de, _ := err.(*lessonplan.Error); de == nil || de.Code != lessonplan.CodeValidation || de.Fields[0].Field != "items.1.skill_codes" {
		t.Fatalf("código inexistente na questão 2: err=%v, quer validation em items.1.skill_codes", err)
	}
	in := assessments.CreateInput{Title: "Frações", Items: []assessment.AssessmentItem{itemWith("ef05ma04")}}
	created, err := svc.Create(ctx, actor, in)
	if err != nil || !reflect.DeepEqual(created.Items[0].SkillCodes, []string{"EF05MA04"}) {
		t.Fatalf("grafia oficial: %+v, %v", created, err)
	}
	if in.Items[0].SkillCodes[0] != "ef05ma04" {
		t.Fatal("a checagem alterou o slice de quem chamou")
	}
}

func TestUpdateAssessmentToleratesStoredCodes(t *testing.T) {
	svc, repo, actor := bnccAssessments(t)
	ctx := context.Background()
	legacy, err := assessment.New("asm_legacy", actor.TenantID, actor.UserID,
		assessment.Input{Title: "Antiga", Items: []assessment.AssessmentItem{itemWith("LEGADO01")}}, assessment.OriginManual, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertAssessment(ctx, legacy); err != nil {
		t.Fatal(err)
	}
	title, items := "Antiga revista", []assessment.AssessmentItem{itemWith("LEGADO01")}
	if _, err := svc.Update(ctx, actor, legacy.ID, assessments.UpdateInput{Title: &title, Items: &items}); err != nil {
		t.Fatalf("editar o título foi bloqueado pelo código antigo: %v", err)
	}
	bad := []assessment.AssessmentItem{itemWith("LEGADO01", "EF05MA99")}
	if _, err := svc.Update(ctx, actor, legacy.ID, assessments.UpdateInput{Items: &bad}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("código novo inexistente: err=%v, quer validation", err)
	}
}

func TestGenerateAssessmentDropsInventedCodes(t *testing.T) {
	svc, _, actor := bnccAssessments(t)
	ctx := context.Background()
	if _, err := svc.Generate(ctx, actor, assessments.GenerateInput{Theme: "Frações", Subject: "Matemática", Grade: "5º ano", Count: 1,
		SkillCodes: []string{"EF05MA99"}}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("briefing com código inexistente: err=%v, quer validation", err)
	}
	got, err := svc.Generate(ctx, actor, assessments.GenerateInput{Theme: "Frações", Subject: "Matemática", Grade: "5º ano", Count: 2})
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range got.Items {
		// F1-17: o código real vira sugestão; o inventado some.
		if len(item.SkillCodes) != 0 || !reflect.DeepEqual(item.SuggestedSkillCodes, []string{"EF05MA03"}) {
			t.Fatalf("confirmadas %v, sugeridas %v: quer só EF05MA03 sugerida", item.SkillCodes, item.SuggestedSkillCodes)
		}
	}
}
