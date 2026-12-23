// Package commercialplan descreve os planos comerciais do Didax
// (DIDAX-BACKOFFICE2.0 RF-005). Mudar preço cria versão nova; contrato já
// fechado guarda os próprios valores e não muda (regra 8).
package commercialplan

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// Periodicity é a periodicidade da cobrança.
type Periodicity string

const (
	Monthly    Periodicity = "mensal"
	Quarterly  Periodicity = "trimestral"
	Semiannual Periodicity = "semestral"
	Annual     Periodicity = "anual"
)

// Months é quantos meses a periodicidade cobre.
func (p Periodicity) Months() int {
	switch p {
	case Monthly:
		return 1
	case Quarterly:
		return 3
	case Semiannual:
		return 6
	case Annual:
		return 12
	}
	return 0
}

// Pricing é o modelo de preço.
type Pricing string

const (
	// PerStudent: preço por aluno licenciado por mês, com mínimo mensal (COM-001).
	PerStudent Pricing = "por_aluno"
	// Fixed: valor fixo por mês.
	Fixed Pricing = "fixo"
	// PerCorrection: preço por correção do Letramento, com um mínimo de
	// correções por mês (decisão de 2026-12-23). Só para plano com produção
	// textual ou Redação ENEM. A proposta diz quantas correções por mês.
	PerCorrection Pricing = "por_correcao"
)

// Kind é o tipo do plano na proposta (decisão de 2026-12-23): a proposta
// leva no máximo um principal (ex.: Core ou Gestão) e quantos adicionais
// quiser (ex.: Redação ENEM).
type Kind string

const (
	KindPrincipal Kind = "principal"
	KindAddon     Kind = "adicional"
)

// Status do plano.
type Status string

const (
	StatusActive   Status = "active"
	StatusInactive Status = "inactive"
)

// Limites.
const (
	MaxName        = 80
	MaxDescription = 1_000
	MaxCents       = 100_000_000_00 // R$ 100 milhões
	MaxStudents    = 1_000_000
	MaxFeatures    = 30
	// DefaultMinCorrections é o mínimo de correções por mês do plano por
	// correção (decisão de 2026-12-23), editável por plano.
	DefaultMinCorrections = 1_000
	MaxCorrections        = 10_000_000
)

// Terms são os campos de preço que versionam.
type Terms struct {
	Pricing              Pricing `json:"pricing"`
	PricePerStudentCents int64   `json:"price_per_student_cents"`
	MinimumCents         int64   `json:"minimum_cents"`
	// PricePerCorrectionCents e MinCorrections: plano por correção.
	PricePerCorrectionCents int64       `json:"price_per_correction_cents"`
	MinCorrections          int         `json:"min_corrections"`
	FixedCents              int64       `json:"fixed_cents"`
	Periodicity             Periodicity `json:"periodicity"`
	// StudentLimit é o teto de alunos licenciados do plano; 0 = sem teto.
	StudentLimit int `json:"student_limit"`
}

// Version é uma versão de preço do plano.
type Version struct {
	Version int       `json:"version"`
	At      time.Time `json:"at"`
	By      string    `json:"by"`
	Terms   Terms     `json:"terms"`
}

