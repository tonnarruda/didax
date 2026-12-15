package archtest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

type listedPackage struct {
	ImportPath   string
	Dir          string
	Imports      []string
	TestImports  []string
	XTestImports []string
}

// LoadGraph roda `go list` no módulo em moduleDir e devolve o grafo de imports
// (produção + testes) com os pacotes do módulo em caminho relativo.
func LoadGraph(moduleDir string) (Graph, error) {
	modulePath, err := goList(moduleDir, "-m")
	if err != nil {
		return nil, err
	}
	modulePath = strings.TrimSpace(modulePath)

	out, err := goList(moduleDir, "-json", "./...")
	if err != nil {
		return nil, err
	}
	graph := Graph{}
	dec := json.NewDecoder(strings.NewReader(out))
	for {
		var p listedPackage
		if err := dec.Decode(&p); err == io.EOF {
			break
		} else if err != nil {
			return nil, fmt.Errorf("archtest: ler saída do go list: %w", err)
		}
		pkg, ok := relative(modulePath, p.ImportPath)
		if !ok {
			continue
		}
		seen := map[string]bool{}
		var imports []string
		for _, group := range [][]string{p.Imports, p.TestImports, p.XTestImports} {
			for _, imp := range group {
				if rel, ok := relative(modulePath, imp); ok {
					imp = rel
				}
				// O pacote _test externo importa o próprio pacote: não é aresta.
				if imp == pkg || imp == "C" || seen[imp] {
					continue
				}
				seen[imp] = true
				imports = append(imports, imp)
			}
		}
		graph[pkg] = imports
	}
	return graph, nil
}

// LoadLiterals lê os literais string de todos os .go (inclusive _test.go) sob
// moduleDir/services, agrupados por pacote relativo.
func LoadLiterals(moduleDir string) (Literals, error) {
	root := filepath.Join(moduleDir, "services")
	lits := Literals{}
	if _, err := os.Stat(root); os.IsNotExist(err) {
		return lits, nil
	}
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if name := d.Name(); name == "testdata" || strings.HasPrefix(name, ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return fmt.Errorf("archtest: %w", err)
		}
		relDir, err := filepath.Rel(moduleDir, filepath.Dir(path))
		if err != nil {
			return err
		}
		pkg := filepath.ToSlash(relDir)
		ast.Inspect(file, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			value, err := strconv.Unquote(lit.Value)
			if err != nil {
				return true
			}
			pos := fset.Position(lit.Pos())
			relFile, _ := filepath.Rel(moduleDir, pos.Filename)
			lits[pkg] = append(lits[pkg], Literal{Value: value, Pos: fmt.Sprintf("%s:%d", filepath.ToSlash(relFile), pos.Line)})
			return true
		})
		return nil
	})
	return lits, err
}

func relative(modulePath, importPath string) (string, bool) {
	if rest, ok := strings.CutPrefix(importPath, modulePath+"/"); ok {
		return rest, true
	}
	return "", false
}

func goList(dir string, args ...string) (string, error) {
	cmd := exec.Command("go", append([]string{"list"}, args...)...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("archtest: go list %s: %w: %s", strings.Join(args, " "), err, stderr.String())
	}
	return stdout.String(), nil
}
