// Package bncc carrega o catálogo de habilidades e permite busca.
package bncc

import (
	"encoding/json"
	"os"
	"strings"
	"unicode"
)

// Skill é uma habilidade do catálogo.
type Skill struct {
	Code          string `json:"code"`
	Description   string `json:"description"`
	ComponentName string `json:"component_name,omitempty"`
	YearsLabel    string `json:"years_label,omitempty"`
	Stage         string `json:"stage,omitempty"`
}

// Catalog é o índice em memória.
type Catalog struct {
	items []Skill
}

// Load lê o JSON do catálogo.
func Load(path string) (*Catalog, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var items []Skill
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, err
	}
	return New(items), nil
}

// LoadFirst carrega o primeiro caminho existente.
func LoadFirst(paths ...string) (*Catalog, error) {
	var last error
	for _, path := range paths {
		cat, err := Load(path)
		if err == nil {
			return cat, nil
		}
		last = err
	}
	return nil, last
}

// New monta o catálogo a partir das habilidades.
func New(items []Skill) *Catalog {
	return &Catalog{items: items}
}

// Search busca por código ou palavra, com filtro opcional de disciplina e série.
func (c *Catalog) Search(q, subject, grade string, limit int) []Skill {
	if c == nil {
		return []Skill{}
	}
	if limit <= 0 {
		limit = 20
	}
	needle := strings.ToLower(strings.TrimSpace(q))
	code := normalize(q)
	out := []Skill{}
	for _, item := range c.items {
		if subject != "" && item.ComponentName != "" && !strings.EqualFold(item.ComponentName, subject) && !strings.Contains(strings.ToLower(item.ComponentName), strings.ToLower(subject)) {
			continue
		}
		if grade != "" && item.YearsLabel != "" && !strings.Contains(strings.ToLower(item.YearsLabel), strings.ToLower(grade)) && !strings.Contains(strings.ToLower(grade), strings.ToLower(item.YearsLabel)) {
			continue
		}
		if needle != "" && !strings.Contains(strings.ToLower(item.Code), needle) && !strings.Contains(strings.ToLower(item.Description), needle) && normalize(item.Code) != code {
			continue
		}
		out = append(out, item)
		if len(out) >= limit {
			break
		}
	}
	return out
}

func normalize(code string) string {
	var b strings.Builder
	for _, r := range code {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(unicode.ToUpper(r))
		}
	}
	return b.String()
}
