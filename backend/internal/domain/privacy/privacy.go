// Package privacy descreve os direitos do titular sobre os dados de um aluno
// (F4-03, LGPD art. 18): o registro de finalidade e base legal de cada
// categoria de dado e o que acontece com ela quando a escola pede a exclusão.
//
// Decisão de produto (2026-12-04): a escola é a controladora e a Didax, a
// operadora. Quem executa é a administração da escola. Aluno com histórico
// (correção, chamada ou boletim) é anonimizado, porque a escola
// provavelmente precisa guardar o registro da vida escolar (art. 16, I);
// aluno sem histórico (cadastro por engano) pode ser excluído por inteiro.
//
// O catálogo é um rascunho técnico: as bases legais precisam da revisão do
// jurídico ou do encarregado (DPO) da escola antes de valer como registro
// oficial de tratamento.
package privacy

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Fate é o que a anonimização faz com uma categoria.
type Fate string

const (
	// FateErased: o dado é apagado.
	FateErased Fate = "erased"
	// FateAliased: o dado fica, ligado ao código anônimo em vez do nome.
	FateAliased Fate = "aliased"
)

// Category é uma categoria de dado do aluno no registro de tratamento.
type Category struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Data      string `json:"data"`
	Purpose   string `json:"purpose"`
	LegalBase string `json:"legal_base"`
	Retention string `json:"retention"`
	// OnErasure é o que a anonimização faz com a categoria.
	OnErasure Fate `json:"on_erasure"`
}

// CatalogVersion muda quando o catálogo muda; vai em toda exportação.
const CatalogVersion = "2026-12-30.2"

// LegalReviewPending marca o catálogo como rascunho técnico.
const LegalReviewPending = true

