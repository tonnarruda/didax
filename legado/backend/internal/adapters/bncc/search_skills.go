package bncc

import (
	"sort"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/ports"
)

// SearchSkills implementa ports.BNCCSearcher para a ferramenta de consulta do
// chat. Diferente de Search (busca do wizard, que exige o trecho inteiro na
// descrição), aqui o termo é quebrado em palavras e o resultado vem ordenado
// pelo número de palavras encontradas: o modelo escreve "frações
// equivalentes" e a descrição oficial diz "Identificar frações equivalentes".
func (c *Catalog) SearchSkills(term, stage, subject, grade string, limit int) []ports.BNCCSkill {
	if c == nil {
		return nil
	}
	if limit <= 0 {
		limit = 15
	}
	term = strings.TrimSpace(term)
	if term != "" && !strings.ContainsAny(term, " \t") {
		if s, ok := c.Lookup(term); ok {
			return []ports.BNCCSkill{toPort(s)}
		}
	}

	subjectFolded := fold(strings.TrimSpace(subject))
	sc := resolveScope(stage, subjectFolded, strings.TrimSpace(grade))
	words := searchWords(term)
	if len(words) == 0 && subjectFolded == "" && !sc.gradeOK && sc.stage != "EI" {
		return nil // sem termo nem recorte, a lista seria o catálogo inteiro
	}
	if sc.unknownSubject() {
		// Disciplina fora do catálogo (ex.: Robótica): sem isso o filtro
		// de disciplina sumiria e viriam habilidades de todas as disciplinas.
		return nil
	}

	type hit struct {
		skill Skill
		score int
	}
	var hits []hit
	for _, s := range c.items {
		if !strings.HasPrefix(s.Code, "E") { // só habilidades, não competências
			continue
		}
		if !sc.match(s) {
			continue
		}
		score := 1
		if len(words) > 0 {
			text := fold(s.Description)
			score = 0
			for _, w := range words {
				if strings.Contains(text, w) {
					score++
				}
			}
			if score == 0 {
				continue
			}
		}
		hits = append(hits, hit{s, score})
	}
	// Mais palavras encontradas primeiro; no empate, o grupo etário da série
	// (Infantil 5 → EI03) antes dos outros grupos do Infantil.
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].score != hits[j].score {
			return hits[i].score > hits[j].score
		}
		return sc.group != "" && hits[i].skill.AgeGroup == sc.group && hits[j].skill.AgeGroup != sc.group
	})
	if len(hits) > limit {
		hits = hits[:limit]
	}
	out := make([]ports.BNCCSkill, 0, len(hits))
	for _, h := range hits {
		out = append(out, toPort(h.skill))
	}
	return out
}

func toPort(s Skill) ports.BNCCSkill {
	comp, years := s.ComponentName, s.YearsLabel
	if comp == "" {
		comp = s.AreaName // ensino médio: área, não componente
	}
	if years == "" && s.Stage == "EM" {
		years = "Ensino Médio"
	}
	return ports.BNCCSkill{Code: s.Code, Description: s.Description, Component: comp, Years: years}
}

// stopWords são palavras que aparecem em quase toda descrição e só poluem a nota.
var stopWords = map[string]bool{
	"com": true, "para": true, "por": true, "dos": true, "das": true, "uma": true, "que": true,
	"como": true, "entre": true, "sobre": true, "nas": true, "nos": true, "ano": true, "anos": true,
	"habilidade": true, "habilidades": true, "bncc": true,
}

// searchWords dobra acentos, descarta palavras curtas ou genéricas e reduz o
// plural e o sufixo -ção: "frações" e "fração" viram "frac", "decimais" vira
// "decima" (casa com "decimal" e "decimais"), "porcentagem" vira "porcentage".
func searchWords(term string) []string {
	var out []string
	seen := map[string]bool{}
	for _, w := range strings.FieldsFunc(fold(term), func(r rune) bool {
		return !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9')
	}) {
		if len(w) < 3 || stopWords[w] {
			continue
		}
		for _, suf := range []struct{ from, to string }{{"coes", "c"}, {"cao", "c"}, {"gens", "ge"}, {"gem", "ge"}, {"ais", "a"}, {"oes", ""}, {"aes", ""}, {"es", ""}, {"s", ""}} {
			if strings.HasSuffix(w, suf.from) && len(w)-len(suf.from)+len(suf.to) >= 3 {
				w = strings.TrimSuffix(w, suf.from) + suf.to
				break
			}
		}
		if !seen[w] {
			seen[w] = true
			out = append(out, w)
		}
	}
	return out
}
