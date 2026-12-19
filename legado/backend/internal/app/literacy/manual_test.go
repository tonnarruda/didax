package literacy

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

// D-19: o professor corrige sem IA, pela rubrica da atividade.
func TestManualAssessment(t *testing.T) {
	ctx := context.Background()
	f := newFlow(t)
	sub := f.submit(t, "al1")
	form, err := f.s.GetManualForm(ctx, prof, sub.ID)
	if err != nil || form.Text != texto || len(form.Rubric.Criteria) == 0 {
		t.Fatalf("tela manual = %+v %v", form, err)
	}
	if _, err := f.s.GetManualForm(ctx, student("al1"), sub.ID); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("aluno abre a correção manual = %v", err)
	}
	all := func(level string) []lit.CriterionResult {
		out := []lit.CriterionResult{}
		for _, c := range form.Rubric.Criteria {
			out = append(out, lit.CriterionResult{Key: c.Key, LevelCode: level, Feedback: "Bom trabalho neste ponto."})
		}
		return out
	}
	// Faltou um critério: recusa.
	missing := all(form.Rubric.Criteria[0].Levels[1].Code)[1:]
	if _, err := f.s.SaveManualAssessment(ctx, prof, sub.ID, ManualInput{Criteria: missing, Publish: true}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("critério faltando = %v", err)
	}
	res, err := f.s.SaveManualAssessment(ctx, prof, sub.ID, ManualInput{Criteria: all(form.Rubric.Criteria[0].Levels[2].Code), Strengths: []string{" Boa ideia ", ""},
		TeacherComment: "Parabéns.", Publish: true})
	if err != nil || !res.Manual || res.ReviewStatus != lit.ReviewPublished || res.TeacherComment != "Parabéns." || len(res.Final.Strengths) != 1 {
		t.Fatalf("correção manual = %+v %v", res, err)
	}
	got, _ := f.repo.FindWritingSubmission(ctx, "sch_a", sub.ID)
	if got.Status != lit.SubmissionCompleted {
		t.Fatalf("produção depois da correção manual = %s", got.Status)
	}
	if st := lit.Agreement([]*lit.AssessmentResult{res}); st.Results != 0 {
		t.Fatalf("correção manual entrou na concordância professor × IA: %+v", st)
	}
	// Já corrigida: não corrige de novo por aqui.
	if _, err := f.s.SaveManualAssessment(ctx, prof, sub.ID, ManualInput{Criteria: all(form.Rubric.Criteria[0].Levels[2].Code)}); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("corrigir duas vezes = %v", err)
	}
	// Com a IA trabalhando: espera.
	other := f.submit(t, "al2")
	if _, err := f.s.CorrectWithAI(ctx, prof, []string{other.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.GetManualForm(ctx, prof, other.ID); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("manual com a IA na fila = %v", err)
	}
}

// D-19: redação por foto que a IA não leu é corrigida olhando a foto (versão sem texto).
func TestManualAssessmentPhotoOnly(t *testing.T) {
	ctx := context.Background()
	f, _ := handwritingFlow(t)
	sub, _ := f.s.OpenSubmission(ctx, student("al1"), f.act.ID)
	if _, err := f.s.UploadHandwriting(ctx, student("al1"), sub.ID, []UploadFile{{Data: page(t, 1100, 1400)}}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.Submit(ctx, student("al1"), sub.ID); err != nil {
		t.Fatal(err)
	}
	form, err := f.s.GetManualForm(ctx, prof, sub.ID)
	if err != nil || form.Text != "" {
		t.Fatalf("tela manual da foto = %+v %v", form, err)
	}
	crit := []lit.CriterionResult{}
	for _, c := range form.Rubric.Criteria {
		crit = append(crit, lit.CriterionResult{Key: c.Key, LevelCode: c.Levels[0].Code})
	}
	res, err := f.s.SaveManualAssessment(ctx, prof, sub.ID, ManualInput{Criteria: crit})
	if err != nil || res.ReviewStatus != lit.ReviewPending {
		t.Fatalf("salvar sem publicar = %+v %v", res, err)
	}
	v, err := f.repo.FindWritingVersion(ctx, "sch_a", res.VersionID)
	if err != nil || v.Source != lit.SourcePhoto || v.Content != "" {
		t.Fatalf("versão da foto = %+v %v", v, err)
	}
}

// D-19: a IA corrigiu, mas o professor prefere corrigir à mão. A correção
// continua uma só (uma por versão); a resposta da IA fica guardada.
func TestManualReplacesAISuggestion(t *testing.T) {
	ctx := context.Background()
	f := newFlow(t)
	sub := f.submit(t, "al1")
	f.drain(t)
	pending, err := f.s.PendingReviews(ctx, prof)
	if err != nil || len(pending) != 1 {
		t.Fatalf("correção da IA = %d %v", len(pending), err)
	}
	ai := pending[0].Result
	form, err := f.s.GetManualForm(ctx, prof, sub.ID)
	if err != nil {
		t.Fatalf("corrigir à mão depois da IA = %v", err)
	}
	crit := []lit.CriterionResult{}
	for _, c := range form.Rubric.Criteria {
		crit = append(crit, lit.CriterionResult{Key: c.Key, LevelCode: c.Levels[len(c.Levels)-1].Code, Feedback: "Ótimo."})
	}
	res, err := f.s.SaveManualAssessment(ctx, prof, sub.ID, ManualInput{Criteria: crit, Publish: true})
	if err != nil || res.ID != ai.ID || !res.Manual || res.ReviewStatus != lit.ReviewPublished {
		t.Fatalf("manual no lugar da IA = %+v %v", res, err)
	}
	if len(res.AI.Criteria) == 0 || res.AI.Criteria[0].LevelCode == res.Final.Criteria[0].LevelCode && res.AI.Criteria[0].Feedback == "Ótimo." {
		t.Fatalf("a resposta da IA não ficou guardada: %+v", res.AI.Criteria)
	}
	if again, _ := f.s.PendingReviews(ctx, prof); len(again) != 0 {
		t.Fatalf("continua pendente depois de publicar: %d", len(again))
	}
}
