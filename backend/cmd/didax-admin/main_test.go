package main

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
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

const turmas = "codigo;nome;professor\n5A;5º ano A;marcia@escola.com\n"
const usuarios = "papel;nome;email;usuario;turmas\nprofessor;Márcia;marcia@escola.com;;\naluno;Ana Souza;;;5A\n"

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
func TestImportCommand(t *testing.T) {
	h := newHarness(t)
	h.run(schoolArgs("sch_a", "Escola A", 1)...)
	tPath, uPath := h.file(t, "turmas.csv", turmas), h.file(t, "usuarios.csv", usuarios)
	out := filepath.Join(h.dir, "convites.csv")

	if code := h.run("import", "--school", "sch_a", "--classes", tPath, "--users", uPath); code != exitUsage {
		t.Fatalf("sem --base-url = %d", code)
	}

	if code := h.run("import", "--school", "sch_a", "--classes", tPath, "--users", uPath, "--dry-run", "--out", out); code != exitOK {
		t.Fatalf("dry-run = %d %s", code, h.stderr)
	}
	if !strings.Contains(h.stdout.String(), "nada foi gravado") {
		t.Errorf("dry-run stdout = %s", h.stdout)
	}
	if _, err := os.Stat(out); err == nil {
		t.Fatal("dry-run não pode gravar o arquivo de convites")
	}

	code := h.run("import", "--school", "sch_a", "--classes", tPath, "--users", uPath,
		"--out", out, "--base-url", "https://app.didax.com.br/")
	if code != exitOK {
		t.Fatalf("import = %d %s", code, h.stderr)
	}
	stdout := h.stdout.String()
	for _, want := range []string{"usuários: 2 criado", "turmas:   1 criada", "matrículas novas: 1", "convites emitidos: 2", "0600", "não compartilhe"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout sem %q:\n%s", want, stdout)
		}
	}

	info, err := os.Stat(out)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("permissão = %o, quer 600", perm)
	}
	raw, _ := os.ReadFile(out)
	if !bytes.HasPrefix(raw, []byte{0xEF, 0xBB, 0xBF}) {
		t.Error("arquivo sem BOM (Excel em português lê errado)")
	}
	r := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})))
	r.Comma = ';'
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(rows[0], ";") != "linha;papel;nome;login;situacao;link_convite;expira_em;usuario" {
		t.Fatalf("cabeçalho = %v", rows[0])
	}
	if len(rows) != 3 {
		t.Fatalf("linhas = %d", len(rows))
	}
	if marcia := rows[1]; marcia[3] != "marcia@escola.com" || marcia[7] != "marcia" {
		t.Fatalf("linha da Márcia = %v", marcia)
	}
	ana := rows[2]
	if ana[3] != "ana.souza" || ana[4] != "criado" || ana[7] != "ana.souza" {
		t.Fatalf("linha da Ana = %v", ana)
	}
	exp, err := time.ParseInLocation("2006-01-02 15:04", ana[6], time.Local)
	if err != nil {
		t.Fatalf("expira_em = %q: %v", ana[6], err)
	}
	if d := time.Until(exp); d < 14*24*time.Hour-2*time.Minute || d > 14*24*time.Hour {
		t.Errorf("expira em %v, quer ~14 dias (IV-02)", d)
	}
	const prefix = "https://app.didax.com.br/convite#token="
	if !strings.HasPrefix(ana[5], prefix) {
		t.Fatalf("link = %q", ana[5])
	}
	// Reemitir pela CLI troca o link (IV-04).
	token := strings.TrimPrefix(ana[5], prefix)
	if code := h.run("invite", "--login", "ana.souza", "--base-url", "https://app.didax.com.br"); code != exitOK {
		t.Fatalf("invite = %d %s", code, h.stderr)
	}
	if !strings.Contains(h.stdout.String(), prefix) || strings.Contains(h.stdout.String(), token) {
		t.Fatalf("reemissão deveria imprimir um link novo: %s", h.stdout)
	}
	if !strings.Contains(h.stdout.String(), "revogados") {
		t.Errorf("invite deveria avisar a revogação: %s", h.stdout)
	}

	// Reimportar: tudo existente, nenhum convite.
	if code := h.run("import", "--school", "sch_a", "--classes", tPath, "--users", uPath, "--out", out, "--base-url", "https://app.didax.com.br"); code != exitOK {
		t.Fatalf("reimport = %d %s", code, h.stderr)
	}
	if !strings.Contains(h.stdout.String(), "2 existente") || !strings.Contains(h.stdout.String(), "convites emitidos: 0") {
		t.Errorf("reimport stdout = %s", h.stdout)
	}
}

