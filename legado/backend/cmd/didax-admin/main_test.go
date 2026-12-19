package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

type harness struct {
	repo   *memrepo.Repo
	dir    string
	stdout *bytes.Buffer
	stderr *bytes.Buffer
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	t.Setenv("APP_BASE_URL", "")
	return &harness{repo: memrepo.New(), dir: t.TempDir(), stdout: &bytes.Buffer{}, stderr: &bytes.Buffer{}}
}

func (h *harness) run(args ...string) int {
	h.stdout.Reset()
	h.stderr.Reset()
	c := cli{
		stdout: h.stdout, stderr: h.stderr,
		connect: func(context.Context) (*backoffice.Service, func(), error) {
			return newService(h.repo), func() {}, nil
		},
		now: func() time.Time { return time.Date(2026, 11, 10, 9, 0, 0, 0, time.UTC) },
	}
	return c.run(context.Background(), args)
}

func (h *harness) file(t *testing.T, name, content string) string {
	t.Helper()
	p := filepath.Join(h.dir, name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// CL-05: erro de uso → 2.
func TestUsageErrors(t *testing.T) {
	h := newHarness(t)
	cases := [][]string{
		{},
		{"desconhecido"},
		{"school"},
		{"school", "apagar"},
		{"school", "create", "--id", "sch_a"},
		{"school", "create", "--id", "sch_a", "--name", "A", "extra"},
		{"school", "create", "--bogus"},
		{"import", "--school", "sch_a"},
		{"import", "--users", "x.csv"},
		{"invite"},
		{"invite", "--login", "a@b.c", "--base-url", "ftp://x"},
		{"user"},
		{"user", "remove", "--login", "x"},
		{"user", "disable"},
	}
	for _, args := range cases {
		if code := h.run(args...); code != exitUsage {
			t.Errorf("%v → %d, quer %d (stderr: %s)", args, code, exitUsage, h.stderr)
		}
	}
	if code := h.run("help"); code != exitOK || !strings.Contains(h.stdout.String(), "didax-admin") {
		t.Errorf("help = %d", code)
	}
}

// SC-02, CL-02.
func TestSchoolCommands(t *testing.T) {
	h := newHarness(t)
	if code := h.run(schoolArgs("sch_a", "Escola A", 1)...); code != exitOK {
		t.Fatalf("create = %d %s", code, h.stderr)
	}
	if code := h.run(schoolArgs("sch_a", "De novo", 2)...); code != exitError {
		t.Fatalf("duplicada = %d", code)
	}
	if code := h.run("school", "suspend", "--id", "sch_a"); code != exitOK || !strings.Contains(h.stdout.String(), "suspended") {
		t.Fatalf("suspend = %d %s", code, h.stdout)
	}
	if !strings.Contains(h.stdout.String(), "15 minutos") {
		t.Error("suspender deveria avisar do prazo do access token (SC-05)")
	}
	if code := h.run("school", "list"); code != exitOK || !strings.Contains(h.stdout.String(), "sch_a") || !strings.Contains(h.stdout.String(), "suspended") {
		t.Fatalf("list = %d %s", code, h.stdout)
	}
	if code := h.run("school", "activate", "--id", "sch_a"); code != exitOK || !strings.Contains(h.stdout.String(), "active") {
		t.Fatalf("activate = %d %s", code, h.stdout)
	}
	if code := h.run("school", "activate", "--id", "sch_x"); code != exitError {
		t.Fatalf("escola inexistente = %d", code)
	}
}

// IM-04, IM-13, CL-03: dry-run, depois importação com arquivo de convites.
// US-06.
func TestUserCommands(t *testing.T) {
	h := newHarness(t)
	h.run(schoolArgs("sch_a", "Escola A", 1)...)
	// A importação saiu (SPEC-025): a pessoa entra pendente direto no diretório.
	if err := h.repo.InsertUser(context.Background(), &domainid.User{ID: "usr_marcia", Name: "Márcia", Email: "marcia@escola.com",
		Username: "marcia", Role: lessonplan.RoleProfessor, TenantID: "sch_a", Status: domainid.StatusPending}); err != nil {
		t.Fatal(err)
	}
	if code := h.run("user", "disable", "--login", "marcia@escola.com"); code != exitOK || !strings.Contains(h.stdout.String(), "disabled") {
		t.Fatalf("disable = %d %s", code, h.stdout)
	}
	if code := h.run("user", "enable", "--login", "marcia@escola.com"); code != exitOK || !strings.Contains(h.stdout.String(), "pending") {
		t.Fatalf("enable sem senha = %d %s", code, h.stdout)
	}
	if !strings.Contains(h.stdout.String(), "didax-admin invite") {
		t.Errorf("enable de pendente deveria orientar a gerar convite: %s", h.stdout)
	}
	if code := h.run("user", "disable", "--login", "ninguem@x.com"); code != exitError {
		t.Fatalf("login inexistente = %d", code)
	}
}

func TestNormalizeBaseURL(t *testing.T) {
	ok := map[string]string{
		"https://app.didax.com.br":    "https://app.didax.com.br",
		" https://app.didax.com.br/ ": "https://app.didax.com.br",
		"http://localhost:5173":       "http://localhost:5173",
	}
	for in, want := range ok {
		got, err := normalizeBaseURL(in)
		if err != nil || got != want {
			t.Errorf("normalizeBaseURL(%q) = %q, %v", in, got, err)
		}
	}
	for _, in := range []string{"", "app.didax.com.br", "javascript:alert(1)", "https://"} {
		if _, err := normalizeBaseURL(in); err == nil {
			t.Errorf("%q deveria ser recusada", in)
		}
	}
	if inviteLink("https://x", "abc") != "https://x/convite#token=abc" {
		t.Error("link fora do formato IV-09")
	}
}

// Regressão (auditoria #4, IM-13): arquivo de saída já existente com 0644
// passa a 0600; erro de validação não deixa arquivo vazio para trás.
// schoolArgs monta "school create" com cadastro completo e CNPJ válido por seed.
func schoolArgs(id, name string, seed int) []string {
	base := fmt.Sprintf("11222333%04d", seed)
	return []string{"school", "create", "--id", id, "--name", name,
		"--legal-name", name + " Ltda", "--cnpj", base + school.CNPJCheckDigits(base),
		"--cep", "01310-100", "--street", "Av. Paulista", "--number", "1000",
		"--district", "Bela Vista", "--city", "São Paulo", "--uf", "SP",
		"--contact-name", "Diretora", "--contact-email", "direcao@escola.com.br", "--contact-phone", "11988887777"}
}

// BO-11 pela CLI: cadastro incompleto e CNPJ repetido são recusados.

func TestSchoolCreateRequiresCompleteProfile(t *testing.T) {
	h := newHarness(t)
	args := schoolArgs("sch_a", "Escola A", 1)
	incompleto := append([]string{}, args[:len(args)-2]...) // sem telefone
	if code := h.run(incompleto...); code != exitError || !strings.Contains(h.stderr.String(), "telefone do responsável") {
		t.Fatalf("sem telefone = %d %s", code, h.stderr)
	}
	if code := h.run(args...); code != exitOK || !strings.Contains(h.stdout.String(), "CNPJ 11.222.333/0001-") {
		t.Fatalf("completo = %d %s %s", code, h.stdout, h.stderr)
	}
	outro := schoolArgs("sch_b", "Escola B", 1) // mesmo CNPJ
	if code := h.run(outro...); code != exitError || !strings.Contains(h.stderr.String(), "CNPJ") {
		t.Fatalf("CNPJ repetido = %d %s", code, h.stderr)
	}
}

type fakeSanitizer struct {
	applied bool
}

func (f *fakeSanitizer) SanitizeSkillCodes(_ context.Context, cat ports.SkillCatalog, apply bool) ([]ports.SkillCodeFinding, error) {
	f.applied = apply
	official, _, _ := cat.SkillDescription("ef05ma03")
	return []ports.SkillCodeFinding{
		{TenantID: "sch_a", Kind: "question", ID: "q_1", Item: -1, Before: []string{"ef05ma03"}, After: []string{official}, Changed: true},
		{TenantID: "sch_a", Kind: "assessment", ID: "asm_1", Item: 1, Before: []string{"LEGADO01"}, After: []string{"LEGADO01"}, Unknown: []string{"LEGADO01"}},
	}, nil
}

func TestBNCCAuditAndFix(t *testing.T) {
	for _, tc := range []struct {
		cmd   string
		apply bool
		want  string
	}{
		{"audit", false, "1 registro(s) com grafia a corrigir (rode bncc fix); 1 com código fora do catálogo"},
		{"fix", true, "1 registro(s) com grafia corrigidos; 1 com código fora do catálogo"},
	} {
		var out, errOut bytes.Buffer
		fake := &fakeSanitizer{}
		c := cli{stdout: &out, stderr: &errOut, now: time.Now,
			sanitizer: func(context.Context) (skillSanitizer, func(), error) { return fake, func() {}, nil }}
		if code := c.run(context.Background(), []string{"bncc", tc.cmd, "--catalog", "../../data/bncc.json"}); code != exitOK {
			t.Fatalf("bncc %s = %d, stderr %s", tc.cmd, code, errOut.String())
		}
		if fake.applied != tc.apply {
			t.Fatalf("bncc %s aplicou=%v, quer %v", tc.cmd, fake.applied, tc.apply)
		}
		if !strings.Contains(out.String(), tc.want) || !strings.Contains(out.String(), "EF05MA03") {
			t.Fatalf("saída de bncc %s:\n%s", tc.cmd, out.String())
		}
	}
	var out, errOut bytes.Buffer
	c := cli{stdout: &out, stderr: &errOut, now: time.Now}
	if code := c.run(context.Background(), []string{"bncc", "apaga"}); code != exitUsage {
		t.Fatalf("subcomando desconhecido = %d, quer %d", code, exitUsage)
	}
}
