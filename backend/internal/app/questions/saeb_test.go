package questions_test

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/bncc"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/adapters/saeb"
	"github.com/tonnarruda/didax/backend/internal/app/questions"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// SPEC-022 SA-02 e SA-04: descritores do Saeb na questão.

var saebTestCatalog = saeb.New([]saeb.Descriptor{
	{Code: "5N1.1", Grade: 5, Component: "MT", Description: "Escrever números racionais."},
	{Code: "5N2.1", Grade: 5, Component: "MT", Description: "Resolver problemas de adição."},
	{Code: "9A1.1", Grade: 9, Component: "MT", Description: "Resolver uma equação de 1º grau."},
	{Code: "5LP-L.R1", Grade: 5, Component: "LP", Description: "Identificar a ideia central do texto."},
})

// saebAI devolve um descritor real (em minúsculas), um inventado e um código
// BNCC no lugar errado, e guarda o briefing recebido.
type saebAI struct{ got *ports.QuestionGeneration }

func (a saebAI) GenerateQuestions(_ context.Context, in ports.QuestionGeneration) ([]question.Input, error) {
	*a.got = in
	out := make([]question.Input, in.Count)
	for i := range out {
		out[i] = question.Input{Prompt: "Quanto é 1/2 + 1/4?", Type: question.TypeOpen, Answer: "3/4",
			SkillCodes: []string{"EF05MA03"}, SaebCodes: []string{"5n2.1", "5N9.9", "EF05MA03"}}
	}
	return out, nil
}

func saebFixture(t *testing.T, ai ports.QuestionAI) (*questions.Service, lessonplan.Actor) {
	t.Helper()
	svc := questions.New(memrepo.New(), ai, &sys.FixedClock{T: time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)}, &sys.SeqIDGen{}).
		SetCatalog(bncc.New([]bncc.Skill{{Code: "EF05MA03"}})).
		SetSaebCatalog(saebTestCatalog)
	return svc, lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
}

func TestCreateQuestionChecksSaebCodes(t *testing.T) {
	svc, actor := saebFixture(t, nil)
	ctx := context.Background()

	in := newQuestion("EF05MA03")
	in.SaebCodes = []string{"5N9.9"}
	_, err := svc.Create(ctx, actor, in)
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("descritor inexistente: err=%v, quer validation", err)
	}

	// Código BNCC não vale como descritor do Saeb: listas diferentes.
	in.SaebCodes = []string{"EF05MA03"}
	if _, err := svc.Create(ctx, actor, in); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("código BNCC aceito como descritor Saeb: err=%v", err)
	}

	in.SaebCodes = []string{" 5n1.1", "5N1.1"}
	created, err := svc.Create(ctx, actor, in)
	if err != nil || !reflect.DeepEqual(created.SaebCodes, []string{"5N1.1"}) {
		t.Fatalf("grafia oficial e sem repetição: %+v, %v", created, err)
	}
	if !reflect.DeepEqual(created.SkillCodes, []string{"EF05MA03"}) {
		t.Fatalf("BNCC não pode mudar com o Saeb: %v", created.SkillCodes)
	}

	// Editar outra coisa mantém o descritor; trocar por um inválido falha.
	bad := []string{"5N9.9"}
	if _, err := svc.Update(ctx, actor, created.ID, questions.UpdateInput{SaebCodes: &bad}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("update com descritor inexistente: %v", err)
	}
	prompt := "Escreva 0,5 por extenso."
	kept, err := svc.Update(ctx, actor, created.ID, questions.UpdateInput{Prompt: &prompt})
	if err != nil || !reflect.DeepEqual(kept.SaebCodes, []string{"5N1.1"}) {
		t.Fatalf("editar o enunciado apagou o descritor: %+v, %v", kept, err)
	}
}

func TestGeneratedSaebIsSuggestionOnly(t *testing.T) {
	var briefing ports.QuestionGeneration
	svc, actor := saebFixture(t, saebAI{got: &briefing})
	ctx := context.Background()

	got, err := svc.Generate(ctx, actor, questions.GenerateInput{Theme: "Frações", Subject: "Matemática", Grade: "4º ano", Count: 1})
	if err != nil {
		t.Fatal(err)
	}
	// 4º ano usa a matriz do 5º: só os descritores de Matemática do 5º vão à IA.
	var offered []string
	for _, o := range briefing.AllowedSaeb {
		offered = append(offered, o.Code)
	}
	if !reflect.DeepEqual(offered, []string{"5N1.1", "5N2.1"}) {
		t.Fatalf("descritores oferecidos à IA = %v", offered)
	}
	q := got[0]
	if len(q.SaebCodes) != 0 {
		t.Fatalf("descritor da IA não pode nascer confirmado: %v", q.SaebCodes)
	}
	if !reflect.DeepEqual(q.SuggestedSaebCodes, []string{"5N2.1"}) {
		t.Fatalf("sugestão = %v, quer só o descritor real, na grafia oficial", q.SuggestedSaebCodes)
	}

	// Aceitar: vai para saeb_codes e sai das sugestões.
	accept := []string{"5N2.1"}
	accepted, err := svc.Update(ctx, actor, q.ID, questions.UpdateInput{SaebCodes: &accept})
	if err != nil || !reflect.DeepEqual(accepted.SaebCodes, accept) || len(accepted.SuggestedSaebCodes) != 0 {
		t.Fatalf("aceitar: %+v, %v", accepted, err)
	}

	// Ensino Médio: o Saeb alinhado à BNCC não tem matriz, nada vai à IA.
	if _, err := svc.Generate(ctx, actor, questions.GenerateInput{Theme: "Funções", Subject: "Matemática", Grade: "1º ano EM", Count: 1}); err != nil {
		t.Fatal(err)
	}
	if len(briefing.AllowedSaeb) != 0 {
		t.Fatalf("Ensino Médio recebeu descritores: %v", briefing.AllowedSaeb)
	}
}

// Sem catálogo do Saeb (arquivo ausente), nada é conferido nem sugerido.
func TestSaebOffWithoutCatalog(t *testing.T) {
	var briefing ports.QuestionGeneration
	svc := questions.New(memrepo.New(), saebAI{got: &briefing}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	got, err := svc.Generate(context.Background(), actor, questions.GenerateInput{Theme: "Frações", Subject: "Matemática", Grade: "5º ano", Count: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(briefing.AllowedSaeb) != 0 || len(got[0].SuggestedSaebCodes) != 0 || len(got[0].SaebCodes) != 0 {
		t.Fatalf("Saeb sem catálogo: oferecidos %v, sugeridos %v", briefing.AllowedSaeb, got[0].SuggestedSaebCodes)
	}
}
