package backoffice

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

// maxRows limita cada arquivo: uma escola do piloto tem ~100 alunos.
const maxRows = 5000

// Arquivos da importação (SPEC-015 §5).
const (
	FileClasses = "turmas.csv"
	FileUsers   = "usuarios.csv"
)

// RowError é um problema numa linha (ou no arquivo inteiro, com Line 0).
type RowError struct {
	File    string
	Line    int
	Message string
}

func (e RowError) String() string {
	if e.Line > 0 {
		return fmt.Sprintf("%s linha %d: %s", e.File, e.Line, e.Message)
	}
	return fmt.Sprintf("%s: %s", e.File, e.Message)
}

// ClassRow é uma linha de turmas.csv.
type ClassRow struct {
	Line      int
	Code      string
	Name      string
	Grade     string
	Subject   string
	Professor string
}

// UserRow é uma linha de usuarios.csv.
type UserRow struct {
	Line     int
	Role     string
	Name     string
	Email    string
	Username string
	Classes  []string // códigos de turma (CSV)
	// ClassIDs são turmas já existentes, pelo ID (cadastro pela tela, BO-16).
	// Alcançam também turmas criadas pelo professor, que não têm código.
	ClassIDs []string
}

var (
	classColumns = columnSet{required: []string{"codigo", "nome", "professor"}, optional: []string{"serie", "disciplina"}}
	userColumns  = columnSet{required: []string{"papel", "nome"}, optional: []string{"email", "usuario", "turmas"}}
)

type columnSet struct {
	required []string
	optional []string
}

func (c columnSet) known(name string) bool {
	for _, k := range append(append([]string{}, c.required...), c.optional...) {
		if k == name {
			return true
		}
	}
	return false
}

// ParseClassesCSV lê turmas.csv (IM-01, IM-02).
func ParseClassesCSV(r io.Reader) ([]ClassRow, []RowError) {
	records, errs := readTable(r, FileClasses, classColumns)
	if len(errs) > 0 {
		return nil, errs
	}
	out := make([]ClassRow, 0, len(records))
	for _, rec := range records {
		out = append(out, ClassRow{
			Line:      rec.line,
			Code:      rec.get("codigo"),
			Name:      rec.get("nome"),
			Grade:     rec.get("serie"),
			Subject:   rec.get("disciplina"),
			Professor: rec.get("professor"),
		})
	}
	return out, nil
}

// ParseUsersCSV lê usuarios.csv (IM-01, IM-02). Turmas separadas por "|".
func ParseUsersCSV(r io.Reader) ([]UserRow, []RowError) {
	records, errs := readTable(r, FileUsers, userColumns)
	if len(errs) > 0 {
		return nil, errs
	}
	out := make([]UserRow, 0, len(records))
	for _, rec := range records {
		out = append(out, UserRow{
			Line:     rec.line,
			Role:     rec.get("papel"),
			Name:     rec.get("nome"),
			Email:    rec.get("email"),
			Username: rec.get("usuario"),
			Classes:  splitClasses(rec.get("turmas")),
		})
	}
	return out, nil
}

func splitClasses(v string) []string {
	if strings.TrimSpace(v) == "" {
		return nil
	}
	seen := map[string]bool{}
	out := []string{}
	for _, part := range strings.Split(v, "|") {
		p := strings.TrimSpace(part)
		if p == "" || seen[classKey(p)] {
			continue
		}
		seen[classKey(p)] = true
		out = append(out, p)
	}
	return out
}

type record struct {
	line   int
	values map[string]string
}

func (r record) get(col string) string { return strings.TrimSpace(r.values[col]) }

var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

// readTable aplica IM-02: BOM ignorado, UTF-8 obrigatório, delimitador ";" ou ","
// detectado pelo cabeçalho, cabeçalho obrigatório e sem colunas desconhecidas.
func readTable(r io.Reader, file string, cols columnSet) ([]record, []RowError) {
	fail := func(msg string) []RowError { return []RowError{{File: file, Message: msg}} }

	raw, err := io.ReadAll(io.LimitReader(r, 16<<20))
	if err != nil {
		return nil, fail("não foi possível ler o arquivo: " + err.Error())
	}
	raw = bytes.TrimPrefix(raw, utf8BOM)
	if !utf8.Valid(raw) {
		return nil, fail(`o arquivo não está em UTF-8: no Excel, use "Salvar como" → "CSV UTF-8 (delimitado por vírgulas)"`)
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, fail("arquivo vazio")
	}

	firstLine := raw
	if i := bytes.IndexByte(raw, '\n'); i >= 0 {
		firstLine = raw[:i]
	}
	reader := csv.NewReader(bytes.NewReader(raw))
	reader.Comma = ','
	if bytes.Count(firstLine, []byte{';'}) > bytes.Count(firstLine, []byte{','}) {
		reader.Comma = ';'
	}
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true

	header, err := reader.Read()
	if err != nil {
		return nil, fail("cabeçalho ilegível: " + err.Error())
	}
	var errs []RowError
	index := map[string]int{}
	for i, h := range header {
		name := normalizeHeader(h)
		if name == "" {
			continue
		}
		if !cols.known(name) {
			errs = append(errs, RowError{File: file, Line: 1, Message: fmt.Sprintf("coluna desconhecida: %q", h)})
			continue
		}
		if _, dup := index[name]; dup {
			errs = append(errs, RowError{File: file, Line: 1, Message: fmt.Sprintf("coluna repetida: %q", h)})
			continue
		}
		index[name] = i
	}
	for _, req := range cols.required {
		if _, ok := index[req]; !ok {
			errs = append(errs, RowError{File: file, Line: 1, Message: fmt.Sprintf("coluna obrigatória ausente: %q", req)})
		}
	}
	if len(errs) > 0 {
		return nil, errs
	}

	var out []record
	for {
		fields, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			// FieldPos não vale depois de erro de parse (panic no 1º campo):
			// a linha vem do próprio erro.
			line := 0
			var pe *csv.ParseError
			if errors.As(err, &pe) {
				line = pe.StartLine
			}
			errs = append(errs, RowError{File: file, Line: line, Message: "linha ilegível (aspas ou separador fora do lugar): " + err.Error()})
			if line == 0 {
				break
			}
			continue
		}
		line, _ := reader.FieldPos(0)
		if blank(fields) {
			continue
		}
		if len(out) >= maxRows {
			return nil, fail(fmt.Sprintf("arquivo com mais de %d linhas: divida a importação", maxRows))
		}
		rec := record{line: line, values: map[string]string{}}
		for name, i := range index {
			if i < len(fields) {
				rec.values[name] = fields[i]
			}
		}
		out = append(out, rec)
	}
	if len(errs) > 0 {
		return nil, errs
	}
	return out, nil
}

func normalizeHeader(h string) string {
	return strings.ReplaceAll(foldAccents(strings.ToLower(strings.TrimSpace(h))), " ", "_")
}

func blank(fields []string) bool {
	for _, f := range fields {
		if strings.TrimSpace(f) != "" {
			return false
		}
	}
	return true
}
