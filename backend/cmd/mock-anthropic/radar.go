package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Radar pedagógico: questões do conjunto de investigação, plano de intervenção
// e pré-requisitos. Tudo determinístico e com "(mock)" no texto, para ninguém
// confundir com conteúdo real.

// scenes são enunciados sem palavras em comum: o app recusa questão parecida
// com outra do mesmo pedido ou do banco.
var scenes = []string{
	"Uma caixa tem %d lápis. Quantos lápis cabem em %d caixas iguais?",
	"Cada ônibus leva %d passageiros. Quantas pessoas viajam em %d ônibus lotados?",
	"Uma padaria assa %d pães por fornada. Qual o total depois de %d fornadas?",
	"Um livro traz %d figurinhas por página. Calcule as figurinhas em %d páginas.",
	"A biblioteca guarda %d revistas em cada estante. Descubra o acervo de %d estantes.",
	"Num jardim foram plantadas %d mudas por canteiro. Conte as mudas de %d canteiros.",
	"Um ciclista percorre %d quilômetros por dia. Que distância faz em %d dias?",
	"O cinema vende %d ingressos por sessão. Some a venda de %d sessões cheias.",
	"Cada bandeja leva %d ovos. Indique o número de ovos em %d bandejas.",
	"Uma torneira enche %d litros por hora. Determine o volume após %d horas.",
	"O time marcou %d pontos por partida. Obtenha a pontuação em %d partidas.",
	"Uma costureira usa %d botões por camisa. Encontre os botões para %d camisas.",
	"O pomar rende %d maçãs por árvore. Estime a colheita de %d árvores.",
	"Um prédio possui %d janelas por andar. Informe as janelas de %d andares.",
	"A fábrica monta %d brinquedos por turno. Mostre a produção em %d turnos.",
	"Cada aquário abriga %d peixes. Registre os peixes de %d aquários.",
}

// freeScenes são os enunciados ainda não usados, começando em from.
func freeScenes(avoid []string, from int) []string {
	used := strings.Join(avoid, "\n")
	out := []string{}
	for i := range scenes {
		s := scenes[(from+i)%len(scenes)]
		if !strings.Contains(used, strings.SplitN(s, "%d ", 2)[0]) {
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		return scenes
	}
	return out
}

// questions devolve múltipla escolha com contas simples, na dificuldade e na
// habilidade pedidas.
func questions(text string) map[string]any {
	var in struct {
		Theme        string
		Subject      string
		Grade        string
		Count        int
		SkillCodes   []string
		Avoid        []string
		Difficulty   string
		Difficulties []string
		Types        []struct {
			Type  string
			Count int
		}
		AllowedSkills []struct {
			Code string `json:"code"`
		}
	}
	_ = json.Unmarshal([]byte(between(text, "dados_do_professor")), &in)
	codes := in.SkillCodes
	if len(codes) == 0 && len(in.AllowedSkills) > 0 {
		codes = []string{in.AllowedSkills[0].Code}
	}
	levels := in.Difficulties
	if len(levels) == 0 {
		levels = []string{in.Difficulty}
	}
	kinds := []string{}
	for _, t := range in.Types {
		for range t.Count {
			kinds = append(kinds, t.Type)
		}
	}
	step := map[string]int{"easy": 3, "medium": 14, "hard": 127}
	free := freeScenes(in.Avoid, pick(fmt.Sprint(codes, levels), len(scenes)))
	items := []map[string]any{}
	for i := range in.Count {
		d := levels[i%len(levels)]
		kind := "mcq"
		if i < len(kinds) {
			kind = kinds[i]
		}
		a, b := step[d]+pick(fmt.Sprint(codes, d, i), 9), 2+i
		item := map[string]any{"prompt": fmt.Sprintf("(mock) "+free[i%len(free)], a, b), "type": kind,
			"choices": []string{}, "answer": fmt.Sprint(a * b), "difficulty": d, "subject": in.Subject, "grade": in.Grade, "skill_codes": codes, "tags": []string{}}
		switch kind {
		case "mcq":
			item["choices"] = []string{fmt.Sprint(a*b - b), fmt.Sprint(a * b), fmt.Sprint(a + b), fmt.Sprint(a*b + 10)}
		case "true_false":
			item["prompt"], item["answer"] = fmt.Sprintf("(mock) %d × %d = %d.", a, b, a*b), "true"
		}
		items = append(items, item)
	}
	return map[string]any{"items": items}
}

func interventionPlan(text string) map[string]any {
	var in struct {
		Students int `json:"students"`
		Skills   []struct {
			Code   string `json:"code"`
			Causes []struct {
				Code string `json:"code"`
			} `json:"possible_causes"`
		} `json:"skills"`
	}
	_ = json.Unmarshal([]byte(between(text, "dados_do_professor")), &in)
	code, first := "a habilidade", "Retome o conceito com material concreto antes do registro escrito."
	if len(in.Skills) > 0 {
		code = in.Skills[0].Code
		if len(in.Skills[0].Causes) > 0 {
			first = "Comece por " + in.Skills[0].Causes[0].Code + ": a dificuldade pode vir dela."
		}
	}
	return map[string]any{
		"objective":        fmt.Sprintf("(mock) Resolver problemas de %s explicando o caminho usado.", code),
		"strategies":       []string{first, fmt.Sprintf("Divida os %d alunos em duplas com níveis próximos.", in.Students), "Peça que cada dupla explique uma solução em voz alta."},
		"activities":       []string{"Representar três situações com desenho ou material.", "Resolver quatro problemas curtos, do mais simples ao mais próximo da prova."},
		"success_criteria": "Cada aluno acerta pelo menos 4 de 5 problemas parecidos, sem ajuda.",
	}
}

func prerequisites(text string) map[string]any {
	var in struct {
		Candidates []struct {
			Code string `json:"code"`
		} `json:"candidates"`
	}
	_ = json.Unmarshal([]byte(between(text, "dados_do_professor")), &in)
	out := []map[string]string{}
	if n := len(in.Candidates); n > 0 {
		out = append(out, map[string]string{"code": in.Candidates[pick(text, n)].Code, "justification": "(mock) Usa o que se aprende na habilidade anterior."})
	}
	return map[string]any{"prerequisites": out}
}
