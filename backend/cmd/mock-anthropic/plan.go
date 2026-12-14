package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Plano de aula no mock: as perguntas do alinhamento com o Tuco
// (emitir_perguntas) e o plano gerado (emitir_plano_de_aula). O conteúdo é de
// exemplo, montado com o assunto, a disciplina, a série e a duração do pedido,
// para o fluxo inteiro rodar sem a IA real.

var promptField = regexp.MustCompile(`(?m)^- ([^:\n]+): (.+)$`)

// briefing lê as linhas "- Campo: valor" do pedido (prompts.go).
func briefing(text string) map[string]string {
	out := map[string]string{}
	for _, m := range promptField.FindAllStringSubmatch(text, -1) {
		key := strings.TrimSpace(m[1])
		if _, seen := out[key]; !seen {
			out[key] = strings.TrimSpace(m[2])
		}
	}
	return out
}

func orDefault(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

func clarifyPlan(text string) map[string]any {
	theme := orDefault(briefing(text)["Assunto"], "o tema da aula")
	return map[string]any{"questions": []map[string]any{
		{
			"question": fmt.Sprintf("Qual recorte de \"%s\" priorizar?", theme),
			"options":  []string{"Conceitos e definições", "Causas e consequências", "Aplicações no cotidiano"},
		},
		{
			"question": "Como a turma costuma aprender melhor?",
			"options":  []string{"Com exemplos visuais", "Discutindo em grupo", "Resolvendo exercícios"},
		},
		{
			"question": "Há alunos que precisam de adaptação?",
			"options":  []string{"Não", "Sim, suporte visual e glossário", "Sim, tempo fracionado e pausas"},
		},
	}}
}

func lessonPlan(text string) map[string]any {
	f := briefing(text)
	theme := orDefault(f["Assunto"], "Tema da aula")
	subject := orDefault(f["Disciplina"], "a disciplina")
	grade := orDefault(f["Ano/série"], "a turma")
	total := 50
	if n, err := strconv.Atoi(strings.Fields(orDefault(f["Carga horária"], "50"))[0]); err == nil && n > 0 {
		total = n
	}
	skills := bnccSkills(text, subject, grade)
	// Abertura 20%, desenvolvimento 60%, fechamento o resto.
	open, dev := total/5, total*3/5
	closing := total - open - dev
	stage := func(name string, min int, desc, script, action string) map[string]any {
		return map[string]any{
			"name": name, "duration_minutes": min, "description": desc,
			"teacher_script": script, "student_action": action, "skills": []string{},
		}
	}
	return map[string]any{
		"title":   theme,
		"summary": fmt.Sprintf("Plano de exemplo (mock) sobre %s para %s.", theme, grade),
		"objectives": []string{
			fmt.Sprintf("Compreender as ideias centrais de %s.", theme),
			fmt.Sprintf("Relacionar %s a situações do cotidiano.", theme),
			"Explicar com as próprias palavras o que aprendeu.",
		},
		"competencies": []map[string]any{
			{"code": "CG02", "description": "Exercitar a curiosidade intelectual e recorrer à abordagem própria das ciências."},
		},
		"skills":      skills,
		"syllabus":    fmt.Sprintf("%s em %s (%s).", theme, subject, grade),
		"methodology": "Aula expositiva dialogada com atividade em duplas.",
		"stages": []map[string]any{
			stage("Abertura", open, "Levantamento do que a turma já sabe sobre o tema.",
				fmt.Sprintf("\"O que vocês já ouviram falar sobre %s?\"", theme), "Respondem e registram ideias no quadro."),
			stage("Desenvolvimento", dev, "Explicação com exemplos e atividade em duplas.",
				"\"Vamos ver um exemplo juntos. Agora tentem vocês.\"", "Resolvem a atividade em duplas e comparam respostas."),
			stage("Fechamento", closing, "Síntese coletiva e verificação rápida.",
				"\"Em uma frase: o que levamos da aula de hoje?\"", "Escrevem uma frase-síntese e entregam."),
		},
		"resources":  []string{"Quadro e giz", "Folha de atividade impressa"},
		"assessment": []string{"Participação na abertura", "Atividade em duplas", "Frase-síntese do fechamento"},
		"activities": []map[string]any{
			{"title": "Atividade em duplas", "description": fmt.Sprintf("Três situações sobre %s para resolver e justificar.", theme), "duration_minutes": dev / 2},
		},
		"homework": fmt.Sprintf("Trazer um exemplo do dia a dia relacionado a %s.", theme),
		"notes":    "Conteúdo gerado pelo mock local da IA: só para teste.",
	}
}

var preferredSkill = regexp.MustCompile(`(?m)^  - ([A-Z]{2}[0-9]{2}[A-Z]{2}[0-9]{2,3})(?::\s*(.+))?$`)

var subjectCode = map[string]string{
	"Matemática": "MA", "Língua Portuguesa": "LP", "Português": "LP", "História": "HI",
	"Geografia": "GE", "Ciências": "CI", "Arte": "AR", "Educação Física": "EF", "Inglês": "LI",
	"Língua Inglesa": "LI", "Ensino Religioso": "ER",
}

// bnccSkills usa as habilidades que o professor escolheu; sem elas, monta a
// primeira habilidade da série e da disciplina (EF05MA01). O Didax confere os
// códigos no catálogo depois e descarta o que não existir.
func bnccSkills(text, subject, grade string) []map[string]any {
	var out []map[string]any
	for _, m := range preferredSkill.FindAllStringSubmatch(text, -1) {
		out = append(out, map[string]any{"code": m[1], "description": orDefault(strings.TrimSpace(m[2]), "Habilidade escolhida pelo professor.")})
	}
	if len(out) > 0 {
		return out
	}
	year := regexp.MustCompile(`[0-9]+`).FindString(grade)
	if len(year) == 1 {
		year = "0" + year
	}
	code := fmt.Sprintf("EF%s%s01", orDefault(year, "05"), orDefault(subjectCode[subject], "MA"))
	return []map[string]any{{"code": code, "description": "Habilidade de exemplo do mock."}}
}
