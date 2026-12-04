package classroom

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Ano letivo da turma (F1-18). A turma de 2026 e a de 2027 são turmas
// diferentes, mesmo com o mesmo nome; a virada cria as do ano novo a partir
// das do ano anterior.

// schoolTZ é o fuso da escola (mesmo do calendário letivo, app/terms).
var schoolTZ = func() *time.Location {
	if loc, err := time.LoadLocation("America/Sao_Paulo"); err == nil {
		return loc
	}
	return time.FixedZone("BRT", -3*60*60)
}()

// Year é o ano letivo da turma. Turma gravada antes da F1-18 não tem o
// campo: vale o ano em que foi criada, no fuso da escola (decisão de
// 2026-12-04: as turmas de produção foram criadas para 2026; nada é escrito
// no banco para migrar).
func (c *Class) Year() int {
	if c.SchoolYear > 0 {
		return c.SchoolYear
	}
	return c.CreatedAt.In(schoolTZ).Year()
}

// YearOf é o ano letivo de um instante, no fuso da escola.
func YearOf(t time.Time) int { return t.In(schoolTZ).Year() }

// ValidYear confere o ano pedido para uma turma: o ano atual ou o próximo
// (montar as turmas do ano novo em dezembro). Anos passados não recebem
// turma nova.
func ValidYear(year, current int) error {
	if year != current && year != current+1 {
		return lessonplan.Invalid("o ano letivo da turma precisa ser o atual ou o próximo",
			lessonplan.FieldError{Field: "year", Reason: "invalid"})
	}
	return nil
}

var leadingNumber = regexp.MustCompile(`^(\D*?)(\d+)(.*)$`)

// Stage diz se a série fecha uma etapa: o 9º ano fecha o fundamental (os
// alunos vão para o médio, nesta escola ou em outra) e a 3ª série fecha o
// médio (os alunos se formam). A tela da virada deixa essas turmas
// desmarcadas: muitas vezes elas não seguem.
type Stage string

const (
	StageNone        Stage = ""
	StageFundamental Stage = "fundamental"
	StageMedio       Stage = "medio"
)

var highSchool = regexp.MustCompile(`(?i)s[ée]rie|m[ée]dio|\bEM\b`)

// EndsStage diz se a série é a última de uma etapa. "3º ano" sozinho é do
// fundamental I; só é médio quando a série diz ("3ª série", "3º ano EM",
// "3º ano do médio").
func EndsStage(grade string) Stage {
	m := leadingNumber.FindStringSubmatch(strings.TrimSpace(grade))
	if m == nil {
		return StageNone
	}
	n, _ := strconv.Atoi(m[2])
	hs := highSchool.MatchString(grade)
	switch {
	case hs && n == 3:
		return StageMedio
	case !hs && n == 9:
		return StageFundamental
	}
	return StageNone
}

// gradeLadder é a sequência das séries da lista do app (a mesma do
// frontend, lib/schoolStage.js, que casa com a BNCC): do berçário ao 3º ano
// do médio. A série que está nela sobe pela lista; a de fora, pelo número.
var gradeLadder = []string{
	"Berçário", "Maternal I", "Maternal II", "Infantil 4", "Infantil 5",
	"1º ano", "2º ano", "3º ano", "4º ano", "5º ano", "6º ano", "7º ano", "8º ano", "9º ano",
	"1º ano EM", "2º ano EM", "3º ano EM",
}

// GradeOrder é a posição da série na sequência do app (berçário primeiro,
// 3º ano do médio por último); série fora da lista vai para o fim.
func GradeOrder(grade string) int {
	for i, g := range gradeLadder {
		if strings.EqualFold(g, strings.TrimSpace(grade)) {
			return i
		}
	}
	return len(gradeLadder)
}

// firstHighSchool é a série depois do 9º ano, no nome usado pelo app.
const firstHighSchool = "1º ano EM"

func ladderNext(grade string) (string, bool) {
	for i, g := range gradeLadder {
		if strings.EqualFold(g, grade) && i+1 < len(gradeLadder) {
			return gradeLadder[i+1], true
		}
	}
	return "", false
}