// Plan é um plano comercial.
type Plan struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	// Modules são os recursos do plano (DIDAX-COM-004), montados no
	// backoffice. Plano antigo não tem: vale Package (core, gestao) mais
	// Addons (fluencia). Use ModuleList.
	Modules []school.Module `json:"modules"`
	// Kind: principal ou adicional. Vazio (plano antigo) é principal.
	Kind    Kind     `json:"kind"`
	Package string   `json:"package"`
	Addons  []string `json:"addons"`
	// Features são as funcionalidades incluídas, em texto (para proposta e tela).
	Features []string `json:"features"`
	Terms
	Status    Status    `json:"status"`
	Version   int       `json:"version"`
	Versions  []Version `json:"versions"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Normalize limpa espaços e listas.
func (p Plan) Normalize() Plan {
	p.Name = strings.TrimSpace(p.Name)
	p.Description = strings.TrimSpace(p.Description)
	p.Package = strings.TrimSpace(p.Package)
	p.Features = cleanList(p.Features)
	p.Addons = cleanList(p.Addons)
	if len(p.Modules) > 0 {
		if norm, err := school.NormalizeModules(p.Modules); err == nil {
			p.Modules = norm
		}
	}
	if p.Status == "" {
		p.Status = StatusActive
	}
	if p.Kind == "" {
		p.Kind = KindPrincipal
	}
	return p
}

func cleanList(in []string) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, v := range in {
		v = strings.TrimSpace(v)
		if v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

// Validate confere o plano.
func (p Plan) Validate() error {
	var fe []lessonplan.FieldError
	add := func(f, r string) { fe = append(fe, lessonplan.FieldError{Field: f, Reason: r}) }
	if p.Name == "" {
		add("name", "required")
	} else if utf8.RuneCountInString(p.Name) > MaxName {
		add("name", "too_long")
	}
	if utf8.RuneCountInString(p.Description) > MaxDescription {
		add("description", "too_long")
	}
	var selErr error
	if len(p.Modules) > 0 {
		if selErr = school.ValidateSelection(p.Modules, "modules"); selErr != nil {
			add("modules", "invalid")
		}
	} else {
		if _, ok := school.PackageModules(p.Package); !ok {
			add("modules", "required")
		}
		for _, a := range p.Addons {
			if _, ok := school.LegacyModule(a); !ok {
				add("addons", "invalid")
				break
			}
		}
	}
	if len(p.Features) > MaxFeatures {
		add("features", "too_many")
	}
	switch p.Pricing {
	case PerStudent:
		if p.PricePerStudentCents <= 0 || p.PricePerStudentCents > MaxCents {
			add("price_per_student_cents", "out_of_range")
		}
		if p.MinimumCents < 0 || p.MinimumCents > MaxCents {
			add("minimum_cents", "out_of_range")
		}
	case Fixed:
		if p.FixedCents <= 0 || p.FixedCents > MaxCents {
			add("fixed_cents", "out_of_range")
		}
	case PerCorrection:
		if p.PricePerCorrectionCents <= 0 || p.PricePerCorrectionCents > MaxCents {
			add("price_per_correction_cents", "out_of_range")
		}
		if p.MinCorrections < 1 || p.MinCorrections > MaxCorrections {
			add("min_corrections", "out_of_range")
		}
		if len(CorrectionScope(p.ModuleList())) == 0 {
			add("pricing", "needs_correction_module")
		}
	default:
		add("pricing", "invalid")
	}
	if p.Periodicity.Months() == 0 {
		add("periodicity", "invalid")
	}
	if p.StudentLimit < 0 || p.StudentLimit > MaxStudents {
		add("student_limit", "out_of_range")
	}
	if p.Status != StatusActive && p.Status != StatusInactive {
		add("status", "invalid")
	}
	if p.Kind != "" && p.Kind != KindPrincipal && p.Kind != KindAddon {
		add("kind", "invalid")
	}
	if len(fe) == 1 && selErr != nil {
		return selErr // a mensagem diz qual recurso ficou sem a dependência
	}
	if len(fe) > 0 {
		return lessonplan.Invalid("confira os campos do plano", fe...)
	}
	return nil
}

// ModuleList são os recursos do plano: a lista montada ou, no plano antigo,
// o nível mais os adicionais.
func (p Plan) ModuleList() []school.Module {
	return school.ModulesOf(p.Modules, p.Package, p.Addons)
}

// CorrectionScope são as partes do Letramento que consomem correção entre
// os recursos (produção textual e Redação ENEM): o escopo do saldo do plano
// por correção.
func CorrectionScope(mods []school.Module) []school.Module {
	var out []school.Module
	for _, m := range mods {
		if m == school.ModuleProducaoTextual || m == school.ModuleRedacaoEnem {
			out = append(out, m)
		}
	}
	return out
}

// MonthlyCents é o valor mensal de referência para os alunos licenciados.
func (t Terms) MonthlyCents(students int) int64 {
	if t.Pricing == Fixed {
		return t.FixedCents
	}
	if t.Pricing == PerCorrection {
		return int64(t.MinCorrections) * t.PricePerCorrectionCents
	}
	v := int64(students) * t.PricePerStudentCents
	if v < t.MinimumCents {
		v = t.MinimumCents
	}
	return v
}

// TermsDiff descreve a mudança de preço, antes → depois.
func TermsDiff(a, b Terms) string {
	var out []string
	cents := func(label string, x, y int64) {
		if x != y {
			out = append(out, fmt.Sprintf("%s %d → %d centavos", label, x, y))
		}
	}
	if a.Pricing != b.Pricing {
		out = append(out, fmt.Sprintf("modelo %s → %s", a.Pricing, b.Pricing))
	}
	cents("preço por aluno", a.PricePerStudentCents, b.PricePerStudentCents)
	cents("mínimo", a.MinimumCents, b.MinimumCents)
	cents("valor fixo", a.FixedCents, b.FixedCents)
	cents("preço por correção", a.PricePerCorrectionCents, b.PricePerCorrectionCents)
	if a.MinCorrections != b.MinCorrections {
		out = append(out, fmt.Sprintf("mínimo de correções %d → %d", a.MinCorrections, b.MinCorrections))
	}
	if a.Periodicity != b.Periodicity {
		out = append(out, fmt.Sprintf("periodicidade %s → %s", a.Periodicity, b.Periodicity))
	}
	if a.StudentLimit != b.StudentLimit {
		out = append(out, fmt.Sprintf("limite de alunos %d → %d", a.StudentLimit, b.StudentLimit))
	}
	return strings.Join(out, "; ")
}

// Defaults são os planos do DIDAX-COM-001, criados na primeira subida.
func Defaults() []Plan {
	return []Plan{
		{
			ID: "plan_core", Name: "Core", Package: school.PackageCore,
			Description: "Planejamento, avaliações e correção com IA, com professores ilimitados.",
			Features: []string{"Planos de aula com IA (geração, revisão, sequência, plano anual)", "Banco de questões e avaliações com IA",
				"Correção: caderno com QR, bolhas sem IA, discursivas transcritas e corrigidas pela IA", "Painel da coordenação e da direção"},
			Terms:  Terms{Pricing: PerStudent, PricePerStudentCents: 490, MinimumCents: 99_000, Periodicity: Monthly},
			Status: StatusActive,
		},
		{
			ID: "plan_gestao", Name: "Gestão", Package: school.PackageGestao,
			Description: "Tudo do Core, mais materiais, quiz ao vivo, diagnóstico e o portal dos responsáveis.",
			Features: []string{"Tudo do Core", "Materiais (slides e fichas) com IA", "Quiz ao vivo com IA",
				"Diagnóstico por habilidade BNCC e intervenções", "Portal dos responsáveis, frequência e boletim"},
			Terms:  Terms{Pricing: PerStudent, PricePerStudentCents: 790, MinimumCents: 149_000, Periodicity: Monthly},
			Status: StatusActive,
		},
	}
}
