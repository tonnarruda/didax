// Package literacy é o domínio do módulo Letramento (SPEC-023): séries e
// gêneros, rubricas versionadas, propostas, atividades, produções, versões e
// avaliações. Um pacote só porque as entidades se referem umas às outras
// (D-09); cada arquivo cuida de uma.
package literacy

import (
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Stage é a etapa escolar do Letramento. A Educação Infantil fica fora da
// Fase 1 (D-06): o §4.1 do PRD pede observação, não produção avaliada.
type Stage string

const (
	StageEFIniciais Stage = "ef_iniciais"
	StageEFFinais   Stage = "ef_finais"
	StageEM         Stage = "em"
)

// Grade é a série em forma canônica: EF1..EF9 e EM1..EM3.
type Grade string

// Grades em ordem escolar.
var Grades = []Grade{"EF1", "EF2", "EF3", "EF4", "EF5", "EF6", "EF7", "EF8", "EF9", "EM1", "EM2", "EM3"}

// Valid diz se a série é uma das canônicas.
func (g Grade) Valid() bool {
	for _, x := range Grades {
		if x == g {
			return true
		}
	}
	return false
}

// Stage é a etapa da série.
func (g Grade) Stage() Stage {
	switch {
	case strings.HasPrefix(string(g), "EM"):
		return StageEM
	case g.Year() >= 6:
		return StageEFFinais
	default:
		return StageEFIniciais
	}
}

// Year é o ano dentro da etapa (1..9 no EF, 1..3 no EM); 0 se inválida.
func (g Grade) Year() int {
	if !g.Valid() {
		return 0
	}
	n, _ := strconv.Atoi(string(g)[2:])
	return n
}

// Index é a posição na escolaridade (EF1 = 1 ... EM3 = 12); 0 se inválida.
func (g Grade) Index() int {
	for i, x := range Grades {
		if x == g {
			return i + 1
		}
	}
	return 0
}

// Label é o rótulo da tela, no padrão das turmas ("5º ano", "2º ano EM").
func (g Grade) Label() string {
	if !g.Valid() {
		return string(g)
	}
	if g.Stage() == StageEM {
		return strconv.Itoa(g.Year()) + "º ano EM"
	}
	return strconv.Itoa(g.Year()) + "º ano"
}

// ParseGrade lê a série como as turmas guardam ("5º ano", "2º ano EM",
// "1ª série do Ensino Médio", "EF5"). ok falso para Educação Infantil ou
// texto sem série reconhecível.
func ParseGrade(s string) (Grade, bool) {
	f := fold(s)
	if f == "" {
		return "", false
	}
	if g := Grade(strings.ToUpper(strings.ReplaceAll(f, " ", ""))); g.Valid() {
		return g, true
	}
	for _, w := range []string{"infantil", "maternal", "bercario", "creche", "pre", "jardim"} {
		if strings.Contains(f, w) {
			return "", false
		}
	}
	em := strings.Contains(f, "medio") || strings.HasSuffix(f, "em") || strings.Contains(f, " em ") || strings.Contains(f, "serie")
	var num strings.Builder
	for _, r := range f {
		if unicode.IsDigit(r) {
			num.WriteRune(r)
		} else if num.Len() > 0 {
			break
		}
	}
	n, err := strconv.Atoi(num.String())
	if err != nil {
		return "", false
	}
	var g Grade
	if em {
		g = Grade("EM" + strconv.Itoa(n))
	} else {
		g = Grade("EF" + strconv.Itoa(n))
	}
	return g, g.Valid()
}

func fold(s string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(strings.ToLower(strings.TrimSpace(s))) {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}
