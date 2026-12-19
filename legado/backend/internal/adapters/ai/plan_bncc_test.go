package ai

import (
	"context"
	"encoding/json"
	"github.com/tonnarruda/didax/backend/internal/ports"
	"net/http"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/bncc"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// QA HAIKU-PROMPTS R2: o plano de frações saiu com EF05MA06 (porcentagem).
// A geração passa a levar a lista oficial do recorte, com as habilidades do
// assunto em destaque, logo depois do briefing.
func TestGenerateSendsOfficialScopeWithThemeFirst(t *testing.T) {
	cat, err := bncc.Load("../../../data/bncc.json")
	if err != nil {
		t.Fatalf("carregar bncc.json: %v", err)
	}
	srv, reqs := scriptedServer(t, func(w http.ResponseWriter) { streamToolUse(w, toolName, planToolInputJSON(), "tool_use") })
	c := testClaude(t, srv.URL, 0).SetBNCC(cat)
	if _, err := c.Generate(context.Background(), lessonplan.WizardInput{
		Subject: "Matemática", Grade: "5º ano", Theme: "Frações", DurationMinutes: 50,
	}); err != nil {
		t.Fatalf("Generate: %v", err)
	}
	content := (*reqs)[0].Messages[0].Content
	if len(content) < 2 {
		t.Fatalf("pedido sem o bloco do recorte: %d blocos", len(content))
	}
	var block struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(content[1], &block); err != nil {
		t.Fatalf("bloco 2: %v", err)
	}
	text := block.Text
	related, others, ok := strings.Cut(text, "Demais habilidades do ano e do componente")
	if !ok || !strings.Contains(related, `Relacionadas ao assunto "Frações"`) {
		t.Fatalf("bloco sem as seções esperadas:\n%s", text)
	}
	for _, code := range []string{"EF05MA03", "EF05MA04", "EF05MA05"} {
		if !strings.Contains(related, "- "+code+": ") {
			t.Errorf("%s fora do bloco do assunto", code)
		}
	}
	if !strings.Contains(related, "- EF05MA04: Identificar frações equivalentes.") {
		t.Errorf("texto oficial completo ausente no bloco do assunto")
	}
	if strings.Contains(related, "EF05MA06") || !strings.Contains(others, "- EF05MA06: ") {
		t.Errorf("EF05MA06 (porcentagem) deveria estar só nas demais habilidades")
	}
	if !strings.Contains(text, "código curto de sempre (ex.: CG02, CE-MAT-3)") {
		t.Errorf("bloco sem a regra do código curto das competências (R3: vieram por extenso)")
	}
	if n := strings.Count(text, "\n- EF05MA"); n != 25 {
		t.Errorf("recorte com %d habilidades, quer as 25 de Matemática do 5º ano", n)
	}
}

func TestGenerateWithoutCatalogOrScopeKeepsBriefingOnly(t *testing.T) {
	srv, reqs := scriptedServer(t,
		func(w http.ResponseWriter) { streamToolUse(w, toolName, planToolInputJSON(), "tool_use") },
		func(w http.ResponseWriter) { streamToolUse(w, toolName, planToolInputJSON(), "tool_use") },
	)
	cat, _ := bncc.Load("../../../data/bncc.json")
	in := lessonplan.WizardInput{Subject: "Matemática", Grade: "5º ano", Theme: "Frações", DurationMinutes: 50}
	if _, err := testClaude(t, srv.URL, 0).Generate(context.Background(), in); err != nil {
		t.Fatal(err)
	}
	in.Subject = "Robótica" // componente fora do catálogo: sem lista, plano segue
	if _, err := testClaude(t, srv.URL, 0).SetBNCC(cat).Generate(context.Background(), in); err != nil {
		t.Fatal(err)
	}
	for i, r := range *reqs {
		if n := len(r.Messages[0].Content); n != 1 {
			t.Errorf("pedido %d: %d blocos, quer só o briefing", i+1, n)
		}
	}
}

func TestShorten(t *testing.T) {
	if got := shorten("curto", 10); got != "curto" {
		t.Fatalf("shorten curto = %q", got)
	}
	got := shorten("Resolver e elaborar problemas de adição e subtração com números naturais", 30)
	if !strings.HasSuffix(got, "…") || len([]rune(got)) > 31 || strings.Contains(got, "subtra…") {
		t.Fatalf("shorten = %q", got)
	}
}

// Prod: turma "Infantil 5" recebia na geração as habilidades do 5º ano do
// Fundamental. Na Educação Infantil o recorte é toda a etapa, sem disciplina.
func TestGenerateInfantilSendsOnlyInfantilObjectives(t *testing.T) {
	cat, err := bncc.Load("../../../data/bncc.json")
	if err != nil {
		t.Fatalf("carregar bncc.json: %v", err)
	}
	srv, reqs := scriptedServer(t, func(w http.ResponseWriter) { streamToolUse(w, toolName, planToolInputJSON(), "tool_use") })
	c := testClaude(t, srv.URL, 0).SetBNCC(cat)
	in := lessonplan.WizardInput{Subject: "Matemática", Grade: "Infantil 5", Theme: "Cores", DurationMinutes: 50}.Normalize()
	if _, err := c.Generate(context.Background(), in); err != nil {
		t.Fatalf("Generate: %v", err)
	}
	var block struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal((*reqs)[0].Messages[0].Content[1], &block); err != nil {
		t.Fatalf("bloco 2: %v", err)
	}
	if !strings.Contains(block.Text, "Educação Infantil (Infantil 5)") {
		t.Fatalf("bloco sem a etapa Infantil:\n%.400s", block.Text)
	}
	if strings.Contains(block.Text, "- EF") {
		t.Fatalf("bloco do Infantil trouxe habilidade do Fundamental")
	}
	if !strings.Contains(block.Text, "A turma é do grupo EI03") {
		t.Fatalf("bloco sem o grupo da turma")
	}
	if !strings.Contains(block.Text, "- EI03EO01:") || !strings.Contains(block.Text, "- EI01CG01:") {
		t.Fatalf("bloco sem os objetivos do Infantil")
	}
}

// QA IA-PROFESSOR A-08: "Ciclo da água" no 6º ano de Ciências não tem
// habilidade que trate do assunto; EF06CI01 (misturas, "água e sal") casava
// só pela palavra "água" e era destacada como relacionada.
func TestRelatedSkillsNeedEveryThemeWord(t *testing.T) {
	if got := ports.ThemeStems("Ciclo da água"); strings.Join(got, ",") != "cicl,agua" {
		t.Fatalf("radicais = %v", got)
	}
	misturas := "Classificar como homogênea ou heterogênea a mistura de dois ou mais materiais (água e sal, água e óleo, água e areia etc.)."
	if ports.MentionsAll(misturas, ports.ThemeStems("Ciclo da água")) {
		t.Error("EF06CI01 não trata do ciclo da água")
	}
	ciclo := "Aplicar os conhecimentos sobre as mudanças de estado físico da água para explicar o ciclo hidrológico."
	if !ports.MentionsAll(ciclo, ports.ThemeStems("Ciclo da água")) {
		t.Error("EF05CI02 trata do ciclo da água")
	}
	if !ports.MentionsAll("Identificar frações equivalentes.", ports.ThemeStems("Frações equivalentes")) {
		t.Error("EF05MA04 trata de frações equivalentes")
	}
}

// A-08/A-19: a série trata do assunto quando cada palavra dele aparece em
// alguma habilidade do recorte, não necessariamente na mesma.
func TestRelatedSkillsCoverage(t *testing.T) {
	cat, err := bncc.Load("../../../data/bncc.json")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		subject, grade, theme string
		covered               bool
		first                 string
	}{
		{"Matemática", "7º ano", "Razão e proporção", true, ""},
		{"Matemática", "6º ano", "Frações equivalentes", true, "EF06MA07"},
		{"Ciências", "6º ano", "Ciclo da água", false, ""},
	}
	for _, tc := range cases {
		all := cat.SearchSkills("", "", tc.subject, tc.grade, 150)
		rel, covered := ports.RelatedSkills(all, tc.theme)
		if covered != tc.covered {
			t.Errorf("%s: coberto = %v, quer %v", tc.theme, covered, tc.covered)
		}
		if tc.first != "" && (len(rel) == 0 || rel[0].Code != tc.first) {
			t.Errorf("%s: primeira relacionada = %v, quer %s", tc.theme, rel, tc.first)
		}
		if !covered && len(rel) != 0 {
			t.Errorf("%s: sem cobertura não pode ter relacionadas: %v", tc.theme, rel)
		}
	}
}
