package literacy

import (
	"math"
	"sort"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Rubrica versionada (SPEC-023 Entrega B). Uma rubrica tem um RubricID
// estável e versões imutáveis; avaliação aponta para RubricID + Version,
// nunca para "a rubrica" (RN-006, RN-007). TenantID vazio marca as rubricas
// DIDAX, globais.

// RubricStatus é o estado da versão.
type RubricStatus string

const (
	RubricActive  RubricStatus = "active"
	RubricRetired RubricStatus = "retired"
)

// Níveis de domínio padrão (PRD §8.2), do menor para o maior.
const (
	LevelInicial           = "inicial"
	LevelEmDesenvolvimento = "em_desenvolvimento"
	LevelAdequado          = "adequado"
	LevelAvancado          = "avancado"
)

// MasteryLabels são os rótulos dos quatro níveis.
var MasteryLabels = map[string]string{
	LevelInicial:           "Inicial",
	LevelEmDesenvolvimento: "Em desenvolvimento",
	LevelAdequado:          "Adequado",
	LevelAvancado:          "Avançado",
}

// RubricKind diferencia a rubrica comum da matriz ENEM (Fase 2).
type RubricKind string

const (
	RubricStandard RubricKind = ""
	RubricENEM     RubricKind = "enem"
)

// Level é um nível de um critério, com o descritor que a IA e o professor leem.
type Level struct {
	Code       string
	Label      string
	Descriptor string
	Points     int
}

// Criterion é um critério da rubrica.
type Criterion struct {
	Key         string
	Name        string
	Description string
	Weight      int
	Levels      []Level
}

// Rubric é uma versão de uma rubrica.
type Rubric struct {
	ID       string // id desta versão
	RubricID string // id estável entre versões
	Version  int
	TenantID string // vazio = rubrica DIDAX
	Name     string
	Stage    Stage
	Grades   []Grade
	Genres   []Genre
	Criteria []Criterion
	Status   RubricStatus
	// Kind é "enem" na matriz de redação do ENEM (SPEC-023 EN-01).
	Kind RubricKind
	// MatrixYear é o ano da cartilha que a matriz ENEM segue (PRD §7.9).
	MatrixYear int
	// Provisional marca rubrica sem o texto pedagógico revisado (D1 do
	// tasks.md): não pode ir para escola real antes da troca.
	Provisional bool
	CopiedFrom  string
	CreatedBy   string
	CreatedAt   time.Time
}

// Global diz se a rubrica é DIDAX (vale para todas as escolas).
func (r *Rubric) Global() bool { return r.TenantID == "" }

// Validate confere a forma da rubrica: nome, etapa, ao menos um critério,
// chaves únicas, peso positivo, ao menos dois níveis com códigos únicos e
// pontos crescentes.
func (r *Rubric) Validate() error {
	var fields []lessonplan.FieldError
	add := func(f, reason string) { fields = append(fields, lessonplan.FieldError{Field: f, Reason: reason}) }
	if strings.TrimSpace(r.Name) == "" {
		add("name", "required")
	}
	switch r.Stage {
	case StageEFIniciais, StageEFFinais, StageEM:
	default:
		add("stage", "invalid")
	}
	for i, g := range r.Grades {
		if !g.Valid() || (g.Stage() != r.Stage && !(r.IsENEM() && EnemModeFor(g) != "")) {
			add("grades["+itoa(i)+"]", "invalid")
		}
	}
	for i, g := range r.Genres {
		if !g.Valid() || (!g.AllowedIn(r.Stage) && !(r.IsENEM() && g == GenreDissertativoArg)) {
			add("genres["+itoa(i)+"]", "invalid")
		}
	}
	if len(r.Criteria) == 0 {
		add("criteria", "required")
	}
	keys := map[string]bool{}
	for i, c := range r.Criteria {
		p := "criteria[" + itoa(i) + "]"
		if strings.TrimSpace(c.Key) == "" || keys[c.Key] {
			add(p+".key", "invalid")
		}
		keys[c.Key] = true
		if strings.TrimSpace(c.Name) == "" {
			add(p+".name", "required")
		}
		if c.Weight <= 0 {
			add(p+".weight", "out_of_range")
		}
		if len(c.Levels) < 2 {
			add(p+".levels", "too_few")
			continue
		}
		codes := map[string]bool{}
		for j, l := range c.Levels {
			if strings.TrimSpace(l.Code) == "" || codes[l.Code] {
				add(p+".levels["+itoa(j)+"].code", "invalid")
			}
			codes[l.Code] = true
			if j > 0 && l.Points <= c.Levels[j-1].Points {
				add(p+".levels["+itoa(j)+"].points", "not_increasing")
			}
		}
	}
	if len(fields) > 0 {
		return lessonplan.Invalid("rubrica inválida", fields...)
	}
	return nil
}

// Criterion devolve o critério pela chave.
func (r *Rubric) Criterion(key string) (Criterion, bool) {
	for _, c := range r.Criteria {
		if c.Key == key {
			return c, true
		}
	}
	return Criterion{}, false
}

// FitsGenre diz se a rubrica serve para o gênero (sem lista = qualquer um da etapa).
func (r *Rubric) FitsGenre(g Genre) bool {
	if len(r.Genres) == 0 {
		return g.AllowedIn(r.Stage)
	}
	for _, x := range r.Genres {
		if x == g {
			return true
		}
	}
	return false
}

// FitsGrade diz se a rubrica serve para a série (sem lista = a etapa toda).
func (r *Rubric) FitsGrade(g Grade) bool {
	if len(r.Grades) == 0 {
		return g.Stage() == r.Stage
	}
	for _, x := range r.Grades {
		if x == g {
			return true
		}
	}
	return false
}

// Score calcula a nota (0 a 10, uma casa) e o nível geral a partir do nível
// escolhido em cada critério (RB-07). A IA nunca manda a nota: ela escolhe
// níveis, e a conta é daqui (PRD §16.4). Falta de critério ou nível
// inexistente é erro.
func (r *Rubric) Score(chosen map[string]string) (score float64, mastery string, err error) {
	var got, max float64
	ranks := make([]float64, 0, len(r.Criteria))
	for _, c := range r.Criteria {
		code, ok := chosen[c.Key]
		if !ok {
			return 0, "", lessonplan.Invalid("falta o nível do critério "+c.Name, lessonplan.FieldError{Field: c.Key, Reason: "required"})
		}
		idx := -1
		for i, l := range c.Levels {
			if l.Code == code {
				idx = i
			}
		}
		if idx < 0 {
			return 0, "", lessonplan.Invalid("nível inexistente no critério "+c.Name, lessonplan.FieldError{Field: c.Key, Reason: "invalid"})
		}
		minP, maxP := float64(c.Levels[0].Points), float64(c.Levels[len(c.Levels)-1].Points)
		w := float64(c.Weight)
		got += w * (float64(c.Levels[idx].Points) - minP)
		max += w * (maxP - minP)
		// Posição relativa do nível (0 = menor, 1 = maior), para o nível geral.
		ranks = append(ranks, float64(idx)/float64(len(c.Levels)-1))
	}
	for k := range chosen {
		if _, ok := r.Criterion(k); !ok {
			return 0, "", lessonplan.Invalid("critério que não é da rubrica: "+k, lessonplan.FieldError{Field: k, Reason: "unknown"})
		}
	}
	if max > 0 {
		score = math.Round(got/max*100) / 10
	}
	return score, masteryFor(median(ranks)), nil
}

// masteryFor converte a posição mediana (0..1) num dos quatro níveis do PRD.
func masteryFor(rank float64) string {
	switch {
	case rank < 0.25:
		return LevelInicial
	case rank < 0.5:
		return LevelEmDesenvolvimento
	case rank < 0.75:
		return LevelAdequado
	default:
		return LevelAvancado
	}
}

func median(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	s := append([]float64(nil), xs...)
	sort.Float64s(s)
	n := len(s)
	if n%2 == 1 {
		return s[n/2]
	}
	return (s[n/2-1] + s[n/2]) / 2
}

// NextVersion monta a versão n+1 a partir desta, com novos critérios: a
// versão atual não muda (RB-03). Quem chama aposenta a anterior.
func (r *Rubric) NextVersion(id string, edited Rubric, by string, now time.Time) *Rubric {
	n := edited
	n.ID = id
	n.RubricID = r.RubricID
	n.Version = r.Version + 1
	n.TenantID = r.TenantID
	n.Status = RubricActive
	n.CreatedBy = by
	n.CreatedAt = now
	n.CopiedFrom = r.CopiedFrom
	return &n
}

func itoa(i int) string {
	const digits = "0123456789"
	if i < 10 {
		return digits[i : i+1]
	}
	return itoa(i/10) + digits[i%10:i%10+1]
}

// IsENEM diz se a rubrica é a matriz ENEM.
func (r *Rubric) IsENEM() bool { return r.Kind == RubricENEM }

// EnemTotal soma os pontos dos níveis escolhidos (0 a 1.000 na matriz ENEM,
// PRD §7.4). Só faz sentido na rubrica ENEM.
func (r *Rubric) EnemTotal(chosen map[string]string) (int, error) {
	total := 0
	for _, c := range r.Criteria {
		code, ok := chosen[c.Key]
		if !ok {
			return 0, lessonplan.Invalid("falta a competência "+c.Name, lessonplan.FieldError{Field: c.Key, Reason: "required"})
		}
		found := false
		for _, l := range c.Levels {
			if l.Code == code {
				total += l.Points
				found = true
			}
		}
		if !found {
			return 0, lessonplan.Invalid("nível inexistente na competência "+c.Name, lessonplan.FieldError{Field: c.Key, Reason: "invalid"})
		}
	}
	return total, nil
}

// EnemMode é o modo de avaliação ENEM da série (PRD §7.5, RN-012).
type EnemMode string

const (
	EnemFormative   EnemMode = "formativo"
	EnemDevelopment EnemMode = "desenvolvimento"
	EnemSimulado    EnemMode = "simulado"
)

// EnemModeFor devolve o modo da série; vazio fora do 9º ao 3º EM.
func EnemModeFor(g Grade) EnemMode {
	switch g {
	case "EF9":
		return EnemFormative
	case "EM1", "EM2":
		return EnemDevelopment
	case "EM3":
		return EnemSimulado
	}
	return ""
}

// ShowsEnemScore diz se o aluno da série vê a pontuação estimada (EN-09):
// o 9º ano vê só os níveis.
func ShowsEnemScore(g Grade) bool {
	m := EnemModeFor(g)
	return m == EnemDevelopment || m == EnemSimulado
}
