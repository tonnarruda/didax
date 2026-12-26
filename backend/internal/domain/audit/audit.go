// Package audit é o histórico de alterações feitas pelos usuários da escola
// (F0-06, PRD §10.5): quem fez, em que escola, o quê, quando, o que mudou e
// de onde veio. Só inclusão: nada é editado nem apagado depois.
//
// O operador da Didax tem o seu próprio registro (domain/operator); este é o
// da escola, lido pela direção, pela coordenação e pelo suporte.
package audit

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Ações registradas.
const (
	GradeSet     = "nota.lancar"  // primeira nota da submissão
	GradeChange  = "nota.alterar" // nota que já existia mudou
	GradeSuggest = "nota.sugerir" // a IA sugeriu a nota; o professor ainda revisa
	// Letramento · Produção Textual (SPEC-023 RV-04): correção publicada e
	// revisão de correção já publicada, com os critérios mudados em relação à IA.
	LiteracyPublish    = "letramento.publicar"
	LiteracyRevise     = "letramento.revisar"
	ReadingSampleDraw  = "leitura.sorteio"     // sorteio da conferência por amostragem
	ReadingSampleCheck = "leitura.conferencia" // leitura sorteada conferida ou devolvida
	ReadingExport      = "leitura.exportar"    // planilha com as leituras dos alunos
	AssessmentPublic   = "avaliacao.publicar"
	PeriodClose        = "periodo.fechar"
	PeriodReopen       = "periodo.reabrir"
	TermChange         = "calendario.alterar"
	ClassStatus        = "turma.situacao"     // turma encerrada, arquivada ou reaberta (F1-03)
	CoordinatorClasses = "coordenacao.turmas" // turmas de um coordenador (F1-01b)
	ClassRollover      = "turma.virada"       // turma passada para o ano seguinte (F1-18)
	// Aluno e matrícula (SPEC-025 RF-11).
	StudentCreate    = "aluno.cadastrar"
	StudentUpdate    = "aluno.alterar"
	StudentStatus    = "aluno.situacao"
	StudentAccess    = "aluno.acesso"
	EnrollmentCreate = "matricula.criar"
	EnrollmentEnd    = "matricula.encerrar"
	EnrollmentMove   = "matricula.transferir"
	TeacherInvite    = "professor.convidar"
	// Direitos do titular (F4-03). O rótulo é o código anônimo depois da
	// anonimização, nunca o nome.
	PrivacyExport    = "lgpd.exportar"
	PrivacyAnonymize = "lgpd.anonimizar"
	PrivacyDelete    = "lgpd.excluir"
	// Observação pedagógica (F2-05): dado sensível de menor, todo acesso
	// entra no histórico, inclusive a leitura. O texto nunca vai para lá.
	ObservationRead   = "observacao.ler"
	ObservationCreate = "observacao.registrar"
	ObservationEdit   = "observacao.alterar"
	ObservationDelete = "observacao.excluir"
	// Intervenção pedagógica (F2-08). As anotações não vão para o histórico
	// (podem citar a família ou a saúde do aluno); o título e a situação vão.
	InterventionCreate   = "intervencao.registrar"
	InterventionEdit     = "intervencao.alterar"
	InterventionStatus   = "intervencao.situacao"
	InterventionActivity = "intervencao.atividade"
	// Relatório executivo da gestão (F4-05): quem gerou, de qual período.
	ExecutiveReport = "gestao.relatorio_executivo"
	// Portal dos responsáveis (F4-02): o que a escola libera e cada vínculo
	// criado ou revogado.
	GuardianPortal = "responsavel.portal"
	GuardianLink   = "responsavel.vincular"
	GuardianRevoke = "responsavel.revogar"
	// Letramento por professor: quem a escola escolheu para ter o módulo.
	FluencyTeachers = "letramento.professores"
)

// Origem da alteração.
const (
	OriginApp       = "app"      // o usuário fez na tela
	OriginAnswerKey = "gabarito" // correção automática pelo gabarito
	OriginAI        = "ia"       // sugestão da IA
	OriginSheet     = "folha"    // folha de respostas lida pelo OMR (SPEC-021)
)

// Change é um campo que mudou. Antes vazio: o campo não tinha valor.
type Change struct {
	Field  string
	Before string
	After  string
}

// Entry é uma alteração registrada.
type Entry struct {
	ID        string
	TenantID  string
	At        time.Time
	ActorID   string
	ActorName string
	ActorRole string
	Action    string
	// ClassIDs são as turmas envolvidas: a coordenação lê só as suas
	// (F1-01b). Vazio: alteração da escola toda (ex.: calendário).
	ClassIDs []string
	// Target identifica o objeto ("submission:<id>"); TargetLabel o descreve
	// para quem lê ("Prova de frações · Ana Souza").
	Target      string
	TargetLabel string
	Changes     []Change
	Reason      string
	Origin      string
	RequestID   string
}

// FormatScore escreve a nota como a escola lê: vírgula, até duas casas.
func FormatScore(v *float64) string {
	if v == nil {
		return ""
	}
	s := strconv.FormatFloat(*v, 'f', 2, 64)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	return strings.ReplaceAll(s, ".", ",")
}

// FormatPercent escreve a porcentagem ("75" → "75%").
func FormatPercent(v float64) string {
	return FormatScore(&v) + "%"
}

// Diff devolve os campos que mudaram, na ordem dada.
func Diff(fields []string, before, after map[string]string) []Change {
	var out []Change
	for _, f := range fields {
		if before[f] != after[f] {
			out = append(out, Change{Field: f, Before: before[f], After: after[f]})
		}
	}
	return out
}

// PeriodLabel descreve um período do calendário ("1º bimestre: 03/02 a 30/04").
func PeriodLabel(name, start, end string) string {
	return fmt.Sprintf("%s: %s a %s", name, shortDate(start), shortDate(end))
}

func shortDate(iso string) string {
	if t, err := time.Parse("2006-01-02", iso); err == nil {
		return t.Format("02/01/2006")
	}
	return iso
}
