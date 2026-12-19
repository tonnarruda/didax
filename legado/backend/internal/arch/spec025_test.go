// Package arch guarda regras de arquitetura verificadas por busca no código.
package arch_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// root devolve a raiz do repositório (backend/..).
func root(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("sem caminho do teste")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", ".."))
}

type rule struct {
	name string
	re   *regexp.Regexp
	// allow são prefixos de caminho (relativos à raiz) onde a regra não vale.
	allow []string
}

func scan(t *testing.T, dir string, exts []string, skipTests bool, rules []rule) {
	t.Helper()
	base := root(t)
	err := filepath.WalkDir(filepath.Join(base, dir), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if n := d.Name(); n == "node_modules" || n == "dist" || n == "e2e" {
				return filepath.SkipDir
			}
			return nil
		}
		okExt := false
		for _, e := range exts {
			okExt = okExt || strings.HasSuffix(path, e)
		}
		if !okExt || (skipTests && (strings.HasSuffix(path, "_test.go") || strings.Contains(path, ".test."))) {
			return nil
		}
		rel, _ := filepath.Rel(base, path)
		rel = filepath.ToSlash(rel)
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, r := range rules {
			allowed := false
			for _, a := range r.allow {
				allowed = allowed || strings.HasPrefix(rel, a)
			}
			if allowed {
				continue
			}
			for i, line := range strings.Split(string(body), "\n") {
				if r.re.MatchString(line) {
					t.Errorf("%s:%d: %s: %s", rel, i+1, r.name, strings.TrimSpace(line))
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// T-14 (SPEC-025): a lista de alunos da turma vem só da matrícula. Fora do
// domínio da turma e dos repositórios (que a montam a partir das matrículas),
// ninguém cria aluno dentro da turma, e as rotas, os métodos e os ganchos do
// vínculo antigo não voltam. A leitura de Class.Students continua permitida:
// é a visão montada pelo repositório (desvio registrado na spec).
func TestNoLegacyRosterWrites(t *testing.T) {
	scan(t, "backend", []string{".go"}, true, []rule{
		{name: "aluno criado dentro da turma", re: regexp.MustCompile(`classroom\.Student\{`),
			allow: []string{"backend/internal/domain/classroom/", "backend/internal/adapters/memrepo/", "backend/internal/adapters/mongo/"}},
		{name: "método antigo de aluno na turma", re: regexp.MustCompile(`func \(c \*Class\) (AddStudent|RemoveStudent)\(`)},
		{name: "vínculo antigo de aluno", re: regexp.MustCompile(`LinkStudentAccount|resolveStudent|Relink(Attendance|Submissions)Student|OnStudentRelinked|OnStudentSession`)},
		{name: "rota antiga de aluno na turma", re: regexp.MustCompile(`"(POST|DELETE) /v1/classes/\{id\}/students(/\{studentId\})?"`)},
		{name: "importação do backoffice", re: regexp.MustCompile(`/v1/backoffice/schools/\{id\}/import`)},
	})
}

// T-14, lado das telas: nada chama as rotas antigas nem agrupa turmas por
// nome (SD-04), e o backoffice não tem mais a importação.
func TestNoLegacyRosterInFrontend(t *testing.T) {
	scan(t, "frontend/src", []string{".js", ".jsx"}, true, []rule{
		{name: "agrupamento antigo por nome", re: regexp.MustCompile(`groupStudentClasses|groupClasses`)},
		{name: "rota antiga de aluno na turma", re: regexp.MustCompile(`export function (addStudent|removeStudent)\(`)},
		{name: "importação do backoffice", re: regexp.MustCompile(`Importar planilha|/schools/\$\{[^}]+\}/import`)},
	})
}
