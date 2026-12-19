package lessonplan

import (
	"strings"
	"unicode"
)

// SchoolStage é a etapa de ensino do plano. Decide o recorte da BNCC: na Educação
// Infantil a BNCC não se organiza por disciplina nem por ano, e sim por
// campos de experiência e grupos etários. Os valores são os prefixos dos
// códigos da BNCC.
type SchoolStage string

const (
	SchoolStageInfantil    SchoolStage = "EI"
	SchoolStageFundamental SchoolStage = "EF"
	SchoolStageMedio       SchoolStage = "EM"
)

// Valid informa se a etapa é conhecida. Vazio não é válido: use SchoolStageOf.
func (s SchoolStage) Valid() bool {
	return s == SchoolStageInfantil || s == SchoolStageFundamental || s == SchoolStageMedio
}

// Label é o nome da etapa para pessoas e para o prompt.
func (s SchoolStage) Label() string {
	switch s {
	case SchoolStageInfantil:
		return "Educação Infantil"
	case SchoolStageFundamental:
		return "Ensino Fundamental"
	case SchoolStageMedio:
		return "Ensino Médio"
	}
	return ""
}

// infantilWords são os nomes de série que só existem na Educação Infantil.
var infantilWords = []string{"infantil", "pre", "maternal", "bercario", "creche", "jardim", "nivel", "grupo", "g1", "g2", "g3", "g4", "g5"}

// SchoolStageOf deduz a etapa pelo nome da série, para turmas e planos que não
// informaram a etapa: "Infantil 5", "Pré II" e "Maternal" são Educação
// Infantil; "1º ano EM" e "2ª série do médio" são Ensino Médio; o resto com
// número é Ensino Fundamental. Sem pista, devolve vazio.
func SchoolStageOf(grade string) SchoolStage {
	g := foldStage(grade)
	if g == "" {
		return ""
	}
	words := strings.FieldsFunc(g, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	for _, w := range words {
		for _, iw := range infantilWords {
			if w == iw {
				return SchoolStageInfantil
			}
		}
		if w == "em" || w == "medio" {
			return SchoolStageMedio
		}
	}
	if strings.ContainsAny(g, "0123456789") {
		return SchoolStageFundamental
	}
	return ""
}

// SchoolStageOrInfer devolve a etapa informada ou, sem ela, a deduzida da série.
func SchoolStageOrInfer(stage SchoolStage, grade string) SchoolStage {
	if stage != "" {
		return stage
	}
	return SchoolStageOf(grade)
}

func foldStage(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		switch r {
		case 'á', 'à', 'â', 'ã':
			r = 'a'
		case 'é', 'ê':
			r = 'e'
		case 'í':
			r = 'i'
		case 'ó', 'ô', 'õ':
			r = 'o'
		case 'ú', 'ü':
			r = 'u'
		case 'ç':
			r = 'c'
		}
		b.WriteRune(r)
	}
	return b.String()
}

// InfantilAgeGroup devolve o grupo etário da BNCC da série da Educação
// Infantil: "01" bebês (berçário), "02" crianças bem pequenas (maternal,
// Infantil 2 e 3), "03" crianças pequenas (pré, jardim, Infantil 4 e 5).
// Sem pista, vazio. Aceita algarismo e romano ("Infantil V", "Pré II").
func InfantilAgeGroup(grade string) string {
	g := foldStage(grade)
	words := strings.FieldsFunc(g, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	for i, w := range words {
		switch w {
		case "bercario", "bebes", "bebe":
			return "01"
		case "maternal":
			return "02"
		case "pre", "jardim":
			return "03"
		case "infantil", "grupo", "g":
			if i+1 < len(words) {
				if group := ageGroupOf(words[i+1]); group != "" {
					return group
				}
			}
		case "g1", "g2", "g3", "g4", "g5":
			return ageGroupOf(w[1:])
		}
	}
	return ""
}

// ageGroupOf converte a idade da série (algarismo ou romano) em grupo etário.
func ageGroupOf(w string) string {
	romans := map[string]int{"i": 1, "ii": 2, "iii": 3, "iv": 4, "v": 5}
	age, ok := romans[w]
	if !ok {
		if len(w) != 1 || w[0] < '0' || w[0] > '9' {
			return ""
		}
		age = int(w[0] - '0')
	}
	switch {
	case age <= 1:
		return "01"
	case age <= 3:
		return "02"
	case age <= 5:
		return "03"
	}
	return ""
}
