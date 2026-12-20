// Package history é o histórico de alterações da escola.
package history

import (
	"errors"
	"strings"
	"time"
)

// Ações registradas.
const (
	GradeSet             = "nota.lancar"
	GradeChange          = "nota.alterar"
	GradeSuggest         = "nota.sugerir"
	LiteracyPublish      = "letramento.publicar"
	LiteracyRevise       = "letramento.revisar"
	AssessmentPublic     = "avaliacao.publicar"
	PeriodClose          = "periodo.fechar"
	PeriodReopen         = "periodo.reabrir"
	CalendarChange       = "calendario.alterar"
	ClassStatus          = "turma.situacao"
	CoordinatorClasses   = "coordenacao.turmas"
	ClassRollover        = "turma.virada"
	StudentCreate        = "aluno.cadastrar"
	StudentUpdate        = "aluno.alterar"
	StudentStatus        = "aluno.situacao"
	StudentAccess        = "aluno.acesso"
	EnrollmentCreate     = "matricula.criar"
	EnrollmentEnd        = "matricula.encerrar"
	EnrollmentMove       = "matricula.transferir"
	TeacherInvite        = "professor.convidar"
	PrivacyExport        = "lgpd.exportar"
	PrivacyAnonymize     = "lgpd.anonimizar"
	PrivacyDelete        = "lgpd.excluir"
	ObservationRead      = "observacao.ler"
	ObservationCreate    = "observacao.registrar"
	ObservationEdit      = "observacao.alterar"
	ObservationDelete    = "observacao.excluir"
	InterventionCreate   = "intervencao.registrar"
	InterventionEdit     = "intervencao.alterar"
	InterventionStatus   = "intervencao.situacao"
	InterventionActivity = "intervencao.atividade"
	ExecutiveReport      = "gestao.relatorio_executivo"
	GuardianPortal       = "responsavel.portal"
	GuardianLink         = "responsavel.vincular"
	GuardianRevoke       = "responsavel.revogar"
	FluencyTeachers      = "letramento.professores"
)

// Origem da alteração.
const (
	OriginApp = "app"
)

// Change é um campo que mudou.
type Change struct {
	Field  string
	Before string
	After  string
}

// Entry é uma linha do histórico.
type Entry struct {
	ID          string
	TenantID    string
	At          time.Time
	ActorID     string
	ActorName   string
	ActorRole   string
	Action      string
	ClassIDs    []string
	Target      string
	TargetLabel string
	Changes     []Change
	Reason      string
	Origin      string
}

// New cria uma entrada válida.
func New(id, tenantID, actorID, actorName, actorRole, action, targetLabel string, now time.Time) (Entry, error) {
	entry := Entry{
		ID: id, TenantID: tenantID, ActorID: strings.TrimSpace(actorID), ActorName: strings.TrimSpace(actorName),
		ActorRole: strings.TrimSpace(actorRole), Action: strings.TrimSpace(action), TargetLabel: strings.TrimSpace(targetLabel),
		At: now, Origin: OriginApp, ClassIDs: []string{}, Changes: []Change{},
	}
	if entry.ActorID == "" {
		return Entry{}, errors.New("ator do histórico é obrigatório")
	}
	if entry.Action == "" {
		return Entry{}, errors.New("ação do histórico é obrigatória")
	}
	if entry.TenantID == "" {
		return Entry{}, errors.New("escola do histórico é obrigatória")
	}
	return entry, nil
}

// Group devolve o tipo usado no filtro da tela.
func (e Entry) Group() string {
	action := e.Action
	if i := strings.IndexByte(action, '.'); i > 0 {
		return action[:i]
	}
	return action
}
