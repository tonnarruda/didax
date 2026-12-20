// Package tip escolhe a dica do dia para professor e coordenação.
package tip

import "time"

// Tip é a dica mostrada na home.
type Tip struct {
	Text string `json:"text"`
	CTA  string `json:"cta"`
	Path string `json:"path"`
}

var catalog = []Tip{
	{Text: "Comece o dia pela turma: veja quem está nela antes de preparar a próxima aula.", CTA: "Ver turmas", Path: "/turmas"},
	{Text: "Uma aula boa cabe no tempo da turma. Escreva o objetivo em uma frase antes de montar a atividade.", CTA: "Ver turmas", Path: "/turmas"},
	{Text: "Peça para o aluno explicar o raciocínio, não só a resposta. Isso mostra o que ainda falta.", CTA: "Ver turmas", Path: "/turmas"},
	{Text: "Revise a frequência da semana. Falta repetida pede conversa cedo, não no fim do bimestre.", CTA: "Ver turmas", Path: "/turmas"},
	{Text: "Combine com a turma o que será cobrado antes da avaliação. Critério claro reduz surpresa na correção.", CTA: "Ver turmas", Path: "/turmas"},
	{Text: "Um exemplo resolvido na lousa vale mais do que três páginas de instrução.", CTA: "Ver turmas", Path: "/turmas"},
	{Text: "Separe cinco minutos no fim da aula para o aluno dizer o que entendeu.", CTA: "Ver turmas", Path: "/turmas"},
}

// ForDay devolve a dica estável da data.
func ForDay(day time.Time) Tip {
	if len(catalog) == 0 {
		return Tip{}
	}
	idx := day.YearDay() % len(catalog)
	return catalog[idx]
}
