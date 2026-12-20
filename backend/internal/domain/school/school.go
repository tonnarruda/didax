// Package school descreve a escola (tenant) e o slug do endereço.
package school

import (
	"regexp"
	"strings"
)

// Status é o estado da escola.
type Status string

const (
	// StatusActive permite login.
	StatusActive Status = "active"
	// StatusSuspended bloqueia login.
	StatusSuspended Status = "suspended"
)

// Module é um módulo da escola. O essencial está sempre ligado.
type Module string

const (
	// ModuleEssencial é o núcleo pedagógico.
	ModuleEssencial Module = "essencial"
	// ModuleGestao liga materiais, quiz, diagnóstico e boletim.
	ModuleGestao Module = "gestao"
	// ModuleFluencia liga o Letramento.
	ModuleFluencia Module = "fluencia"
)

var slugPattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

var reservedSlugs = map[string]struct{}{
	"admin":      {},
	"www":        {},
	"api":        {},
	"backoffice": {},
}

// School é a escola no sistema novo.
type School struct {
	ID               string
	Slug             string
	Name             string
	Status           Status
	Modules          []Module
	LiteracyWriting   bool
	LiteracyTeachers  []string
	CreditQuota       int
	CreditUsed        int
	CreditMode        string
	CreditCaps        map[string]int
	CreditTeacherUsed map[string]int
}

// ValidSlug confere o slug usado no host da escola.
func ValidSlug(slug string) bool {
	if _, reserved := reservedSlugs[slug]; reserved {
		return false
	}
	return slugPattern.MatchString(slug)
}

// Active diz se a escola pode receber login.
func (s School) Active() bool {
	return s.Status == StatusActive
}

// HasModule diz se o módulo está ligado. O essencial nunca desliga.
func (s School) HasModule(module Module) bool {
	if module == ModuleEssencial || module == "" {
		return true
	}
	for _, item := range s.Modules {
		if item == module {
			return true
		}
	}
	return false
}

// ModuleNames devolve os módulos ligados, com o essencial na frente.
func (s School) ModuleNames() []string {
	out := []string{string(ModuleEssencial)}
	seen := map[Module]struct{}{ModuleEssencial: {}}
	for _, item := range s.Modules {
		if item == "" {
			continue
		}
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		out = append(out, string(item))
	}
	return out
}

// NormalizeSlug deixa o slug em minúsculas, sem espaço.
func NormalizeSlug(slug string) string {
	return strings.ToLower(strings.TrimSpace(slug))
}

// SlugFromLegacyID tira o slug do identificador do backoffice atual (sch_nome).
func SlugFromLegacyID(id string) string {
	id = NormalizeSlug(id)
	rest, ok := strings.CutPrefix(id, "sch_")
	if !ok || rest == "" {
		return ""
	}
	if !ValidSlug(rest) {
		return ""
	}
	return rest
}
