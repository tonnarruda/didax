package ports_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/bncc"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Toda questão gerada sai com habilidade BNCC da lista oficial do recorte.

func realCatalog(t *testing.T) *bncc.Catalog {
	t.Helper()
	c, err := bncc.Load("../../data/bncc.json")
	if err != nil {
		t.Fatalf("carregar bncc.json: %v", err)
	}
	return c
}

func TestSkillOptionsForPutsThemeFirstAndCoversTheGrade(t *testing.T) {
	got := ports.SkillOptionsFor(realCatalog(t), "frações equivalentes", "Matemática", "5º ano")
	if len(got) < 10 {
		t.Fatalf("Matemática 5º ano: %d habilidades, quer o recorte inteiro", len(got))
	}
	if got[0].Code != "EF05MA04" || got[0].Description == "" {
		t.Fatalf("primeira = %+v, quer EF05MA04 (frações equivalentes) com descrição", got[0])
	}
	seen := map[string]bool{}
	for _, s := range got {
		if seen[s.Code] {
			t.Fatalf("código repetido na lista: %s", s.Code)
		}
		seen[s.Code] = true
		if !strings.HasPrefix(s.Code, "EF05MA") {
			t.Fatalf("fora do recorte: %s", s.Code)
		}
	}
}

func TestSkillOptionsForIsEmptyWithoutBNCC(t *testing.T) {
	cat := realCatalog(t)
	// Inglês só começa no 6º ano; Robótica não está na BNCC.
	for _, c := range [][2]string{{"Inglês", "3º ano"}, {"Robótica", "5º ano"}} {
		if got := ports.SkillOptionsFor(cat, "cores", c[0], c[1]); len(got) != 0 {
			t.Fatalf("%s %s: %d habilidades, quer nenhuma", c[0], c[1], len(got))
		}
	}
	// Catálogo que só confere código (sem busca) não oferece lista.
	if got := ports.SkillOptionsFor(describeOnly{cat}, "frações", "Matemática", "5º ano"); got != nil {
		t.Fatalf("sem BNCCSearcher: %v, quer nil", got)
	}
}

func TestMissingSkills(t *testing.T) {
	in := ports.QuestionGeneration{AllowedSkills: []ports.SkillOption{{Code: "EF05MA03", Related: true}, {Code: "EF05MA04"}}}
	items := []question.Input{
		{SkillCodes: []string{"ef05ma04"}},             // grafia diferente conta
		{SkillCodes: nil},                              // sem código
		{SkillCodes: []string{"EF06MA01"}},             // código de fora da lista
		{SkillCodes: []string{"EF99XX99", "EF05MA03"}}, // um da lista basta
	}
	if got := in.MissingSkills(items); !reflect.DeepEqual(got, []int{2, 3}) {
		t.Fatalf("faltando = %v, quer [2 3]", got)
	}
	// QA IA-PROFESSOR A-19: nenhuma habilidade da série cita o assunto: a
	// regra não força código (a IA não chuta uma habilidade de outro conteúdo).
	offTopic := ports.QuestionGeneration{AllowedSkills: []ports.SkillOption{{Code: "EF06CI01"}, {Code: "EF06CI02"}}}
	if got := offTopic.MissingSkills(items); got != nil {
		t.Fatalf("sem habilidade relacionada: %v, quer nada faltando", got)
	}
	// O código pedido pelo professor também vale.
	asked := ports.QuestionGeneration{SkillCodes: []string{"EF06MA01"}}
	if got := asked.MissingSkills(items[2:3]); got != nil {
		t.Fatalf("código do briefing: %v, quer nada faltando", got)
	}
	// Com habilidade escolhida, a prova fica presa a ela: outro código da
	// série, mesmo oficial, não basta.
	chosen := ports.QuestionGeneration{
		SkillCodes:    []string{"EF05MA04"},
		AllowedSkills: []ports.SkillOption{{Code: "EF05MA03"}, {Code: "EF05MA04"}},
	}
	if got := chosen.MissingSkills(items); !reflect.DeepEqual(got, []int{2, 3, 4}) {
		t.Fatalf("presa à escolha do professor: faltando = %v, quer [2 3 4]", got)
	}
	// Sem lista nem código pedido (recorte sem BNCC), a regra não vale.
	if got := (ports.QuestionGeneration{}).MissingSkills(items); got != nil {
		t.Fatalf("sem BNCC no recorte: %v, quer nada faltando", got)
	}
}

// describeOnly esconde a busca do catálogo: só confere código.
type describeOnly struct{ c *bncc.Catalog }

func (d describeOnly) SkillDescription(code string) (string, string, bool) {
	return d.c.SkillDescription(code)
}

func TestSkillOptionsForBriefingUsesTeacherChoiceWithDescription(t *testing.T) {
	got := ports.SkillOptionsForBriefing(realCatalog(t), []string{"ef05ma03"}, "frações", "Matemática", "5º ano")
	if len(got) != 1 || got[0].Code != "EF05MA03" || got[0].Description == "" {
		t.Fatalf("escolha do professor: %+v, quer só EF05MA03 com a descrição oficial", got)
	}
}

func TestDifficultyMismatch(t *testing.T) {
	easyHard := ports.QuestionGeneration{Difficulties: []question.Difficulty{question.DifficultyEasy, question.DifficultyHard}}
	mixed := []question.Input{{Difficulty: question.DifficultyEasy}, {Difficulty: question.DifficultyHard}, {Difficulty: question.DifficultyEasy}}
	if got := easyHard.DifficultyMismatch(mixed); got != "" {
		t.Fatalf("distribuição certa: %q", got)
	}
	allMedium := []question.Input{{Difficulty: question.DifficultyMedium}, {Difficulty: question.DifficultyMedium}}
	if got := easyHard.DifficultyMismatch(allMedium); got != "as questões 1, 2 estão fora das dificuldades pedidas; nenhuma questão easy, hard" {
		t.Fatalf("tudo médio com fácil e difícil pedidos: %q", got)
	}
	onlyEasy := []question.Input{{Difficulty: question.DifficultyEasy}, {Difficulty: question.DifficultyEasy}}
	if got := easyHard.DifficultyMismatch(onlyEasy); got != "nenhuma questão hard" {
		t.Fatalf("faltou difícil: %q", got)
	}
	// Uma questão só não cobre duas dificuldades: só se confere o que está fora.
	if got := easyHard.DifficultyMismatch(onlyEasy[:1]); got != "" {
		t.Fatalf("uma questão, duas dificuldades: %q", got)
	}
	// Sem dificuldade pedida, vale médio.
	if got := (ports.QuestionGeneration{}).DifficultyMismatch(allMedium); got != "" {
		t.Fatalf("padrão médio: %q", got)
	}
}