// Catalog é o registro de finalidade e base legal dos dados do aluno.
func Catalog() []Category {
	const minors = " Por serem dados de crianças e adolescentes, o tratamento observa o melhor interesse do titular (art. 14)."
	return []Category{
		{ID: "identification", Name: "Identificação", Data: "Nome, e-mail e turmas do aluno.",
			Purpose:   "Identificar o aluno nas turmas, avaliações, chamadas e relatórios.",
			LegalBase: "Execução do contrato de prestação de serviços educacionais (art. 7º, V) e cumprimento de obrigação legal da escola (art. 7º, II)." + minors,
			Retention: "Enquanto o aluno estiver matriculado; depois, enquanto a escola precisar do registro da vida escolar.",
			OnErasure: FateAliased},
		{ID: "account", Name: "Conta de acesso", Data: "E-mail de login, senha cifrada, sessões abertas, convites e foto de perfil.",
			Purpose:   "Permitir que o aluno entre no Didax e faça as atividades.",
			LegalBase: "Execução do contrato (art. 7º, V)." + minors,
			Retention: "Enquanto o aluno usar o Didax.",
			OnErasure: FateErased},
		{ID: "answers", Name: "Respostas e devolutivas", Data: "Texto das respostas, comentários por questão e devolutiva do professor.",
			Purpose:   "Corrigir as atividades e orientar o aluno.",
			LegalBase: "Execução do contrato (art. 7º, V)." + minors,
			Retention: "Enquanto a escola mantiver a avaliação.",
			OnErasure: FateErased},
		{ID: "scans", Name: "Digitalizações de provas", Data: "Imagens ou PDFs das provas em papel.",
			Purpose:   "Corrigir provas em papel por digitalização.",
			LegalBase: "Execução do contrato (art. 7º, V)." + minors,
			Retention: "Até o fim do ano letivo; depois são apagadas automaticamente.",
			OnErasure: FateErased},
		{ID: "observations", Name: "Observações pedagógicas", Data: "Texto livre do professor ou da coordenação sobre a aprendizagem do aluno.",
			Purpose:   "Acompanhar o aluno e planejar intervenções. Só os professores da turma e a coordenação acessam, e todo acesso fica no histórico.",
			LegalBase: "Execução do contrato (art. 7º, V)." + minors,
			Retention: "Enquanto o aluno estiver na turma.",
			OnErasure: FateErased},
		{ID: "interventions", Name: "Intervenções pedagógicas", Data: "Participação em intervenções: habilidades trabalhadas, situação do aluno no diagnóstico que as motivou, atividades e anotações do professor sobre o grupo.",
			Purpose:   "Planejar e acompanhar a recuperação das habilidades em dificuldade, e comparar o antes e o depois.",
			LegalBase: "Execução do contrato (art. 7º, V)." + minors,
			Retention: "Enquanto a escola mantiver o registro da vida escolar. As anotações ficam como o professor escreveu: revise-as se citarem o aluno pelo nome.",
			OnErasure: FateAliased},
		{ID: "investigations", Name: "Investigações de aprendizagem", Data: "Respostas do aluno às questões da atividade individual, a conclusão da regra e a habilidade anterior apontada como possível causa.",
			Purpose:   "Confirmar uma dificuldade antes de planejar a intervenção. O aluno e a família não veem a conclusão na tela.",
			LegalBase: "Execução do contrato (art. 7º, V)." + minors,
			Retention: "Enquanto a escola mantiver o registro da vida escolar.",
			OnErasure: FateAliased},
		{ID: "writings", Name: "Produções de texto", Data: "Textos do Letramento, fotos de manuscrito, transcrição, trechos citados e comentários da correção.",
			Purpose:   "Corrigir a produção textual e orientar a reescrita. O nível e a nota ficam no registro escolar, sob o código.",
			LegalBase: "Execução do contrato (art. 7º, V)." + minors,
			Retention: "Enquanto a escola mantiver a atividade.",
			OnErasure: FateErased},
		{ID: "readings", Name: "Leituras em voz alta", Data: "Áudio da leitura do aluno e palavras reconhecidas. A voz identifica a criança.",
			Purpose:   "Avaliar a fluência leitora. Os indicadores e a faixa ficam no registro escolar, sob o código.",
			LegalBase: "Execução do contrato (art. 7º, V), a confirmar para o áudio." + minors,
			Retention: "O áudio, até o prazo de retenção da escola; depois é apagado automaticamente.",
			OnErasure: FateErased},
		{ID: "school_record", Name: "Notas, frequência e boletim", Data: "Notas por avaliação e por questão, presenças, médias e boletins fechados.",
			Purpose:   "Registrar a vida escolar e acompanhar a aprendizagem.",
			LegalBase: "Cumprimento de obrigação legal da escola (art. 7º, II) e execução do contrato (art. 7º, V)." + minors,
			Retention: "Pelo prazo que a escola for obrigada a guardar o registro da vida escolar.",
			OnErasure: FateAliased},
		{ID: "skills", Name: "Desempenho por habilidade", Data: "Diagnóstico por habilidade BNCC, calculado das notas por questão.",
			Purpose:   "Identificar dificuldades e orientar a recuperação.",
			LegalBase: "Execução do contrato (art. 7º, V)." + minors,
			Retention: "Calculado na hora a partir das notas; não é guardado à parte.",
			OnErasure: FateAliased},
		{ID: "guardians", Name: "Vínculos com responsáveis", Data: "Quem é responsável pelo aluno no portal (F4-02): o responsável, o parentesco e quando o vínculo foi criado ou revogado.",
			Purpose:   "Dar ao responsável acesso ao que a escola liberou no portal sobre o aluno.",
			LegalBase: "Execução do contrato com a família (art. 7º, V) e melhor interesse da criança (art. 14, § 1º), a confirmar." + minors,
			Retention: "Enquanto o vínculo estiver ativo; o revogado fica registrado para a auditoria.",
			OnErasure: FateErased},
		{ID: "history", Name: "Histórico de alterações", Data: "Registro de quem alterou notas e quando.",
			Purpose:   "Rastrear alterações de notas e de configurações da escola.",
			LegalBase: "Cumprimento de obrigação legal (art. 7º, II) e exercício regular de direitos (art. 7º, VI).",
			Retention: "Enquanto a escola usar o Didax.",
			OnErasure: FateAliased},
	}
}

// Alias é o código anônimo do aluno: estável para a mesma escola e o mesmo
// aluno, sem revelar o nome ("Aluno removido 7F3A").
func Alias(tenantID, studentID string) string {
	h := sha256.Sum256([]byte("didax-privacy|" + tenantID + "|" + studentID))
	return "Aluno removido " + strings.ToUpper(hex.EncodeToString(h[:2]))
}

// IsAlias diz se o nome já é um código anônimo (aluno já anonimizado).
func IsAlias(name string) bool { return strings.HasPrefix(name, "Aluno removido ") }

// ConfirmMatches confere a confirmação digitada pela administração contra o
// nome do aluno, sem diferenciar maiúsculas, acentos nem espaços extras.
func ConfirmMatches(typed, name string) bool {
	n := fold(name)
	return n != "" && fold(typed) == n
}

func fold(s string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(strings.ToLower(strings.Join(strings.Fields(s), " "))) {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}
