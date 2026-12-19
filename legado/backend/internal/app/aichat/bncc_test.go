package aichat

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/bncc"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func realCatalog(t *testing.T) *bncc.Catalog {
	t.Helper()
	cat, err := bncc.Load("../../../data/bncc.json")
	if err != nil {
		t.Fatalf("carregar bncc.json: %v", err)
	}
	return cat
}

func official(t *testing.T, cat *bncc.Catalog, code string) string {
	t.Helper()
	_, desc, ok := cat.SkillDescription(code)
	if !ok {
		t.Fatalf("%s fora do catálogo", code)
	}
	return desc
}

// Resposta real do Claude Haiku 5.5 (rodada QA HAIKU-PROMPTS, 2026-11-27):
// EF05MA06 e EF05MA07 vieram com descrição de outra habilidade.
const haikuReply = `Na BNCC de Matemática do 5º ano, as habilidades ligadas a frações estão no eixo Números. Os códigos que tenho segurança em citar são:

- EF05MA03: identificar e representar frações (próprias, impróprias e mistas), associando-as a partes de um todo, a pontos da reta numérica e a resultados de divisões.
- EF05MA04: identificar frações equivalentes.
- EF05MA05: comparar e ordenar frações de denominadores diferentes e de mesmo numerador, por meio de estratégias diversas.
- EF05MA06: associar a representação decimal de um número racional à representação fracionária com denominadores 10, 100 ou 1000.
- EF05MA07: resolver problemas de adição e subtração de frações com denominadores diferentes.
- EF05MA08: resolver problemas de multiplicação e divisão com números racionais cuja representação decimal é finita.

Se quiser, posso montar um plano de aula sobre uma dessas habilidades.`

// Resposta real do Claude Sonnet 5 na mesma pergunta: negrito e travessão,
// EF05MA04 com o texto de porcentagem (que é da EF05MA06).
const sonnetReply = `No 5º ano, as principais habilidades de Matemática ligadas a frações são:

- **EF05MA03** – Identificar e representar frações (menores e maiores que a unidade) na reta numérica, com foco na equivalência.
- **EF05MA04** – Associar as representações 10%, 20%, 25%, 50% e 100% a frações e aplicar esse conhecimento no cálculo de porcentagens.
- **EF05MA06** – Associar as representações fracionária e decimal dos números racionais.`

func TestGroundSkillsReplacesWrongDescriptions(t *testing.T) {
	cat := realCatalog(t)
	got := groundSkills(haikuReply, cat)

	for _, code := range []string{"EF05MA03", "EF05MA04", "EF05MA05", "EF05MA06", "EF05MA07", "EF05MA08"} {
		want := "- " + code + ": " + official(t, cat, code)
		if !strings.Contains(got, want) {
			t.Errorf("falta a linha oficial de %s:\n%s\n--- resposta ---\n%s", code, want, got)
		}
	}
	// Os textos errados do modelo não podem sobrar.
	for _, wrong := range []string{
		"com denominadores 10, 100 ou 1000",
		"adição e subtração de frações com denominadores diferentes",
		"frações de denominadores diferentes e de mesmo numerador",
	} {
		if strings.Contains(got, wrong) {
			t.Errorf("descrição errada do modelo sobrou: %q", wrong)
		}
	}
	// O texto fora da lista é preservado.
	if !strings.Contains(got, "Se quiser, posso montar um plano de aula") {
		t.Errorf("texto livre perdido:\n%s", got)
	}
}

func TestGroundSkillsKeepsBoldAndDash(t *testing.T) {
	cat := realCatalog(t)
	got := groundSkills(sonnetReply, cat)
	want := "- **EF05MA04**: " + official(t, cat, "EF05MA04")
	if !strings.Contains(got, want) {
		t.Fatalf("linha com negrito não foi corrigida; quer %q em:\n%s", want, got)
	}
	if strings.Contains(got, "10%, 20%, 25%") {
		t.Fatalf("texto de porcentagem trocado sobrou na EF05MA04:\n%s", got)
	}
}

func TestGroundSkillsRemovesInventedCode(t *testing.T) {
	cat := realCatalog(t)
	got := groundSkills("Veja:\n- EF05MA99: uma habilidade inventada\n- EF05MA04: frações", cat)
	if strings.Contains(got, "uma habilidade inventada") {
		t.Fatalf("linha de código inexistente não saiu:\n%s", got)
	}
	if !strings.Contains(got, "Retirei código que não existe na BNCC: EF05MA99.") {
		t.Fatalf("aviso de código retirado ausente:\n%s", got)
	}
	if !strings.Contains(got, "- EF05MA04: "+official(t, cat, "EF05MA04")) {
		t.Fatalf("código válido perdido:\n%s", got)
	}
}

func TestGroundSkillsAppendsOfficialTextForCodesInProse(t *testing.T) {
	cat := realCatalog(t)
	got := groundSkills("A habilidade EF05MA06 fala de frações decimais e a EF05MA98 de outra coisa.", cat)
	if !strings.Contains(got, "Texto oficial da BNCC:\n- EF05MA06: "+official(t, cat, "EF05MA06")) {
		t.Fatalf("bloco oficial ausente:\n%s", got)
	}
	if !strings.Contains(got, "EF05MA98 (código inexistente na BNCC)") {
		t.Fatalf("código inexistente no texto não foi marcado:\n%s", got)
	}
}

func TestGroundSkillsHighSchoolCodeAndNoCodes(t *testing.T) {
	cat := realCatalog(t)
	got := groundSkills("- EM13MAT101: qualquer coisa", cat)
	if want := "- EM13MAT101: " + official(t, cat, "EM13MAT101"); got != want {
		t.Fatalf("código do ensino médio: %q, quer %q", got, want)
	}
	plain := "Peça que cada aluno escreva uma dúvida. Competência CG02 continua igual."
	if got := groundSkills(plain, cat); got != plain {
		t.Fatalf("texto sem habilidade mudou: %q", got)
	}
	if got := groundSkills(haikuReply, nil); got != haikuReply {
		t.Fatal("sem catálogo a resposta deve passar intacta")
	}
}

// fixedChatAI devolve sempre a mesma resposta, para o teste de integração do serviço.
type fixedChatAI struct{ reply string }

func (f fixedChatAI) Chat(context.Context, ports.ChatInput) (string, error) { return f.reply, nil }

func TestPostMessageStoresOfficialBNCCText(t *testing.T) {
	cat := realCatalog(t)
	svc := New(memrepo.New(), nil, fixedChatAI{reply: sonnetReply}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}).SetCatalog(cat)
	actor := lessonplan.Actor{TenantID: "t", UserID: "u", Role: lessonplan.RoleProfessor}
	if _, err := svc.PostMessage(context.Background(), actor, "habilidades de frações do 5º ano?"); err != nil {
		t.Fatalf("PostMessage: %v", err)
	}
	// Relê do repositório: o que fica salvo (e volta para a tela) é o texto oficial.
	thread, err := svc.ListMessages(context.Background(), actor)
	if err != nil {
		t.Fatalf("ListMessages: %v", err)
	}
	last := thread.Messages[len(thread.Messages)-1].Content
	if !strings.Contains(last, official(t, cat, "EF05MA04")) || strings.Contains(last, "10%, 20%, 25%") {
		t.Fatalf("mensagem salva sem o texto oficial:\n%s", last)
	}
}
