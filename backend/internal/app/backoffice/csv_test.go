package backoffice_test

import (
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
)

// IM-01, IM-02: vírgula, ordem livre de colunas, acento no cabeçalho.
func TestParseClassesCSVComma(t *testing.T) {
	in := "professor,codigo,nome,série,disciplina\nmarcia@x.com,5A,5º ano A,5º ano,Português\n"
	rows, errs := backoffice.ParseClassesCSV(strings.NewReader(in))
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if len(rows) != 1 {
		t.Fatalf("rows = %+v", rows)
	}
	r := rows[0]
	if r.Line != 2 || r.Code != "5A" || r.Name != "5º ano A" || r.Grade != "5º ano" || r.Subject != "Português" || r.Professor != "marcia@x.com" {
		t.Fatalf("row = %+v", r)
	}
}

// IM-02: CSV do Excel em português: ";", BOM, CRLF, linha em branco.
func TestParseUsersCSVExcelSemicolonBOM(t *testing.T) {
	in := "\xEF\xBB\xBFpapel;nome;email;usuario;turmas\r\n" +
		"aluno;Ana Souza;;;5A|5A-MAT\r\n" +
		";;;;\r\n" +
		"professor;Márcia;marcia@x.com;;\r\n"
	rows, errs := backoffice.ParseUsersCSV(strings.NewReader(in))
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if len(rows) != 2 {
		t.Fatalf("rows = %+v", rows)
	}
	if rows[0].Line != 2 || rows[0].Role != "aluno" || len(rows[0].Classes) != 2 || rows[0].Classes[1] != "5A-MAT" {
		t.Fatalf("aluno = %+v", rows[0])
	}
	if rows[1].Line != 4 || rows[1].Email != "marcia@x.com" || rows[1].Classes != nil {
		t.Fatalf("professor = %+v", rows[1])
	}
}

func TestParseUsersCSVDedupesClasses(t *testing.T) {
	rows, errs := backoffice.ParseUsersCSV(strings.NewReader("papel,nome,turmas\naluno,Ana,5a| 5A |5B\n"))
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if got := rows[0].Classes; len(got) != 2 || got[0] != "5a" || got[1] != "5B" {
		t.Fatalf("turmas = %v", got)
	}
}

// IM-02: não UTF-8 é recusado com instrução.
func TestParseRejectsLatin1(t *testing.T) {
	in := "papel,nome\naluno,Jo\xe3o\n" // "João" em Latin-1
	_, errs := backoffice.ParseUsersCSV(strings.NewReader(in))
	if len(errs) != 1 || !strings.Contains(errs[0].Message, "UTF-8") {
		t.Fatalf("errs = %v", errs)
	}
}

func TestParseHeaderProblems(t *testing.T) {
	cases := map[string]string{
		"coluna desconhecida": "papel,nome,telefone\n",
		"coluna repetida":     "papel,nome,nome\n",
		"obrigatória ausente": "nome,email\n",
		"arquivo vazio":       "   \n",
	}
	for want, in := range cases {
		_, errs := backoffice.ParseUsersCSV(strings.NewReader(in))
		if len(errs) == 0 || !strings.Contains(errs[0].Message, want) {
			t.Errorf("%q: errs = %v", want, errs)
		}
	}
}

func TestParseClassesRequiresProfessorColumn(t *testing.T) {
	_, errs := backoffice.ParseClassesCSV(strings.NewReader("codigo,nome\n5A,5A\n"))
	if len(errs) != 1 || !strings.Contains(errs[0].Message, "professor") {
		t.Fatalf("errs = %v", errs)
	}
}

func TestParseReportsMalformedLine(t *testing.T) {
	_, errs := backoffice.ParseUsersCSV(strings.NewReader("papel,nome\naluno,\"Ana\n"))
	if len(errs) == 0 || !strings.Contains(errs[0].Message, "ilegível") {
		t.Fatalf("errs = %v", errs)
	}
}

func TestRowErrorString(t *testing.T) {
	e := backoffice.RowError{File: "usuarios.csv", Line: 3, Message: "x"}
	if e.String() != "usuarios.csv linha 3: x" {
		t.Errorf("%q", e.String())
	}
	e.Line = 0
	if e.String() != "usuarios.csv: x" {
		t.Errorf("%q", e.String())
	}
}

// Regressão: defeito no 1º campo fazia FieldPos entrar em panic.
func TestParseMalformedFirstFieldDoesNotPanic(t *testing.T) {
	for _, in := range []string{
		"papel;nome\n\"a\"b;c\n",
		"papel;nome\na\"b;c\n",
		"papel;nome\n\"abc\n",
	} {
		_, errs := backoffice.ParseUsersCSV(strings.NewReader(in))
		if len(errs) == 0 || errs[0].Line != 2 {
			t.Errorf("%q: errs = %v", in, errs)
		}
	}
}