var ninthPrefix = regexp.MustCompile(`(?i)^(\D*?)9\s*[ºª°o]?(\s*ano)?`)

// NextGrade sugere a série do ano seguinte: "7º ano" vira "8º ano"; o 9º
// ano vira "1º ano EM"; "Infantil 5" vira "1º ano". A 3ª série do médio e a
// série sem número ficam iguais (a administração decide na tela).
func NextGrade(grade string) string {
	grade = strings.TrimSpace(grade)
	switch EndsStage(grade) {
	case StageFundamental:
		return firstHighSchool
	case StageMedio:
		return grade
	}
	if next, ok := ladderNext(grade); ok {
		return next
	}
	return bumpFirstNumber(grade)
}

// NextName sugere o nome da turma no ano seguinte, pela série dela: "7º A"
// vira "8º A"; "9º A" vira "1º EM A"; "Infantil 5 A" vira "1º ano A".
func NextName(name, grade string) string {
	name, grade = strings.TrimSpace(name), strings.TrimSpace(grade)
	stage := EndsStage(grade)
	if stage == StageMedio {
		return name
	}
	// O nome traz a série inteira ("Infantil 5 A", "7º ano B"): troca por ela.
	if grade != "" {
		if i := strings.Index(strings.ToLower(name), strings.ToLower(grade)); i >= 0 {
			return strings.TrimSpace(name[:i] + NextGrade(grade) + name[i+len(grade):])
		}
	}
	if stage == StageFundamental {
		if loc := ninthPrefix.FindStringSubmatchIndex(name); loc != nil {
			rest := strings.TrimSpace(name[loc[1]:])
			return strings.TrimSpace(name[loc[2]:loc[3]] + "1º EM " + rest)
		}
		return name
	}
	return bumpFirstNumber(name)
}

func bumpFirstNumber(s string) string {
	s = strings.TrimSpace(s)
	m := leadingNumber.FindStringSubmatch(s)
	if m == nil {
		return s
	}
	n, err := strconv.Atoi(m[2])
	if err != nil {
		return s
	}
	return m[1] + strconv.Itoa(n+1) + m[3]
}

// PromoteOptions diz o que a turma nova leva da antiga.
type PromoteOptions struct {
	Teachers     bool
	Coordinators bool
	Students     bool
}

// Promote cria a turma do ano seguinte a partir desta (a virada, F1-18): nome
// e série revisados pela administração, a grade de horários e, conforme as
// opções, professores (com as disciplinas), coordenadores e alunos. A turma
// antiga fica marcada como promovida e não é promovida de novo.
func (c *Class) Promote(newID, name, grade string, year int, opt PromoteOptions, now time.Time) (*Class, error) {
	if c.PromotedTo != "" {
		return nil, lessonplan.Conflict("esta turma já foi passada para o ano seguinte")
	}
	if year != c.Year()+1 {
		return nil, lessonplan.Invalid("a virada é para o ano seguinte ao da turma",
			lessonplan.FieldError{Field: "to_year", Reason: "invalid"})
	}
	next, err := New(newID, c.TenantID, "", name, grade, "", now)
	if err != nil {
		return nil, err
	}
	next.SchoolYear = year
	next.PromotedFrom = c.ID
	next.Weekdays = append([]int(nil), c.Weekdays...)
	next.StartTime = c.StartTime
	if opt.Teachers {
		next.Teachers = append([]Assignment(nil), c.Teachers...)
	}
	if opt.Coordinators {
		next.Coordinators = append([]string(nil), c.Coordinators...)
	}
	if opt.Students {
		for _, s := range c.Students {
			// Anonimizado (F4-03) não segue para o ano novo: fica só no
			// registro do ano em que estudou.
			if s.Anonymized() {
				continue
			}
			s.CreatedAt = now
			next.Students = append(next.Students, s)
		}
	}
	c.PromotedTo = next.ID
	c.UpdatedAt = now
	return next, nil
}
