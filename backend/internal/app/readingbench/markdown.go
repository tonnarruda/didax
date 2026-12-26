package readingbench

import (
	"fmt"
	"strconv"
	"strings"
)

func num(v *float64, decimals int) string {
	if v == nil {
		return "—"
	}
	return strings.Replace(strconv.FormatFloat(*v, 'f', decimals, 64), ".", ",", 1)
}

func pct(v *float64) string {
	if v == nil {
		return "—"
	}
	x := *v * 100
	return num(&x, 1) + "%"
}

func table(b *strings.Builder, header []string, rows [][]string) {
	line := func(cells []string) {
		for i, c := range cells {
			cells[i] = strings.ReplaceAll(c, "|", "/")
		}
		b.WriteString("| " + strings.Join(cells, " | ") + " |\n")
	}
	line(header)
	b.WriteString(strings.Repeat("|---", len(header)) + "|\n")
	for _, r := range rows {
		line(r)
	}
	b.WriteString("\n")
}

// Markdown é a concordância entre os avaliadores, em texto.
func (a Agreement) Markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Concordância entre %s e %s\n\n", a.A, a.B)
	table(&b, []string{"Medida", "Resultado"}, [][]string{
		{"Gravações avaliadas pelos dois", strconv.Itoa(a.Recordings)},
		{"Discordam se dá para avaliar", strconv.Itoa(a.Situation)},
		{"Palavras comparadas", strconv.Itoa(a.Words)},
		{"Mesma marca na palavra", pct(a.WordAgree)},
		{"Kappa das palavras (1 é perfeito, 0 é acaso)", num(a.WordKappa, 2)},
		{"Diferença média em palavras por minuto", num(a.WCPMDiff, 1)},
	})
	b.WriteString("## Prosódia\n\n")
	var rows [][]string
	for _, p := range a.Prosody {
		rows = append(rows, []string{p.Name, strconv.Itoa(p.N), pct(p.Exact), pct(p.Adjacent), num(p.Kappa, 2)})
	}
	table(&b, []string{"Dimensão", "Gravações", "Nota igual", "Igual ou vizinha", "Kappa ponderado"}, rows)
	b.WriteString("Kappa com traço: não dá para calcular, porque faltam notas ou os dois usaram sempre a mesma.\n")
	return b.String()
}

// Markdown é o relatório do benchmark (V04). Só tem códigos e totais.
func (r *Report) Markdown() string {
	var b strings.Builder
	b.WriteString("# Benchmark da Fluência Leitora\n\n")
	fmt.Fprintf(&b, "%d gravações no lote. %d inaudíveis também para os especialistas, fora da conta. **%d comparadas**, as que todos os modelos transcreveram.\n\n", r.Recordings, r.Unusable, r.Compared)
	b.WriteString("## Metas do PRD\n\n")
	b.WriteString("A meta só é dada como atingida ou não quando o intervalo de 95% inteiro confirma. Os alunos são sorteados com reposição para calcular o intervalo.\n\n")
	var rows [][]string
	for _, m := range r.Models {
		for _, g := range m.Goals {
			value, interval := num(g.Value, 2), "—"
			if g.Percent {
				value = pct(g.Value)
			}
			if g.Value != nil && (g.Low != 0 || g.High != 0) {
				interval = num(&g.Low, 2) + " a " + num(&g.High, 2)
				if g.Percent {
					interval = pct(&g.Low) + " a " + pct(&g.High)
				}
			}
			verdict := string(g.Verdict)
			if g.Why != "" {
				verdict += " (" + g.Why + ")"
			}
			rows = append(rows, []string{m.Model, g.Name, g.Target, value, interval, verdict})
		}
	}
	table(&b, []string{"Modelo", "Medida", "Meta", "Resultado", "Intervalo", "Situação"}, rows)
	b.WriteString("A prosódia atual é estimada só pelas pausas. A meta dela só vale depois da análise acústica (S04).\n\n")

	b.WriteString("## Erros de leitura\n\n")
	rows = nil
	for _, m := range r.Models {
		s := m.Overall
		rows = append(rows, []string{m.Model, pct(s.Hidden), pct(s.HiddenFlagged), pct(s.FalseErrors), pct(s.Precision), pct(s.Recall), pct(s.WordAgree)})
	}
	table(&b, []string{"Modelo", "Erros que o modelo escondeu", "Escondidos, mas sinalizados", "Acertos marcados como erro", "Precisão dos erros", "Erros encontrados", "Palavras em acordo"}, rows)
	b.WriteString("Erro escondido é o mais grave: a criança errou e o modelo \"consertou\" a palavra.\n\n")

	fmt.Fprintf(&b, "## Revisão e confiança (limites %d e %d)\n\n", r.Policy.ReviewBelow, r.Policy.HighFrom)
	rows = nil
	for _, m := range r.Models {
		s := m.Overall
		rows = append(rows, []string{m.Model, pct(s.Review), pct(s.High), pct(s.WrongAccepted)})
	}
	table(&b, []string{"Modelo", "Vão para revisão obrigatória", "Confiança alta", "Falso aceite"}, rows)
	b.WriteString("Falso aceite: entre as de confiança alta, as que erram mais de 5 palavras por minuto. Hoje nenhuma leitura é publicada sozinha.\n\n")

	b.WriteString("## Operação\n\n")
	rows = nil
	for _, m := range r.Models {
		cost := "não informado"
		if m.USDPerItem != nil {
			cost = "US$ " + num(m.USDPerItem, 4)
		}
		skipped := "nenhuma"
		if len(m.NotAnalyzed) > 0 {
			skipped = fmt.Sprintf("%d (%s)", len(m.NotAnalyzed), strings.Join(m.NotAnalyzed, ", "))
		}
		rows = append(rows, []string{m.Model, skipped, num(m.Overall.Speed, 2), cost})
	}
	table(&b, []string{"Modelo", "Não transcritas", "Segundos por segundo de áudio", "Custo por gravação"}, rows)

	for _, m := range r.Models {
		fmt.Fprintf(&b, "## %s: por grupo\n\n", m.Model)
		rows = nil
		for _, g := range m.Groups {
			s := g.Summary
			rows = append(rows, []string{g.Name + ": " + g.Value, strconv.Itoa(s.Students), strconv.Itoa(s.Recordings), pct(s.WER), num(s.WCPMError, 1), pct(s.Hidden), pct(s.FalseErrors)})
		}
		if len(rows) == 0 {
			b.WriteString("Nenhuma coluna de grupo em gravacoes.csv.\n\n")
		} else {
			table(&b, []string{"Grupo", "Alunos", "Gravações", "Erro de transcrição", "Erro em palavras/min", "Erros escondidos", "Acertos marcados como erro"}, rows)
			fmt.Fprintf(&b, "Grupo com menos de %d alunos serve de indício, não de conclusão.\n\n", minStudents)
		}
		b.WriteString("Gravações para ouvir de novo, da maior diferença para a menor:\n\n")
		rows = nil
		for _, w := range m.Worst {
			rows = append(rows, []string{w.ID, num(&w.HumanWCPM, 1), num(&w.MachineWCPM, 1), strconv.Itoa(w.Hidden), strconv.Itoa(w.False)})
		}
		table(&b, []string{"Gravação", "Palavras/min (pessoa)", "Palavras/min (modelo)", "Erros escondidos", "Acertos marcados como erro"}, rows)
	}
	return b.String()
}