// IM-03: erro de validação → código 1, lista no stderr, nada gravado.
func TestImportCommandValidationErrors(t *testing.T) {
	h := newHarness(t)
	h.run(schoolArgs("sch_a", "Escola A", 1)...)
	uPath := h.file(t, "usuarios.csv", "papel;nome;turmas\naluno;Ana;9Z\naluno;;5A\n")
	out := filepath.Join(h.dir, "convites.csv")
	code := h.run("import", "--school", "sch_a", "--users", uPath, "--out", out, "--base-url", "https://app.didax.com.br")
	if code != exitError {
		t.Fatalf("código = %d", code)
	}
	stderr := h.stderr.String()
	if !strings.Contains(stderr, "usuarios.csv linha 2") || !strings.Contains(stderr, "usuarios.csv linha 3") || !strings.Contains(stderr, "nada foi gravado") {
		t.Fatalf("stderr = %s", stderr)
	}
	if _, err := os.Stat(out); err == nil {
		t.Fatal("erro de validação não pode gravar convites")
	}
	if users, _ := h.repo.ListUsersByTenant(context.Background(), "sch_a"); len(users) != 0 {
		t.Fatalf("gravou %d usuários", len(users))
	}

	bad := h.file(t, "ruim.csv", "papel,nome,telefone\n")
	if code := h.run("import", "--school", "sch_a", "--users", bad, "--dry-run"); code != exitError || !strings.Contains(h.stderr.String(), "coluna desconhecida") {
		t.Fatalf("cabeçalho ruim = %d %s", code, h.stderr)
	}
	if code := h.run("import", "--school", "sch_a", "--users", filepath.Join(h.dir, "nao-existe.csv"), "--dry-run"); code != exitError {
		t.Fatalf("arquivo inexistente = %d", code)
	}
}

// US-06.
func TestUserCommands(t *testing.T) {
	h := newHarness(t)
	h.run(schoolArgs("sch_a", "Escola A", 1)...)
	uPath := h.file(t, "usuarios.csv", "papel,nome,email\nprofessor,Márcia,marcia@escola.com\n")
	if code := h.run("import", "--school", "sch_a", "--users", uPath, "--out", filepath.Join(h.dir, "c.csv"), "--base-url", "http://localhost:5173"); code != exitOK {
		t.Fatalf("import = %d %s", code, h.stderr)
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
func TestImportOutputPermissionOnExistingFile(t *testing.T) {
	h := newHarness(t)
	h.run(schoolArgs("sch_a", "Escola A", 1)...)
	out := filepath.Join(h.dir, "convites.csv")
	if err := os.WriteFile(out, []byte("velho"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(out, 0o644); err != nil {
		t.Fatal(err)
	}
	uPath := h.file(t, "usuarios.csv", "papel,nome,email\nprofessor,M,m@x.com\n")
	if code := h.run("import", "--school", "sch_a", "--users", uPath, "--out", out, "--base-url", "https://x.com"); code != exitOK {
		t.Fatalf("import = %d %s", code, h.stderr)
	}
	info, _ := os.Stat(out)
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("permissão = %o", info.Mode().Perm())
	}

	bad := filepath.Join(h.dir, "novo.csv")
	ruim := h.file(t, "ruim.csv", "papel,nome,turmas\naluno,Ana,9Z\n")
	if code := h.run("import", "--school", "sch_a", "--users", ruim, "--out", bad, "--base-url", "https://x.com"); code != exitError {
		t.Fatalf("código = %d", code)
	}
	if _, err := os.Stat(bad); err == nil {
		t.Fatal("arquivo vazio ficou para trás após erro de validação")
	}
	if code := h.run("import", "--school", "sch_a", "--users", uPath, "--out", filepath.Join(h.dir, "nao", "existe.csv"), "--base-url", "https://x.com"); code != exitError {
		t.Fatalf("saída em diretório inexistente = %d", code)
	}
}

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
